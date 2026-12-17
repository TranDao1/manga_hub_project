package cli

import (
	"fmt"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"
)

func (c *CLI) viewProfile() error {
	c.clearScreen()
	fmt.Println("\n╔════════════════════════════════════════╗")
	fmt.Println("║            👤 User Profile             ║")
	fmt.Println("╚════════════════════════════════════════╝")

	fmt.Printf("\n👤 Username: %s\n", c.currentUser.Username)
	fmt.Printf("📧 Email: %s\n", c.currentUser.Email)
	fmt.Printf("📅 Member Since: %s\n", c.currentUser.CreatedAt.Format("January 2, 2006"))

	// Get statistics
	stats := c.getUserStats()

	fmt.Println("\n--- Reading Statistics ---")
	fmt.Printf("📚 Total Manga in Library: %d\n", stats.TotalManga)
	fmt.Printf("📖 Currently Reading: %d\n", stats.Reading)
	fmt.Printf("✅ Completed: %d\n", stats.Completed)
	fmt.Printf("📝 Plan to Read: %d\n", stats.PlanToRead)
	fmt.Printf("📊 Total Chapters Read: %d\n", stats.ChaptersRead)
	fmt.Printf("⭐ Reviews Written: %d\n", stats.ReviewsWritten)
	fmt.Printf("🔖 Bookmarks: %d\n", stats.Bookmarks)

	fmt.Println("\n--- Actions ---")
	fmt.Println("1. Change Password")
	fmt.Println("2. Update Email")
	fmt.Println("3. Delete Account")
	fmt.Println("4. Back")

	choice := c.readInput("\nSelect (1-4): ")

	switch choice {
	case "1":
		c.changePassword()
	case "2":
		c.updateEmail()
	case "3":
		c.deleteAccount()
	case "4":
		return nil
	}

	return nil
}

type UserStats struct {
	TotalManga     int
	Reading        int
	Completed      int
	PlanToRead     int
	ChaptersRead   int
	ReviewsWritten int
	Bookmarks      int
}

func (c *CLI) getUserStats() UserStats {
	var stats UserStats

	// Total manga in library
	c.db.QueryRow("SELECT COUNT(*) FROM user_progress WHERE user_id = ?",
		c.currentUser.ID).Scan(&stats.TotalManga)

	// By status
	c.db.QueryRow("SELECT COUNT(*) FROM user_progress WHERE user_id = ? AND status = 'reading'",
		c.currentUser.ID).Scan(&stats.Reading)
	c.db.QueryRow("SELECT COUNT(*) FROM user_progress WHERE user_id = ? AND status = 'completed'",
		c.currentUser.ID).Scan(&stats.Completed)
	c.db.QueryRow("SELECT COUNT(*) FROM user_progress WHERE user_id = ? AND status = 'plan-to-read'",
		c.currentUser.ID).Scan(&stats.PlanToRead)

	// Total chapters read
	c.db.QueryRow("SELECT COALESCE(SUM(current_chapter), 0) FROM user_progress WHERE user_id = ?",
		c.currentUser.ID).Scan(&stats.ChaptersRead)

	// Reviews
	c.db.QueryRow("SELECT COUNT(*) FROM reviews WHERE user_id = ?",
		c.currentUser.ID).Scan(&stats.ReviewsWritten)

	// Bookmarks
	c.db.QueryRow("SELECT COUNT(*) FROM bookmarks WHERE user_id = ?",
		c.currentUser.ID).Scan(&stats.Bookmarks)

	return stats
}

func (c *CLI) changePassword() error {
	fmt.Println("\n--- Change Password ---")

	currentPassword := c.readPassword("Current Password: ")

	// Verify current password
	if err := bcrypt.CompareHashAndPassword([]byte(c.currentUser.PasswordHash), []byte(currentPassword)); err != nil {
		fmt.Println("❌ Incorrect current password")
		c.readInput("\nPress Enter to continue...")
		return nil
	}

	newPassword := c.readPassword("New Password (min 6 chars): ")
	if len(newPassword) < 6 {
		fmt.Println("❌ Password must be at least 6 characters")
		c.readInput("\nPress Enter to continue...")
		return nil
	}

	confirmPassword := c.readPassword("Confirm New Password: ")
	if newPassword != confirmPassword {
		fmt.Println("❌ Passwords do not match")
		c.readInput("\nPress Enter to continue...")
		return nil
	}

	// Hash new password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		fmt.Printf("❌ Failed to hash password: %v\n", err)
		c.readInput("\nPress Enter to continue...")
		return err
	}

	// Update in database
	_, err = c.db.Exec("UPDATE users SET password_hash = ? WHERE id = ?",
		string(hashedPassword), c.currentUser.ID)
	if err != nil {
		fmt.Printf("❌ Failed to update password: %v\n", err)
		c.readInput("\nPress Enter to continue...")
		return err
	}

	c.currentUser.PasswordHash = string(hashedPassword)
	fmt.Println("✅ Password updated successfully!")
	c.readInput("\nPress Enter to continue...")
	return nil
}

func (c *CLI) updateEmail() error {
	fmt.Println("\n--- Update Email ---")

	newEmail := c.readInput("New Email: ")
	if newEmail == "" || !strings.Contains(newEmail, "@") {
		fmt.Println("❌ Please enter a valid email")
		c.readInput("\nPress Enter to continue...")
		return nil
	}

	// Update in database
	_, err := c.db.Exec("UPDATE users SET email = ? WHERE id = ?", newEmail, c.currentUser.ID)
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE constraint") {
			fmt.Println("❌ Email already in use")
		} else {
			fmt.Printf("❌ Failed to update email: %v\n", err)
		}
		c.readInput("\nPress Enter to continue...")
		return err
	}

	c.currentUser.Email = newEmail
	fmt.Println("✅ Email updated successfully!")
	c.readInput("\nPress Enter to continue...")
	return nil
}

func (c *CLI) deleteAccount() error {
	fmt.Println("\n⚠️  WARNING: This action cannot be undone!")
	fmt.Println("All your data will be permanently deleted:")
	fmt.Println("  - Reading progress")
	fmt.Println("  - Bookmarks")
	fmt.Println("  - Reviews and ratings")

	confirm1 := c.readInput("\nType your username to confirm deletion: ")
	if confirm1 != c.currentUser.Username {
		fmt.Println("❌ Username does not match. Cancelling deletion.")
		c.readInput("\nPress Enter to continue...")
		return nil
	}

	confirm2 := c.readInput("Are you absolutely sure? (yes/no): ")
	if strings.ToLower(confirm2) != "yes" {
		fmt.Println("❌ Account deletion cancelled.")
		c.readInput("\nPress Enter to continue...")
		return nil
	}

	// Delete all user data
	tx, err := c.db.Begin()
	if err != nil {
		fmt.Printf("❌ Failed to delete account: %v\n", err)
		c.readInput("\nPress Enter to continue...")
		return err
	}

	// Delete in order (due to foreign keys)
	tx.Exec("DELETE FROM bookmarks WHERE user_id = ?", c.currentUser.ID)
	tx.Exec("DELETE FROM reviews WHERE user_id = ?", c.currentUser.ID)
	tx.Exec("DELETE FROM user_progress WHERE user_id = ?", c.currentUser.ID)
	tx.Exec("DELETE FROM users WHERE id = ?", c.currentUser.ID)

	if err := tx.Commit(); err != nil {
		tx.Rollback()
		fmt.Printf("❌ Failed to delete account: %v\n", err)
		c.readInput("\nPress Enter to continue...")
		return err
	}

	fmt.Println("\n✅ Account deleted successfully.")
	fmt.Println("Goodbye! 👋")
	time.Sleep(2 * time.Second)

	return fmt.Errorf("exit")
}
