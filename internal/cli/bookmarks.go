package cli

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
)

type Bookmark struct {
	ID        string
	UserID    string
	MangaID   string
	Chapter   int
	Note      string
	CreatedAt time.Time
}

func (c *CLI) addBookmark(mangaID string, chapter int) error {
	fmt.Println("\n--- Add Bookmark ---")

	// If chapter is 0, ask for chapter number
	if chapter == 0 {
		chapterStr := c.readInput("Chapter number: ")
		var err error
		chapter, err = strconv.Atoi(chapterStr)
		if err != nil || chapter < 1 {
			fmt.Println("❌ Invalid chapter number")
			c.readInput("\nPress Enter to continue...")
			return nil
		}
	}

	note := c.readInput("Add a note (optional): ")

	bookmark := Bookmark{
		ID:        uuid.New().String(),
		UserID:    c.currentUser.ID,
		MangaID:   mangaID,
		Chapter:   chapter,
		Note:      note,
		CreatedAt: time.Now(),
	}

	query := `INSERT INTO bookmarks (id, user_id, manga_id, chapter, note, created_at) 
              VALUES (?, ?, ?, ?, ?, ?)`
	_, err := c.db.Exec(query, bookmark.ID, bookmark.UserID, bookmark.MangaID,
		bookmark.Chapter, bookmark.Note, bookmark.CreatedAt)
	if err != nil {
		fmt.Printf("❌ Failed to save bookmark: %v\n", err)
		c.readInput("\nPress Enter to continue...")
		return err
	}

	fmt.Println("✅ Bookmark added!")
	c.readInput("\nPress Enter to continue...")
	return nil
}

func (c *CLI) viewBookmarks() error {
	c.clearScreen()
	fmt.Println("\n╔════════════════════════════════════════╗")
	fmt.Println("║           🔖 My Bookmarks              ║")
	fmt.Println("╚════════════════════════════════════════╝")

	query := `
        SELECT b.id, b.manga_id, b.chapter, b.note, b.created_at, m.title
        FROM bookmarks b
        JOIN manga m ON b.manga_id = m.id
        WHERE b.user_id = ?
        ORDER BY b.created_at DESC
    `

	rows, err := c.db.Query(query, c.currentUser.ID)
	if err != nil {
		fmt.Printf("❌ Failed to load bookmarks: %v\n", err)
		c.readInput("\nPress Enter to continue...")
		return err
	}
	defer rows.Close()

	var bookmarks []struct {
		Bookmark
		MangaTitle string
	}

	for rows.Next() {
		var b struct {
			Bookmark
			MangaTitle string
		}
		err := rows.Scan(&b.ID, &b.MangaID, &b.Chapter, &b.Note, &b.CreatedAt, &b.MangaTitle)
		if err != nil {
			continue
		}
		bookmarks = append(bookmarks, b)
	}

	if len(bookmarks) == 0 {
		fmt.Println("\n📭 No bookmarks yet.")
		fmt.Println("💡 Add bookmarks while reading to mark important chapters!")
		c.readInput("\nPress Enter to continue...")
		return nil
	}

	fmt.Printf("\n🔖 Bookmarks (%d total):\n\n", len(bookmarks))
	for i, b := range bookmarks {
		fmt.Printf("%d. %s - Chapter %d\n", i+1, b.MangaTitle, b.Chapter)
		if b.Note != "" {
			fmt.Printf("   📝 %s\n", b.Note)
		}
		fmt.Printf("   🕐 %s\n\n", formatTimeAgo(b.CreatedAt))
	}

	fmt.Println("--- Actions ---")
	fmt.Println("1. Go to bookmarked chapter")
	fmt.Println("2. Delete bookmark")
	fmt.Println("3. Back")

	choice := c.readInput("\nSelect (1-3): ")

	switch choice {
	case "1":
		selection := c.readInput("Enter bookmark number: ")
		index, err := strconv.Atoi(selection)
		if err != nil || index < 1 || index > len(bookmarks) {
			fmt.Println("❌ Invalid selection")
			c.readInput("\nPress Enter to continue...")
			return nil
		}

		b := bookmarks[index-1]
		manga, _ := c.mangaRepo.GetByID(b.MangaID)
		if manga != nil {
			chapters, _ := c.mangaRepo.GetChaptersByMangaID(b.MangaID)
			if b.Chapter > 0 && b.Chapter <= len(chapters) {
				return c.readChapter(b.MangaID, &chapters[b.Chapter-1], b.Chapter)
			}
		}

	case "2":
		selection := c.readInput("Enter bookmark number to delete: ")
		index, err := strconv.Atoi(selection)
		if err != nil || index < 1 || index > len(bookmarks) {
			fmt.Println("❌ Invalid selection")
			c.readInput("\nPress Enter to continue...")
			return nil
		}

		confirm := c.readInput("Are you sure? (y/n): ")
		if strings.ToLower(confirm) == "y" {
			_, err := c.db.Exec("DELETE FROM bookmarks WHERE id = ?", bookmarks[index-1].ID)
			if err != nil {
				fmt.Printf("❌ Failed to delete: %v\n", err)
			} else {
				fmt.Println("✅ Bookmark deleted!")
			}
		}
		c.readInput("\nPress Enter to continue...")

	case "3":
		return nil
	}

	return nil
}
