package tcp

import (
	"encoding/json"
	"fmt"
	"log"
	"net"
	"sync"
	"time"
)

// MessageType defines the type of TCP message
type MessageType string

const (
	MsgTypeProgress   MessageType = "progress_update"
	MsgTypeConnect    MessageType = "connect"
	MsgTypeDisconnect MessageType = "disconnect"
	MsgTypeBroadcast  MessageType = "broadcast"
	MsgTypeHeartbeat  MessageType = "heartbeat"
)

// Message represents a TCP message using JSON protocol
type Message struct {
	Type      MessageType            `json:"type"`
	ClientID  string                 `json:"client_id,omitempty"`
	Timestamp int64                  `json:"timestamp"`
	Data      map[string]interface{} `json:"data,omitempty"`
}

// ProgressUpdate represents a user's reading progress
type ProgressUpdate struct {
	UserID         string `json:"user_id"`
	MangaID        string `json:"manga_id"`
	CurrentChapter int    `json:"current_chapter"`
	Status         string `json:"status"`
}

// Client represents a connected TCP client
type Client struct {
	ID       string
	Conn     net.Conn
	Server   *Server
	SendChan chan Message
}

// Server manages TCP connections and broadcasts
type Server struct {
	address    string
	listener   net.Listener
	clients    map[string]*Client
	mu         sync.RWMutex
	broadcast  chan Message
	register   chan *Client
	unregister chan *Client
	shutdown   chan struct{}
}

// NewServer creates a new TCP server
func NewServer(address string) *Server {
	return &Server{
		address:    address,
		clients:    make(map[string]*Client),
		broadcast:  make(chan Message, 100),
		register:   make(chan *Client),
		unregister: make(chan *Client),
		shutdown:   make(chan struct{}),
	}
}

// Start begins listening for TCP connections
func (s *Server) Start() error {
	listener, err := net.Listen("tcp", s.address)
	if err != nil {
		return fmt.Errorf("failed to start TCP server: %w", err)
	}
	s.listener = listener

	log.Printf("TCP Progress Sync Server started on %s", s.address)

	// Start the hub goroutine to manage clients and broadcasts
	go s.run()

	// Accept incoming connections
	go s.acceptConnections()

	return nil
}

// run manages client registration, unregistration, and broadcasting
func (s *Server) run() {
	for {
		select {
		case client := <-s.register:
			s.mu.Lock()
			s.clients[client.ID] = client
			s.mu.Unlock()
			log.Printf("Client connected: %s (Total: %d)", client.ID, len(s.clients))
			// Print connect notification to server console
			s.printBroadcast("CONNECT", fmt.Sprintf("Client %s joined", client.ID), nil)

		case client := <-s.unregister:
			s.mu.Lock()
			if _, ok := s.clients[client.ID]; ok {
				delete(s.clients, client.ID)
				close(client.SendChan)
			}
			s.mu.Unlock()
			log.Printf("Client disconnected: %s (Total: %d)", client.ID, len(s.clients))
			// Print disconnect notification to server console
			s.printBroadcast("DISCONNECT", fmt.Sprintf("Client %s left", client.ID), nil)

		case message := <-s.broadcast:
			s.broadcastMessage(message)
			// Print broadcast to server console
			s.printBroadcast(string(message.Type), "", message.Data)

		case <-s.shutdown:
			log.Println("Shutting down TCP server...")
			return
		}
	}
}

// printBroadcast prints a formatted broadcast message to the server console
func (s *Server) printBroadcast(eventType string, description string, data map[string]interface{}) {
	timestamp := time.Now().Format("15:04:05")

	fmt.Println()
	fmt.Println("┌─────────────────────────────────────────────────────────")
	fmt.Printf("│ 📡 BROADCAST [%s] - %s\n", timestamp, eventType)
	fmt.Println("├─────────────────────────────────────────────────────────")

	if description != "" {
		fmt.Printf("│ 📢 %s\n", description)
	}

	if data != nil {
		if userID, ok := data["user_id"].(string); ok {
			fmt.Printf("│ 👤 User: %s\n", userID)
		}
		if mangaID, ok := data["manga_id"].(string); ok {
			fmt.Printf("│ 📚 Manga ID: %s\n", mangaID)
		}
		if chapter, ok := data["current_chapter"]; ok {
			fmt.Printf("│ 📖 Chapter: %v\n", chapter)
		}
		if status, ok := data["status"].(string); ok {
			fmt.Printf("│ 📌 Status: %s\n", status)
		}
	}

	s.mu.RLock()
	clientCount := len(s.clients)
	s.mu.RUnlock()
	fmt.Printf("│ 🔗 Connected clients: %d\n", clientCount)
	fmt.Println("└─────────────────────────────────────────────────────────")
	fmt.Println()
}

// broadcastMessage sends a message to all connected clients
func (s *Server) broadcastMessage(message Message) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	for clientID, client := range s.clients {
		select {
		case client.SendChan <- message:
			// Message sent successfully
		default:
			// Client's send channel is full, skip
			log.Printf("Warning: Could not send message to client %s (channel full)", clientID)
		}
	}
}

// acceptConnections accepts incoming TCP connections
func (s *Server) acceptConnections() {
	for {
		conn, err := s.listener.Accept()
		if err != nil {
			select {
			case <-s.shutdown:
				return
			default:
				log.Printf("Error accepting connection: %v", err)
				continue
			}
		}

		// Handle new connection in a goroutine
		go s.handleConnection(conn)
	}
}

// handleConnection manages a single client connection
func (s *Server) handleConnection(conn net.Conn) {
	// Generate client ID based on remote address
	clientID := fmt.Sprintf("client_%s_%d", conn.RemoteAddr().String(), time.Now().Unix())

	client := &Client{
		ID:       clientID,
		Conn:     conn,
		Server:   s,
		SendChan: make(chan Message, 50),
	}

	// Register client
	s.register <- client

	// Start goroutines for reading and writing
	go client.writePump()
	go client.readPump()
}

// readPump reads messages from the client connection
func (c *Client) readPump() {
	defer func() {
		c.Server.unregister <- c
		c.Conn.Close()
	}()

	decoder := json.NewDecoder(c.Conn)

	for {
		var msg Message
		if err := decoder.Decode(&msg); err != nil {
			if err.Error() != "EOF" {
				log.Printf("Error reading from client %s: %v", c.ID, err)
			}
			break
		}

		// Add client ID and timestamp if not present
		if msg.ClientID == "" {
			msg.ClientID = c.ID
		}
		if msg.Timestamp == 0 {
			msg.Timestamp = time.Now().Unix()
		}

		// Handle different message types
		switch msg.Type {
		case MsgTypeProgress:
			// Broadcast progress update to all clients
			c.Server.broadcast <- msg
			log.Printf("Progress update from %s: %+v", c.ID, msg.Data)

		case MsgTypeHeartbeat:
			// Respond to heartbeat
			c.SendChan <- Message{
				Type:      MsgTypeHeartbeat,
				ClientID:  "server",
				Timestamp: time.Now().Unix(),
			}

		default:
			// Broadcast other messages
			c.Server.broadcast <- msg
		}
	}
}

// writePump writes messages to the client connection
func (c *Client) writePump() {
	encoder := json.NewEncoder(c.Conn)

	for message := range c.SendChan {
		if err := encoder.Encode(message); err != nil {
			log.Printf("Error writing to client %s: %v", c.ID, err)
			return
		}
	}
}

// Shutdown gracefully shuts down the server
func (s *Server) Shutdown() {
	close(s.shutdown)

	// Close all client connections
	s.mu.Lock()
	for _, client := range s.clients {
		client.Conn.Close()
	}
	s.mu.Unlock()

	if s.listener != nil {
		s.listener.Close()
	}

	log.Println("TCP server shutdown complete")
}

// BroadcastProgress broadcasts a progress update to all clients
func (s *Server) BroadcastProgress(progress ProgressUpdate) {
	message := Message{
		Type:      MsgTypeProgress,
		ClientID:  "server",
		Timestamp: time.Now().Unix(),
		Data: map[string]interface{}{
			"user_id":         progress.UserID,
			"manga_id":        progress.MangaID,
			"current_chapter": progress.CurrentChapter,
			"status":          progress.Status,
		},
	}
	s.broadcast <- message
}

// GetClientCount returns the number of connected clients
func (s *Server) GetClientCount() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.clients)
}
