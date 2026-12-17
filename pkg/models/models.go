package models

import (
	"database/sql/driver"
	"encoding/json"
	"errors"
	"time"
)

type User struct {
	ID           string    `json:"id" db:"id"`
	Username     string    `json:"username" db:"username"`
	Email        string    `json:"email" db:"email"`
	PasswordHash string    `json:"-" db:"password_hash"`
	CreatedAt    time.Time `json:"created_at" db:"created_at"`
	LastLogin    time.Time `json:"last_login,omitempty" db:"last_login"`
}

type Manga struct {
	ID            string      `json:"id" db:"id"`
	Title         string      `json:"title" db:"title"`
	Author        string      `json:"author" db:"author"`
	Genres        StringArray `json:"genres" db:"genres"`
	Status        string      `json:"status" db:"status"`
	TotalChapters int         `json:"total_chapters" db:"total_chapters"`
	Description   string      `json:"description" db:"description"`
	CoverURL      string      `json:"cover_url" db:"cover_url"`
}

type Chapter struct {
	ID        string      `json:"id" db:"id"`
	MangaID   string      `json:"manga_id" db:"manga_id"`
	Title     string      `json:"title" db:"title"`
	URL       string      `json:"url" db:"url"`
	Images    StringArray `json:"images" db:"images"` // Automatically handles JSON string -> []string
	CreatedAt time.Time   `json:"created_at" db:"created_at"`
}

type UserProgress struct {
	UserID         string    `json:"user_id" db:"user_id"`
	MangaID        string    `json:"manga_id" db:"manga_id"`
	CurrentChapter int       `json:"current_chapter" db:"current_chapter"`
	Status         string    `json:"status" db:"status"`
	UpdatedAt      time.Time `json:"last_updated" db:"updated_at"`
}

type Review struct {
	ID           string `json:"id" db:"id"`
	UserID       string `json:"user_id" db:"user_id"`
	Username     string `json:"username"` // Populated from JOIN with users table
	MangaID      string `json:"manga_id" db:"manga_id"`
	Rating       int    `json:"rating" db:"rating"` // 1-10
	Text         string `json:"text" db:"text"`
	Timestamp    int64  `json:"timestamp" db:"timestamp"`
	HelpfulVotes int    `json:"helpful" db:"helpful_votes"`
}

type Bookmark struct {
	ID        string    `json:"id" db:"id"`
	UserID    string    `json:"user_id" db:"user_id"`
	MangaID   string    `json:"manga_id" db:"manga_id"`
	Chapter   int       `json:"chapter" db:"chapter"`
	Note      string    `json:"note" db:"note"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

type StringArray []string

func (a StringArray) Value() (driver.Value, error) {
	return json.Marshal(a)
}

// Scan implements the sql.Scanner interface for database retrieval
func (a *StringArray) Scan(value interface{}) error {
	if value == nil {
		*a = []string{}
		return nil
	}

	bytes, ok := value.([]byte)
	if !ok {
		// Handle string type just in case driver returns string
		if str, ok := value.(string); ok {
			bytes = []byte(str)
		} else {
			return errors.New("type assertion to []byte failed")
		}
	}

	return json.Unmarshal(bytes, a)
}
