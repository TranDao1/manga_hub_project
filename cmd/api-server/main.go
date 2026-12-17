package main

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"

	"manga_hub_project/internal/auth"
	"manga_hub_project/internal/manga"
	"manga_hub_project/internal/user"
	"manga_hub_project/pkg/config"
	"manga_hub_project/pkg/database"
)

func main() {
	log.Println("Starting MangaHub API Server...")

	// Load configuration
	cfg := config.Get()

	// Initialize Database
	db, err := database.Initialize(cfg.Database.Path)
	if err != nil {
		log.Fatalf("FATAL: Could not connect to database: %v", err)
	}
	defer db.Close()

	// Gin Router
	r := gin.Default()

	// Middleware
	r.Use(func(c *gin.Context) {
		c.Set("db", db)
		c.Next()
	})

	// Health Check
	r.GET("/health", func(c *gin.Context) {
		if err := db.Ping(); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "db": "disconnected"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"status": "ok", "db": "connected"})
	})

	// Initialize Handlers
	mangaHandler := manga.NewHandler(db, nil)
	authHandler := auth.NewHandler(db)
	userHandler := user.NewHandler(db)

	// API Routes
	api := r.Group("/api")
	{
		// Auth Routes
		authGroup := api.Group("/auth")
		{
			authGroup.POST("/register", authHandler.Register)
			authGroup.POST("/login", authHandler.Login)
		}

		// Public Manga Routes
		api.GET("/manga", mangaHandler.GetManga)
		api.GET("/manga/:id", mangaHandler.GetMangaByID)
		api.GET("/manga/:id/cover", mangaHandler.GetMangaCover)
		api.GET("/manga/:id/ratings", mangaHandler.GetMangaRatings)

		// Authenticated User Routes
		users := api.Group("/users")
		users.Use(auth.AuthMiddleware())
		{
			users.POST("/library", mangaHandler.PostUserLibrary)
			users.GET("/library", mangaHandler.GetUserLibrary)
			users.PUT("/progress", mangaHandler.PutUserProgress)

			// Bookmarks
			users.POST("/bookmarks", mangaHandler.PostBookmark)
			users.GET("/bookmarks", mangaHandler.GetBookmarks)
			users.DELETE("/bookmarks/:id", mangaHandler.DeleteBookmark)

			// User Statistics and History
			users.GET("/:id/stats", userHandler.GetUserStatistics)

			// Rating
			users.POST("/manga/:id/rate", mangaHandler.PostMangaRating)
		}

		// Chapter Routes
		api.GET("/chapters/:id", mangaHandler.GetChapterDetails)
	}

	// Start Server
	log.Printf("✓ Server listening on http://%s%s", cfg.Server.Host, cfg.HTTPAddress())
	if err := r.Run(cfg.HTTPAddress()); err != nil {
		log.Fatal("Server failed to start:", err)
	}
}
