package cli

import (
	"fmt"
	"sync"
	"time"

	"manga_hub_project/internal/udp"
)

// NotificationLog stores received UDP notifications for viewing
type NotificationLog struct {
	mu     sync.RWMutex
	logs   []NotificationEntry
	maxLen int
}

// NotificationEntry represents a single notification log entry
type NotificationEntry struct {
	Timestamp    time.Time
	MangaID      string
	MangaTitle   string
	ChapterNum   int
	ChapterTitle string
}

var notificationLog = &NotificationLog{
	logs:   make([]NotificationEntry, 0),
	maxLen: 50,
}

// AddEntry adds a new notification entry to the log
func (nl *NotificationLog) AddEntry(entry NotificationEntry) {
	nl.mu.Lock()
	defer nl.mu.Unlock()

	nl.logs = append(nl.logs, entry)
	if len(nl.logs) > nl.maxLen {
		nl.logs = nl.logs[1:]
	}
}

// GetEntries returns a copy of all notification entries
func (nl *NotificationLog) GetEntries() []NotificationEntry {
	nl.mu.RLock()
	defer nl.mu.RUnlock()

	result := make([]NotificationEntry, len(nl.logs))
	copy(result, nl.logs)
	return result
}

// ClearEntries clears all notification entries
func (nl *NotificationLog) ClearEntries() {
	nl.mu.Lock()
	defer nl.mu.Unlock()
	nl.logs = make([]NotificationEntry, 0)
}

func (c *CLI) viewUDPNotifications() error {
	c.clearScreen()
	fmt.Println("\n╔════════════════════════════════════════╗")
	fmt.Println("║       🔔 UDP Notifications             ║")
	fmt.Println("╚════════════════════════════════════════╝")

	// Check UDP connection status
	if c.udpClient == nil || !c.udpClient.IsConnected() {
		fmt.Println("\n⚠️  Not connected to UDP notification server.")
		fmt.Println("💡 Go to Settings → Enable Notifications first.")
		c.readInput("\nPress Enter to continue...")
		return nil
	}

	fmt.Println("\n✅ Connected to UDP notification server")
	fmt.Println("🔔 Listening for chapter release notifications...")
	fmt.Println("\n💡 Notifications will appear when new chapters are released.")

	// Show existing notification log
	entries := notificationLog.GetEntries()
	if len(entries) > 0 {
		fmt.Println("\n--- Recent Notifications ---")
		fmt.Println()
		for _, entry := range entries {
			c.printNotificationEntry(entry)
		}
	} else {
		fmt.Println("\n📭 No notifications received yet.")
	}

	fmt.Println("\n--- Options ---")
	fmt.Println("1. 👁️  Watch Live (real-time notifications)")
	fmt.Println("2. 🗑️  Clear Notification History")
	fmt.Println("3. 📊 Connection Status")
	fmt.Println("4. 🔙 Back to Main Menu")

	choice := c.readInput("\nSelect (1-4): ")

	switch choice {
	case "1":
		return c.watchLiveNotifications()
	case "2":
		notificationLog.ClearEntries()
		fmt.Println("\n✅ Notification history cleared!")
		c.readInput("\nPress Enter to continue...")
	case "3":
		c.showUDPStatus()
		c.readInput("\nPress Enter to continue...")
	case "4":
		return nil
	default:
		fmt.Println("❌ Invalid option")
		c.readInput("\nPress Enter to continue...")
	}

	return nil
}

func (c *CLI) watchLiveNotifications() error {
	c.clearScreen()
	fmt.Println("\n╔════════════════════════════════════════╗")
	fmt.Println("║     🔔 Live Notification Monitor       ║")
	fmt.Println("╚════════════════════════════════════════╝")
	fmt.Println("\n🔴 LIVE - Watching for notifications...")
	fmt.Println("💡 Press Enter at any time to stop and return to menu.")
	fmt.Println()

	// Create a channel for notifications
	notifChan := make(chan udp.Message, 10)
	stopChan := make(chan struct{})

	// Register enhanced handler for this view
	c.udpClient.OnMessage(udp.MsgTypeNotification, func(msg udp.Message) {
		select {
		case notifChan <- msg:
		default:
		}
	})

	// Create a channel to detect Enter key press
	enterChan := make(chan struct{})
	go func() {
		c.readInput("")
		close(enterChan)
	}()

	// Listen for notifications
	for {
		select {
		case msg := <-notifChan:
			mangaID, _ := msg.Data["manga_id"].(string)
			mangaTitle, _ := msg.Data["manga_title"].(string)
			chapterNum, _ := msg.Data["chapter_num"].(float64)
			chapterTitle, _ := msg.Data["chapter_title"].(string)

			entry := NotificationEntry{
				Timestamp:    time.Now(),
				MangaID:      mangaID,
				MangaTitle:   mangaTitle,
				ChapterNum:   int(chapterNum),
				ChapterTitle: chapterTitle,
			}

			// Add to log
			notificationLog.AddEntry(entry)

			// Display
			c.printNotificationEntry(entry)

		case <-enterChan:
			fmt.Println("\n⏹️  Stopped watching notifications.")
			return nil

		case <-stopChan:
			return nil
		}
	}
}

func (c *CLI) printNotificationEntry(entry NotificationEntry) {
	timeStr := entry.Timestamp.Format("15:04:05")

	fmt.Println("╔═════════════════════════════════════════")
	fmt.Printf("║ 🔔 [%s] NEW CHAPTER RELEASE!\n", timeStr)
	fmt.Println("╠═════════════════════════════════════════")
	fmt.Printf("║ 📚 Manga: %s\n", entry.MangaTitle)
	fmt.Printf("║ 📖 Chapter: %d\n", entry.ChapterNum)
	if entry.ChapterTitle != "" {
		fmt.Printf("║ 📝 Title: \"%s\"\n", entry.ChapterTitle)
	}
	fmt.Printf("║ 🆔 Manga ID: %s\n", entry.MangaID)
	fmt.Println("╚═════════════════════════════════════════")
	fmt.Println()
}

func (c *CLI) showUDPStatus() {
	fmt.Println("\n╔════════════════════════════════════════╗")
	fmt.Println("║       📊 UDP Connection Status         ║")
	fmt.Println("╚════════════════════════════════════════╝")

	fmt.Printf("\n📍 Server Address: %s\n", c.settings.UDPServerAddr)

	if c.udpClient != nil && c.udpClient.IsConnected() {
		fmt.Println("🔗 Status: ✅ Connected")
		fmt.Printf("👤 Client ID: %s\n", c.currentUser.ID)
	} else {
		fmt.Println("🔗 Status: ❌ Disconnected")
	}

	fmt.Printf("🔔 Notifications Enabled: %v\n", c.settings.NotifyEnabled)

	entries := notificationLog.GetEntries()
	fmt.Printf("📬 Notifications Received: %d\n", len(entries))
}
