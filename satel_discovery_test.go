package satel

import (
	"bufio"
	"fmt"
	"net"
	"testing"

	"github.com/stretchr/testify/require"
)

// Device types for command 0xEE.
const (
	partitionKind = 0x00
	outputKind    = 0x04
	zoneKind      = 0x05
)

type deviceQuery struct {
	kind, id byte
}

func deviceReply(kind, id, function byte, name string, extra ...byte) []byte {
	data := fmt.Appendf([]byte{ReadDeviceCmd, kind, id, function}, "%-16s", name)
	return frame(append(data, extra...)...)
}

// discoveryClient simulates a panel with sparse device replies. Unlisted devices
// return "not found". Check the complete request history after the server stops.
func discoveryClient(t *testing.T, model device, replies map[deviceQuery][]byte, wantIDs map[byte][]byte) *Satel {
	t.Helper()
	client, panel := net.Pipe()
	done := make(chan struct{})
	ids := make(map[byte][]byte)
	go func() {
		defer close(done)
		defer silentClose(panel)
		scanner := bufio.NewScanner(panel)
		scanner.Split(scan)
		for scanner.Scan() {
			cmd, data, err := decomposePayload(scanner.Bytes()...)
			if err != nil {
				t.Errorf("reading request: %v", err)
				return
			}
			var reply []byte
			switch cmd {
			case SatelDeviceInfoCmd:
				info := append([]byte{cmd, byte(model)}, "12120230221"...)
				reply = frame(append(info, byte(English), 0)...)
			case SatelDeviceVersion:
				reply = frame(ResponseStatusCmd, byte(Ok))
			case ReadDeviceCmd:
				if len(data) != 2 {
					t.Errorf("unexpected device query: %x", data)
					return
				}
				kind, id := data[0], data[1]
				ids[kind] = append(ids[kind], id)
				reply = replies[deviceQuery{kind, id}]
				if reply == nil {
					reply = frame(ResponseStatusCmd, byte(OtherError))
				}
			default:
				t.Errorf("unexpected command: %x", cmd)
				return
			}
			if _, err := panel.Write(reply); err != nil {
				return
			}
		}
	}()

	s, err := NewWithConn(client, "0000")
	t.Cleanup(func() {
		if s != nil {
			silentClose(s)
		}
		<-done
		require.Equal(t, wantIDs, ids)
	})
	require.NoError(t, err)
	return s
}

func TestDiscovery(t *testing.T) {
	cases := []struct {
		model      device
		capacity   int
		lastWireID byte
	}{
		{INTEGRA24, 24, 24},
		{INTEGRA32, 32, 32},
		{INTEGRA64, 64, 64},
		{INTEGRA128, 128, 128},
		{INTEGRA256Plus, 256, 0},
	}
	for _, tc := range cases {
		for _, configured := range []bool{true, false} {
			t.Run(fmt.Sprintf("%s/lastConfigured=%t", tc.model, configured), func(t *testing.T) {
				// Given.
				ids := make([]byte, tc.capacity)
				for i := range ids {
					ids[i] = byte(i + 1)
				}
				partition := Partition{ID: 2, Name: "Home"}
				replies := map[deviceQuery][]byte{
					{partitionKind, 2}: deviceReply(partitionKind, 2, 0, "Home"),
					{zoneKind, 1}:      deviceReply(zoneKind, 1, 0, "Door", 2),
					{outputKind, 1}:    deviceReply(outputKind, 1, byte(NotUsed), "Unused"),
				}
				wantZones := []Zone{{ID: 1, Name: "Door", Partition: partition}}
				wantOutputs := []Output{{ID: 1, Name: "Unused", Function: NotUsed}}
				if configured {
					replies[deviceQuery{zoneKind, tc.lastWireID}] = deviceReply(zoneKind, tc.lastWireID, 0, "Window", 2)
					replies[deviceQuery{outputKind, tc.lastWireID}] = deviceReply(outputKind, tc.lastWireID, byte(BiSwitch), "Lights")
					last := uint64(tc.capacity)
					wantZones = append(wantZones, Zone{ID: last, Name: "Window", Partition: partition})
					wantOutputs = append(wantOutputs, Output{ID: last, Name: "Lights", Function: BiSwitch})
				}
				s := discoveryClient(t, tc.model, replies, map[byte][]byte{partitionKind: {2}, zoneKind: ids, outputKind: ids})

				// When.
				zones, zoneErr := s.GetZones()
				outputs, outputErr := s.GetOutputs()

				// Then.
				require.NoError(t, zoneErr)
				require.NoError(t, outputErr)
				require.Equal(t, wantZones, zones)
				require.Equal(t, wantOutputs, outputs)
			})
		}
	}
}

func TestDiscoveryStopsOnError(t *testing.T) {
	cases := []struct {
		name    string
		kind    byte
		reply   []byte
		wantIDs map[byte][]byte
		wantErr error
	}{
		{
			"wrong zone ID", zoneKind, deviceReply(zoneKind, 3, 0, "Window", 1),
			map[byte][]byte{zoneKind: {1, 2}}, ErrProtocolViolation,
		},
		{
			"wrong output ID", outputKind, deviceReply(outputKind, 3, byte(BiSwitch), "Lights"),
			map[byte][]byte{outputKind: {1, 2}}, ErrProtocolViolation,
		},
		{
			"wrong device type", outputKind, deviceReply(partitionKind, 2, 0, "Home"),
			map[byte][]byte{outputKind: {1, 2}}, ErrProtocolViolation,
		},
		{
			"unexpected status", outputKind, frame(ResponseStatusCmd, byte(NoAccess)),
			map[byte][]byte{outputKind: {1, 2}}, ErrProtocolViolation,
		},
		{
			"missing partition", zoneKind, deviceReply(zoneKind, 2, 0, "Window", 1),
			map[byte][]byte{zoneKind: {1, 2}, partitionKind: {1}}, ErrDeviceNotFound,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// Given.
			replies := map[deviceQuery][]byte{{tc.kind, 2}: tc.reply}
			s := discoveryClient(t, INTEGRA32, replies, tc.wantIDs)

			// When.
			var err error
			if tc.kind == zoneKind {
				_, err = s.GetZones()
			} else {
				_, err = s.GetOutputs()
			}

			// Then.
			require.ErrorIs(t, err, tc.wantErr)
		})
	}
}
