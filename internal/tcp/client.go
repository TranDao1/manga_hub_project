package tcp

import (
	"encoding/json"
	"fmt"
	"log"
	"net"
	"time"
)

// TCPClient represents a client connection to the TCP server
type TCPClient struct {
	address  string
	conn     net.Conn
	encoder  *json.Encoder
	decoder  *json.Decoder
	handlers map[MessageType]func(Message)
	stopChan chan struct{}
}

// NewClient creates a new TCP client
func NewClient(address string) *TCPClient {
	return &TCPClient{
		address:  address,
		handlers: make(map[MessageType]func(Message)),
		stopChan: make(chan struct{}),
	}
}

// Connect establishes a connection to the TCP server
func (c *TCPClient) Connect() error {
	conn, err := net.Dial("tcp", c.address)
	if err != nil {
		return fmt.Errorf("failed to connect: %w", err)
	}

	c.conn = conn
	c.encoder = json.NewEncoder(conn)
	c.decoder = json.NewDecoder(conn)

	log.Printf("Connected to TCP server at %s", c.address)

	// Start receiving messages
	go c.receiveMessages()

	return nil
}

// IsConnected returns true if connected to server
func (c *TCPClient) IsConnected() bool {
	return c.conn != nil
}

// Messages returns a channel for receiving messages (for compatibility)
func (c *TCPClient) Messages() <-chan Message {
	ch := make(chan Message, 10)
	// This is a compatibility method - messages are handled via OnMessage
	// Return empty channel
	go func() {
		<-c.stopChan
		close(ch)
	}()
	return ch
}

// OnMessage registers a handler for a specific message type
func (c *TCPClient) OnMessage(msgType MessageType, handler func(Message)) {
	c.handlers[msgType] = handler
}

// SendProgress sends a progress update to the server
func (c *TCPClient) SendProgress(userID, mangaID string, currentChapter int, status string) error {
	message := Message{
		Type:      MsgTypeProgress,
		Timestamp: time.Now().Unix(),
		Data: map[string]interface{}{
			"user_id":         userID,
			"manga_id":        mangaID,
			"current_chapter": currentChapter,
			"status":          status,
		},
	}

	return c.SendMessage(message)
}

// SendMessage sends a message to the server
func (c *TCPClient) SendMessage(msg Message) error {
	if c.conn == nil {
		return fmt.Errorf("not connected")
	}

	if msg.Timestamp == 0 {
		msg.Timestamp = time.Now().Unix()
	}

	return c.encoder.Encode(msg)
}

// SendHeartbeat sends a heartbeat message
func (c *TCPClient) SendHeartbeat() error {
	return c.SendMessage(Message{
		Type:      MsgTypeHeartbeat,
		Timestamp: time.Now().Unix(),
	})
}

// receiveMessages continuously receives and handles messages
func (c *TCPClient) receiveMessages() {
	for {
		select {
		case <-c.stopChan:
			return
		default:
			var msg Message
			if err := c.decoder.Decode(&msg); err != nil {
				if err.Error() != "EOF" {
					log.Printf("Error receiving message: %v", err)
				}
				return
			}

			// Call registered handler for this message type
			if handler, ok := c.handlers[msg.Type]; ok {
				go handler(msg)
			} else {
				// Default handler: just log
				log.Printf("Received message [%s]: %+v", msg.Type, msg.Data)
			}
		}
	}
}

// Close closes the connection
func (c *TCPClient) Close() error {
	close(c.stopChan)
	if c.conn != nil {
		return c.conn.Close()
	}
	return nil
}

// StartHeartbeat starts sending periodic heartbeats
func (c *TCPClient) StartHeartbeat(interval time.Duration) {
	go func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()

		for {
			select {
			case <-ticker.C:
				if err := c.SendHeartbeat(); err != nil {
					log.Printf("Error sending heartbeat: %v", err)
					return
				}
			case <-c.stopChan:
				return
			}
		}
	}()
}
