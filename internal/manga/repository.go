// repository.go: Repository handles manga data operations

package manga

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"manga_hub_project/internal/mangadex"
	"manga_hub_project/pkg/models"
	"math/rand"
	"time"
)

type Repository struct {
	DB *sql.DB
	md *mangadex.Client
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{
		DB: db,
		md: mangadex.NewClient(),
	}
}

type SearchFilters struct {
	Query  string
	Genre  string
	Status string
	Limit  int
	Offset int
}

type LibraryEntry struct {
	MangaID        string    `json:"manga_id"`
	Title          string    `json:"title"`
	CoverURL       string    `json:"cover_url"`
	CurrentChapter int       `json:"current_chapter"`
	TotalChapters  int       `json:"total_chapters"`
	Status         string    `json:"status"`
	UpdatedAt      time.Time `json:"updated_at"`
}

// Helper function to generate unique IDs
func generateID() string {
	return fmt.Sprintf("%d-%d", time.Now().UnixNano(), rand.Intn(10000))
}

// Search manga by query, genre, or status
func (r *Repository) Search(query, genre, status string) ([]models.Manga, error) {
	sqlQuery := `SELECT id, title, COALESCE(author, ''), COALESCE(genres, '[]'), COALESCE(status, ''), total_chapters, COALESCE(description, ''), COALESCE(cover_url, '') 
                 FROM manga WHERE 1=1`
	args := []interface{}{}

	if query != "" {
		sqlQuery += " AND (title LIKE ? OR author LIKE ?)"
		searchTerm := "%" + query + "%"
		args = append(args, searchTerm, searchTerm)
	}

	if genre != "" {
		sqlQuery += " AND genres LIKE ?"
		args = append(args, "%"+genre+"%")
	}

	if status != "" {
		sqlQuery += " AND status = ?"
		args = append(args, status)
	}

	sqlQuery += " ORDER BY title LIMIT 10"

	rows, err := r.DB.Query(sqlQuery, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var manga []models.Manga
	for rows.Next() {
		var m models.Manga
		var genresBytes []byte

		err := rows.Scan(&m.ID, &m.Title, &m.Author, &genresBytes, &m.Status, &m.TotalChapters, &m.Description, &m.CoverURL)
		if err != nil {
			fmt.Printf("Error scanning manga: %v\n", err)
			continue
		}

		if len(genresBytes) > 0 {
			_ = json.Unmarshal(genresBytes, &m.Genres)
		}

		manga = append(manga, m)
	}

	return manga, nil
}

// GetByID retrieves a single manga by ID
func (r *Repository) GetByID(id string) (*models.Manga, error) {
	query := `SELECT id, title, COALESCE(author, ''), COALESCE(genres, '[]'), COALESCE(status, ''), total_chapters, COALESCE(description, ''), COALESCE(cover_url, '') 
              FROM manga WHERE id = ?`

	var m models.Manga
	var genresBytes []byte

	err := r.DB.QueryRow(query, id).Scan(&m.ID, &m.Title, &m.Author, &genresBytes, &m.Status, &m.TotalChapters, &m.Description, &m.CoverURL)
	if err != nil {
		return nil, err
	}

	if len(genresBytes) > 0 {
		json.Unmarshal(genresBytes, &m.Genres)
	}

	return &m, nil
}

// GetChaptersByMangaID retrieves all chapters for a manga
func (r *Repository) GetChaptersByMangaID(mangaID string) ([]models.Chapter, error) {
	query := "SELECT id, manga_id, title, url, images, created_at FROM chapters WHERE manga_id = ? ORDER BY created_at ASC"

	rows, err := r.DB.Query(query, mangaID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var chapters []models.Chapter
	for rows.Next() {
		var ch models.Chapter
		var imagesBytes []byte

		err := rows.Scan(&ch.ID, &ch.MangaID, &ch.Title, &ch.URL, &imagesBytes, &ch.CreatedAt)
		if err != nil {
			continue
		}

		if len(imagesBytes) > 0 {
			json.Unmarshal(imagesBytes, &ch.Images)
		}

		chapters = append(chapters, ch)
	}

	return chapters, nil
}

// IsInLibrary checks if a manga is already in the user's library
func (r *Repository) IsInLibrary(userID, mangaID string) (bool, error) {
	query := `SELECT COUNT(*) FROM user_progress WHERE user_id = ? AND manga_id = ?`
	var count int
	err := r.DB.QueryRow(query, userID, mangaID).Scan(&count)
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

// AddToLibrary adds manga to user's library
// Returns (alreadyExists, error) - alreadyExists is true if manga was already in library
func (r *Repository) AddToLibrary(userID string, p models.UserProgress) (bool, error) {
	// First check if already exists
	exists, err := r.IsInLibrary(userID, p.MangaID)
	if err != nil {
		return false, err
	}

	query := `
        INSERT INTO user_progress (user_id, manga_id, status, current_chapter, updated_at)
        VALUES (?, ?, ?, ?, CURRENT_TIMESTAMP)
        ON CONFLICT(user_id, manga_id) DO UPDATE SET
            status = excluded.status,
            updated_at = CURRENT_TIMESTAMP
    `
	_, err = r.DB.Exec(query, userID, p.MangaID, p.Status, p.CurrentChapter)
	return exists, err
}

// GetLibrary retrieves user's library
func (r *Repository) GetLibrary(userID string) ([]LibraryEntry, error) {
	query := `
        SELECT up.manga_id, m.title, m.cover_url, up.current_chapter, m.total_chapters, up.status, up.updated_at
        FROM user_progress up
        JOIN manga m ON up.manga_id = m.id
        WHERE up.user_id = ?
        ORDER BY up.updated_at DESC
    `

	rows, err := r.DB.Query(query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var library []LibraryEntry
	for rows.Next() {
		var entry LibraryEntry
		err := rows.Scan(&entry.MangaID, &entry.Title, &entry.CoverURL, &entry.CurrentChapter, &entry.TotalChapters, &entry.Status, &entry.UpdatedAt)
		if err != nil {
			continue
		}
		library = append(library, entry)
	}

	return library, nil
}

// UpdateProgress updates reading progress
func (r *Repository) UpdateProgress(userID, mangaID string, chapter int) error {
	query := `UPDATE user_progress SET current_chapter = ?, updated_at = CURRENT_TIMESTAMP WHERE user_id = ? AND manga_id = ?`
	result, err := r.DB.Exec(query, chapter, userID, mangaID)
	if err != nil {
		return err
	}

	rows, _ := result.RowsAffected()
	if rows == 0 {
		return fmt.Errorf("no rows updated - manga not in library")
	}

	return nil
}

// GetProgress retrieves user's progress for a specific manga
func (r *Repository) GetProgress(userID, mangaID string) (*models.UserProgress, error) {
	query := `SELECT user_id, manga_id, current_chapter, status, updated_at FROM user_progress WHERE user_id = ? AND manga_id = ?`

	var p models.UserProgress
	err := r.DB.QueryRow(query, userID, mangaID).Scan(&p.UserID, &p.MangaID, &p.CurrentChapter, &p.Status, &p.UpdatedAt)
	if err != nil {
		return nil, err
	}

	return &p, nil
}

// GetChapterImages returns the images for a specific chapter ID.
func (r *Repository) GetChapterImages(chapterID string) ([]string, error) {
	// 1. Check DB
	var imagesBytes []byte
	var url string

	err := r.DB.QueryRow("SELECT images, url FROM chapters WHERE id = ?", chapterID).Scan(&imagesBytes, &url)
	if err != nil {
		return nil, err
	}

	var images []string
	if len(imagesBytes) > 0 {
		_ = json.Unmarshal(imagesBytes, &images)
	}

	// If we have images, return them
	if len(images) > 0 {
		return images, nil
	}

	// If no images, try to fetch from Mangadex
	mdID := mangadex.ExtractChapterID(url)
	if mdID == "" {
		mdID = mangadex.ExtractChapterID(chapterID)
	}

	if mdID != "" {
		newImages, err := r.md.GetChapterPages(mdID)
		if err == nil && len(newImages) > 0 {
			// Update DB synchronously (or async if preferred)
			imagesJSON, _ := json.Marshal(newImages)
			_, _ = r.DB.Exec("UPDATE chapters SET images = ? WHERE id = ?", string(imagesJSON), chapterID)

			return newImages, nil
		}
	}

	return nil, nil
}

// RateManga creates or updates a user's rating for a manga
func (r *Repository) RateManga(userID, mangaID string, rating int, reviewText string) error {
	var existingID string
	err := r.DB.QueryRow("SELECT id FROM reviews WHERE user_id = ? AND manga_id = ?",
		userID, mangaID).Scan(&existingID)

	timestamp := time.Now().Unix()

	if err == sql.ErrNoRows {
		reviewID := generateID()
		query := `INSERT INTO reviews (id, user_id, manga_id, rating, text, timestamp, helpful_votes)
                  VALUES (?, ?, ?, ?, ?, ?, 0)`
		_, err = r.DB.Exec(query, reviewID, userID, mangaID, rating, reviewText, timestamp)
		return err
	}

	query := `UPDATE reviews SET rating = ?, text = ?, timestamp = ? 
              WHERE user_id = ? AND manga_id = ?`
	_, err = r.DB.Exec(query, rating, reviewText, timestamp, userID, mangaID)
	return err
}

// GetMangaRatings returns all ratings for a specific manga
func (r *Repository) GetMangaRatings(mangaID string) ([]models.Review, float64, error) {
	query := `
        SELECT r.id, r.user_id, r.manga_id, r.rating, r.text, r.timestamp, r.helpful_votes,
               u.username
        FROM reviews r
        JOIN users u ON r.user_id = u.id
        WHERE r.manga_id = ?
        ORDER BY r.timestamp DESC
    `

	rows, err := r.DB.Query(query, mangaID)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var reviews []models.Review
	var totalRating int

	for rows.Next() {
		var r models.Review

		err := rows.Scan(&r.ID, &r.UserID, &r.MangaID, &r.Rating, &r.Text,
			&r.Timestamp, &r.HelpfulVotes, &r.Username)
		if err != nil {
			continue
		}

		reviews = append(reviews, r)
		totalRating += r.Rating
	}

	avgRating := 0.0
	if len(reviews) > 0 {
		avgRating = float64(totalRating) / float64(len(reviews))
	}

	return reviews, avgRating, nil
}

// AddBookmark adds a new bookmark for a user (prevents duplicates on same manga+chapter)
func (r *Repository) AddBookmark(userID, mangaID string, chapter int, note string) error {
	// Check for existing bookmark on same manga and chapter
	var existingID string
	checkQuery := `SELECT id FROM bookmarks WHERE user_id = ? AND manga_id = ? AND chapter = ?`
	err := r.DB.QueryRow(checkQuery, userID, mangaID, chapter).Scan(&existingID)
	if err == nil {
		// Bookmark exists, update the note instead
		updateQuery := `UPDATE bookmarks SET note = ?, created_at = CURRENT_TIMESTAMP WHERE id = ?`
		_, err = r.DB.Exec(updateQuery, note, existingID)
		return err
	}

	id := generateID()
	query := `INSERT INTO bookmarks (id, user_id, manga_id, chapter, note, created_at)
              VALUES (?, ?, ?, ?, ?, CURRENT_TIMESTAMP)`
	_, err = r.DB.Exec(query, id, userID, mangaID, chapter, note)
	return err
}

// GetUserBookmarks retrieves all bookmarks for a user
func (r *Repository) GetUserBookmarks(userID string) ([]BookmarkEntry, error) {
	query := `
        SELECT b.id, b.manga_id, b.chapter, b.note, b.created_at, m.title, m.cover_url
        FROM bookmarks b
        JOIN manga m ON b.manga_id = m.id
        WHERE b.user_id = ?
        ORDER BY b.created_at DESC
    `

	rows, err := r.DB.Query(query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var bookmarks []BookmarkEntry
	for rows.Next() {
		var entry BookmarkEntry
		err := rows.Scan(&entry.ID, &entry.MangaID, &entry.Chapter, &entry.Note,
			&entry.CreatedAt, &entry.MangaTitle, &entry.CoverURL)
		if err != nil {
			continue
		}
		bookmarks = append(bookmarks, entry)
	}

	return bookmarks, nil
}

// DeleteBookmark removes a bookmark by ID
func (r *Repository) DeleteBookmark(userID, bookmarkID string) error {
	query := `DELETE FROM bookmarks WHERE id = ? AND user_id = ?`
	result, err := r.DB.Exec(query, bookmarkID, userID)
	if err != nil {
		return err
	}

	rows, _ := result.RowsAffected()
	if rows == 0 {
		return fmt.Errorf("bookmark not found or unauthorized")
	}

	return nil
}

type BookmarkEntry struct {
	ID         string    `json:"id"`
	MangaID    string    `json:"manga_id"`
	MangaTitle string    `json:"manga_title"`
	CoverURL   string    `json:"cover_url"`
	Chapter    int       `json:"chapter"`
	Note       string    `json:"note"`
	CreatedAt  time.Time `json:"created_at"`
}
