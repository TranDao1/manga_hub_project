package cli

import (
	"fmt"
)

func (c *CLI) mainMenu() error {
	fmt.Printf("\n╔════════════════════════════════════════╗\n")
	fmt.Printf("║  👤 %-35s ║\n", c.currentUser.Username)
	fmt.Println("╠════════════════════════════════════════╣")
	fmt.Println("║  1. 🔍 Search Manga                    ║")
	fmt.Println("║  2. 📚 My Library                      ║")
	fmt.Println("║  3. 📖 Reading Progress                ║")
	fmt.Println("║  4. 🔖 Bookmarks                       ║")
	fmt.Println("║  5. ⭐ My Ratings & Reviews            ║")
	fmt.Println("║  6. 👤 Profile                         ║")
	fmt.Println("║  7. 🔄 Sync Progress                   ║")
	fmt.Println("║  8. 🔗 Peer Connection                 ║")
	fmt.Println("║  9. ⚙️  Settings                        ║")
	fmt.Println("║ 10. 📡 Live Broadcasts (TCP)           ║")
	fmt.Println("║ 11. 🔔 UDP Notifications               ║")
	fmt.Println("║  0. 🚪 Logout                          ║")
	fmt.Println("╚════════════════════════════════════════╝")

	choice := c.readInput("\nSelect option (0-11): ")

	switch choice {
	case "1":
		return c.searchManga()
	case "2":
		return c.viewLibrary()
	case "3":
		return c.viewProgress()
	case "4":
		return c.viewBookmarks()
	case "5":
		return c.viewRatings()
	case "6":
		return c.viewProfile()
	case "7":
		return c.syncProgress()
	case "8":
		return c.peerMenu()
	case "9":
		return c.settingsMenu()
	case "10":
		return c.viewLiveBroadcasts()
	case "11":
		return c.viewUDPNotifications()
	case "0":
		fmt.Println("\n👋 Logged out successfully!")
		return fmt.Errorf("logout")
	default:
		fmt.Println("❌ Invalid option. Please try again.")
	}

	return nil
}
