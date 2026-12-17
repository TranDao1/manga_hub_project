package websocket

import (
	"log"
	"sync"
	"time"
)

const maxHistorySize = 50

type Room struct {
	ID         string
	Clients    map[*Client]bool
	Broadcast  chan ChatMessage
	Register   chan *Client
	Unregister chan *Client
	Shutdown   chan struct{}       // Signal to stop the room goroutine
	OnEmpty    func(roomID string) // Callback when room becomes empty
	History    []ChatMessage
	mu         sync.RWMutex // Protects the Clients map and History
}

func NewRoom(id string) *Room {
	return &Room{
		ID:         id,
		Broadcast:  make(chan ChatMessage),
		Register:   make(chan *Client),
		Unregister: make(chan *Client),
		Shutdown:   make(chan struct{}),
		Clients:    make(map[*Client]bool),
		History:    make([]ChatMessage, 0, maxHistorySize),
	}
}

func (r *Room) Run() {
	for {
		select {
		case <-r.Shutdown:
			log.Printf("[Room %s] Shutting down", r.ID)
			return

		case client := <-r.Register:
			r.mu.Lock()
			r.Clients[client] = true

			//	 Send chat history to newly joined client
			for _, msg := range r.History {
				select {
				case client.Send <- msg:
				default:
					// Client buffer full, skip
				}
			}

			// join notification
			joinMsg := ChatMessage{
				Type:      MsgSystem,
				Username:  "System",
				Message:   client.Username + " joined the chat",
				Timestamp: time.Now().Unix(),
				RoomID:    r.ID,
			}
			for c := range r.Clients {
				if c != client {
					select {
					case c.Send <- joinMsg:
					default:
					}
				}
			}
			r.mu.Unlock()
			log.Printf("[Room %s] Client %s joined. Total: %d", r.ID, client.Username, len(r.Clients))

		case client := <-r.Unregister:
			r.mu.Lock()
			if _, ok := r.Clients[client]; ok {
				delete(r.Clients, client)
				close(client.Send)

				// leave notification
				leaveMsg := ChatMessage{
					Type:      MsgSystem,
					Username:  "System",
					Message:   client.Username + " left the chat",
					Timestamp: time.Now().Unix(),
					RoomID:    r.ID,
				}
				for c := range r.Clients {
					select {
					case c.Send <- leaveMsg:
					default:
					}
				}
				log.Printf("[Room %s] Client %s left. Total: %d", r.ID, client.Username, len(r.Clients))

				// Check if room is empty and trigger cleanup
				if len(r.Clients) == 0 {
					r.mu.Unlock()
					if r.OnEmpty != nil {
						r.OnEmpty(r.ID)
					}
					return // Stop the room goroutine
				}
			}
			r.mu.Unlock()

		case message := <-r.Broadcast:
			r.mu.Lock()
			if message.Type == MsgChat {
				if len(r.History) >= maxHistorySize {
					r.History = r.History[1:] // Remove oldest message
				}
				r.History = append(r.History, message)
			}

			// Broadcast to all clients
			for client := range r.Clients {
				select {
				case client.Send <- message:
				default:
					close(client.Send)
					delete(r.Clients, client)
				}
			}
			r.mu.Unlock()
		}
	}
}

// GetUserList returns a list of usernames safely
func (r *Room) GetUserList() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var users []string
	for client := range r.Clients {
		users = append(users, client.Username)
	}
	return users
}
