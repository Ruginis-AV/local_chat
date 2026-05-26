package main

import (
	"Ruginis-AV_chat/internal/chat"
	"encoding/json"
	"log"
	"net/http"

	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

func wsHandler(hub *chat.Hub, w http.ResponseWriter, r *http.Request) {
	res := r.URL.Query().Get("name")

	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}

	client := &chat.Client{
		Conn: conn,
		Send: make(chan []byte, 256),
		Name: res,
		Hub:  hub,
	}

	client.Hub.Register <- client

	go client.WritePump()
	client.ReadPump()
}

func main() {
	hub := chat.NewHub()

	go hub.Run()

	mux := http.NewServeMux()
	mux.HandleFunc("/ws", func(w http.ResponseWriter, r *http.Request) { wsHandler(hub, w, r) })

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "static/index.html")
	})

	mux.HandleFunc("/users", func(w http.ResponseWriter, r *http.Request) {
    hub.Mu.Lock()
    names := make([]string, 0, len(hub.Clients))
    for name := range hub.Clients {
        names = append(names, name)
    }
    hub.Mu.Unlock()
    
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(names)})

	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))

	err := http.ListenAndServe(":8080", mux)
	if err != nil {
		log.Fatal(err)
		return
	}

}
