package satel

import (
	"net"
	"testing"

	"github.com/stretchr/testify/require"
)

type troublePart3Event struct {
	kind  Trouble3Type
	index int
}

type troublePart3Recorder struct {
	IgnoreHandler
	events []troublePart3Event
}

func (h *troublePart3Recorder) OnTroublePart3(index int, kind Trouble3Type, _, _ bool) {
	h.events = append(h.events, troublePart3Event{kind, index})
}

func TestTroublePart3RadioIndices(t *testing.T) {
	// Given.
	client, panel := net.Pipe()
	h := &troublePart3Recorder{}
	s := &Satel{conn: client, handler: h, done: make(chan bool)}
	// An initial Trouble Part 3 frame reports all bits of four 15-byte bitmaps.
	payload := append([]byte{byte(TroublePart3)}, make([]byte, 60)...)

	// When.
	go s.read()
	_, err := panel.Write(frame(payload...))
	require.NoError(t, err)
	require.NoError(t, panel.Close())
	<-s.done

	// Then.
	require.Equal(t, 120, TroublePart3MaxRadioIndex)
	kinds := []Trouble3Type{ACU100ModuleJam, LowBattery, DeviceNoCommunication, OutputNoCommunication}
	require.Len(t, h.events, len(kinds)*TroublePart3MaxRadioIndex)
	for i, kind := range kinds {
		start := i * TroublePart3MaxRadioIndex
		for j := range TroublePart3MaxRadioIndex {
			require.Equal(t, troublePart3Event{kind, j + 1}, h.events[start+j])
		}
	}
}
