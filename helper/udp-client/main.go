package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"manga_hub_project/internal/udp"
)

func main() {
	// Get server address from command-line args or environment variable
	serverAddress := "localhost:9091"
	if len(os.Args) > 1 {
		serverAddress = os.Args[1]
	} else if addr := os.Getenv("UDP_SERVER_ADDRESS"); addr != "" {
		serverAddress = addr
	}

	// Get client ID from command-line args or environment variable
	clientID := ""
	if len(os.Args) > 2 {
		clientID = os.Args[2]
	} else if id := os.Getenv("CLIENT_ID"); id != "" {
		clientID = id
	} else {
		clientID = fmt.Sprintf("client_%d", time.Now().Unix())
	}

	// Create UDP client
	client, err := udp.NewClient(serverAddress, clientID)
	if err != nil {
		log.Fatalf("Failed to create client: %v", err)
	}
	defer client.Close()

	// Register message handlers
	client.OnMessage(udp.MsgTypeNotification, func(msg udp.Message) {
		fmt.Printf("\n🔔 NEW CHAPTER NOTIFICATION!\n")
		fmt.Printf("   Manga: %v\n", msg.Data["manga_title"])
		fmt.Printf("   Chapter: %v", msg.Data["chapter_num"])
		if title, ok := msg.Data["chapter_title"]; ok && title != "" {
			fmt.Printf(" - %v", title)
		}
		fmt.Println()
		if releaseDate, ok := msg.Data["release_date"].(float64); ok {
			fmt.Printf("   Released: %s\n", time.Unix(int64(releaseDate), 0).Format(time.RFC3339))
		}
		fmt.Print("\n> ")
	})

	client.OnMessage(udp.MsgTypeAck, func(msg udp.Message) {
		if status, ok := msg.Data["status"].(string); ok {
			switch status {
			case "registered":
				fmt.Printf("\n✅ Successfully registered! (Total clients: %v)\n", msg.Data["total_clients"])
			case "unregistered":
				fmt.Printf("\n✅ Successfully unregistered!\n")
			case "alive":
				fmt.Printf("\n💓 Heartbeat acknowledged\n")
			}
			fmt.Print("> ")
		}
	})

	// Register with server
	if err := client.Register(); err != nil {
		log.Fatalf("Failed to register: %v", err)
	}

	// Start heartbeat (every 60 seconds)
	client.StartHeartbeat(60 * time.Second)

	// Interactive CLI
	fmt.Println("\n=== UDP Notification Client ===")
	fmt.Printf("Client ID: %s\n", clientID)
	fmt.Printf("Server: %s\n", serverAddress)
	fmt.Println("\nCommands:")
	fmt.Println("  heartbeat - Send heartbeat to server")
	fmt.Println("  unregister - Unregister from server")
	fmt.Println("  quit - Exit")
	fmt.Println("\nWaiting for notifications...")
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
			fmt.Println("Unregistering and disconnecting...")
			client.Unregister()
			time.Sleep(100 * time.Millisecond) // Give time for unregister message
			return

		case "heartbeat", "h":
			if err := client.SendHeartbeat(); err != nil {
				fmt.Printf("Error sending heartbeat: %v\n", err)
			} else {
				fmt.Println("Heartbeat sent")
			}

		case "unregister", "u":
			if err := client.Unregister(); err != nil {
				fmt.Printf("Error unregistering: %v\n", err)
			}

		case "help", "?":
			fmt.Println("\nCommands:")
			fmt.Println("  heartbeat - Send heartbeat to server")
			fmt.Println("  unregister - Unregister from server")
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
