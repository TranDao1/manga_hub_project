package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	"manga_hub_project/internal/udp"
)

func main() {
	// Get port from environment variable or use default
	address := os.Getenv("UDP_SERVER_ADDRESS")
	if address == "" {
		address = ":8082" // Default UDP port
	}

	// Create and start UDP server
	server := udp.NewServer(address)

	if err := server.Start(); err != nil {
		log.Fatalf("Failed to start UDP server: %v", err)
	}

	fmt.Println()
	fmt.Println("╔═══════════════════════════════════════════════════════════╗")
	fmt.Println("║       🔔 UDP Notification Server                          ║")
	fmt.Println("╠═══════════════════════════════════════════════════════════╣")
	fmt.Printf("║  🔗 Listening on: %-40s ║\n", address)
	fmt.Println("║                                                           ║")
	fmt.Println("║  📺 This console will display LIVE:                       ║")
	fmt.Println("║     • Client registrations/unregistrations                ║")
	fmt.Println("║     • Chapter release notifications                       ║")
	fmt.Println("║     • Heartbeat events                                    ║")
	fmt.Println("║                                                           ║")
	fmt.Println("║  📝 Commands:                                             ║")
	fmt.Println("║     notify <mangaID> <title> <chapterNum> [chapterTitle]  ║")
	fmt.Println("║     clients - Show registered clients                     ║")
	fmt.Println("║     help - Show all commands                              ║")
	fmt.Println("║                                                           ║")
	fmt.Println("║  Press Ctrl+C to stop the server                          ║")
	fmt.Println("╚═══════════════════════════════════════════════════════════╝")
	fmt.Println()

	// Start interactive CLI for sending notifications
	go handleCommands(server)

	// Wait for interrupt signal to gracefully shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")
	server.Shutdown()
	log.Println("Server stopped")
}

func handleCommands(server *udp.Server) {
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
		case "notify", "n":
			if len(parts) < 4 {
				fmt.Println("Usage: notify <mangaID> <title> <chapterNum> [chapterTitle]")
				continue
			}

			mangaID := parts[1]
			mangaTitle := parts[2]
			chapterNum, err := strconv.Atoi(parts[3])
			if err != nil {
				fmt.Printf("Invalid chapter number: %v\n", err)
				continue
			}

			chapterTitle := ""
			if len(parts) > 4 {
				chapterTitle = strings.Join(parts[4:], " ")
			}

			notification := udp.ChapterNotification{
				MangaID:      mangaID,
				MangaTitle:   mangaTitle,
				ChapterNum:   chapterNum,
				ChapterTitle: chapterTitle,
				ReleaseDate:  time.Now().Unix(),
			}

			server.BroadcastNotification(notification)
			fmt.Printf("✓ Notification sent: %s - Chapter %d\n", mangaTitle, chapterNum)

		case "clients", "c":
			clients := server.GetClients()
			fmt.Printf("\n=== Registered Clients (%d) ===\n", len(clients))
			if len(clients) == 0 {
				fmt.Println("No clients registered")
			} else {
				for i, client := range clients {
					fmt.Printf("%d. ID: %s | Address: %s | Last Seen: %v\n",
						i+1, client.ID, client.Address.String(), client.LastSeen.Format(time.RFC3339))
				}
			}
			fmt.Println()

		case "help", "h", "?":
			fmt.Println("\nCommands:")
			fmt.Println("  notify <mangaID> <title> <chapterNum> [chapterTitle] - Send chapter notification")
			fmt.Println("  clients - Show registered clients")
			fmt.Println("  help - Show this help")
			fmt.Println()

		default:
			fmt.Printf("Unknown command: %s (type 'help' for commands)\n", command)
		}
	}

	if err := scanner.Err(); err != nil {
		log.Printf("Error reading input: %v", err)
	}
}
