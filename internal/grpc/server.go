package grpc

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log"

	"manga_hub_project/internal/tcp"
	"manga_hub_project/internal/user"
	"manga_hub_project/pkg/pb"
)

// ProgressBroadcaster interface for TCP broadcast
type ProgressBroadcaster interface {
	BroadcastProgress(progress tcp.ProgressUpdate)
}

// Server implements the generated MangaServiceServer interface
type Server struct {
	pb.UnimplementedMangaServiceServer
	DB          *sql.DB
	Broadcaster ProgressBroadcaster // UC-016: TCP broadcaster for real-time sync
	UserRepo    *user.Repository
}

// NewServer creates a new gRPC server instance
func NewServer(db *sql.DB) *Server {
	return &Server{DB: db, UserRepo: user.NewRepository(db)}
}

// NewServerWithBroadcaster creates a new gRPC server with TCP broadcaster
func NewServerWithBroadcaster(db *sql.DB, broadcaster ProgressBroadcaster) *Server {
	return &Server{DB: db, Broadcaster: broadcaster, UserRepo: user.NewRepository(db)}
}

// GetManga fetches details for a specific manga ID
func (s *Server) GetManga(ctx context.Context, req *pb.GetMangaRequest) (*pb.MangaResponse, error) {
	log.Printf("[gRPC] GetManga request for ID: %s", req.Id)

	var m pb.MangaResponse
	var genresJSON string
	query := "SELECT id, title, COALESCE(author, ''), COALESCE(status, ''), total_chapters, COALESCE(description, ''), COALESCE(cover_url, ''), COALESCE(genres, '[]') FROM manga WHERE id = ?"

	err := s.DB.QueryRow(query, req.Id).Scan(&m.Id, &m.Title, &m.Author, &m.Status, &m.TotalChapters, &m.Description, &m.CoverUrl, &genresJSON)
	if err != nil {
		if err == sql.ErrNoRows {
			return &pb.MangaResponse{Found: false}, nil
		}
		return nil, err
	}

	// Parse genres JSON array
	if genresJSON != "" && genresJSON != "[]" {
		_ = json.Unmarshal([]byte(genresJSON), &m.Genres)
	}

	m.Found = true
	return &m, nil
}

// SearchManga finds manga matching a query
func (s *Server) SearchManga(ctx context.Context, req *pb.SearchRequest) (*pb.SearchResponse, error) {
	log.Printf("[gRPC] SearchManga query: '%s' genre: '%s' status: '%s' limit: %d", req.Query, req.Genre, req.Status, req.Limit)

	limit := req.Limit
	if limit <= 0 || limit > 50 {
		limit = 10
	}

	// Build dynamic query with filters
	sqlQuery := "SELECT id, title, COALESCE(author, ''), COALESCE(status, ''), total_chapters, COALESCE(description, ''), COALESCE(cover_url, ''), COALESCE(genres, '[]') FROM manga WHERE 1=1"
	args := []interface{}{}

	if req.Query != "" {
		sqlQuery += " AND (title LIKE ? OR author LIKE ?)"
		searchTerm := "%" + req.Query + "%"
		args = append(args, searchTerm, searchTerm)
	}

	if req.Genre != "" {
		sqlQuery += " AND genres LIKE ?"
		args = append(args, "%"+req.Genre+"%")
	}

	if req.Status != "" {
		sqlQuery += " AND status = ?"
		args = append(args, req.Status)
	}

	sqlQuery += " ORDER BY title LIMIT ?"
	args = append(args, limit)

	rows, err := s.DB.Query(sqlQuery, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []*pb.MangaResponse
	for rows.Next() {
		var m pb.MangaResponse
		var genresJSON string
		if err := rows.Scan(&m.Id, &m.Title, &m.Author, &m.Status, &m.TotalChapters, &m.Description, &m.CoverUrl, &genresJSON); err != nil {
			return nil, err
		}
		// Parse genres JSON array
		if genresJSON != "" && genresJSON != "[]" {
			_ = json.Unmarshal([]byte(genresJSON), &m.Genres)
		}
		m.Found = true
		results = append(results, &m)
	}

	return &pb.SearchResponse{Results: results}, nil
}

// UpdateProgress updates the reading status for a user
// UC-016: Now triggers TCP broadcast for real-time sync
func (s *Server) UpdateProgress(ctx context.Context, req *pb.ProgressRequest) (*pb.ProgressResponse, error) {
	log.Printf("[gRPC] UpdateProgress User: %s, Manga: %s, Ch: %d", req.UserId, req.MangaId, req.ChapterNumber)

	// Upsert logic (Insert or Update)
	query := `
		INSERT INTO user_progress (user_id, manga_id, current_chapter, status, updated_at)
		VALUES (?, ?, ?, 'reading', CURRENT_TIMESTAMP)
		ON CONFLICT(user_id, manga_id) DO UPDATE SET
			current_chapter = excluded.current_chapter,
			updated_at = CURRENT_TIMESTAMP
	`

	_, err := s.DB.Exec(query, req.UserId, req.MangaId, req.ChapterNumber)
	if err != nil {
		return &pb.ProgressResponse{Success: false, Message: err.Error()}, nil
	}

	// Trigger TCP broadcast for real-time sync
	if s.Broadcaster != nil {
		go s.Broadcaster.BroadcastProgress(tcp.ProgressUpdate{
			UserID:         req.UserId,
			MangaID:        req.MangaId,
			CurrentChapter: int(req.ChapterNumber),
			Status:         "reading",
		})
		log.Printf("[gRPC] TCP broadcast triggered for progress update")
	}

	return &pb.ProgressResponse{
		Success: true,
		Message: fmt.Sprintf("Updated progress for %s to chapter %d", req.MangaId, req.ChapterNumber),
	}, nil
}
