package cli

import (
	"fmt"
	"time"
)

func (c *CLI) syncProgress() error {
	c.clearScreen()
	fmt.Println("\n╔════════════════════════════════════════╗")
	fmt.Println("║         🔄 Sync Progress               ║")
	fmt.Println("╚════════════════════════════════════════╝")

	if c.tcpClient == nil || !c.tcpClient.IsConnected() {
		fmt.Println("\n⚠️  Not connected to sync server")
		fmt.Println("\n--- Options ---")
		fmt.Println("1. Connect to sync server")
		fmt.Println("2. Back")

		choice := c.readInput("\nSelect (1-2): ")
		if choice == "1" {
			c.connectToServers()
			return nil
		}
		return nil
	}

	fmt.Println("\n✅ Connected to sync server")
	fmt.Printf("📡 Server: %s\n", c.settings.TCPServerAddr)

	// Get all progress to sync
	library, err := c.mangaRepo.GetLibrary(c.currentUser.ID)
	if err != nil {
		fmt.Printf("❌ Failed to load library: %v\n", err)
		c.readInput("\nPress Enter to continue...")
		return err
	}

	fmt.Printf("\n--- Syncing Progress ---\n")
	fmt.Printf("📚 Syncing %d manga...\n", len(library))

	successCount := 0
	for _, item := range library {
		err := c.tcpClient.SendProgress(
			c.currentUser.ID,
			item.MangaID,
			item.CurrentChapter,
			item.Status,
		)
		if err != nil {
			fmt.Printf("⚠️  Failed to sync: %s\n", item.Title)
		} else {
			successCount++
		}
		time.Sleep(50 * time.Millisecond) // Small delay to avoid overwhelming server
	}

	fmt.Printf("\n✅ Sync complete: %d/%d successful\n", successCount, len(library))
	c.readInput("\nPress Enter to continue...")
	return nil
}
