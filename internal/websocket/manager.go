package websocket

import (
	"database/sql"
	"log"
	"strings"
	"sync"
	"time"
)

type Manager struct {
	rooms map[string]*Room
	mutex sync.RWMutex
	db    *sql.DB
}

func NewManager() *Manager {
	return &Manager{
		rooms: make(map[string]*Room),
	}
}

// NewManagerWithDB creates a Manager with database access for manga name lookup
func NewManagerWithDB(db *sql.DB) *Manager {
	return &Manager{
		rooms: make(map[string]*Room),
		db:    db,
	}
}

// SetDB sets the database connection for manga name lookup
func (m *Manager) SetDB(db *sql.DB) {
	m.db = db
}

// getMangaName looks up the manga name from the database
func (m *Manager) getMangaName(mangaID string) string {
	if m.db == nil {
		return mangaID
	}

	var title string
	err := m.db.QueryRow("SELECT title FROM manga WHERE id = ?", mangaID).Scan(&title)
	if err != nil || title == "" {
		return mangaID // Return ID if name not found
	}
	return title
}

func (m *Manager) GetOrCreateRoom(roomID string) *Room {
	m.mutex.Lock()
	defer m.mutex.Unlock()

	if room, exists := m.rooms[roomID]; exists {
		return room
	}

	newRoom := NewRoom(roomID)
	// Set callback to delete room when it becomes empty
	newRoom.OnEmpty = m.DeleteRoom
	m.rooms[roomID] = newRoom
	go newRoom.Run()

	log.Printf("Created new chat room: %s", roomID)
	return newRoom
}

// DeleteRoom removes an empty room from the manager
func (m *Manager) DeleteRoom(roomID string) {
	m.mutex.Lock()
	defer m.mutex.Unlock()

	if _, exists := m.rooms[roomID]; exists {
		delete(m.rooms, roomID)
		log.Printf("Deleted empty chat room: %s", roomID)
	}
}

// GetStats returns global statistics for /stats command
func (m *Manager) GetStats() *StatsMessage {
	m.mutex.RLock()
	defer m.mutex.RUnlock()

	totalUsers := 0
	details := make(map[string]int)

	for id, room := range m.rooms {
		room.mu.RLock()
		count := len(room.Clients)
		room.mu.RUnlock()

		// Use manga name instead of ID
		roomName := m.getMangaName(id)
		details[roomName] = count
		totalUsers += count
	}

	return &StatsMessage{
		TotalUsers:  totalUsers,
		TotalRooms:  len(m.rooms),
		RoomDetails: details,
	}
}

// BroadcastNotification sends an admin message to targets
func (m *Manager) BroadcastNotification(n Notification) {
	msg := ChatMessage{
		Type:      MsgNotification,
		Username:  "SYSTEM",
		Message:   n.Message, // Display text
		Timestamp: time.Now().Unix(),
	}

	m.mutex.RLock()
	defer m.mutex.RUnlock()

	// Logic to route the notification
	if n.Target == "all" {
		for _, room := range m.rooms {
			room.Broadcast <- msg
		}
	} else if strings.HasPrefix(n.Target, "room:") {
		targetRoom := strings.TrimPrefix(n.Target, "room:")
		if room, ok := m.rooms[targetRoom]; ok {
			room.Broadcast <- msg
		}
	} else if strings.HasPrefix(n.Target, "user:") {
		targetUser := strings.TrimPrefix(n.Target, "user:")
		// We have to search all rooms for this user
		for _, room := range m.rooms {
			room.mu.RLock()
			for client := range room.Clients {
				if client.Username == targetUser {
					client.Send <- msg
				}
			}
			room.mu.RUnlock()
		}
	}
}
