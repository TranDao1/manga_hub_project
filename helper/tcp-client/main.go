package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"manga_hub_project/internal/tcp"
)

func main() {
	// Connect to TCP server
	address := os.Getenv("TCP_SYNC_ADDRESS")
	if address == "" {
		address = "localhost:9090"
	}

	client := tcp.NewClient(address)

	// Register message handlers
	client.OnMessage(tcp.MsgTypeProgress, func(msg tcp.Message) {
		fmt.Printf("\n📖 Progress Update Received:\n")
		fmt.Printf("   Client: %s\n", msg.ClientID)
		fmt.Printf("   User: %v\n", msg.Data["user_id"])
		fmt.Printf("   Manga: %v\n", msg.Data["manga_id"])
		fmt.Printf("   Chapter: %v\n", msg.Data["current_chapter"])
		fmt.Printf("   Status: %v\n", msg.Data["status"])
		fmt.Printf("   Time: %s\n", time.Unix(msg.Timestamp, 0).Format(time.RFC3339))
		fmt.Print("\n> ")
	})

	client.OnMessage(tcp.MsgTypeConnect, func(msg tcp.Message) {
		fmt.Printf("\n✅ Client connected: %s (Total: %v)\n", msg.ClientID, msg.Data["total_clients"])
		fmt.Print("> ")
	})

	client.OnMessage(tcp.MsgTypeDisconnect, func(msg tcp.Message) {
		fmt.Printf("\n❌ Client disconnected: %s (Total: %v)\n", msg.ClientID, msg.Data["total_clients"])
		fmt.Print("> ")
	})

	client.OnMessage(tcp.MsgTypeHeartbeat, func(msg tcp.Message) {
		fmt.Printf("\n💓 Heartbeat response from server\n")
		fmt.Print("> ")
	})

	// Connect to server
	if err := client.Connect(); err != nil {
		log.Fatalf("Failed to connect: %v", err)
	}
	defer client.Close()

	// Start heartbeat (every 30 seconds)
	client.StartHeartbeat(30 * time.Second)

	// Interactive CLI
	fmt.Println("\n=== TCP Progress Sync Client ===")
	fmt.Println("Commands:")
	fmt.Println("  progress <userID> <mangaID> <chapter> <status> - Send progress update")
	fmt.Println("  heartbeat - Send heartbeat")
	fmt.Println("  quit - Exit")
	fmt.Println("\nExample: progress user123 manga456 25 reading")
	fmt.Println()

	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("> ")
		if !scanner.Scan() {
			break
		}

		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		parts := strings.Fields(line)
		if len(parts) == 0 {
			continue
		}

		command := parts[0]

		switch command {
		case "quit", "exit", "q":
			fmt.Println("Disconnecting...")
			return

		case "heartbeat", "h":
			if err := client.SendHeartbeat(); err != nil {
				fmt.Printf("Error sending heartbeat: %v\n", err)
			} else {
				fmt.Println("Heartbeat sent")
			}

		case "progress", "p":
			if len(parts) < 5 {
				fmt.Println("Usage: progress <userID> <mangaID> <chapter> <status>")
				continue
			}

			userID := parts[1]
			mangaID := parts[2]
			var chapter int
			fmt.Sscanf(parts[3], "%d", &chapter)
			status := parts[4]

			if err := client.SendProgress(userID, mangaID, chapter, status); err != nil {
				fmt.Printf("Error sending progress: %v\n", err)
			} else {
				fmt.Printf("✓ Progress sent: %s reading %s chapter %d (%s)\n",
					userID, mangaID, chapter, status)
			}

		case "help", "?":
			fmt.Println("\nCommands:")
			fmt.Println("  progress <userID> <mangaID> <chapter> <status> - Send progress update")
			fmt.Println("  heartbeat - Send heartbeat")
			fmt.Println("  quit - Exit")
			fmt.Println()

		default:
			fmt.Printf("Unknown command: %s (type 'help' for commands)\n", command)
		}
	}

	if err := scanner.Err(); err != nil {
		log.Printf("Error reading input: %v", err)
	}
}
