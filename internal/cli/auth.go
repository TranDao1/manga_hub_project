package cli

import (
	"fmt"
	"strings"
	"time"

	"manga_hub_project/pkg/models"

	"golang.org/x/crypto/bcrypt"

	"github.com/google/uuid"
)

func (c *CLI) authMenu() error {
	fmt.Println("\n╔════════════════════════════════════════╗")
	fmt.Println("║          Authentication Menu           ║")
	fmt.Println("╠════════════════════════════════════════╣")
	fmt.Println("║  1. Login                              ║")
	fmt.Println("║  2. Register                           ║")
	fmt.Println("║  3. Exit                               ║")
	fmt.Println("╚════════════════════════════════════════╝")

	choice := c.readInput("\nSelect option (1-3): ")

	switch choice {
	case "1":
		return c.login()
	case "2":
		return c.register()
	case "3":
		fmt.Println("\n👋 Goodbye! Happy reading!")
		return fmt.Errorf("exit")
	default:
		fmt.Println("❌ Invalid option. Please try again.")
	}

	return nil
}

func (c *CLI) login() error {
	fmt.Println("\n═══ Login ═══")

	username := c.readInput("Username: ")
	if username == "" {
		fmt.Println("❌ Username cannot be empty")
		return nil
	}

	password := c.readPassword("Password: ")
	if password == "" {
		fmt.Println("❌ Password cannot be empty")
		return nil
	}

	// Get user from database
	user, err := c.authRepo.GetUserByUsername(username)
	if err != nil {
		fmt.Println("❌ Invalid credentials")
		return nil
	}

	// Verify password
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		fmt.Println("❌ Invalid credentials")
		return nil
	}

	// Update last login
	user.LastLogin = time.Now()
	c.authRepo.UpdateLastLogin(user.ID)

	c.currentUser = user
	fmt.Printf("\n✅ Welcome back, %s!\n", user.Username)

	// Connect to sync servers
	c.connectToServers()

	return nil
}

func (c *CLI) register() error {
	fmt.Println("\n═══ Register New Account ═══")

	username := c.readInput("Username: ")
	if username == "" || len(username) < 3 {
		fmt.Println("❌ Username must be at least 3 characters")
		return nil
	}

	email := c.readInput("Email: ")
	if email == "" || !strings.Contains(email, "@") {
		fmt.Println("❌ Please enter a valid email")
		return nil
	}

	password := c.readPassword("Password (min 6 chars): ")
	if len(password) < 6 {
		fmt.Println("❌ Password must be at least 6 characters")
		return nil
	}

	confirmPassword := c.readPassword("Confirm Password: ")
	if password != confirmPassword {
		fmt.Println("❌ Passwords do not match")
		return nil
	}

	// Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("failed to hash password: %w", err)
	}

	// Create user
	user := &models.User{
		ID:           uuid.New().String(),
		Username:     username,
		Email:        email,
		PasswordHash: string(hashedPassword),
		CreatedAt:    time.Now(),
	}

	if err := c.authRepo.CreateUser(user); err != nil {
		if strings.Contains(err.Error(), "UNIQUE constraint failed") {
			fmt.Println("❌ Username or email already exists")
		} else {
			fmt.Printf("❌ Registration failed: %v\n", err)
		}
		return nil
	}

	fmt.Println("\n✅ Registration successful! Please login.")
	return nil
}
