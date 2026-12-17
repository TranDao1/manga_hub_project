package cli

import (
	"encoding/json"
	"fmt"
	"net"
	"strings"
	"time"
)

// PeerConnection represents an active connection to another MangaHub node
type PeerConnection struct {
	Address       string
	Conn          net.Conn
	Connected     bool
	LastPing      time.Time
	stopHeartbeat chan struct{}
}

// promptPeerConnection prompts the user to connect to a peer at startup
func (c *CLI) promptPeerConnection() {
	fmt.Println("\n╔════════════════════════════════════════╗")
	fmt.Println("║         🔗 Peer Connection Setup        ║")
	fmt.Println("╚════════════════════════════════════════╝")

	confirm := c.readInput("\nWould you like to connect to a peer? (y/n): ")
	if strings.ToLower(confirm) != "y" {
		fmt.Println("⏭️  Skipping peer connection...")
		return
	}

	peerIP := c.readInput("Enter peer IP address: ")
	if peerIP == "" {
		fmt.Println("❌ IP address cannot be empty. Skipping peer connection.")
		return
	}

	// Default to TCP port from settings
	peerPort := c.readInput("Enter peer TCP port (default: 9090): ")
	if peerPort == "" {
		peerPort = "9090"
	}

	address := fmt.Sprintf("%s:%s", peerIP, peerPort)
	fmt.Printf("\n🔄 Attempting to connect to %s...\n", address)

	// Attempt connection with timeout
	conn, err := net.DialTimeout("tcp", address, 5*time.Second)
	if err != nil {
		fmt.Printf("❌ Failed to connect to peer: %v\n", err)
		fmt.Println("You can try again later from the Peer Connection menu.")
		return
	}

	c.peerConn = &PeerConnection{
		Address:       address,
		Conn:          conn,
		Connected:     true,
		LastPing:      time.Now(),
		stopHeartbeat: make(chan struct{}),
	}

	fmt.Printf("✅ Successfully connected to peer at %s\n", address)

	// Update settings to use peer IP for TCP and UDP servers
	c.settings.TCPServerAddr = address
	// Use same IP but with UDP port (9091)
	c.settings.UDPServerAddr = fmt.Sprintf("%s:9091", peerIP)
	fmt.Printf("📡 TCP server address set to: %s\n", c.settings.TCPServerAddr)
	fmt.Printf("📡 UDP server address set to: %s\n", c.settings.UDPServerAddr)

	// Start heartbeat to keep connection alive
	go c.startPeerHeartbeat()

	// Start listening for messages from peer in background
	go c.listenToPeer()
}

// peerMenu displays the peer connection menu
func (c *CLI) peerMenu() error {
	c.clearScreen()
	fmt.Println("\n╔════════════════════════════════════════╗")
	fmt.Println("║         🔗 Peer Connection              ║")
	fmt.Println("╚════════════════════════════════════════╝")

	// Display current status
	if c.peerConn != nil && c.peerConn.Connected {
		fmt.Printf("\n✅ Connected to peer: %s\n", c.peerConn.Address)
		fmt.Printf("   Last ping: %s\n", c.peerConn.LastPing.Format(time.RFC3339))
	} else {
		fmt.Println("\n❌ Not connected to any peer")
	}

	fmt.Println("\n📋 Options:")
	fmt.Println("  1. Connect to a peer")
	fmt.Println("  2. Disconnect from peer")
	fmt.Println("  3. Send test message to peer")
	fmt.Println("  4. View connection status")
	fmt.Println("  5. Back")

	choice := c.readInput("\nSelect option (1-5): ")

	switch choice {
	case "1":
		c.connectToPeer()
	case "2":
		c.disconnectFromPeer()
	case "3":
		c.sendTestMessageToPeer()
	case "4":
		c.viewPeerStatus()
	case "5":
		return nil
	default:
		fmt.Println("❌ Invalid option")
	}

	c.readInput("\nPress Enter to continue...")
	return c.peerMenu()
}

// connectToPeer establishes a connection to another MangaHub node
func (c *CLI) connectToPeer() {
	if c.peerConn != nil && c.peerConn.Connected {
		fmt.Printf("\n⚠️ Already connected to peer at %s\n", c.peerConn.Address)
		confirm := c.readInput("Disconnect and connect to new peer? (y/n): ")
		if strings.ToLower(confirm) != "y" {
			return
		}
		c.disconnectFromPeer()
	}

	fmt.Println("\n🔗 Connect to Peer")
	fmt.Println("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")

	peerIP := c.readInput("Enter peer IP address: ")
	if peerIP == "" {
		fmt.Println("❌ IP address cannot be empty")
		return
	}

	// Default to TCP port from settings
	peerPort := c.readInput("Enter peer TCP port (default: 9090): ")
	if peerPort == "" {
		peerPort = "9090"
	}

	address := fmt.Sprintf("%s:%s", peerIP, peerPort)
	fmt.Printf("\n🔄 Attempting to connect to %s...\n", address)

	// Attempt connection with timeout
	conn, err := net.DialTimeout("tcp", address, 5*time.Second)
	if err != nil {
		fmt.Printf("❌ Failed to connect to peer: %v\n", err)
		return
	}

	c.peerConn = &PeerConnection{
		Address:       address,
		Conn:          conn,
		Connected:     true,
		LastPing:      time.Now(),
		stopHeartbeat: make(chan struct{}),
	}

	fmt.Printf("✅ Successfully connected to peer at %s\n", address)

	// Update settings to use peer IP for TCP and UDP servers
	c.settings.TCPServerAddr = address
	// Use same IP but with UDP port (9091)
	c.settings.UDPServerAddr = fmt.Sprintf("%s:9091", peerIP)
	fmt.Printf("📡 TCP server address set to: %s\n", c.settings.TCPServerAddr)
	fmt.Printf("📡 UDP server address set to: %s\n", c.settings.UDPServerAddr)

	// Start heartbeat to keep connection alive
	go c.startPeerHeartbeat()

	// Start listening for messages from peer in background
	go c.listenToPeer()
}

// startPeerHeartbeat sends periodic pings to keep the connection alive
func (c *CLI) startPeerHeartbeat() {
	ticker := time.NewTicker(15 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			if c.peerConn == nil || !c.peerConn.Connected {
				return
			}

			// Send heartbeat ping
			heartbeat := map[string]interface{}{
				"type":      "heartbeat",
				"timestamp": time.Now().Unix(),
			}
			data, _ := json.Marshal(heartbeat)
			// Add newline for JSON decoder on server side
			data = append(data, '\n')

			c.peerConn.Conn.SetWriteDeadline(time.Now().Add(5 * time.Second))
			_, err := c.peerConn.Conn.Write(data)
			if err != nil {
				if c.peerConn != nil && c.peerConn.Connected {
					c.peerConn.Connected = false
				}
				return
			}
		case <-c.peerConn.stopHeartbeat:
			return
		}
	}
}

// listenToPeer receives messages from the connected peer
func (c *CLI) listenToPeer() {
	if c.peerConn == nil || c.peerConn.Conn == nil {
		return
	}

	buffer := make([]byte, 4096)
	for {
		if c.peerConn == nil || !c.peerConn.Connected {
			return
		}

		// Set read deadline to detect connection issues
		c.peerConn.Conn.SetReadDeadline(time.Now().Add(60 * time.Second))

		n, err := c.peerConn.Conn.Read(buffer)
		if err != nil {
			// Check if it's a timeout error - if so, continue waiting
			if netErr, ok := err.(net.Error); ok && netErr.Timeout() {
				// Timeout is expected when no messages, just continue
				continue
			}
			if c.peerConn != nil && c.peerConn.Connected {
				fmt.Printf("\n⚠️ Peer connection lost: %v\n", err)
				c.peerConn.Connected = false
			}
			return
		}

		message := string(buffer[:n])
		c.peerConn.LastPing = time.Now()

		// Try to parse as JSON for formatted display
		var jsonMsg map[string]interface{}
		if err := json.Unmarshal(buffer[:n], &jsonMsg); err == nil {
			// Skip heartbeat messages silently
			if msgType, ok := jsonMsg["type"].(string); ok && msgType == "heartbeat" {
				continue
			}
			// It's JSON - format nicely
			fmt.Printf("\n📩 [PEER] Message received:\n")
			if msgType, ok := jsonMsg["type"].(string); ok {
				fmt.Printf("   Type: %s\n", msgType)
			}
			if data, ok := jsonMsg["data"].(map[string]interface{}); ok {
				for key, value := range data {
					fmt.Printf("   %s: %v\n", key, value)
				}
			}
		} else {
			// Plain text message
			fmt.Printf("\n📩 [PEER] %s\n", message)
		}
		fmt.Print("> ")
	}
}

// disconnectFromPeer closes the peer connection
func (c *CLI) disconnectFromPeer() {
	if c.peerConn == nil || !c.peerConn.Connected {
		fmt.Println("\n❌ Not connected to any peer")
		return
	}

	address := c.peerConn.Address

	// Stop heartbeat
	if c.peerConn.stopHeartbeat != nil {
		close(c.peerConn.stopHeartbeat)
	}

	c.peerConn.Conn.Close()
	c.peerConn.Connected = false
	c.peerConn = nil

	fmt.Printf("\n✅ Disconnected from peer at %s\n", address)
}

// sendTestMessageToPeer sends a test message to verify the connection
func (c *CLI) sendTestMessageToPeer() {
	if c.peerConn == nil || !c.peerConn.Connected {
		fmt.Println("\n❌ Not connected to any peer")
		return
	}

	// Create test message using broadcast type so server will relay it
	testMsg := map[string]interface{}{
		"type":      "broadcast",
		"timestamp": time.Now().Unix(),
		"client_id": c.currentUser.ID,
		"data": map[string]interface{}{
			"message":  "Hello from MangaHub CLI!",
			"username": c.currentUser.Username,
		},
	}

	data, err := json.Marshal(testMsg)
	if err != nil {
		fmt.Printf("❌ Failed to create message: %v\n", err)
		return
	}

	// Add newline for JSON decoder on server side
	data = append(data, '\n')

	fmt.Println("\n📤 Sending test message to peer...")

	// Set write deadline before sending
	c.peerConn.Conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
	_, err = c.peerConn.Conn.Write(data)
	if err != nil {
		fmt.Printf("❌ Failed to send message: %v\n", err)
		c.peerConn.Connected = false
		return
	}

	c.peerConn.LastPing = time.Now()
	fmt.Println("✅ Test message sent successfully!")
}

// viewPeerStatus displays detailed connection status
func (c *CLI) viewPeerStatus() {
	fmt.Println("\n╔════════════════════════════════════════╗")
	fmt.Println("║          📊 Peer Status                 ║")
	fmt.Println("╚════════════════════════════════════════╝")

	if c.peerConn == nil {
		fmt.Println("\n❌ No peer connection initialized")
		return
	}

	fmt.Printf("\n📋 Connection Details:\n")
	fmt.Printf("   Address: %s\n", c.peerConn.Address)

	if c.peerConn.Connected {
		fmt.Println("   Status: ✅ Connected")
		fmt.Printf("   Last Activity: %s\n", c.peerConn.LastPing.Format(time.RFC3339))
		duration := time.Since(c.peerConn.LastPing)
		fmt.Printf("   Time Since Last Activity: %s\n", duration.Round(time.Second))
	} else {
		fmt.Println("   Status: ❌ Disconnected")
	}

	// Display current user info
	fmt.Printf("\n👤 Local Client Info:\n")
	fmt.Printf("   User ID: %s\n", c.currentUser.ID)
	fmt.Printf("   Username: %s\n", c.currentUser.Username)
	fmt.Printf("   TCP Server: %s\n", c.settings.TCPServerAddr)
	fmt.Printf("   UDP Server: %s\n", c.settings.UDPServerAddr)
}

// syncWithPeer requests a sync from the connected peer
func (c *CLI) syncWithPeer() error {
	if c.peerConn == nil || !c.peerConn.Connected {
		return fmt.Errorf("not connected to any peer")
	}

	syncMsg := map[string]interface{}{
		"type":      "sync_request",
		"timestamp": time.Now().Unix(),
		"client_id": c.currentUser.ID,
		"data": map[string]interface{}{
			"request_type": "full_sync",
		},
	}

	data, err := json.Marshal(syncMsg)
	if err != nil {
		return fmt.Errorf("failed to create sync request: %w", err)
	}

	// Add newline for JSON decoder on server side
	data = append(data, '\n')

	// Set write deadline before sending
	c.peerConn.Conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
	_, err = c.peerConn.Conn.Write(data)
	if err != nil {
		c.peerConn.Connected = false
		return fmt.Errorf("failed to send sync request: %w", err)
	}

	return nil
}
