package websocket

import (
	"log"
	"sync"
)

type Hub struct {
	Rooms map[string]map[*Client]bool

	Register   chan *Client
	Unregister chan *Client

	Broadcast chan Message

	mutex sync.RWMutex
}

func NewHub() *Hub {
	return &Hub{
		Rooms:      make(map[string]map[*Client]bool),
		Register:   make(chan *Client),
		Unregister: make(chan *Client),
		Broadcast:  make(chan Message),
	}
}

func (h *Hub) Run() {
	for {
		select {
		case client := <-h.Register:
			h.mutex.Lock()

			if _, ok := h.Rooms[client.RoomID]; !ok {
				h.Rooms[client.RoomID] = make(map[*Client]bool)
			}

			h.Rooms[client.RoomID][client] = true

			go h.notifyUserJoined(client)
			h.mutex.Unlock()

			log.Printf("Cliente %s se unió a sala %s", client.ID, client.RoomID)

		case client := <-h.Unregister:
			h.mutex.Lock()
			if _, ok := h.Rooms[client.RoomID]; ok {
				if _, ok := h.Rooms[client.RoomID][client]; ok {
					delete(h.Rooms[client.RoomID], client)
					close(client.Send)

					if len(h.Rooms[client.RoomID]) == 0 {
						delete(h.Rooms, client.RoomID)
					}

					log.Printf("Cliente %s se desconectó de sala %s", client.ID, client.RoomID)
				}
			}
			h.mutex.Unlock()

		case message := <-h.Broadcast:
			h.mutex.Lock()

			for roomID, clients := range h.Rooms {
				for client := range clients {
					select {
					case client.Send <- message:
					default:
						close(client.Send)
						delete(clients, client)
					}
				}

				if len(clients) == 0 {
					delete(h.Rooms, roomID)
				}
			}
			h.mutex.Unlock()
		}
	}
}

func (h *Hub) notifyUserJoined(newClient *Client) {
	h.mutex.RLock()
	defer h.mutex.RUnlock()

	if clients, ok := h.Rooms[newClient.RoomID]; ok {
		for client := range clients {
			if client.ID != newClient.ID {
				select {
				case client.Send <- Message{
					Type:   UserJoined,
					RoomID: newClient.RoomID,
					UserID: newClient.ID,
					Payload: map[string]string{
						"userId":  newClient.ID,
						"message": "Un usuario se ha unido a la sala",
					},
				}:
				default:
				}
			}
		}
	}
}

func (h *Hub) GetRoomClients(roomID string) []string {
	h.mutex.RLock()
	defer h.mutex.RUnlock()

	var clients []string
	if roomClients, ok := h.Rooms[roomID]; ok {
		for client := range roomClients {
			clients = append(clients, client.ID)
		}
	}
	return clients
}
