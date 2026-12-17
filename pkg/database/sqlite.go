package database

import (
	"database/sql"
	"log"
	"os"
	"path/filepath"

	_ "github.com/mattn/go-sqlite3"
)

// Initialize connects to the SQLite DB and creates tables if they don't exist
func Initialize(dbPath string) (*sql.DB, error) {
	if err := os.MkdirAll(filepath.Dir(dbPath), 0755); err != nil {
		return nil, err
	}

	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		return nil, err
	}

	if err := db.Ping(); err != nil {
		return nil, err
	}

	log.Println("✓ Database connection established")

	if err := createTables(db); err != nil {
		return nil, err
	}

	return db, nil
}

func createTables(db *sql.DB) error {
	queries := []string{
		// Users table with last_login column
		`CREATE TABLE IF NOT EXISTS users (
			id TEXT PRIMARY KEY,
			username TEXT UNIQUE NOT NULL,
			email TEXT UNIQUE,
			password_hash TEXT NOT NULL,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			last_login TIMESTAMP
		);`,

		// Manga table
		`CREATE TABLE IF NOT EXISTS manga (
			id TEXT PRIMARY KEY,
			title TEXT NOT NULL,
			author TEXT,
			genres TEXT,
			status TEXT,
			total_chapters INTEGER,
			description TEXT,
			cover_url TEXT
		);`,

		// Chapters table
		`CREATE TABLE IF NOT EXISTS chapters (
			id TEXT PRIMARY KEY,
			manga_id TEXT NOT NULL,
			title TEXT,
			number REAL, 
			url TEXT,
			images TEXT, 
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (manga_id) REFERENCES manga(id) ON DELETE CASCADE
		);`,

		// User progress table
		`CREATE TABLE IF NOT EXISTS user_progress (
			user_id TEXT NOT NULL,
			manga_id TEXT NOT NULL,
			current_chapter INTEGER DEFAULT 0,
			status TEXT,
			updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			PRIMARY KEY (user_id, manga_id),
			FOREIGN KEY (user_id) REFERENCES users(id),
			FOREIGN KEY (manga_id) REFERENCES manga(id)
		);`,

		// Reading History table
		`CREATE TABLE IF NOT EXISTS reading_history (
		id TEXT PRIMARY KEY,
		user_id TEXT NOT NULL,
		manga_id TEXT NOT NULL,
		chapter_id TEXT NOT NULL,
		chapter_number INTEGER NOT NULL,
		read_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
		FOREIGN KEY (manga_id) REFERENCES manga(id) ON DELETE CASCADE
		);`,

		// Bookmarks table
		`CREATE TABLE IF NOT EXISTS bookmarks (
            id TEXT PRIMARY KEY,
            user_id TEXT NOT NULL,
            manga_id TEXT NOT NULL,
            chapter INTEGER NOT NULL,
            note TEXT,
            created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
            FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
            FOREIGN KEY (manga_id) REFERENCES manga(id) ON DELETE CASCADE
        );`,

		// Reviews table
		`CREATE TABLE IF NOT EXISTS reviews (
            id TEXT PRIMARY KEY,
            user_id TEXT NOT NULL,
            manga_id TEXT NOT NULL,
            rating INTEGER NOT NULL CHECK(rating >= 1 AND rating <= 10),
            text TEXT,
            timestamp INTEGER NOT NULL,
            helpful_votes INTEGER DEFAULT 0,
            FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
            FOREIGN KEY (manga_id) REFERENCES manga(id) ON DELETE CASCADE,
            UNIQUE(user_id, manga_id)
        );`,

		// Indexes for better performance
		`CREATE INDEX IF NOT EXISTS idx_manga_title ON manga(title);`,
		`CREATE INDEX IF NOT EXISTS idx_user_progress_user ON user_progress(user_id);`,
		`CREATE INDEX IF NOT EXISTS idx_bookmarks_user ON bookmarks(user_id);`,
		`CREATE INDEX IF NOT EXISTS idx_reviews_manga ON reviews(manga_id);`,
		`CREATE INDEX IF NOT EXISTS idx_chapters_manga ON chapters(manga_id);`,
		`CREATE INDEX IF NOT EXISTS idx_reading_history_user ON reading_history(user_id, read_at DESC);`,
	}

	for _, query := range queries {
		_, err := db.Exec(query)
		if err != nil {
			return err
		}
	}

	log.Println("✓ Tables initialized successfully")
	return nil
} // end of createTables

// applyMigrations handles schema updates for existing databases
func applyMigrations(db *sql.DB) error {
	// Check if last_login column exists in users table
	var columnExists bool
	err := db.QueryRow(`
        SELECT COUNT(*) > 0 
        FROM pragma_table_info('users') 
        WHERE name='last_login'
    `).Scan(&columnExists)

	if err != nil {
		return err
	}

	// Add last_login column if it doesn't exist
	if !columnExists {
		_, err := db.Exec(`ALTER TABLE users ADD COLUMN last_login TIMESTAMP;`)
		if err != nil {
			log.Printf("Warning: Could not add last_login column: %v", err)
		} else {
			log.Println("✓ Added last_login column to users table")
		}
	}

	// Check if ON DELETE CASCADE exists for user_progress foreign keys
	// This is a safety migration in case old schema didn't have it
	_, err = db.Exec(`
        CREATE TABLE IF NOT EXISTS user_progress_new (
            user_id TEXT NOT NULL,
            manga_id TEXT NOT NULL,
            current_chapter INTEGER DEFAULT 0,
            status TEXT,
            updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
            PRIMARY KEY (user_id, manga_id),
            FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
            FOREIGN KEY (manga_id) REFERENCES manga(id) ON DELETE CASCADE
        );
    `)
	if err != nil {
		log.Printf("Warning: Migration table creation failed: %v", err)
	}

	log.Println("✓ Migrations applied successfully")
	return nil
}
