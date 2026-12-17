package cli

import (
	"fmt"
	"strconv"
	"strings"

	"manga_hub_project/pkg/models"
)

func (c *CLI) viewChapters(mangaID string) error {
	chapters, err := c.mangaRepo.GetChaptersByMangaID(mangaID)
	if err != nil {
		fmt.Printf("❌ Failed to load chapters: %v\n", err)
		c.readInput("\nPress Enter to continue...")
		return err
	}

	if len(chapters) == 0 {
		fmt.Println("\n❌ No chapters available")
		c.readInput("\nPress Enter to continue...")
		return nil
	}

	// Get current progress
	progress, _ := c.mangaRepo.GetProgress(c.currentUser.ID, mangaID)
	currentChapter := 0
	if progress != nil {
		currentChapter = progress.CurrentChapter
	}

	c.clearScreen()
	fmt.Printf("\n📖 Chapters (%d total):\n\n", len(chapters))

	// Display chapters in batches
	pageSize := 15
	currentPage := 0
	totalPages := (len(chapters) + pageSize - 1) / pageSize

	for {
		start := currentPage * pageSize
		end := start + pageSize
		if end > len(chapters) {
			end = len(chapters)
		}

		fmt.Printf("--- Page %d/%d ---\n\n", currentPage+1, totalPages)

		for i := start; i < end; i++ {
			marker := "  "
			if i+1 == currentChapter {
				marker = "➤ "
			}
			fmt.Printf("%s%d. %s\n", marker, i+1, chapters[i].Title)
		}

		fmt.Println("\n--- Navigation ---")
		if currentPage > 0 {
			fmt.Println("p) Previous Page")
		}
		if currentPage < totalPages-1 {
			fmt.Println("n) Next Page")
		}
		fmt.Println("#) Enter chapter number to read")
		fmt.Println("b) Back")

		selection := c.readInput("\nSelect: ")
		selection = strings.ToLower(strings.TrimSpace(selection))

		switch selection {
		case "p":
			if currentPage > 0 {
				currentPage--
				c.clearScreen()
				fmt.Printf("\n📖 Chapters (%d total):\n\n", len(chapters))
			}
		case "n":
			if currentPage < totalPages-1 {
				currentPage++
				c.clearScreen()
				fmt.Printf("\n📖 Chapters (%d total):\n\n", len(chapters))
			}
		case "b", "back":
			return nil
		default:
			// Try to parse as chapter number
			chapterNum, err := strconv.Atoi(selection)
			if err != nil || chapterNum < 1 || chapterNum > len(chapters) {
				fmt.Println("❌ Invalid input")
				c.readInput("\nPress Enter to continue...")
				continue
			}
			return c.readChapter(mangaID, &chapters[chapterNum-1], chapterNum)
		}
	}
}

func (c *CLI) readChapter(mangaID string, chapter *models.Chapter, chapterNum int) error {
	c.clearScreen()
	fmt.Println("\n╔════════════════════════════════════════╗")
	chapterTitle := fmt.Sprintf("Chapter %d", chapterNum)
	if chapter.Title != "" {
		chapterTitle = chapter.Title
	}
	if len(chapterTitle) > 38 {
		chapterTitle = chapterTitle[:35] + "..."
	}
	fmt.Printf("║  %s%s║\n", chapterTitle, strings.Repeat(" ", 40-len(chapterTitle)))
	fmt.Println("╚════════════════════════════════════════╝")

	// Display page count (CLI can't show images)
	var imageURLs []string
	if len(chapter.Images) > 0 {
		imageURLs = chapter.Images
	}

	if len(imageURLs) > 0 {
		fmt.Printf("\n📄 Total Pages: %d\n", len(imageURLs))
		fmt.Println("\n💡 Note: This is a CLI - images cannot be displayed here.")
		fmt.Println("   To read manga with images:")
		fmt.Println("   1. Run the web server: go run cmd/api-server/main.go")
		fmt.Println("   2. Open browser: http://localhost:8080")
		fmt.Println("   3. Navigate to this chapter")
	} else {
		fmt.Println("\n⚠️  No images available for this chapter")
	}

	// Update progress
	err := c.mangaRepo.UpdateProgress(c.currentUser.ID, mangaID, chapterNum)
	if err != nil {
		// If not in library, add it first
		if strings.Contains(err.Error(), "no rows") {
			progress := models.UserProgress{
				UserID:         c.currentUser.ID,
				MangaID:        mangaID,
				CurrentChapter: chapterNum,
				Status:         "reading",
			}
			c.mangaRepo.AddToLibrary(c.currentUser.ID, progress)
		} else {
			fmt.Printf("⚠️  Failed to update progress: %v\n", err)
		}
	} else {
		fmt.Println("\n✅ Progress updated!")

		// Sync via TCP if connected
		if c.tcpClient != nil && c.tcpClient.IsConnected() {
			c.tcpClient.SendProgress(c.currentUser.ID, mangaID, chapterNum, "reading")
		}
	}

	fmt.Println("\n--- Navigation ---")
	fmt.Println("1. ▶️  Next Chapter")
	fmt.Println("2. ◀️  Previous Chapter")
	fmt.Println("3. 🔖 Add Bookmark Here")
	fmt.Println("4. 📚 Back to Chapters")

	choice := c.readInput("\nSelect (1-4): ")

	switch choice {
	case "1":
		// Load next chapter
		chapters, _ := c.mangaRepo.GetChaptersByMangaID(mangaID)
		if chapterNum < len(chapters) {
			return c.readChapter(mangaID, &chapters[chapterNum], chapterNum+1)
		}
		fmt.Println("❌ No next chapter available")
		c.readInput("\nPress Enter to continue...")
	case "2":
		if chapterNum > 1 {
			chapters, _ := c.mangaRepo.GetChaptersByMangaID(mangaID)
			return c.readChapter(mangaID, &chapters[chapterNum-2], chapterNum-1)
		}
		fmt.Println("❌ Already at first chapter")
		c.readInput("\nPress Enter to continue...")
	case "3":
		c.addBookmark(mangaID, chapterNum)
		return c.readChapter(mangaID, chapter, chapterNum) // Redisplay same chapter
	case "4":
		return nil
	}

	return nil
}
