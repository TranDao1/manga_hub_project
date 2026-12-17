package cli

import (
	"database/sql"
	"fmt"
	"strconv"
	"strings"
	"time"

	"manga_hub_project/pkg/models"

	"github.com/google/uuid"
)

func (c *CLI) rateManga(mangaID string) error {
	fmt.Println("\n--- Rate & Review ---")

	// Check if already rated
	existing, _ := c.getExistingRating(mangaID)

	if existing != nil {
		fmt.Printf("You previously rated this manga: %d/10\n", existing.Rating)
		if existing.Text != "" {
			fmt.Printf("Your review: %s\n", existing.Text)
		}
		fmt.Println()
		update := c.readInput("Update your rating? (y/n): ")
		if strings.ToLower(update) != "y" {
			return nil
		}
	}

	ratingStr := c.readInput("Rating (1-10): ")
	rating, err := strconv.Atoi(ratingStr)
	if err != nil || rating < 1 || rating > 10 {
		fmt.Println("❌ Invalid rating. Must be between 1 and 10.")
		c.readInput("\nPress Enter to continue...")
		return nil
	}

	reviewText := c.readInput("Write a review (optional, press Enter to skip): ")

	review := models.Review{
		ID:        uuid.New().String(),
		UserID:    c.currentUser.ID,
		MangaID:   mangaID,
		Rating:    rating,
		Text:      reviewText,
		Timestamp: time.Now().Unix(),
	}

	if existing != nil {
		// Update existing
		query := `UPDATE reviews SET rating = ?, text = ?, timestamp = ? 
                  WHERE user_id = ? AND manga_id = ?`
		_, err = c.db.Exec(query, review.Rating, review.Text, review.Timestamp,
			c.currentUser.ID, mangaID)
	} else {
		// Insert new
		query := `INSERT INTO reviews (id, user_id, manga_id, rating, text, timestamp, helpful_votes) 
                  VALUES (?, ?, ?, ?, ?, ?, 0)`
		_, err = c.db.Exec(query, review.ID, review.UserID, review.MangaID,
			review.Rating, review.Text, review.Timestamp)
	}

	if err != nil {
		fmt.Printf("❌ Failed to save rating: %v\n", err)
		c.readInput("\nPress Enter to continue...")
		return err
	}

	fmt.Println("✅ Rating saved!")
	c.readInput("\nPress Enter to continue...")
	return nil
}

func (c *CLI) getExistingRating(mangaID string) (*models.Review, error) {
	query := `SELECT id, user_id, manga_id, rating, text, timestamp, helpful_votes 
              FROM reviews WHERE user_id = ? AND manga_id = ?`

	row := c.db.QueryRow(query, c.currentUser.ID, mangaID)

	var r models.Review
	err := row.Scan(&r.ID, &r.UserID, &r.MangaID, &r.Rating, &r.Text, &r.Timestamp, &r.HelpfulVotes)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}

	return &r, nil
}

func (c *CLI) viewRatings() error {
	c.clearScreen()
	fmt.Println("\n╔════════════════════════════════════════╗")
	fmt.Println("║       ⭐ My Ratings & Reviews          ║")
	fmt.Println("╚════════════════════════════════════════╝")

	query := `
        SELECT r.id, r.manga_id, r.rating, r.text, r.timestamp, r.helpful_votes, m.title
        FROM reviews r
        JOIN manga m ON r.manga_id = m.id
        WHERE r.user_id = ?
        ORDER BY r.timestamp DESC
    `

	rows, err := c.db.Query(query, c.currentUser.ID)
	if err != nil {
		fmt.Printf("❌ Failed to load ratings: %v\n", err)
		c.readInput("\nPress Enter to continue...")
		return err
	}
	defer rows.Close()

	var ratings []struct {
		models.Review
		MangaTitle string
	}

	for rows.Next() {
		var r struct {
			models.Review
			MangaTitle string
		}
		err := rows.Scan(&r.ID, &r.MangaID, &r.Rating, &r.Text, &r.Timestamp,
			&r.HelpfulVotes, &r.MangaTitle)
		if err != nil {
			continue
		}
		ratings = append(ratings, r)
	}

	if len(ratings) == 0 {
		fmt.Println("\n📭 You haven't rated any manga yet.")
		fmt.Println("💡 Rate manga to help others discover great reads!")
		c.readInput("\nPress Enter to continue...")
		return nil
	}

	fmt.Printf("\n⭐ Your Ratings (%d total):\n\n", len(ratings))

	totalRating := 0
	for i, r := range ratings {
		totalRating += r.Rating

		fmt.Printf("%d. %s\n", i+1, r.MangaTitle)
		fmt.Printf("   ⭐ Rating: %d/10 %s\n", r.Rating, getStarRating(r.Rating))
		if r.Text != "" {
			fmt.Printf("   📝 Review: %s\n", wrapText(r.Text, 60))
		}
		fmt.Printf("   👍 %d people found this helpful\n", r.HelpfulVotes)
		fmt.Printf("   🕐 %s\n\n", formatTimeAgo(time.Unix(r.Timestamp, 0)))
	}

	// Statistics
	avgRating := float64(totalRating) / float64(len(ratings))
	fmt.Println("--- Statistics ---")
	fmt.Printf("📊 Average Rating: %.1f/10\n", avgRating)
	fmt.Printf("📚 Total Reviews: %d\n", len(ratings))

	c.readInput("\nPress Enter to continue...")
	return nil
}

func getStarRating(rating int) string {
	stars := rating / 2 // Convert 1-10 to 0-5 stars
	filled := strings.Repeat("★", stars)
	empty := strings.Repeat("☆", 5-stars)
	return filled + empty
}
