package satel

const troublePart3BitmapBytes = 15

// TroublePart3MaxRadioIndex is the highest one-based index reported by
// [Handler.OnTroublePart3] for each category. Indices are relative to their
// category, not panel zone IDs.
const TroublePart3MaxRadioIndex = troublePart3BitmapBytes * 8

// Trouble3Type is the trouble category for OnTroublePart3 (e.g. low battery, no communication).
type Trouble3Type int

const (
	ACU100ModuleJam Trouble3Type = iota
	LowBattery
	DeviceNoCommunication
	OutputNoCommunication
)
