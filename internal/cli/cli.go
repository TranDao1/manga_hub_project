package cli

import (
	"bufio"
	"database/sql"
	"fmt"
	"os"
	"time"

	"manga_hub_project/internal/auth"
	"manga_hub_project/internal/manga"
	"manga_hub_project/internal/tcp"
	"manga_hub_project/internal/udp"
	"manga_hub_project/pkg/config"
	"manga_hub_project/pkg/database"
	"manga_hub_project/pkg/models"

	"golang.org/x/term"
)

type CLI struct {
	db          *sql.DB
	scanner     *bufio.Scanner
	authRepo    *auth.Repository
	mangaRepo   *manga.Repository
	currentUser *models.User
	tcpClient   *tcp.TCPClient
	udpClient   *udp.UDPClient
	peerConn    *PeerConnection
	settings    *Settings
}

type Settings struct {
	TCPServerAddr string
	UDPServerAddr string
	AutoSync      bool
	NotifyEnabled bool
}

func NewCLI() (*CLI, error) {
	// Load configuration
	cfg := config.Get()

	// Initialize database using config path
	dbPath := cfg.Database.Path
	db, err := database.Initialize(dbPath)
	if err != nil {
		return nil, fmt.Errorf("failed to initialize database: %w", err)
	}

	settings := &Settings{
		TCPServerAddr: cfg.FullTCPAddress(),
		UDPServerAddr: cfg.FullUDPAddress(),
		AutoSync:      cfg.Sync.AutoSync,
		NotifyEnabled: cfg.Notifications.Enabled,
	}

	return &CLI{
		db:        db,
		scanner:   bufio.NewScanner(os.Stdin),
		authRepo:  auth.NewRepository(db),
		mangaRepo: manga.NewRepository(db),
		settings:  settings,
	}, nil
}

func (c *CLI) Run() error {
	defer c.Close()

	c.printWelcome()

	// Prompt for peer connection first before login
	c.promptPeerConnection()

	for {
		if c.currentUser == nil {
			if err := c.authMenu(); err != nil {
				if err.Error() == "exit" {
					return nil
				}
				return err
			}
		} else {
			if err := c.mainMenu(); err != nil {
				if err.Error() == "logout" {
					c.currentUser = nil
					c.disconnectServers()
					continue
				}
				if err.Error() == "exit" {
					return nil
				}
				return err
			}
		}
	}
}

func (c *CLI) printWelcome() {
	fmt.Println("\n╔════════════════════════════════════════╗")
	fmt.Println("║        📚 MangaHub CLI v1.0           ║")
	fmt.Println("║   Your Personal Manga Reading Tracker ║")
	fmt.Println("╚════════════════════════════════════════╝")
}

func (c *CLI) readInput(prompt string) string {
	fmt.Print(prompt)
	c.scanner.Scan()
	return c.scanner.Text()
}

func (c *CLI) readPassword(prompt string) string {
	fmt.Print(prompt, "(input hidden; press Enter when finished): ")
	// Use golang.org/x/term to hide password input
	password, err := term.ReadPassword(int(os.Stdin.Fd()))
	fmt.Println()
	if err != nil {
		fmt.Printf("Password masking unavailable (%v); type your password and press Enter:\n", err)
		return c.readInput("")
	}
	return string(password)
}

func (c *CLI) connectToServers() {
	if !c.settings.AutoSync {
		return
	}

	// Connect to TCP sync server
	c.tcpClient = tcp.NewClient(c.settings.TCPServerAddr)
	if err := c.tcpClient.Connect(); err != nil {
		fmt.Printf("⚠️  TCP sync unavailable: %v\n", err)
	} else {
		fmt.Println("✅ Connected to progress sync server")
		c.setupTCPHandlers()
	}

	// Connect to UDP notification server
	if c.settings.NotifyEnabled {
		var err error
		c.udpClient, err = udp.NewClient(c.settings.UDPServerAddr, c.currentUser.ID)
		if err != nil {
			fmt.Printf("⚠️  UDP notifications unavailable: %v\n", err)
		} else {
			if err := c.udpClient.Register(); err != nil {
				fmt.Printf("⚠️  Failed to register for notifications: %v\n", err)
			} else {
				fmt.Println("✅ Subscribed to notifications")
				go c.udpClient.StartHeartbeat(60 * time.Second)
				c.setupUDPHandlers()
			}
		}
	}
}

func (c *CLI) disconnectServers() {
	if c.tcpClient != nil {
		c.tcpClient.Close()
		c.tcpClient = nil
	}
	if c.udpClient != nil {
		c.udpClient.Close()
		c.udpClient = nil
	}
}

func (c *CLI) setupTCPHandlers() {
	// Use OnMessage instead of Messages() channel
	c.tcpClient.OnMessage(tcp.MsgTypeProgress, func(msg tcp.Message) {
		userID, _ := msg.Data["user_id"].(string)
		mangaID, _ := msg.Data["manga_id"].(string)
		chapter, _ := msg.Data["current_chapter"].(float64)
		status, _ := msg.Data["status"].(string)

		// Log broadcast for the Live Broadcasts view
		entry := BroadcastEntry{
			Timestamp: time.Now(),
			UserID:    userID,
			MangaID:   mangaID,
			Chapter:   int(chapter),
			Status:    status,
		}
		broadcastLog.AddEntry(entry)

		if userID == c.currentUser.ID {
			// Progress synced for current user
			fmt.Printf("\n🔄 Progress synced: Manga %s - Chapter %d\n", mangaID, int(chapter))
		} else {
			// Another user is viewing a chapter - broadcast notification
			fmt.Printf("\n👀 [LIVE] User '%s' is reading Manga %s - Chapter %d\n", userID, mangaID, int(chapter))
		}
		fmt.Print("> ")
	})
}

func (c *CLI) setupUDPHandlers() {
	// Use OnMessage instead of Messages() channel
	c.udpClient.OnMessage(udp.MsgTypeNotification, func(msg udp.Message) {
		mangaID, _ := msg.Data["manga_id"].(string)
		mangaTitle, _ := msg.Data["manga_title"].(string)
		chapterTitle, _ := msg.Data["chapter_title"].(string)

		// chapter_num can be float64 (from JSON) or int
		var chapterNum int
		if num, ok := msg.Data["chapter_num"].(float64); ok {
			chapterNum = int(num)
		} else if numStr, ok := msg.Data["chapter_num"].(string); ok {
			fmt.Sscanf(numStr, "%d", &chapterNum)
		}

		// Log notification for the UDP Notifications view
		entry := NotificationEntry{
			Timestamp:    time.Now(),
			MangaID:      mangaID,
			MangaTitle:   mangaTitle,
			ChapterNum:   chapterNum,
			ChapterTitle: chapterTitle,
		}
		notificationLog.AddEntry(entry)

		fmt.Printf("\n🔔 NEW RELEASE: %s - Chapter %d\n", mangaTitle, chapterNum)
		if chapterTitle != "" {
			fmt.Printf("   \"%s\"\n", chapterTitle)
		}
		fmt.Print("> ")
	})
}

func (c *CLI) Close() {
	c.disconnectServers()
	// Disconnect peer if connected
	if c.peerConn != nil && c.peerConn.Connected {
		c.peerConn.Conn.Close()
		c.peerConn = nil
	}
	if c.db != nil {
		c.db.Close()
	}
}
