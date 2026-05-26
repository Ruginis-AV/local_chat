package chat

import (
	"encoding/json"
	"sync"
)

type Hub struct {
	Clients    map[string]*Client
	Register   chan *Client
	Unregister chan *Client
	Broadcast  chan []byte
	Mu         sync.Mutex
}

func NewHub() *Hub {
	return &Hub{
		Clients:    make(map[string]*Client),
		Register:   make(chan *Client),
		Unregister: make(chan *Client),
		Broadcast:  make(chan []byte),
	}
}

func (h *Hub) Run() {
	for {
		select {
		case client := <-h.Register:
			h.Mu.Lock()
			h.Clients[client.Name] = client
			h.Mu.Unlock()
		case client := <-h.Unregister:
			h.Mu.Lock()
			delete(h.Clients, client.Name)
			h.Mu.Unlock()
		case message := <-h.Broadcast:
			var msg Message
			json.Unmarshal(message, &msg)

			if msg.To == "" {
				for _, client := range h.Clients {
					client.Send <- message
				}
			} else {
				if target, ok := h.Clients[msg.To]; ok {
					target.Send <- message
				}
				if sender, ok := h.Clients[msg.Name]; ok {
					sender.Send <- message
				}
			}
		}
	}
}
