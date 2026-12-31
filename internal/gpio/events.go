package gpio

import "time"

type InputChangedEvent struct {
	Edge      string        `json:"edge"`
	Chip      string        `json:"chip"`
	Pin       int           `json:"pin"`
	Timestamp time.Duration `json:"timestamp"`
}
