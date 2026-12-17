package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net"
	"time"
)

// Message represents a UDP message
type Message struct {
	Type      string                 `json:"type"`
	ClientID  string                 `json:"client_id"`
	Timestamp int64                  `json:"timestamp"`
	Data      map[string]interface{} `json:"data,omitempty"`
}

func main() {
	serverAddr := flag.String("server", "localhost:9091", "UDP server address")
	mangaTitle := flag.String("manga", "One Piece", "Manga title for notification")
	chapterNum := flag.Int("chapter", 1100, "Chapter number")
	chapterTitle := flag.String("title", "The New Era Begins!", "Chapter title")
	flag.Parse()

	fmt.Println("╔════════════════════════════════════════╗")
	fmt.Println("║     📢 UDP Notification Sender          ║")
	fmt.Println("╚════════════════════════════════════════╝")
	fmt.Printf("\nTarget UDP Server: %s\n", *serverAddr)

	// Resolve UDP address
	addr, err := net.ResolveUDPAddr("udp", *serverAddr)
	if err != nil {
		log.Fatalf("❌ Failed to resolve address: %v", err)
	}

	// Create UDP connection
	conn, err := net.DialUDP("udp", nil, addr)
	if err != nil {
		log.Fatalf("❌ Failed to connect: %v", err)
	}
	defer conn.Close()

	// Create notification message
	notification := Message{
		Type:      "notification",
		ClientID:  "test_sender",
		Timestamp: time.Now().Unix(),
		Data: map[string]interface{}{
			"manga_id":      "test-manga-001",
			"manga_title":   *mangaTitle,
			"chapter_num":   *chapterNum,
			"chapter_title": *chapterTitle,
			"release_date":  time.Now().Unix(),
		},
	}

	data, err := json.Marshal(notification)
	if err != nil {
		log.Fatalf("❌ Failed to marshal message: %v", err)
	}

	fmt.Printf("\n📤 Sending notification:\n")
	fmt.Printf("   Manga: %s\n", *mangaTitle)
	fmt.Printf("   Chapter: %d - %s\n", *chapterNum, *chapterTitle)

	// Send the notification
	_, err = conn.Write(data)
	if err != nil {
		log.Fatalf("❌ Failed to send: %v", err)
	}

	fmt.Println("\n✅ Notification sent successfully!")
	fmt.Println("\n💡 Note: This sends directly to the UDP server.")
	fmt.Println("   The server will broadcast it to all registered clients.")
	fmt.Println("   Make sure the CLI is connected and waiting for notifications.")
}
