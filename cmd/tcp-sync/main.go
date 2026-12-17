package main

import (
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"manga_hub_project/internal/tcp"
)

func main() {
	// Get port from environment variable or use default
	address := os.Getenv("TCP_SYNC_ADDRESS")
	if address == "" {
		address = ":8081" // Default TCP port
	}

	// Create and start TCP server
	server := tcp.NewServer(address)

	if err := server.Start(); err != nil {
		log.Fatalf("Failed to start TCP server: %v", err)
	}

	fmt.Println()
	fmt.Println("╔═══════════════════════════════════════════════════════════╗")
	fmt.Println("║       📡 TCP Progress Sync Server                         ║")
	fmt.Println("╠═══════════════════════════════════════════════════════════╣")
	fmt.Printf("║  🔗 Listening on: %-40s ║\n", address)
	fmt.Println("║                                                           ║")
	fmt.Println("║  📺 This console will display LIVE broadcasts:            ║")
	fmt.Println("║     • Client connections/disconnections                   ║")
	fmt.Println("║     • Chapter viewing activity from all users             ║")
	fmt.Println("║     • Progress sync events                                ║")
	fmt.Println("║                                                           ║")
	fmt.Println("║  Press Ctrl+C to stop the server                          ║")
	fmt.Println("╚═══════════════════════════════════════════════════════════╝")
	fmt.Println()

	// Wait for interrupt signal to gracefully shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")
	server.Shutdown()
	log.Println("Server stopped")
}
