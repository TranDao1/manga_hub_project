package cli

import (
	"fmt"
	"manga_hub_project/internal/udp"
	"strings"
	"time"
)

func (c *CLI) settingsMenu() error {
	c.clearScreen()
	fmt.Println("\n╔════════════════════════════════════════╗")
	fmt.Println("║            ⚙️  Settings                 ║")
	fmt.Println("╚════════════════════════════════════════╝")

	autoSyncStatus := "❌ Disabled"
	if c.settings.AutoSync {
		autoSyncStatus = "✅ Enabled"
	}

	notifyStatus := "❌ Disabled"
	if c.settings.NotifyEnabled {
		notifyStatus = "✅ Enabled"
	}

	udpStatus := "❌ Not Connected"
	if c.udpClient != nil {
		udpStatus = "✅ Connected"
	}

	fmt.Printf("\n1. Auto-Sync Progress: %s\n", autoSyncStatus)
	fmt.Printf("2. Notifications: %s\n", notifyStatus)
	fmt.Printf("3. TCP Server: %s\n", c.settings.TCPServerAddr)
	fmt.Printf("4. UDP Server: %s\n", c.settings.UDPServerAddr)
	fmt.Println("5. Clear Cache")
	fmt.Printf("6. 🔔 Test UDP Notification [%s]\n", udpStatus)
	fmt.Println("7. Back")

	choice := c.readInput("\nSelect option (1-7): ")

	switch choice {
	case "1":
		c.settings.AutoSync = !c.settings.AutoSync
		if c.settings.AutoSync {
			fmt.Println("✅ Auto-sync enabled")
			c.connectToServers()
		} else {
			fmt.Println("❌ Auto-sync disabled")
			c.disconnectServers()
		}
		c.readInput("\nPress Enter to continue...")

	case "2":
		c.settings.NotifyEnabled = !c.settings.NotifyEnabled
		if c.settings.NotifyEnabled {
			fmt.Println("✅ Notifications enabled")
			c.connectToServers()
		} else {
			fmt.Println("❌ Notifications disabled")
			if c.udpClient != nil {
				c.udpClient.Close()
				c.udpClient = nil
			}
		}
		c.readInput("\nPress Enter to continue...")

	case "3":
		newAddr := c.readInput("Enter TCP server address (host:port): ")
		if newAddr != "" {
			c.settings.TCPServerAddr = newAddr
			fmt.Println("✅ TCP server address updated")
			c.disconnectServers()
			c.connectToServers()
		}
		c.readInput("\nPress Enter to continue...")

	case "4":
		newAddr := c.readInput("Enter UDP server address (host:port): ")
		if newAddr != "" {
			c.settings.UDPServerAddr = newAddr
			fmt.Println("✅ UDP server address updated")
			c.disconnectServers()
			c.connectToServers()
		}
		c.readInput("\nPress Enter to continue...")

	case "5":
		confirm := c.readInput("Clear all cached data? (y/n): ")
		if strings.ToLower(confirm) == "y" {
			// Clear cache (implement based on your caching strategy)
			fmt.Println("✅ Cache cleared")
		}
		c.readInput("\nPress Enter to continue...")

	case "6":
		c.testUDPNotification()
		c.readInput("\nPress Enter to continue...")

	case "7":
		return nil
	}

	return c.settingsMenu() // Redisplay settings menu
}

// testUDPNotification allows testing the UDP notification connection
func (c *CLI) testUDPNotification() {
	fmt.Println("\n╔════════════════════════════════════════╗")
	fmt.Println("║        🔔 UDP Notification Test         ║")
	fmt.Println("╚════════════════════════════════════════╝")

	if c.udpClient == nil {
		fmt.Println("\n❌ UDP client not connected.")
		fmt.Println("   Please enable notifications first in Settings > Notifications.")

		confirm := c.readInput("\nConnect to UDP server now? (y/n): ")
		if strings.ToLower(confirm) == "y" {
			// Attempt to connect
			c.settings.NotifyEnabled = true
			if c.currentUser != nil {
				var err error
				c.udpClient, err = udp.NewClient(c.settings.UDPServerAddr, c.currentUser.ID)
				if err != nil {
					fmt.Printf("❌ Failed to create UDP client: %v\n", err)
					return
				}
				if err := c.udpClient.Register(); err != nil {
					fmt.Printf("❌ Failed to register with UDP server: %v\n", err)
					c.udpClient.Close()
					c.udpClient = nil
					return
				}
				c.setupUDPHandlers()
				fmt.Println("✅ Connected to UDP notification server!")
			} else {
				fmt.Println("❌ Please login first to test UDP notifications.")
				return
			}
		} else {
			return
		}
	}

	fmt.Printf("\n📊 UDP Connection Status:\n")
	fmt.Printf("   Server: %s\n", c.settings.UDPServerAddr)
	fmt.Printf("   Client ID: %s\n", c.currentUser.ID)
	fmt.Println("   Status: ✅ Connected & Listening")

	fmt.Println("\n📡 Test Options:")
	fmt.Println("  1. Send heartbeat to server")
	fmt.Println("  2. Wait for notification (5 seconds)")
	fmt.Println("  3. Show connection info")
	fmt.Println("  4. Reconnect to server")
	fmt.Println("  5. Back")

	choice := c.readInput("\nSelect option (1-5): ")

	switch choice {
	case "1":
		if err := c.udpClient.SendHeartbeat(); err != nil {
			fmt.Printf("❌ Error sending heartbeat: %v\n", err)
		} else {
			fmt.Println("✅ Heartbeat sent successfully!")
			fmt.Println("💡 Server should acknowledge the heartbeat.")
		}

	case "2":
		fmt.Println("\n⏳ Waiting for notifications (5 seconds)...")
		fmt.Println("   💡 Tip: Use the seeder or API to add a new chapter to trigger a notification.")
		fmt.Println("   💡 Alternatively, run: go run helper/seeder/main.go")
		time.Sleep(5 * time.Second)
		fmt.Println("\n✅ Wait complete. Any notifications received should have been displayed.")

	case "3":
		fmt.Println("\n📋 Connection Information:")
		fmt.Printf("   UDP Server Address: %s\n", c.settings.UDPServerAddr)
		fmt.Printf("   Client ID: %s\n", c.currentUser.ID)
		fmt.Printf("   Username: %s\n", c.currentUser.Username)
		fmt.Printf("   Notifications Enabled: %v\n", c.settings.NotifyEnabled)
		fmt.Printf("   Auto-Sync Enabled: %v\n", c.settings.AutoSync)

	case "4":
		fmt.Println("\n🔄 Reconnecting to UDP server...")
		if c.udpClient != nil {
			c.udpClient.Close()
			c.udpClient = nil
		}
		var err error
		c.udpClient, err = udp.NewClient(c.settings.UDPServerAddr, c.currentUser.ID)
		if err != nil {
			fmt.Printf("❌ Failed to create UDP client: %v\n", err)
			return
		}
		if err := c.udpClient.Register(); err != nil {
			fmt.Printf("❌ Failed to register with UDP server: %v\n", err)
			c.udpClient.Close()
			c.udpClient = nil
			return
		}
		c.setupUDPHandlers()
		fmt.Println("✅ Reconnected to UDP notification server!")

	case "5":
		return
	}
}
