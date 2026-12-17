// internal/auth/repository.go: Authentication Repository for MangaHub

package auth

import (
	"database/sql"
	"manga_hub_project/pkg/models"
)

type Repository struct {
	DB *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{DB: db}
}

// CreateUser inserts a new user into the database
func (r *Repository) CreateUser(user *models.User) error {
	query := `INSERT INTO users (id, username, email, password_hash, created_at) VALUES (?, ?, ?, ?, CURRENT_TIMESTAMP)`
	_, err := r.DB.Exec(query, user.ID, user.Username, user.Email, user.PasswordHash)
	return err
}

// GetUserByUsername fetches a user by their username to verify login
func (r *Repository) GetUserByUsername(username string) (*models.User, error) {
	query := `SELECT id, username, email, password_hash, created_at FROM users WHERE username = ?`
	row := r.DB.QueryRow(query, username)

	var u models.User
	err := row.Scan(&u.ID, &u.Username, &u.Email, &u.PasswordHash, &u.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &u, nil
}

// GetUserByEmail fetches a user by their email to verify login (UC-002 support)
func (r *Repository) GetUserByEmail(email string) (*models.User, error) {
	query := `SELECT id, username, email, password_hash, created_at FROM users WHERE email = ?`
	row := r.DB.QueryRow(query, email)

	var u models.User
	err := row.Scan(&u.ID, &u.Username, &u.Email, &u.PasswordHash, &u.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func (r *Repository) UpdateLastLogin(userID string) error {
	query := `UPDATE users SET last_login = CURRENT_TIMESTAMP WHERE id = ?`
	_, err := r.DB.Exec(query, userID)
	return err
}
