package udp

import (
	"encoding/json"
	"fmt"
	"log"
	"net"
	"time"
)

// UDPClient represents a client connection to the UDP notification server
type UDPClient struct {
	clientID   string
	serverAddr *net.UDPAddr
	conn       *net.UDPConn
	handlers   map[MessageType]func(Message)
	stopChan   chan struct{}
}

// NewClient creates a new UDP client
func NewClient(serverAddress, clientID string) (*UDPClient, error) {
	serverAddr, err := net.ResolveUDPAddr("udp", serverAddress)
	if err != nil {
		return nil, fmt.Errorf("failed to resolve server address: %w", err)
	}

	conn, err := net.DialUDP("udp", nil, serverAddr)
	if err != nil {
		return nil, fmt.Errorf("failed to create UDP connection: %w", err)
	}

	client := &UDPClient{
		clientID:   clientID,
		serverAddr: serverAddr,
		conn:       conn,
		handlers:   make(map[MessageType]func(Message)),
		stopChan:   make(chan struct{}),
	}

	return client, nil
}

// Register registers the client with the server
func (c *UDPClient) Register() error {
	msg := Message{
		Type:      MsgTypeRegister,
		ClientID:  c.clientID,
		Timestamp: time.Now().Unix(),
		Data: map[string]interface{}{
			"client_id": c.clientID,
		},
	}

	if err := c.sendMessage(msg); err != nil {
		return fmt.Errorf("failed to register: %w", err)
	}

	log.Printf("Sent registration request as %s", c.clientID)

	// Start receiving messages
	go c.receiveMessages()

	return nil
}

// Unregister unregisters the client from the server
func (c *UDPClient) Unregister() error {
	msg := Message{
		Type:      MsgTypeUnregister,
		ClientID:  c.clientID,
		Timestamp: time.Now().Unix(),
	}

	if err := c.sendMessage(msg); err != nil {
		return fmt.Errorf("failed to unregister: %w", err)
	}

	log.Printf("Sent unregistration request")
	return nil
}

// SendHeartbeat sends a heartbeat message to the server
func (c *UDPClient) SendHeartbeat() error {
	msg := Message{
		Type:      MsgTypeHeartbeat,
		ClientID:  c.clientID,
		Timestamp: time.Now().Unix(),
	}

	return c.sendMessage(msg)
}

// OnMessage registers a handler for a specific message type
func (c *UDPClient) OnMessage(msgType MessageType, handler func(Message)) {
	c.handlers[msgType] = handler
}

// IsConnected returns true if connected to server
func (c *UDPClient) IsConnected() bool {
	return c.conn != nil
}

// Messages returns a channel for receiving messages (for compatibility)
func (c *UDPClient) Messages() <-chan Message {
	ch := make(chan Message, 10)
	// This is a compatibility method - messages are handled via OnMessage
	// Return empty channel
	go func() {
		<-c.stopChan
		close(ch)
	}()
	return ch
}

// sendMessage sends a message to the server
func (c *UDPClient) sendMessage(msg Message) error {
	data, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("failed to marshal message: %w", err)
	}

	_, err = c.conn.Write(data)
	if err != nil {
		return fmt.Errorf("failed to send message: %w", err)
	}

	return nil
}

// receiveMessages continuously receives and handles messages
func (c *UDPClient) receiveMessages() {
	buffer := make([]byte, 8192)

	for {
		select {
		case <-c.stopChan:
			return
		default:
			c.conn.SetReadDeadline(time.Now().Add(1 * time.Second))
			n, err := c.conn.Read(buffer)
			if err != nil {
				if netErr, ok := err.(net.Error); ok && netErr.Timeout() {
					continue
				}
				select {
				case <-c.stopChan:
					return
				default:
					log.Printf("Error receiving message: %v", err)
					continue
				}
			}

			var msg Message
			if err := json.Unmarshal(buffer[:n], &msg); err != nil {
				log.Printf("Error unmarshaling message: %v", err)
				continue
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

// StartHeartbeat starts sending periodic heartbeats
func (c *UDPClient) StartHeartbeat(interval time.Duration) {
	go func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()

		for {
			select {
			case <-ticker.C:
				if err := c.SendHeartbeat(); err != nil {
					log.Printf("Error sending heartbeat: %v", err)
				}
			case <-c.stopChan:
				return
			}
		}
	}()
}

// Close closes the client connection
func (c *UDPClient) Close() error {
	close(c.stopChan)
	if c.conn != nil {
		return c.conn.Close()
	}
	return nil
}
