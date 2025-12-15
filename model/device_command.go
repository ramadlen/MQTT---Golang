package model

type DeviceCommand struct {
	DeviceID string `json:"device_id"`
	Command  string `json:"command"` // ON | OFF
}
