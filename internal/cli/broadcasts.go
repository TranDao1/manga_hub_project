package cli

import (
	"fmt"
	"sync"
	"time"

	"manga_hub_project/internal/tcp"
)

// BroadcastLog stores received broadcasts for viewing
type BroadcastLog struct {
	mu     sync.RWMutex
	logs   []BroadcastEntry
	maxLen int
}

// BroadcastEntry represents a single broadcast log entry
type BroadcastEntry struct {
	Timestamp time.Time
	UserID    string
	MangaID   string
	Chapter   int
	Status    string
}

var broadcastLog = &BroadcastLog{
	logs:   make([]BroadcastEntry, 0),
	maxLen: 50,
}

// AddEntry adds a new broadcast entry to the log
func (bl *BroadcastLog) AddEntry(entry BroadcastEntry) {
	bl.mu.Lock()
	defer bl.mu.Unlock()

	bl.logs = append(bl.logs, entry)
	if len(bl.logs) > bl.maxLen {
		bl.logs = bl.logs[1:]
	}
}

// GetEntries returns a copy of all broadcast entries
func (bl *BroadcastLog) GetEntries() []BroadcastEntry {
	bl.mu.RLock()
	defer bl.mu.RUnlock()

	result := make([]BroadcastEntry, len(bl.logs))
	copy(result, bl.logs)
	return result
}

// ClearEntries clears all broadcast entries
func (bl *BroadcastLog) ClearEntries() {
	bl.mu.Lock()
	defer bl.mu.Unlock()
	bl.logs = make([]BroadcastEntry, 0)
}

func (c *CLI) viewLiveBroadcasts() error {
	c.clearScreen()
	fmt.Println("\n╔════════════════════════════════════════╗")
	fmt.Println("║        📡 Live Broadcasts              ║")
	fmt.Println("╚════════════════════════════════════════╝")

	// Check TCP connection status
	if c.tcpClient == nil || !c.tcpClient.IsConnected() {
		fmt.Println("\n⚠️  Not connected to TCP sync server.")
		fmt.Println("💡 Go to Settings → Connect to TCP Server first.")
		c.readInput("\nPress Enter to continue...")
		return nil
	}

	fmt.Println("\n✅ Connected to TCP sync server")
	fmt.Println("📡 Watching for live broadcasts from other users...")
	fmt.Println("\n💡 When other users view chapters, their activity will appear here.")
	fmt.Println("   You'll also see broadcasts in the main CLI while using other menus.")

	// Setup enhanced broadcast handler for live view
	stopChan := make(chan struct{})
	broadcastChan := make(chan tcp.Message, 10)

	// Register enhanced handler for this view
	c.tcpClient.OnMessage(tcp.MsgTypeProgress, func(msg tcp.Message) {
		select {
		case broadcastChan <- msg:
		default:
		}
	})

	// Show existing broadcast log
	entries := broadcastLog.GetEntries()
	if len(entries) > 0 {
		fmt.Println("\n--- Recent Broadcasts ---")
		for _, entry := range entries {
			c.printBroadcastEntry(entry)
		}
	} else {
		fmt.Println("\n📭 No broadcasts received yet.")
	}

	fmt.Println("\n--- Options ---")
	fmt.Println("1. 👁️  Watch Live (updates in real-time)")
	fmt.Println("2. 🗑️  Clear Broadcast History")
	fmt.Println("3. 🔙 Back to Main Menu")

	choice := c.readInput("\nSelect (1-3): ")

	switch choice {
	case "1":
		return c.watchLiveBroadcasts(broadcastChan, stopChan)
	case "2":
		broadcastLog.ClearEntries()
		fmt.Println("\n✅ Broadcast history cleared!")
		c.readInput("\nPress Enter to continue...")
	case "3":
		return nil
	default:
		fmt.Println("❌ Invalid option")
		c.readInput("\nPress Enter to continue...")
	}

	return nil
}

func (c *CLI) watchLiveBroadcasts(broadcastChan chan tcp.Message, stopChan chan struct{}) error {
	c.clearScreen()
	fmt.Println("\n╔════════════════════════════════════════╗")
	fmt.Println("║      📡 Live Broadcast Monitor         ║")
	fmt.Println("╚════════════════════════════════════════╝")
	fmt.Println("\n🔴 LIVE - Watching for broadcasts...")
	fmt.Println("💡 Press Enter at any time to stop and return to menu.")
	fmt.Println()

	// Create a channel to detect Enter key press
	enterChan := make(chan struct{})
	go func() {
		c.readInput("")
		close(enterChan)
	}()

	// Listen for broadcasts
	for {
		select {
		case msg := <-broadcastChan:
			userID, _ := msg.Data["user_id"].(string)
			mangaID, _ := msg.Data["manga_id"].(string)
			chapter, _ := msg.Data["current_chapter"].(float64)
			status, _ := msg.Data["status"].(string)

			entry := BroadcastEntry{
				Timestamp: time.Now(),
				UserID:    userID,
				MangaID:   mangaID,
				Chapter:   int(chapter),
				Status:    status,
			}

			// Add to log
			broadcastLog.AddEntry(entry)

			// Display
			c.printBroadcastEntry(entry)

		case <-enterChan:
			fmt.Println("\n⏹️  Stopped watching broadcasts.")
			return nil

		case <-stopChan:
			return nil
		}
	}
}

func (c *CLI) printBroadcastEntry(entry BroadcastEntry) {
	timeStr := entry.Timestamp.Format("15:04:05")

	fmt.Println("┌─────────────────────────────────────────")
	fmt.Printf("│ 📡 [%s] User Activity\n", timeStr)
	fmt.Println("├─────────────────────────────────────────")
	fmt.Printf("│ 👤 User: %s\n", entry.UserID)
	fmt.Printf("│ 📚 Manga: %s\n", entry.MangaID)
	fmt.Printf("│ 📖 Chapter: %d\n", entry.Chapter)
	fmt.Printf("│ 📌 Status: %s\n", entry.Status)
	fmt.Println("└─────────────────────────────────────────")
	fmt.Println()
}
