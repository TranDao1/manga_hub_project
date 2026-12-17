package cli

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"manga_hub_project/internal/manga"
	"manga_hub_project/pkg/models"
)

func (c *CLI) addToLibrary(mangaID string) error {
	fmt.Println("\n--- Add to Library ---")
	fmt.Println("Select reading status:")
	fmt.Println("1. 📖 Reading")
	fmt.Println("2. ✅ Completed")
	fmt.Println("3. 📝 Plan to Read")
	fmt.Println("4. ⏸️  On Hold")
	fmt.Println("5. ❌ Dropped")

	choice := c.readInput("\nSelect (1-5): ")

	var status string
	switch choice {
	case "1":
		status = "reading"
	case "2":
		status = "completed"
	case "3":
		status = "plan-to-read"
	case "4":
		status = "on-hold"
	case "5":
		status = "dropped"
	default:
		fmt.Println("❌ Invalid selection")
		c.readInput("\nPress Enter to continue...")
		return nil
	}

	progress := models.UserProgress{
		UserID:         c.currentUser.ID,
		MangaID:        mangaID,
		CurrentChapter: 0,
		Status:         status,
		UpdatedAt:      time.Now(),
	}

	alreadyExists, err := c.mangaRepo.AddToLibrary(c.currentUser.ID, progress)
	if err != nil {
		fmt.Printf("❌ Failed to add to library: %v\n", err)
		c.readInput("\nPress Enter to continue...")
		return nil
	}

	if alreadyExists {
		fmt.Println("⚠️  Already in library. Status has been updated!")
	} else {
		fmt.Println("✅ Added to library!")
	}
	c.readInput("\nPress Enter to continue...")
	return nil
}

func (c *CLI) viewLibrary() error {
	c.clearScreen()
	fmt.Println("\n╔════════════════════════════════════════╗")
	fmt.Println("║            📚 My Library               ║")
	fmt.Println("╚════════════════════════════════════════╝")

	fmt.Println("\nFilter by status:")
	fmt.Println("1. 📚 All")
	fmt.Println("2. 📖 Reading")
	fmt.Println("3. ✅ Completed")
	fmt.Println("4. 📝 Plan to Read")
	fmt.Println("5. ⏸️  On Hold")
	fmt.Println("6. ❌ Dropped")

	choice := c.readInput("\nSelect filter (1-6): ")

	var statusFilter string
	switch choice {
	case "1":
		statusFilter = ""
	case "2":
		statusFilter = "reading"
	case "3":
		statusFilter = "completed"
	case "4":
		statusFilter = "plan-to-read"
	case "5":
		statusFilter = "on-hold"
	case "6":
		statusFilter = "dropped"
	default:
		fmt.Println("❌ Invalid selection")
		c.readInput("\nPress Enter to continue...")
		return nil
	}

	library, err := c.mangaRepo.GetLibrary(c.currentUser.ID)
	if err != nil {
		fmt.Printf("❌ Failed to load library: %v\n", err)
		c.readInput("\nPress Enter to continue...")
		return err
	}

	// Filter by status if needed
	var filtered []manga.LibraryEntry
	for _, item := range library {
		if statusFilter == "" || item.Status == statusFilter {
			filtered = append(filtered, item)
		}
	}

	if len(filtered) == 0 {
		fmt.Println("\n📭 No manga found with this status.")
		c.readInput("\nPress Enter to continue...")
		return nil
	}

	fmt.Printf("\n📚 Library (%d manga):\n\n", len(filtered))
	for i, item := range filtered {
		statusEmoji := getStatusEmoji(item.Status)
		fmt.Printf("%d. %s %s\n", i+1, statusEmoji, item.Title)

		percentage := 0
		if item.TotalChapters > 0 {
			percentage = (item.CurrentChapter * 100) / item.TotalChapters
		}

		fmt.Printf("   Progress: %d/%d chapters (%d%%)\n",
			item.CurrentChapter, item.TotalChapters, percentage)
		fmt.Printf("   Last Updated: %s\n\n",
			formatTimeAgo(item.UpdatedAt))
	}

	// Select manga
	selection := c.readInput("Select manga number for details (or 'back'): ")
	if strings.ToLower(selection) == "back" || selection == "" {
		return nil
	}

	index, err := strconv.Atoi(selection)
	if err != nil || index < 1 || index > len(filtered) {
		fmt.Println("❌ Invalid selection")
		c.readInput("\nPress Enter to continue...")
		return nil
	}

	// Load full manga details
	m, err := c.mangaRepo.GetByID(filtered[index-1].MangaID)
	if err != nil {
		fmt.Printf("❌ Failed to load manga: %v\n", err)
		c.readInput("\nPress Enter to continue...")
		return err
	}

	return c.viewMangaDetails(m)
}

func getStatusEmoji(status string) string {
	switch status {
	case "reading":
		return "📖"
	case "completed":
		return "✅"
	case "plan-to-read":
		return "📝"
	case "on-hold":
		return "⏸️"
	case "dropped":
		return "❌"
	default:
		return "📚"
	}
}
