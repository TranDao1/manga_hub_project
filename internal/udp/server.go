package udp

import (
	"encoding/json"
	"fmt"
	"log"
	"net"
	"sync"
	"time"
)

// MessageType defines the type of UDP message
type MessageType string

const (
	MsgTypeRegister     MessageType = "register"
	MsgTypeUnregister   MessageType = "unregister"
	MsgTypeNotification MessageType = "notification"
	MsgTypeAck          MessageType = "ack"
	MsgTypeHeartbeat    MessageType = "heartbeat"
)

// Message represents a UDP message using JSON protocol
type Message struct {
	Type      MessageType            `json:"type"`
	ClientID  string                 `json:"client_id,omitempty"`
	Timestamp int64                  `json:"timestamp"`
	Data      map[string]interface{} `json:"data,omitempty"`
}

// ChapterNotification represents a new chapter release notification
type ChapterNotification struct {
	MangaID      string `json:"manga_id"`
	MangaTitle   string `json:"manga_title"`
	ChapterNum   int    `json:"chapter_num"`
	ChapterTitle string `json:"chapter_title,omitempty"`
	ReleaseDate  int64  `json:"release_date"`
}

// Client represents a registered UDP client
type Client struct {
	ID       string
	Address  *net.UDPAddr
	LastSeen time.Time
}

// Server manages UDP connections and notifications
type Server struct {
	address   string
	conn      *net.UDPConn
	clients   map[string]*Client
	mu        sync.RWMutex
	shutdown  chan struct{}
	maxPacket int
}

// NewServer creates a new UDP notification server
func NewServer(address string) *Server {
	return &Server{
		address:   address,
		clients:   make(map[string]*Client),
		shutdown:  make(chan struct{}),
		maxPacket: 8192, // 8KB max packet size
	}
}

// Start begins listening for UDP messages
func (s *Server) Start() error {
	addr, err := net.ResolveUDPAddr("udp", s.address)
	if err != nil {
		return fmt.Errorf("failed to resolve UDP address: %w", err)
	}

	conn, err := net.ListenUDP("udp", addr)
	if err != nil {
		return fmt.Errorf("failed to start UDP server: %w", err)
	}
	s.conn = conn

	log.Printf("UDP Notification Server started on %s", s.address)

	// Start goroutines
	go s.handleMessages()
	go s.cleanupInactiveClients()

	return nil
}

// handleMessages continuously receives and processes UDP messages
func (s *Server) handleMessages() {
	buffer := make([]byte, s.maxPacket)

	for {
		select {
		case <-s.shutdown:
			return
		default:
			n, addr, err := s.conn.ReadFromUDP(buffer)
			if err != nil {
				select {
				case <-s.shutdown:
					return
				default:
					log.Printf("Error reading UDP message: %v", err)
					continue
				}
			}

			// Process message in a goroutine
			go s.processMessage(buffer[:n], addr)
		}
	}
}

// processMessage handles a single UDP message
func (s *Server) processMessage(data []byte, addr *net.UDPAddr) {
	var msg Message
	if err := json.Unmarshal(data, &msg); err != nil {
		log.Printf("Error unmarshaling message from %s: %v", addr.String(), err)
		return
	}

	// Add timestamp if not present
	if msg.Timestamp == 0 {
		msg.Timestamp = time.Now().Unix()
	}

	// Handle different message types
	switch msg.Type {
	case MsgTypeRegister:
		s.handleRegister(msg, addr)

	case MsgTypeUnregister:
		s.handleUnregister(msg, addr)

	case MsgTypeHeartbeat:
		s.handleHeartbeat(msg, addr)

	default:
		log.Printf("Unknown message type from %s: %s", addr.String(), msg.Type)
	}
}

// handleRegister registers a new client
func (s *Server) handleRegister(msg Message, addr *net.UDPAddr) {
	clientID := msg.ClientID
	if clientID == "" {
		clientID = addr.String()
	}

	s.mu.Lock()
	s.clients[clientID] = &Client{
		ID:       clientID,
		Address:  addr,
		LastSeen: time.Now(),
	}
	clientCount := len(s.clients)
	s.mu.Unlock()

	log.Printf("Client registered: %s from %s (Total: %d)", clientID, addr.String(), clientCount)

	// Print formatted registration to server console
	s.printEvent("REGISTER", clientID, map[string]interface{}{
		"address": addr.String(),
	})

	// Send acknowledgment
	ack := Message{
		Type:      MsgTypeAck,
		ClientID:  "server",
		Timestamp: time.Now().Unix(),
		Data: map[string]interface{}{
			"status":        "registered",
			"client_id":     clientID,
			"total_clients": clientCount,
		},
	}
	s.sendMessage(ack, addr)
}

// handleUnregister removes a client from the list
func (s *Server) handleUnregister(msg Message, addr *net.UDPAddr) {
	clientID := msg.ClientID
	if clientID == "" {
		clientID = addr.String()
	}

	s.mu.Lock()
	delete(s.clients, clientID)
	clientCount := len(s.clients)
	s.mu.Unlock()

	log.Printf("Client unregistered: %s from %s (Total: %d)", clientID, addr.String(), clientCount)

	// Print formatted unregistration to server console
	s.printEvent("UNREGISTER", clientID, map[string]interface{}{
		"address": addr.String(),
	})

	// Send acknowledgment
	ack := Message{
		Type:      MsgTypeAck,
		ClientID:  "server",
		Timestamp: time.Now().Unix(),
		Data: map[string]interface{}{
			"status":    "unregistered",
			"client_id": clientID,
		},
	}
	s.sendMessage(ack, addr)
}

// handleHeartbeat updates client's last seen time
func (s *Server) handleHeartbeat(msg Message, addr *net.UDPAddr) {
	clientID := msg.ClientID
	if clientID == "" {
		clientID = addr.String()
	}

	s.mu.Lock()
	if client, ok := s.clients[clientID]; ok {
		client.LastSeen = time.Now()
		log.Printf("Heartbeat received from: %s", clientID)
	}
	s.mu.Unlock()

	// Send acknowledgment
	ack := Message{
		Type:      MsgTypeAck,
		ClientID:  "server",
		Timestamp: time.Now().Unix(),
		Data: map[string]interface{}{
			"status": "alive",
		},
	}
	s.sendMessage(ack, addr)
}

// sendMessage sends a message to a specific address
func (s *Server) sendMessage(msg Message, addr *net.UDPAddr) {
	data, err := json.Marshal(msg)
	if err != nil {
		log.Printf("Error marshaling message: %v", err)
		return
	}

	_, err = s.conn.WriteToUDP(data, addr)
	if err != nil {
		log.Printf("Error sending message to %s: %v", addr.String(), err)
	}
}

// BroadcastNotification broadcasts a chapter release notification to all registered clients
func (s *Server) BroadcastNotification(notification ChapterNotification) {
	s.mu.RLock()
	totalClients := len(s.clients)

	if totalClients == 0 {
		s.mu.RUnlock()
		log.Println("No clients registered for notification broadcast")
		return
	}

	message := Message{
		Type:      MsgTypeNotification,
		ClientID:  "server",
		Timestamp: time.Now().Unix(),
		Data: map[string]interface{}{
			"manga_id":      notification.MangaID,
			"manga_title":   notification.MangaTitle,
			"chapter_num":   notification.ChapterNum,
			"chapter_title": notification.ChapterTitle,
			"release_date":  notification.ReleaseDate,
		},
	}

	data, err := json.Marshal(message)
	if err != nil {
		s.mu.RUnlock()
		log.Printf("Error marshaling notification: %v", err)
		return
	}

	// Broadcast to all clients
	successCount := 0
	for clientID, client := range s.clients {
		_, err := s.conn.WriteToUDP(data, client.Address)
		if err != nil {
			log.Printf("Error sending notification to client %s: %v", clientID, err)
		} else {
			successCount++
		}
	}
	s.mu.RUnlock()

	log.Printf("Notification broadcast: %s - Chapter %d (sent to %d/%d clients)",
		notification.MangaTitle, notification.ChapterNum, successCount, totalClients)

	// Print formatted notification to server console
	s.printNotification(notification, successCount, totalClients)
}

// cleanupInactiveClients removes clients that haven't sent heartbeat in 5 minutes
func (s *Server) cleanupInactiveClients() {
	ticker := time.NewTicker(1 * time.Minute)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			s.mu.Lock()
			now := time.Now()
			for clientID, client := range s.clients {
				if now.Sub(client.LastSeen) > 5*time.Minute {
					delete(s.clients, clientID)
					log.Printf("Removed inactive client: %s (last seen: %v)", clientID, client.LastSeen)
				}
			}
			s.mu.Unlock()

		case <-s.shutdown:
			return
		}
	}
}

// GetClientCount returns the number of registered clients
func (s *Server) GetClientCount() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.clients)
}

// GetClients returns a list of all registered clients
func (s *Server) GetClients() []Client {
	s.mu.RLock()
	defer s.mu.RUnlock()

	clients := make([]Client, 0, len(s.clients))
	for _, client := range s.clients {
		clients = append(clients, *client)
	}
	return clients
}

// Shutdown gracefully shuts down the server
func (s *Server) Shutdown() {
	close(s.shutdown)

	if s.conn != nil {
		s.conn.Close()
	}

	log.Println("UDP server shutdown complete")
}

// printEvent prints a formatted event message to the server console
func (s *Server) printEvent(eventType string, clientID string, data map[string]interface{}) {
	timestamp := time.Now().Format("15:04:05")

	fmt.Println()
	fmt.Println("┌─────────────────────────────────────────────────────────")
	fmt.Printf("│ 📡 UDP EVENT [%s] - %s\n", timestamp, eventType)
	fmt.Println("├─────────────────────────────────────────────────────────")

	if clientID != "" {
		fmt.Printf("│ 👤 Client ID: %s\n", clientID)
	}

	if data != nil {
		if address, ok := data["address"].(string); ok {
			fmt.Printf("│ 📍 Address: %s\n", address)
		}
	}

	s.mu.RLock()
	clientCount := len(s.clients)
	s.mu.RUnlock()
	fmt.Printf("│ 🔗 Registered clients: %d\n", clientCount)
	fmt.Println("└─────────────────────────────────────────────────────────")
	fmt.Println()
}

// printNotification prints a formatted notification broadcast to the server console
func (s *Server) printNotification(notification ChapterNotification, successCount, totalClients int) {
	timestamp := time.Now().Format("15:04:05")

	fmt.Println()
	fmt.Println("╔═════════════════════════════════════════════════════════")
	fmt.Printf("║ 🔔 NOTIFICATION BROADCAST [%s]\n", timestamp)
	fmt.Println("╠═════════════════════════════════════════════════════════")
	fmt.Printf("║ 📚 Manga: %s (ID: %s)\n", notification.MangaTitle, notification.MangaID)
	fmt.Printf("║ 📖 Chapter: %d\n", notification.ChapterNum)
	if notification.ChapterTitle != "" {
		fmt.Printf("║ 📝 Title: %s\n", notification.ChapterTitle)
	}
	fmt.Printf("║ 📤 Sent to: %d/%d clients\n", successCount, totalClients)
	fmt.Println("╚═════════════════════════════════════════════════════════")
	fmt.Println()
}
