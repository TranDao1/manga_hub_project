package cli

import (
	"fmt"
	"strconv"
	"strings"

	"manga_hub_project/pkg/models"
)

func (c *CLI) searchManga() error {
	fmt.Println("\n╔════════════════════════════════════════╗")
	fmt.Println("║           🔍 Search Manga              ║")
	fmt.Println("╚════════════════════════════════════════╝")

	// Search query
	query := c.readInput("\nEnter manga title (or 'back'): ")
	if strings.ToLower(query) == "back" || query == "" {
		return nil
	}

	// Optional filters
	fmt.Println("\n--- Optional Filters ---")
	genre := c.readInput("Genre (or press Enter to skip): ")

	fmt.Println("Status: 1) Ongoing  2) Completed  3) Any")
	statusChoice := c.readInput("Select status (1-3, or Enter to skip): ")

	var status string
	switch statusChoice {
	case "1":
		status = "ongoing"
	case "2":
		status = "completed"
	default:
		status = ""
	}

	// Search database
	results, err := c.mangaRepo.Search(query, genre, status)
	if err != nil {
		return fmt.Errorf("search failed: %w", err)
	}

	if len(results) == 0 {
		fmt.Println("\n❌ No manga found matching your search.")
		c.readInput("\nPress Enter to continue...")
		return nil
	}

	// Display results
	fmt.Printf("\n📋 Found %d manga:\n\n", len(results))
	for i, m := range results {
		fmt.Printf("%d. %s\n", i+1, m.Title)
		fmt.Printf("   ✍️  Author: %s | Status: %s\n", m.Author, m.Status)
		if len(m.Genres) > 0 {
			fmt.Printf("   🏷️  Genres: %s\n", strings.Join(m.Genres, ", "))
		}
		fmt.Printf("   📚 Chapters: %d\n\n", m.TotalChapters)
	}

	// Select manga for details
	choice := c.readInput("Select manga number for details (or 'back'): ")
	if strings.ToLower(choice) == "back" || choice == "" {
		return nil
	}

	index, err := strconv.Atoi(choice)
	if err != nil || index < 1 || index > len(results) {
		fmt.Println("❌ Invalid selection")
		c.readInput("\nPress Enter to continue...")
		return nil
	}

	return c.viewMangaDetails(&results[index-1])
}

func (c *CLI) viewMangaDetails(m *models.Manga) error {
	for {
		c.clearScreen()
		fmt.Println("\n╔════════════════════════════════════════╗")
		titleDisplay := m.Title
		if len(titleDisplay) > 38 {
			titleDisplay = titleDisplay[:35] + "..."
		}
		fmt.Printf("║  %s%s║\n", titleDisplay, strings.Repeat(" ", 40-len(titleDisplay)))
		fmt.Println("╚════════════════════════════════════════╝")

		fmt.Printf("\n📖 Title: %s\n", m.Title)
		fmt.Printf("✍️  Author: %s\n", m.Author)
		fmt.Printf("📊 Status: %s\n", m.Status)
		fmt.Printf("📚 Total Chapters: %d\n", m.TotalChapters)
		if len(m.Genres) > 0 {
			fmt.Printf("🏷️  Genres: %s\n", strings.Join(m.Genres, ", "))
		}
		if m.Description != "" {
			fmt.Printf("\n📝 Description:\n%s\n", wrapText(m.Description, 60))
		}

		// Check if in library
		progress, _ := c.mangaRepo.GetProgress(c.currentUser.ID, m.ID)
		if progress != nil {
			fmt.Printf("\n📖 Your Progress: Chapter %d/%d (%s)\n",
				progress.CurrentChapter, m.TotalChapters, progress.Status)
		}

		fmt.Println("\n--- Actions ---")
		fmt.Println("1. Add to Library")
		fmt.Println("2. View Chapters")
		fmt.Println("3. Rate & Review")
		fmt.Println("4. Add Bookmark")
		fmt.Println("5. Back to Search")

		choice := c.readInput("\nSelect action (1-5): ")

		switch choice {
		case "1":
			c.addToLibrary(m.ID)
		case "2":
			c.viewChapters(m.ID)
		case "3":
			c.rateManga(m.ID)
		case "4":
			c.addBookmark(m.ID, 0)
		case "5":
			return nil
		default:
			fmt.Println("❌ Invalid option")
			c.readInput("\nPress Enter to continue...")
		}
	}
}
