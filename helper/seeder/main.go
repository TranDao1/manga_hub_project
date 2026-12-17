package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"

	"manga_hub_project/pkg/config"

	_ "github.com/mattn/go-sqlite3"
)

type MangaFullData struct {
	ID          string    `json:"id"`
	Title       string    `json:"title"`
	Author      string    `json:"author"`
	Genres      []string  `json:"genres"`
	Status      string    `json:"status"`
	Description string    `json:"description"`
	CoverURL    string    `json:"cover_url"`
	Chapters    []Chapter `json:"chapters"`
}

type Chapter struct {
	ID        string   `json:"id"`
	Title     string   `json:"title"`
	URL       string   `json:"url"`
	ImageURLs []string `json:"images"`
}

func main() {
	fmt.Println("Starting Database Seeder...")

	// Load configuration
	cfg := config.Get()

	// 1. Connect to Database
	dbPath := cfg.Database.Path
	dataDir := filepath.Dir(dbPath)
	jsonPath := filepath.Join(dataDir, "manga_full_data.json")

	// Ensure data folder exists
	os.MkdirAll(filepath.Dir(dbPath), 0755)

	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	// Initialize tables if they don't exist (Just to be safe)
	initTables(db)

	// 2. Read JSON File
	fmt.Printf("Reading JSON file from: %s\n", jsonPath)
	jsonData, err := os.ReadFile(jsonPath)
	if err != nil {
		log.Fatalf("Error reading json: %v", err)
	}

	var mangaList []MangaFullData
	if err := json.Unmarshal(jsonData, &mangaList); err != nil {
		log.Fatalf("Error parsing json: %v", err)
	}
	fmt.Printf("Loaded %d manga series to insert.\n", len(mangaList))

	// 3. Begin Transaction
	// This is the secret to speed. We turn off auto-commit for the batch.
	tx, err := db.Begin()
	if err != nil {
		log.Fatal(err)
	}

	// 3a. Load Existing Manga IDs
	// optimization: load all IDs into a map to avoid "INSERT OR IGNORE" inefficiency or constraint errors
	rows, err := tx.Query("SELECT id FROM manga")
	if err != nil {
		log.Fatal(err)
	}
	existingManga := make(map[string]bool)
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err == nil {
			existingManga[id] = true
		}
	}
	rows.Close()
	fmt.Printf("Found %d existing manga in database.\n", len(existingManga))

	// Prepare Statements (Optimization)
	stmtManga, err := tx.Prepare(`
		INSERT OR REPLACE INTO manga (id, title, author, genres, status, total_chapters, description, cover_url) 
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
	`)
	if err != nil {
		log.Fatal(err)
	}
	defer stmtManga.Close()

	stmtChapter, err := tx.Prepare(`
		INSERT OR REPLACE INTO chapters (id, manga_id, title, url, images) 
		VALUES (?, ?, ?, ?, ?)
	`)
	if err != nil {
		log.Fatal(err)
	}
	defer stmtChapter.Close()

	// 4. Loop and Insert
	totalChapters := 0
	skippedCount := 0
	for _, m := range mangaList {
		// Use your scraped ID, or generate one if empty
		mID := m.ID
		if mID == "" {
			mID = generateSlug(m.Title)
		}

		// CHECK: Skip if already exists
		if existingManga[mID] {
			skippedCount++
			// Optional: fmt.Printf("Skipping %s (Already exists)\n", m.Title)
			continue
		}

		// Convert Genres slice to JSON string for SQLite
		genresJSON, _ := json.Marshal(m.Genres)

		// Insert Manga
		_, err = stmtManga.Exec(
			mID,
			m.Title,
			m.Author,
			string(genresJSON),
			m.Status,
			len(m.Chapters), // Calculate total chapters automatically
			m.Description,
			m.CoverURL,
		)
		if err != nil {
			log.Printf("Error inserting manga %s: %v", m.Title, err)
			continue
		}

		// Insert Chapters
		for _, ch := range m.Chapters {
			// Create unique Chapter ID (e.g., "naruto-ch-1")
			chID := fmt.Sprintf("%s-%s", mID, ch.ID)

			// Convert Images slice to JSON string
			imagesJSON, _ := json.Marshal(ch.ImageURLs)

			_, err = stmtChapter.Exec(
				chID,
				mID,
				ch.Title,
				ch.URL,
				string(imagesJSON),
			)
			if err != nil {
				log.Printf("Error inserting chapter %s: %v", ch.Title, err)
			}
			totalChapters++
		}
	}
	fmt.Printf("Skipped %d manga that already existed.\n", skippedCount)

	// 5. Commit Transaction
	fmt.Println("Committing data to database...")
	if err := tx.Commit(); err != nil {
		log.Fatal("Failed to commit transaction:", err)
	}

	fmt.Printf("✓ Success! Inserted %d new manga and %d chapters into %s\n", len(mangaList)-skippedCount, totalChapters, dbPath)
}

func initTables(db *sql.DB) {
	// Basic table creation to ensure script runs standalone
	queries := []string{
		`CREATE TABLE IF NOT EXISTS manga (
            id TEXT PRIMARY KEY,
            title TEXT,
            author TEXT,
            genres TEXT,
            status TEXT,
            total_chapters INTEGER,
            description TEXT,
            cover_url TEXT
        );`,
		`CREATE TABLE IF NOT EXISTS chapters (
            id TEXT PRIMARY KEY,
            manga_id TEXT NOT NULL,
            title TEXT,
            url TEXT,
            images TEXT,
            created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
            FOREIGN KEY (manga_id) REFERENCES manga(id) ON DELETE CASCADE
        );`,
	}
	for _, q := range queries {
		db.Exec(q)
	}
}

func generateSlug(input string) string {
	lower := strings.ToLower(input)
	slug := strings.ReplaceAll(lower, " ", "-")
	return strings.Map(func(r rune) rune {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '-' {
			return r
		}
		return -1
	}, slug)
}
