package cli

import (
	"fmt"
	"manga_hub_project/internal/manga"
	"strings"
)

func (c *CLI) viewProgress() error {
	c.clearScreen()
	fmt.Println("\n╔════════════════════════════════════════╗")
	fmt.Println("║         📖 Reading Progress            ║")
	fmt.Println("╚════════════════════════════════════════╝")

	library, err := c.mangaRepo.GetLibrary(c.currentUser.ID)
	if err != nil {
		fmt.Printf("❌ Failed to load progress: %v\n", err)
		c.readInput("\nPress Enter to continue...")
		return err
	}

	// Filter only currently reading manga
	var reading []manga.LibraryEntry
	for _, item := range library {
		if item.Status == "reading" {
			reading = append(reading, item)
		}
	}

	if len(reading) == 0 {
		fmt.Println("\n📭 You're not currently reading any manga.")
		fmt.Println("💡 Add manga to your library and start reading!")
		c.readInput("\nPress Enter to continue...")
		return nil
	}

	fmt.Printf("\n📖 Currently Reading (%d manga):\n\n", len(reading))

	for i, item := range reading {
		percentage := 0
		if item.TotalChapters > 0 {
			percentage = (item.CurrentChapter * 100) / item.TotalChapters
		}

		fmt.Printf("%d. %s\n", i+1, item.Title)
		fmt.Printf("   Progress: %d/%d chapters (%d%%)\n",
			item.CurrentChapter, item.TotalChapters, percentage)

		// Progress bar
		progressBar := createProgressBar(percentage, 30)
		fmt.Printf("   %s\n", progressBar)

		fmt.Printf("   Last Updated: %s\n\n", formatTimeAgo(item.UpdatedAt))
	}

	// Statistics
	totalChaptersRead := 0
	totalChapters := 0
	for _, item := range reading {
		totalChaptersRead += item.CurrentChapter
		totalChapters += item.TotalChapters
	}

	fmt.Println("--- Statistics ---")
	fmt.Printf("📊 Total Chapters Read: %d\n", totalChaptersRead)
	fmt.Printf("📚 Total Manga Reading: %d\n", len(reading))
	if totalChapters > 0 {
		overallProgress := (totalChaptersRead * 100) / totalChapters
		fmt.Printf("📈 Overall Progress: %d%%\n", overallProgress)
	}

	c.readInput("\nPress Enter to continue...")
	return nil
}

func createProgressBar(percentage, width int) string {
	if percentage < 0 {
		percentage = 0
	}
	if percentage > 100 {
		percentage = 100
	}

	filled := (percentage * width) / 100
	empty := width - filled

	bar := "[" + strings.Repeat("█", filled) + strings.Repeat("░", empty) + "]"
	return fmt.Sprintf("%s %d%%", bar, percentage)
}
