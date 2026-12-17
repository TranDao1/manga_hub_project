//handler.go: REST API Handler for MangaHub Manga Service

package manga

import (
	"context"
	"database/sql"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"manga_hub_project/internal/tcp"
	"manga_hub_project/internal/user"
	"manga_hub_project/pkg/models"
	"manga_hub_project/pkg/pb"

	"github.com/gin-gonic/gin"
)

type ProgressBroadcaster interface {
	BroadcastProgress(progress tcp.ProgressUpdate)
}

// MangaGRPCServer interface for direct gRPC service calls (avoids network round-trip)
type MangaGRPCServer interface {
	GetManga(ctx context.Context, req *pb.GetMangaRequest) (*pb.MangaResponse, error)
	SearchManga(ctx context.Context, req *pb.SearchRequest) (*pb.SearchResponse, error)
	UpdateProgress(ctx context.Context, req *pb.ProgressRequest) (*pb.ProgressResponse, error)
}

type Handler struct {
	Repo        *Repository
	Broadcaster ProgressBroadcaster
	UserRepo    *user.Repository
	GRPCClient  pb.MangaServiceClient // Network client (deprecated)
	GRPCServer  MangaGRPCServer       // Direct server calls (preferred)
}

type AddLibraryRequest struct {
	MangaID string `json:"manga_id" binding:"required"`
	Status  string `json:"status" binding:"required,oneof=reading completed plan-to-read on-hold dropped"`
}

type UpdateProgressRequest struct {
	MangaID string `json:"manga_id" binding:"required"`
	Chapter int    `json:"chapter" binding:"required,min=0"`
}

type RateMangaRequest struct {
	Rating int    `json:"rating" binding:"required,min=1,max=10"`
	Review string `json:"review"`
}

type AddBookmarkRequest struct {
	MangaID string `json:"manga_id" binding:"required"`
	Chapter int    `json:"chapter" binding:"required,min=1"`
	Note    string `json:"note"`
}

func NewHandler(db *sql.DB, b ProgressBroadcaster) *Handler {
	return NewHandlerWithGRPC(db, b, nil)
}

func NewHandlerWithGRPC(db *sql.DB, b ProgressBroadcaster, grpcClient pb.MangaServiceClient) *Handler {
	return &Handler{
		Repo:        NewRepository(db),
		Broadcaster: b,
		UserRepo:    user.NewRepository(db),
		GRPCClient:  grpcClient,
	}
}

func NewHandlerWithGRPCServer(db *sql.DB, b ProgressBroadcaster, grpcServer MangaGRPCServer) *Handler {
	return &Handler{
		Repo:        NewRepository(db),
		Broadcaster: b,
		UserRepo:    user.NewRepository(db),
		GRPCServer:  grpcServer,
	}
}

func getUserID(c *gin.Context) string {
	userID, exists := c.Get("user_id")
	if !exists {
		return ""
	}
	return userID.(string)
}

// GetManga handles GET /manga
func (h *Handler) GetManga(c *gin.Context) {
	query := c.Query("q")
	genre := c.Query("genre")
	status := c.Query("status")

	if h.GRPCServer != nil {
		ctx := c.Request.Context()
		resp, err := h.GRPCServer.SearchManga(ctx, &pb.SearchRequest{
			Query:  query,
			Limit:  10,
			Genre:  genre,
			Status: status,
		})
		if err == nil && resp != nil {
			// Convert gRPC response to the expected JSON format
			data := make([]map[string]interface{}, 0, len(resp.Results))
			for _, m := range resp.Results {
				genres := m.Genres
				if genres == nil {
					genres = []string{}
				}
				data = append(data, map[string]interface{}{
					"id":             m.Id,
					"title":          m.Title,
					"author":         m.Author,
					"status":         m.Status,
					"total_chapters": m.TotalChapters,
					"description":    m.Description,
					"cover_url":      m.CoverUrl,
					"genres":         genres,
				})
			}
			c.JSON(http.StatusOK, gin.H{
				"data":  data,
				"count": len(data),
			})
			return
		}
		// Fall through to repository on error
	}

	// Fallback: use gRPC network client if available
	if h.GRPCClient != nil {
		ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
		defer cancel()

		resp, err := h.GRPCClient.SearchManga(ctx, &pb.SearchRequest{
			Query:  query,
			Limit:  10,
			Genre:  genre,
			Status: status,
		})
		if err == nil && resp != nil {
			data := make([]map[string]interface{}, 0, len(resp.Results))
			for _, m := range resp.Results {
				genres := m.Genres
				if genres == nil {
					genres = []string{}
				}
				data = append(data, map[string]interface{}{
					"id":             m.Id,
					"title":          m.Title,
					"author":         m.Author,
					"status":         m.Status,
					"total_chapters": m.TotalChapters,
					"description":    m.Description,
					"cover_url":      m.CoverUrl,
					"genres":         genres,
				})
			}
			c.JSON(http.StatusOK, gin.H{
				"data":  data,
				"count": len(data),
			})
			return
		}
	}

	manga, err := h.Repo.Search(query, genre, status)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch manga"})
		return
	}

	if manga == nil {
		manga = []models.Manga{}
	}

	c.JSON(http.StatusOK, gin.H{
		"data":  manga,
		"count": len(manga),
	})
}

// GetMangaByID handles GET /manga/:id
func (h *Handler) GetMangaByID(c *gin.Context) {
	id := c.Param("id")

	if h.GRPCServer != nil {
		ctx := c.Request.Context()
		resp, err := h.GRPCServer.GetManga(ctx, &pb.GetMangaRequest{Id: id})
		if err == nil && resp != nil {
			if !resp.Found {
				c.JSON(http.StatusNotFound, gin.H{"error": "Manga not found"})
				return
			}
			// Fetch chapters from repository
			chapters, _ := h.Repo.GetChaptersByMangaID(id)
			if chapters == nil {
				chapters = []models.Chapter{}
			}
			genres := resp.Genres
			if genres == nil {
				genres = []string{}
			}

			c.JSON(http.StatusOK, gin.H{
				"manga": map[string]interface{}{
					"id":             resp.Id,
					"title":          resp.Title,
					"author":         resp.Author,
					"status":         resp.Status,
					"total_chapters": resp.TotalChapters,
					"description":    resp.Description,
					"cover_url":      resp.CoverUrl,
					"genres":         genres,
				},
				"chapters": chapters,
			})
			return
		}
	}

	// Fallback: use gRPC network client if available
	if h.GRPCClient != nil {
		ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
		defer cancel()

		resp, err := h.GRPCClient.GetManga(ctx, &pb.GetMangaRequest{Id: id})
		if err == nil && resp != nil {
			if !resp.Found {
				c.JSON(http.StatusNotFound, gin.H{"error": "Manga not found"})
				return
			}
			chapters, _ := h.Repo.GetChaptersByMangaID(id)
			if chapters == nil {
				chapters = []models.Chapter{}
			}
			genres := resp.Genres
			if genres == nil {
				genres = []string{}
			}

			c.JSON(http.StatusOK, gin.H{
				"manga": map[string]interface{}{
					"id":             resp.Id,
					"title":          resp.Title,
					"author":         resp.Author,
					"status":         resp.Status,
					"total_chapters": resp.TotalChapters,
					"description":    resp.Description,
					"cover_url":      resp.CoverUrl,
					"genres":         genres,
				},
				"chapters": chapters,
			})
			return
		}
	}

	manga, err := h.Repo.GetByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Manga not found"})
		return
	}

	chapters, _ := h.Repo.GetChaptersByMangaID(id)
	if chapters == nil {
		chapters = []models.Chapter{}
	}

	c.JSON(http.StatusOK, gin.H{
		"manga":    manga,
		"chapters": chapters,
	})
}

// GetMangaCover proxies MangaDex cover images through the API so browsers can
// load them without cross-origin response blocking.
func (h *Handler) GetMangaCover(c *gin.Context) {
	mangaID := c.Param("id")
	manga, err := h.Repo.GetByID(mangaID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Manga not found"})
		return
	}

	coverURL, err := url.Parse(manga.CoverURL)
	if err != nil || coverURL.Scheme != "https" || coverURL.User != nil ||
		coverURL.RawQuery != "" || coverURL.Fragment != "" ||
		!strings.HasPrefix(coverURL.Path, "/covers/"+mangaID+"/") {
		c.JSON(http.StatusBadGateway, gin.H{"error": "Invalid manga cover URL"})
		return
	}

	switch strings.ToLower(coverURL.Hostname()) {
	case "mangadex.org", "uploads.mangadex.org":
		coverURL.Host = "uploads.mangadex.org"
	default:
		c.JSON(http.StatusBadGateway, gin.H{"error": "Untrusted manga cover host"})
		return
	}

	client := &http.Client{
		Timeout: 15 * time.Second,
		CheckRedirect: func(req *http.Request, _ []*http.Request) error {
			if req.URL.Scheme != "https" || req.URL.Port() != "" || req.URL.User != nil ||
				strings.ToLower(req.URL.Hostname()) != "uploads.mangadex.org" {
				return errors.New("redirect to untrusted manga cover host")
			}
			return nil
		},
	}
	req, err := http.NewRequestWithContext(c.Request.Context(), http.MethodGet, coverURL.String(), nil)
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": "Failed to create manga cover request"})
		return
	}

	resp, err := client.Do(req)
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": "Failed to fetch manga cover"})
		return
	}
	defer resp.Body.Close()

	contentType := strings.ToLower(resp.Header.Get("Content-Type"))
	if resp.StatusCode != http.StatusOK || !strings.HasPrefix(contentType, "image/") {
		c.JSON(http.StatusBadGateway, gin.H{"error": "MangaDex returned an invalid cover response"})
		return
	}

	const maxCoverSize = 10 << 20
	cover, err := io.ReadAll(io.LimitReader(resp.Body, maxCoverSize+1))
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": "Failed to read manga cover"})
		return
	}
	if len(cover) > maxCoverSize {
		c.JSON(http.StatusBadGateway, gin.H{"error": "Manga cover exceeds the size limit"})
		return
	}

	c.Header("Cache-Control", "public, max-age=3600")
	c.Data(http.StatusOK, contentType, cover)
}

// PostUserLibrary handles POST /users/library
func (h *Handler) PostUserLibrary(c *gin.Context) {
	userID := getUserID(c)
	var req AddLibraryRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	progress := models.UserProgress{
		UserID:         userID,
		MangaID:        req.MangaID,
		CurrentChapter: 0,
		Status:         req.Status,
	}

	alreadyExists, err := h.Repo.AddToLibrary(userID, progress)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to add to library"})
		return
	}

	if alreadyExists {
		c.JSON(http.StatusOK, gin.H{
			"status":  "updated",
			"message": "Manga already in library. Status has been updated.",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "success", "message": "Manga added to library"})
}

// GetUserLibrary handles GET /users/library
func (h *Handler) GetUserLibrary(c *gin.Context) {
	userID := getUserID(c)

	library, err := h.Repo.GetLibrary(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch library"})
		return
	}

	if library == nil {
		library = []LibraryEntry{}
	}

	c.JSON(http.StatusOK, gin.H{
		"data":  library,
		"count": len(library),
	})
}

// PutUserProgress handles PUT /users/progress
// UC-016: Update Progress via gRPC - triggers TCP broadcast for real-time sync
func (h *Handler) PutUserProgress(c *gin.Context) {
	userID := getUserID(c)
	var req UpdateProgressRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// First try: Direct gRPC Server call (preferred - no network round-trip)
	if h.GRPCServer != nil {
		ctx := c.Request.Context()
		resp, err := h.GRPCServer.UpdateProgress(ctx, &pb.ProgressRequest{
			UserId:        userID,
			MangaId:       req.MangaID,
			ChapterNumber: int32(req.Chapter),
		})
		if err == nil && resp != nil {
			if resp.Success {
				c.JSON(http.StatusOK, gin.H{
					"status":  "success",
					"message": resp.Message,
					"method":  "grpc_direct",
				})
				return
			}
			c.JSON(http.StatusInternalServerError, gin.H{"error": resp.Message})
			return
		}
		// Fall through to next method on error
	}

	// Second try: gRPC Network Client
	if h.GRPCClient != nil {
		ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
		defer cancel()

		resp, err := h.GRPCClient.UpdateProgress(ctx, &pb.ProgressRequest{
			UserId:        userID,
			MangaId:       req.MangaID,
			ChapterNumber: int32(req.Chapter),
		})
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		if resp != nil && !resp.Success {
			c.JSON(http.StatusInternalServerError, gin.H{"error": resp.Message})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"status":  "success",
			"message": resp.Message,
			"method":  "grpc_network",
		})
		return
	}

	// Fallback: Direct Database Update with TCP Broadcast
	err := h.Repo.UpdateProgress(userID, req.MangaID, req.Chapter)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update database"})
		return
	}

	// TCP BROADCAST
	if h.Broadcaster != nil {
		update := tcp.ProgressUpdate{
			UserID:         userID,
			MangaID:        req.MangaID,
			CurrentChapter: req.Chapter,
			Status:         "reading",
		}
		go h.Broadcaster.BroadcastProgress(update)
	}

	c.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"message": "Progress updated",
		"method":  "direct_db",
	})
}

// PostMangaRating handles POST /users/manga/:id/rate
func (h *Handler) PostMangaRating(c *gin.Context) {
	userID := getUserID(c)
	mangaID := c.Param("id")

	var req RateMangaRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err := h.Repo.RateManga(userID, mangaID, req.Rating, req.Review)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save rating"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"message": "Rating saved successfully",
	})
}

// GetMangaRatings handles GET /manga/:id/ratings
func (h *Handler) GetMangaRatings(c *gin.Context) {
	mangaID := c.Param("id")

	reviews, avgRating, err := h.Repo.GetMangaRatings(mangaID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get ratings"})
		return
	}

	if reviews == nil {
		reviews = []models.Review{}
	}

	c.JSON(http.StatusOK, gin.H{
		"data":           reviews,
		"count":          len(reviews),
		"average_rating": avgRating,
	})
}

// GetChapterDetails handles GET /chapters/:id
func (h *Handler) GetChapterDetails(c *gin.Context) {
	chapterID := c.Param("id")

	images, err := h.Repo.GetChapterImages(chapterID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to load chapter images: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"id":     chapterID,
		"images": images,
	})
}

// PostBookmark handles POST /users/bookmarks
func (h *Handler) PostBookmark(c *gin.Context) {
	userID := getUserID(c)
	var req AddBookmarkRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err := h.Repo.AddBookmark(userID, req.MangaID, req.Chapter, req.Note)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to add bookmark"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "success", "message": "Bookmark added"})
}

// GetBookmarks handles GET /users/bookmarks
func (h *Handler) GetBookmarks(c *gin.Context) {
	userID := getUserID(c)

	bookmarks, err := h.Repo.GetUserBookmarks(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve bookmarks"})
		return
	}

	if bookmarks == nil {
		bookmarks = []BookmarkEntry{}
	}

	c.JSON(http.StatusOK, gin.H{
		"data":  bookmarks,
		"count": len(bookmarks),
	})
}

// DeleteBookmark handles DELETE /users/bookmarks/:id
func (h *Handler) DeleteBookmark(c *gin.Context) {
	userID := getUserID(c)
	bookmarkID := c.Param("id")

	err := h.Repo.DeleteBookmark(userID, bookmarkID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "success", "message": "Bookmark deleted"})
}
