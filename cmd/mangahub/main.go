package main

import (
	"database/sql"
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"google.golang.org/grpc"

	"manga_hub_project/internal/auth"
	"manga_hub_project/internal/cli"
	mangaGrpc "manga_hub_project/internal/grpc"
	"manga_hub_project/internal/manga"
	"manga_hub_project/internal/tcp"
	"manga_hub_project/internal/udp"
	"manga_hub_project/internal/user"
	"manga_hub_project/internal/websocket"
	"manga_hub_project/pkg/config"
	"manga_hub_project/pkg/database"
	"manga_hub_project/pkg/pb"
)

func main() {
	mode := os.Getenv("MODE")
	if mode == "cli" {
		runCLI()
	} else {
		runServer()
	}
}

func runCLI() {
	log.Println("🖥️  Starting MangaHub CLI...")

	app, err := cli.NewCLI()
	if err != nil {
		log.Fatalf("Failed to initialize CLI: %v", err)
	}
	defer app.Close()

	if err := app.Run(); err != nil {
		log.Fatalf("CLI error: %v", err)
	}
}

func runServer() {
	targetPeer := flag.String("peer", "", "IP address of another MangaHub node to sync with")
	configPath := flag.String("config", "", "Path to configuration file (default: config.yaml)")
	flag.Parse()

	// Load configuration
	cfg := config.Get()
	if *configPath != "" {
		var err error
		cfg, err = config.Load(*configPath)
		if err != nil {
			log.Fatalf("Failed to load config: %v", err)
		}
	}

	log.Println("🚀 Starting MangaHub Node...")

	// If a peer is specified, try to connect to it first
	if *targetPeer != "" {
		log.Printf("🔄 Attempting to connect to peer at %s...", *targetPeer)
		if tryConnectToPeer(*targetPeer, cfg) {
			// Successfully connected to peer, act as client only
			log.Println("✅ Connected to peer server, running as client node...")
			// Keep the connection alive by waiting indefinitely
			select {}
		}
		log.Println("⚠️ Could not connect to peer, starting own server...")
	}

	// Start own server if no peer specified or peer connection failed
	db, err := database.Initialize(cfg.Database.Path)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	tcpServer := tcp.NewServer(cfg.TCPAddress())
	udpServer := udp.NewServer(cfg.UDPAddress())
	wsManager := websocket.NewManagerWithDB(db)
	grpcService := mangaGrpc.NewServerWithBroadcaster(db, tcpServer)

	mangaHandler := manga.NewHandlerWithGRPCServer(db, tcpServer, grpcService)
	authHandler := auth.NewHandler(db)

	r := gin.Default()
	setupRoutes(r, mangaHandler, authHandler, wsManager, db)

	var wg sync.WaitGroup
	wg.Add(4) // TCP, UDP, HTTP, gRPC

	go func() {
		defer wg.Done()
		log.Printf("📡 Starting TCP Sync Server on %s...", cfg.TCPAddress())
		if err := tcpServer.Start(); err != nil {
			log.Printf("TCP Server error: %v", err)
		}
	}()

	go func() {
		defer wg.Done()
		log.Printf("📡 Starting UDP Notification Server on %s...", cfg.UDPAddress())
		if err := udpServer.Start(); err != nil {
			log.Printf("UDP Server error: %v", err)
		}
	}()

	go func() {
		defer wg.Done()
		log.Printf("🌐 Starting HTTP/WebSocket Server on %s...", cfg.HTTPAddress())
		if err := r.Run(cfg.HTTPAddress()); err != nil {
			log.Printf("HTTP Server error: %v", err)
		}
	}()

	go func() {
		defer wg.Done()
		log.Printf("🔌 Starting gRPC Server on %s...", cfg.GRPCAddress())
		lis, err := net.Listen("tcp", cfg.GRPCAddress())
		if err != nil {
			log.Printf("gRPC Listen error: %v", err)
			return
		}
		grpcServer := grpc.NewServer()
		pb.RegisterMangaServiceServer(grpcServer, grpcService)
		if err := grpcServer.Serve(lis); err != nil {
			log.Printf("gRPC Server error: %v", err)
		}
	}()

	log.Println("✅ MangaHub Server Node is running!")
	wg.Wait()
}

func tryConnectToPeer(ip string, cfg *config.Config) bool {
	address := fmt.Sprintf("%s:%d", ip, cfg.Server.TCPPort)
	log.Printf("🔄 [Client] Attempting to connect to peer at %s...", address)

	conn, err := net.DialTimeout("tcp", address, 5*time.Second)
	if err != nil {
		log.Printf("❌ [Client] Failed to connect to peer: %v", err)
		return false
	}

	log.Printf("✅ [Client] Successfully connected to peer %s", address)

	// Start receiving messages from peer in a goroutine
	go func() {
		defer conn.Close()
		buffer := make([]byte, 1024)
		for {
			n, err := conn.Read(buffer)
			if err != nil {
				log.Printf("⚠️ [Client] Disconnected from peer: %v", err)
				log.Println("🔄 Peer connection lost. Restart the application to reconnect or start your own server.")
				return
			}
			message := string(buffer[:n])
			log.Printf("📩 [Client] Received update from peer: %s", message)
		}
	}()

	return true
}

func setupRoutes(r *gin.Engine, mh *manga.Handler, ah *auth.Handler, wsm *websocket.Manager, db *sql.DB) {
	// Serve static files (CSS, JS)
	r.Static("/static", "../../web")
	r.StaticFile("/", "../../web/index.html")
	r.StaticFile("/styles.css", "../../web/styles.css")
	r.StaticFile("/app.js", "../../web/app.js")

	// WebSocket Chat endpoint (integrated into main HTTP server)
	r.GET("/chat", func(c *gin.Context) {
		websocket.ServeWs(wsm, c)
	})

	api := r.Group("/api")

	api.POST("/auth/register", ah.Register)
	api.POST("/auth/login", ah.Login)
	api.GET("/manga", mh.GetManga)
	api.GET("/manga/:id", mh.GetMangaByID)
	api.GET("/manga/:id/cover", mh.GetMangaCover)
	api.GET("/chapters/:id", mh.GetChapterDetails)

	// Public endpoints
	api.GET("/manga/:id/ratings", mh.GetMangaRatings)

	api.POST("/notify", func(c *gin.Context) {
		var notif websocket.Notification
		if err := c.BindJSON(&notif); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		wsm.BroadcastNotification(notif)
		c.JSON(http.StatusOK, gin.H{"status": "notification sent"})
	})

	users := api.Group("/users")
	users.Use(auth.AuthMiddleware())
	{
		users.POST("/library", mh.PostUserLibrary)
		users.PUT("/progress", mh.PutUserProgress)
		users.GET("/library", mh.GetUserLibrary)

		// User statistics endpoints
		userHandler := user.NewHandler(db)
		users.GET("/:id/stats", userHandler.GetUserStatistics)

		// Rating endpoint
		users.POST("/manga/:id/rate", mh.PostMangaRating)

		// Bookmark endpoints
		users.GET("/bookmarks", mh.GetBookmarks)
		users.POST("/bookmarks", mh.PostBookmark)
		users.DELETE("/bookmarks/:id", mh.DeleteBookmark)
	}
}
