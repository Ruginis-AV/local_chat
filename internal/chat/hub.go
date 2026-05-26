package chat

import "sync"

type Hub struct {
	Clients    map[*Client]bool
	Register   chan *Client
	Unregister chan *Client
	Broadcast  chan []byte
	Mu         sync.Mutex
}

func NewHub() *Hub {
	return &Hub{
		Clients: make(map[*Client]bool),
		Register: make(chan *Client),
		Unregister: make(chan *Client),
		Broadcast: make(chan []byte),
	}
}

func (h *Hub) Run() {
	for {
		select {
		case client := <- h.Register:
			h.Mu.Lock()
			h.Clients[client] = true
			h.Mu.Unlock()
		case client := <- h.Unregister:
			h.Mu.Lock()
			delete(h.Clients, client)
			h.Mu.Unlock()
		case message := <- h.Broadcast:
			for client := range h.Clients {
				client.Send <- message
			}
		}
	}
}