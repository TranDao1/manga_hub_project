package websocket

// Message Types
const (
	MsgChat         = "chat"
	MsgSystem       = "system"
	MsgUserList     = "user_list"
	MsgRoomList     = "room_list"
	MsgStats        = "stats"
	MsgNotification = "notification"
)

// ChatMessage represents a single message in the chat
type ChatMessage struct {
	Type      string `json:"type"` // "chat", "system", "notification", etc.
	UserID    string `json:"user_id,omitempty"`
	Username  string `json:"username,omitempty"`
	Message   string `json:"message"`
	Timestamp int64  `json:"timestamp"`
	RoomID    string `json:"room_id,omitempty"`

	// Optional fields for commands/notifications
	Users []string      `json:"users,omitempty"`
	Stats *StatsMessage `json:"stats,omitempty"`
}

type StatsMessage struct {
	TotalUsers  int            `json:"total_users"`
	TotalRooms  int            `json:"total_rooms"`
	RoomDetails map[string]int `json:"room_details"`
}

// Notification represents an admin alert sent via HTTP
type Notification struct {
	Target  string `json:"target"` // "all", "room:name", "user:name"
	Title   string `json:"title"`
	Message string `json:"message"`
	Type    string `json:"type"` // "info", "warning", "error"
}
