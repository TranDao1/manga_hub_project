package main

import (
	"log"
	"net/http"

	"manga_hub_project/internal/websocket"

	"github.com/gin-gonic/gin"
)

func main() {
	log.Println("Starting MangaHub WebSocket Chat Server...")

	manager := websocket.NewManager()

	r := gin.Default()

	// WebSocket Endpoint
	r.GET("/chat", func(c *gin.Context) {
		websocket.ServeWs(manager, c)
	})

	// Example: curl -X POST http://localhost:9093/api/notify -d '{"target":"all", "message":"Server restarting!"}'
	r.POST("/api/notify", func(c *gin.Context) {
		var notif websocket.Notification
		if err := c.BindJSON(&notif); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		manager.BroadcastNotification(notif)

		c.JSON(http.StatusOK, gin.H{"status": "notification sent"})
	})
	// ----------------------------------------

	port := ":9093"
	log.Printf("✓ WebSocket Server running on ws://localhost%s/chat", port)
	r.Run(port)
}
