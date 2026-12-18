package satel

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/require"
)

type troublePart3Event struct {
	kind    Trouble3Type
	index   int
	trouble bool
	initial bool
}

type troublePart3Recorder struct {
	IgnoreHandler
	events []troublePart3Event
}

func (h *troublePart3Recorder) OnTroublePart3(index int, kind Trouble3Type, trouble, initial bool) {
	h.events = append(h.events, troublePart3Event{kind: kind, index: index, trouble: trouble, initial: initial})
}

func TestTroublePart3RadioIndices(t *testing.T) {
	// Given.
	// Start with four clear 15-byte bitmaps, then set the last low-battery bit.
	payload := append([]byte{byte(TroublePart3)}, make([]byte, 60)...)
	initial := frame(payload...)
	payload[30] = 0x80
	conn := stubConn{reader: bytes.NewReader(append(initial, frame(payload...)...))}
	h := &troublePart3Recorder{}
	s := &Satel{conn: conn, handler: h, done: make(chan bool)}

	// When.
	s.read()

	// Then.
	require.Equal(t, 120, TroublePart3MaxRadioIndex)
	kinds := []Trouble3Type{ACU100ModuleJam, LowBattery, DeviceNoCommunication, OutputNoCommunication}
	initialCount := len(kinds) * TroublePart3MaxRadioIndex
	require.Len(t, h.events, initialCount+1)
	for i, kind := range kinds {
		start := i * TroublePart3MaxRadioIndex
		for j := range TroublePart3MaxRadioIndex {
			want := troublePart3Event{kind: kind, index: j + 1, initial: true}
			require.Equal(t, want, h.events[start+j])
		}
	}
	require.Equal(t, troublePart3Event{
		kind: LowBattery, index: TroublePart3MaxRadioIndex, trouble: true,
	}, h.events[initialCount])
}
