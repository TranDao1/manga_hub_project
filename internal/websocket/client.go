package websocket

import (
	"encoding/json"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

const (
	writeWait  = 10 * time.Second
	pongWait   = 60 * time.Second
	pingPeriod = (pongWait * 9) / 10
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin:     func(r *http.Request) bool { return true },
}

// ChatMessage structure MUST match JSON sent by client
type Client struct {
	Manager  *Manager // Add reference to Manager for stats
	Room     *Room
	Conn     *websocket.Conn
	Send     chan ChatMessage
	UserID   string
	Username string
}

func (c *Client) readPump() {
	defer func() {
		c.Room.Unregister <- c
		c.Conn.Close()
	}()

	c.Conn.SetReadLimit(512)
	c.Conn.SetReadDeadline(time.Now().Add(pongWait))
	c.Conn.SetPongHandler(func(string) error { c.Conn.SetReadDeadline(time.Now().Add(pongWait)); return nil })

	const maxMessageLength = 500

	for {
		_, messageBytes, err := c.Conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				log.Printf("error: %v", err)
			}
			break
		}

		var msg ChatMessage

		var jsonCheck ChatMessage
		if err := json.Unmarshal(messageBytes, &jsonCheck); err == nil && jsonCheck.Message != "" {
			msg = jsonCheck
		} else {
			msg.Message = string(messageBytes)
		}

		if len(msg.Message) > 0 && msg.Message[0] == '/' {
			c.handleCommand(msg.Message)
			continue
		}

		if len(msg.Message) > maxMessageLength {
			errorMsg := ChatMessage{
				Type:      MsgSystem,
				Username:  "System",
				Message:   "Message too long! Maximum 500 characters allowed.",
				Timestamp: time.Now().Unix(),
				RoomID:    c.Room.ID,
			}
			c.Send <- errorMsg
			continue
		}

		if len(strings.TrimSpace(msg.Message)) == 0 {
			continue // Silently ignore empty messages
		}

		msg.Type = MsgChat
		msg.UserID = c.UserID
		msg.Username = c.Username
		msg.RoomID = c.Room.ID
		msg.Timestamp = time.Now().Unix()

		c.Room.Broadcast <- msg
	}
}

// handleCommand processes prefix commands
func (c *Client) handleCommand(cmdText string) {
	resp := ChatMessage{
		Type:      MsgSystem,
		Timestamp: time.Now().Unix(),
		RoomID:    c.Room.ID,
		Username:  "System",
	}

	switch cmdText {
	case "/users":
		resp.Message = "Current users in room:"
		resp.Users = c.Room.GetUserList()
		resp.Type = MsgUserList

	case "/stats":
		resp.Message = "Server Statistics"
		resp.Stats = c.Manager.GetStats()
		resp.Type = MsgStats

	case "/rooms":
		// List active rooms
		resp.Message = "Active Rooms:"
		stats := c.Manager.GetStats()
		var rooms []string
		for r := range stats.RoomDetails {
			rooms = append(rooms, r)
		}
		resp.Users = rooms
		resp.Type = MsgRoomList

	default:
		resp.Message = "Unknown command. Try: /users, /stats, /rooms"
	}

	// Send response ONLY to the user who typed the command
	c.Send <- resp
}

func (c *Client) writePump() {
	ticker := time.NewTicker(pingPeriod)
	defer func() {
		ticker.Stop()
		c.Conn.Close()
	}()

	for {
		select {
		case message, ok := <-c.Send:
			c.Conn.SetWriteDeadline(time.Now().Add(writeWait))
			if !ok {
				c.Conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}
			if err := c.Conn.WriteJSON(message); err != nil {
				return
			}

		case <-ticker.C:
			c.Conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err := c.Conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}

// ServeWs handles websocket requests
func ServeWs(manager *Manager, c *gin.Context) {
	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		return
	}

	roomID := c.DefaultQuery("manga_id", "general")
	username := c.DefaultQuery("username", "Guest")
	userID := c.DefaultQuery("user_id", "anon")

	room := manager.GetOrCreateRoom(roomID)

	client := &Client{
		Manager:  manager,
		Room:     room,
		Conn:     conn,
		Send:     make(chan ChatMessage, 256),
		Username: username,
		UserID:   userID,
	}

	client.Room.Register <- client

	go client.writePump()
	go client.readPump()
}
