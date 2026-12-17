package user

import (
	"database/sql"
	"fmt"
	"math/rand"
	"time"
)

type Repository struct {
	DB *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{DB: db}
}

type UserStatistics struct {
	TotalMangaInLibrary int               `json:"total_manga_in_library"`
	TotalChaptersRead   int               `json:"total_chapters_read"`
	StatusBreakdown     map[string]int    `json:"status_breakdown"`
	GenrePreferences    []GenrePreference `json:"genre_preferences"`
	TotalReviews        int               `json:"total_reviews"`
	TotalBookmarks      int               `json:"total_bookmarks"`
	AverageRatingGiven  float64           `json:"average_rating_given"`
	ReadingStreak       int               `json:"reading_streak_days"`
	FavoriteAuthor      string            `json:"favorite_author"`
}

type GenrePreference struct {
	Genre string `json:"genre"`
	Count int    `json:"count"`
}

// Helper function to generate unique IDs
func generateID() string {
	return fmt.Sprintf("%d-%d", time.Now().UnixNano(), rand.Intn(10000))
}

// GetUserStatistics returns comprehensive statistics for a user
func (r *Repository) GetUserStatistics(userID string) (*UserStatistics, error) {
	stats := &UserStatistics{
		StatusBreakdown:  make(map[string]int),
		GenrePreferences: []GenrePreference{},
	}

	// Total manga in library
	r.DB.QueryRow("SELECT COUNT(*) FROM user_progress WHERE user_id = ?", userID).
		Scan(&stats.TotalMangaInLibrary)

	// Total chapters read
	r.DB.QueryRow("SELECT COALESCE(SUM(current_chapter), 0) FROM user_progress WHERE user_id = ?", userID).
		Scan(&stats.TotalChaptersRead)

	// Status breakdown
	rows, _ := r.DB.Query(`
        SELECT status, COUNT(*) as count 
        FROM user_progress 
        WHERE user_id = ? 
        GROUP BY status
    `, userID)
	defer rows.Close()

	for rows.Next() {
		var status string
		var count int
		rows.Scan(&status, &count)
		stats.StatusBreakdown[status] = count
	}

	// Total reviews
	r.DB.QueryRow("SELECT COUNT(*) FROM reviews WHERE user_id = ?", userID).
		Scan(&stats.TotalReviews)

	// Average rating given
	r.DB.QueryRow("SELECT COALESCE(AVG(rating), 0) FROM reviews WHERE user_id = ?", userID).
		Scan(&stats.AverageRatingGiven)

	// Total bookmarks
	r.DB.QueryRow("SELECT COUNT(*) FROM bookmarks WHERE user_id = ?", userID).
		Scan(&stats.TotalBookmarks)

	// Favorite author (most read)
	r.DB.QueryRow(`
        SELECT COALESCE(m.author, 'N/A')
        FROM user_progress up
        JOIN manga m ON up.manga_id = m.id
        WHERE up.user_id = ?
        GROUP BY m.author
        ORDER BY COUNT(*) DESC
        LIMIT 1
    `, userID).Scan(&stats.FavoriteAuthor)

	return stats, nil
}
