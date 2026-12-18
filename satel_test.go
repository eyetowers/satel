package satel

import (
	"bufio"
	"bytes"
	"fmt"
	"net"
	"testing"

	"github.com/stretchr/testify/require"
)

func appendBytes(bytes ...[]byte) []byte {
	newBytes := []byte{}
	for _, b := range bytes {
		newBytes = append(newBytes, b...)
	}
	return newBytes
}

func Test_Scan_Pass(t *testing.T) {

	garbageBytes := []byte{0xA6, 0x75, 0xF8, 0x23, 0xE9, 0x44, 0xC0, 0x5A, 0x0B, 0x9D}
	preamble := []byte{0xFE, 0xFE}
	postamble := []byte{0xFE, 0x0D}

	cases := []struct {
		name   string
		input  []byte
		expect [][]byte
	}{
		{
			name:   "single data bytes scan",
			input:  appendBytes(garbageBytes, preamble, []byte{0x01, 0xCD, 0xEF, 0x12, 0x34, 0x56, 0x78}, postamble, garbageBytes),
			expect: append([][]byte{}, []byte{0x01, 0xCD, 0xEF, 0x12, 0x34, 0x56, 0x78}),
		},
		{
			name:   "double data bytes scan",
			input:  appendBytes(preamble, []byte{0x01, 0xCD, 0xEF, 0x12, 0x34, 0x56, 0x78}, postamble, garbageBytes, preamble, []byte{0x02, 0xCD, 0xEF, 0x56, 0x78}, postamble),
			expect: append([][]byte{}, []byte{0x01, 0xCD, 0xEF, 0x12, 0x34, 0x56, 0x78}, []byte{0x02, 0xCD, 0xEF, 0x56, 0x78}),
		},
		{
			name:   "mutiple data bytes scan",
			input:  appendBytes(preamble, []byte{0x01, 0x56, 0x78}, postamble, garbageBytes, preamble, []byte{0x02, 0x01, 0x78}, postamble, garbageBytes, garbageBytes, preamble, []byte{0xCD, 0x00, 0x12, 0x34}, postamble),
			expect: [][]byte{{0x01, 0x56, 0x78}, {0x02, 0x01, 0x78}, {0xCD, 0x00, 0x12, 0x34}},
		},
		{
			name:   "start with garbage bytes",
			input:  appendBytes(garbageBytes, preamble, []byte{0x01, 0xCD, 0xEF, 0x12, 0x34, 0x56, 0x78}, postamble, garbageBytes, preamble, []byte{0x02, 0xCD, 0xEF, 0x56, 0x78}, postamble),
			expect: [][]byte{{0x01, 0xCD, 0xEF, 0x12, 0x34, 0x56, 0x78}, {0x02, 0xCD, 0xEF, 0x56, 0x78}},
		},
		{
			name:   "with special value 0xFE",
			input:  appendBytes(preamble, []byte{0x01, 0xCD, 0xEF, 0x12, 0xFE, 0xF0, 0x78}, postamble, garbageBytes, garbageBytes, preamble, []byte{0x02, 0xFE, 0xF0, 0xFE, 0xF0}, postamble),
			expect: [][]byte{{0x01, 0xCD, 0xEF, 0x12, 0xFE, 0x78}, {0x02, 0xFE, 0xFE}},
		},
		{
			name:   "with 0x0D cmd",
			input:  appendBytes(preamble, []byte{0x0D, 0x11, 0x11}, postamble),
			expect: [][]byte{{0x0D, 0x11, 0x11}},
		},
		{
			name:   "with spacial value 0xFE and start with garbage bytes",
			input:  appendBytes(garbageBytes, garbageBytes, preamble, []byte{0x01, 0xCD, 0xEF, 0x12, 0xFE, 0xF0, 0x78}, postamble, garbageBytes, garbageBytes, preamble, []byte{0x02, 0xFE, 0xF0, 0xFE, 0xF0}, postamble),
			expect: append([][]byte{}, []byte{0x01, 0xCD, 0xEF, 0x12, 0xFE, 0x78}, []byte{0x02, 0xFE, 0xFE}),
		},
		{
			name:   "bigger bytes with special value",
			input:  appendBytes(garbageBytes, preamble, []byte{0x01, 0x02, 0x03, 0x04, 0x05, 0x06, 0x07, 0x08, 0x09, 0x0A, 0x0B, 0x0C, 0x0D, 0x0E, 0x0F, 0x10, 0x11, 0x12, 0x13, 0x14, 0x15, 0x16, 0x17, 0x18, 0x19, 0x1A, 0x1B, 0xFE, 0xF0, 0x1E, 0x1F, 0x20}, postamble),
			expect: [][]byte{{0x01, 0x02, 0x03, 0x04, 0x05, 0x06, 0x07, 0x08, 0x09, 0x0A, 0x0B, 0x0C, 0x0D, 0x0E, 0x0F, 0x10, 0x11, 0x12, 0x13, 0x14, 0x15, 0x16, 0x17, 0x18, 0x19, 0x1A, 0x1B, 0xFE, 0x1E, 0x1F, 0x20}},
		},
		{
			name:   "mutiple preamble",
			input:  appendBytes(garbageBytes, preamble, preamble, preamble, []byte{0x01, 0xCD, 0xEF, 0x12, 0xFE, 0xF0, 0x78}, postamble, garbageBytes, garbageBytes, preamble, []byte{0x02, 0xFE, 0xF0, 0xFE, 0xF0}, postamble),
			expect: [][]byte{{0x01, 0xCD, 0xEF, 0x12, 0xFE, 0x78}, {0x02, 0xFE, 0xFE}},
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			// When.
			mockReader := bytes.NewReader(c.input)
			scanner := bufio.NewScanner(mockReader)
			scanner.Split(scan)

			result := [][]byte{}
			for scanner.Scan() {
				result = append(result, scanner.Bytes())
			}

			// Then.
			require.ErrorIs(t, scanner.Err(), nil)
			require.Equal(t, len(c.expect), len(result))
			for i := range result {
				require.Equal(t, c.expect[i], result[i])
			}
		})
	}
}

func Test_Scan_Fail(t *testing.T) {

	garbageBytes := []byte{0xA6, 0x75, 0xF8, 0x23, 0xE9, 0x44, 0xC0, 0x5A, 0x0B, 0x9D}
	preamble := []byte{0xFE, 0xFE}
	postamble := []byte{0xFE, 0x0D}

	cases := []struct {
		name  string
		input []byte
	}{
		{
			name:  "postamble before preamble",
			input: appendBytes(garbageBytes, postamble, []byte{0xFE, 0xCD, 0xEF, 0x12, 0x34, 0x56, 0x78}, preamble, garbageBytes),
		},
		{
			name:  "no preamble",
			input: appendBytes([]byte{0x01, 0xCD, 0xEF, 0x12, 0x34, 0x56, 0x78}, postamble, garbageBytes, []byte{0x02, 0xCD, 0xEF, 0x56, 0x78}, postamble),
		},
		{
			name:  "no escape byte for 0xFE",
			input: appendBytes(preamble, []byte{0x01, 0xCD, 0xEF, 0x12, 0xFE, 0x78}, postamble, garbageBytes, garbageBytes, preamble, []byte{0x02, 0xFE, 0xFE, 0xF0}, postamble),
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			// When.
			mockReader := bytes.NewReader(c.input)
			scanner := bufio.NewScanner(mockReader)
			scanner.Split(scan)

			for scanner.Scan() {
				scanner.Bytes()
			}

			// Then.
			require.Error(t, scanner.Err())
		})
	}
}

func Test_Frame(t *testing.T) {
	preamble := []byte{0xFE, 0xFE}
	postamble := []byte{0xFE, 0x0D}

	cases := []struct {
		name   string
		input  []byte
		expect []byte
	}{
		{
			name:   "normal",
			input:  []byte{0xA6, 0x75, 0xF8, 0x23, 0xE9, 0x44, 0xC0, 0x5A, 0x0B, 0x9D},
			expect: appendBytes(preamble, []byte{0xA6, 0x75, 0xF8, 0x23, 0xE9, 0x44, 0xC0, 0x5A, 0x0B, 0x9D}, crc([]byte{0xA6, 0x75, 0xF8, 0x23, 0xE9, 0x44, 0xC0, 0x5A, 0x0B, 0x9D}), postamble),
		},
		{
			name:   "with special byte",
			input:  []byte{0xA6, 0x75, 0xF8, 0x23, 0xE9, 0x44, 0xC0, 0xFE, 0x0B, 0x9D},
			expect: appendBytes(preamble, []byte{0xA6, 0x75, 0xF8, 0x23, 0xE9, 0x44, 0xC0, 0xFE, 0xF0, 0x0B, 0x9D}, crc([]byte{0xA6, 0x75, 0xF8, 0x23, 0xE9, 0x44, 0xC0, 0xFE, 0x0B, 0x9D}), postamble),
		},
		{
			name:   "with mutiple special byte",
			input:  []byte{0xA6, 0x75, 0xF8, 0x23, 0xE9, 0x44, 0xC0, 0xFE, 0xFE, 0x9D},
			expect: appendBytes(preamble, []byte{0xA6, 0x75, 0xF8, 0x23, 0xE9, 0x44, 0xC0, 0xFE, 0xF0, 0xFE, 0xF0, 0x9D}, crc([]byte{0xA6, 0x75, 0xF8, 0x23, 0xE9, 0x44, 0xC0, 0xFE, 0xFE, 0x9D}), postamble),
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			// When.
			result := frame(c.input...)

			// Then.
			require.Equal(t, c.expect, result)
		})
	}
}

func Test_TransformCode(t *testing.T) {
	cases := []struct {
		input  string
		expect []byte
	}{
		{
			"0",
			[]byte{0x0F, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF},
		},
		{
			"0000",
			[]byte{0x00, 0x00, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF},
		},
		{
			"000",
			[]byte{0x00, 0x0F, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF},
		},
		{
			"123456",
			[]byte{0x12, 0x34, 0x56, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF},
		},
		{
			"98124",
			[]byte{0x98, 0x12, 0x4F, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF},
		},
		{
			"12345678901234",
			[]byte{0x12, 0x34, 0x56, 0x78, 0x90, 0x12, 0x34, 0xFF},
		},
	}

	for _, c := range cases {
		t.Run(c.input, func(t *testing.T) {
			// When.
			result := transformCode(c.input)

			// Then.
			require.Equal(t, c.expect, result)
		})
	}
}

func TestSubscribe(t *testing.T) {
	cases := []struct {
		name   string
		input  []StateType
		expect []byte
	}{
		{
			"first eight states",
			[]StateType{
				ZoneViolation,
				ZoneTamper,
				ZoneAlarm,
				ZoneTamperAlarm,
				ZoneAlarmMemory,
				ZoneTamperAlarmMemory,
				ZoneBypass,
				ZoneNoViolationTrouble,
			},
			[]byte{0x7F, 0xFF, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00},
		},
		{
			"multiple bytes",
			[]StateType{
				ZoneViolation,
				ZoneTamper,
				ZoneAlarm,
				ZoneTamperAlarm,
				ZoneAlarmMemory,
				ZoneTamperAlarmMemory,
				ZoneBypass,
				ZoneNoViolationTrouble,
				TroublePart3,
			},
			[]byte{0x7F, 0xFF, 0x00, 0x00, 0x20, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00},
		},
		{
			"empty subscription",
			[]StateType{},
			[]byte{0x7F, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00},
		},
		{
			"partition states",
			[]StateType{
				ArmedPartition,
				PartitionArmedInMode2,
			},
			[]byte{0x7F, 0x00, 0x0C, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00},
		},
		{
			"last supported state",
			[]StateType{ZoneIsolate},
			[]byte{0x7F, 0x00, 0x00, 0x00, 0x00, 0x40, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00},
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			// Given.
			s, written := commandTestClient()

			// When.
			err := s.Subscribe(c.input...)

			// Then.
			require.NoError(t, err)
			require.Equal(t, frame(c.expect...), written.Bytes())
		})
	}
}

func TestSubscribeInvalidStateType(t *testing.T) {
	for _, invalid := range []StateType{ZoneIsolate + 1, 95, 96, 255} {
		t.Run(fmt.Sprintf("%d", invalid), func(t *testing.T) {
			// Given.
			s, written := commandTestClient()

			// When.
			err := s.Subscribe(ZoneViolation, invalid)

			// Then.
			require.ErrorIs(t, err, ErrInvalidStateType)
			require.False(t, ShouldReconnect(err))
			require.Zero(t, written.Len())
		})
	}
}

func TestStateTypeString(t *testing.T) {
	require.Equal(t, "zone-violation", ZoneViolation.String())
	require.Equal(t, "zone-isolate", ZoneIsolate.String())
	require.Equal(t, "StateType(39)", StateType(39).String())
	require.Equal(t, "StateType(255)", StateType(255).String())
}

func TestShouldReconnect(t *testing.T) {
	t.Run("terminal errors", func(t *testing.T) {
		require.True(t, ShouldReconnect(ErrTimeout))
		require.True(t, ShouldReconnect(ErrDisconnected))
		require.True(t, ShouldReconnect(ErrNoConnection))
		require.True(t, ShouldReconnect(ErrCrcNotMatch))
		require.True(t, ShouldReconnect(ErrCorruptedResponse))
		require.True(t, ShouldReconnect(fmt.Errorf("wrapped: %w", ErrProtocolViolation)))
	})

	t.Run("wrapped net.Error", func(t *testing.T) {
		netErr := &net.DNSError{IsTimeout: true}
		err := fmt.Errorf("read failed: %w", netErr)
		require.True(t, ShouldReconnect(err))
	})

	t.Run("non-terminal status error", func(t *testing.T) {
		err := fmt.Errorf("error response status received %q", NoAccess)
		require.False(t, ShouldReconnect(err))
	})

	t.Run("nil", func(t *testing.T) {
		require.False(t, ShouldReconnect(nil))
	})
}

func Test_decodeSatelDeviceInfo(t *testing.T) {
	// 14 bytes: model(1) + version(11) + language(1) + unused(1).
	// Version segments (1+2+4+2+2) = "1" "." "00" " " "2020" "-" "01" "-" "01" -> "1.00 2020-01-01"
	wellBehaved := []byte{
		0x00, 0x31, 0x30, 0x30, 0x32, 0x30, 0x32, 0x30,
		0x30, 0x31, 0x30, 0x31, 0x00, 0x00,
	}
	if len(wellBehaved) != 14 {
		t.Fatalf("test data must be 14 bytes, got %d", len(wellBehaved))
	}

	t.Run("well-behaved printable version", func(t *testing.T) {
		// Given.
		input := wellBehaved

		// When.
		model, version, lang, err := decodeSatelDeviceInfo(input...)

		// Then.
		require.NoError(t, err)
		require.Equal(t, device(0x00), model)
		require.Contains(t, version, "1.00")
		require.Contains(t, version, "2020")
		require.Equal(t, language(0), lang)
	})

	t.Run("non-printable bytes become question mark", func(t *testing.T) {
		// Given.
		bad := make([]byte, 14)
		copy(bad, wellBehaved)
		bad[6] = 0x00 // non-printable in version segment
		bad[9] = 0xFF

		// When.
		_, version, _, err := decodeSatelDeviceInfo(bad...)

		// Then.
		require.NoError(t, err)
		require.Contains(t, version, "?")
		for _, r := range version {
			require.True(t, r >= 0x20 && r <= 0x7E || r == '?', "version should be printable ASCII or ?, got %q", version)
		}
	})

	t.Run("wrong length returns error", func(t *testing.T) {
		// Given.
		shortPayload := wellBehaved[:13]
		longPayload := append(wellBehaved, 0)

		// When.
		_, _, _, errShort := decodeSatelDeviceInfo(shortPayload...)
		_, _, _, errLong := decodeSatelDeviceInfo(longPayload...)

		// Then.
		require.Error(t, errShort)
		require.Error(t, errLong)
	})
}

func commandTestClient() (*Satel, *bytes.Buffer) {
	var written bytes.Buffer
	s := &Satel{cmdSize: 16, usercode: transformCode("0000"), cmdTimeout: CmdTimeout}
	s.conn = stubConn{onWrite: func(data []byte) {
		written.Write(data)
		s.returnResponse(ResponseStatusCmd, byte(Ok))
	}}
	return s, &written
}

func TestInvalidArmMode(t *testing.T) {
	cases := []struct {
		name string
		arm  func(*Satel, int, int) error
	}{
		{"arm", (*Satel).ArmPartition},
		{"arm no delay", (*Satel).ArmPartitionNoDelay},
		{"force arm", (*Satel).ForceArmPartition},
		{"force arm no delay", (*Satel).ForceArmPartitionNoDelay},
	}
	for _, tc := range cases {
		for _, mode := range []int{-1, 4, 5, 256} {
			t.Run(fmt.Sprintf("%s/%d", tc.name, mode), func(t *testing.T) {
				// Given.
				s, written := commandTestClient()

				// When.
				err := tc.arm(s, mode, 1)

				// Then.
				require.ErrorIs(t, err, ErrInvalidMode)
				require.False(t, ShouldReconnect(err))
				require.Zero(t, written.Len())
			})
		}
	}
}

func TestAlarmCheckInvalidID(t *testing.T) {
	for _, id := range []int{-1, 0, 33, 256} {
		t.Run(fmt.Sprint(id), func(t *testing.T) {
			// Given.
			s, written := commandTestClient()

			// When.
			err := s.AlarmCheck(id)

			// Then.
			require.ErrorIs(t, err, ErrInvalidID)
			require.False(t, ShouldReconnect(err))
			require.Zero(t, written.Len())
		})
	}
}

func TestCommandBounds(t *testing.T) {
	cases := []struct {
		name       string
		cmd        byte
		bitmapSize int
		suffix     []byte
		send       func(*Satel, int) error
	}{
		{"arm", 0x81, 4, nil, func(s *Satel, id int) error { return s.ArmPartition(1, id) }},
		{"arm no delay", 0x82, 4, []byte{0x80}, func(s *Satel, id int) error { return s.ArmPartitionNoDelay(2, id) }},
		{"force arm", 0xA3, 4, nil, func(s *Satel, id int) error { return s.ForceArmPartition(3, id) }},
		{"force arm no delay", 0xA0, 4, []byte{0x80}, func(s *Satel, id int) error { return s.ForceArmPartitionNoDelay(0, id) }},
		{"disarm", 0x84, 4, nil, (*Satel).DisarmPartition},
		{"clear alarm", 0x85, 4, nil, (*Satel).ClearAlarm},
		{"bypass", 0x86, 16, nil, (*Satel).ZoneBypass},
		{"unbypass", 0x87, 16, nil, (*Satel).ZoneUnBypass},
		{"output on", 0x88, 16, nil, func(s *Satel, id int) error { return s.SetOutput(id, true) }},
		{"output off", 0x89, 16, nil, func(s *Satel, id int) error { return s.SetOutput(id, false) }},
	}
	for _, tc := range cases {
		maxID := tc.bitmapSize * 8
		for _, id := range []int{-1, 0, 1, maxID, maxID + 1, 256} {
			t.Run(fmt.Sprintf("%s/%d", tc.name, id), func(t *testing.T) {
				// Given.
				s, written := commandTestClient()

				// When.
				err := tc.send(s, id)

				// Then.
				bitmap := make([]byte, tc.bitmapSize)
				switch id {
				case 1:
					bitmap[0] = 0x01
				case maxID:
					bitmap[tc.bitmapSize-1] = 0x80
				default:
					require.ErrorIs(t, err, ErrInvalidID)
					require.False(t, ShouldReconnect(err))
					require.Zero(t, written.Len())
					return
				}
				require.NoError(t, err)
				require.Equal(t, frame(appendBytes([]byte{tc.cmd}, s.usercode, bitmap, tc.suffix)...), written.Bytes())
			})
		}
	}
}
