package chat

import "time"

type Message struct {
	Name string    `json:"name"`
	To   string    `json:"to"`
	Text string    `json:"text"`
	Time time.Time `json:"time"`
}
