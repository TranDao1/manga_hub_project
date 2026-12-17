package user

import (
	"database/sql"
	"net/http"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	Repo *Repository
}

func NewHandler(db *sql.DB) *Handler {
	return &Handler{
		Repo: NewRepository(db),
	}
}

// GetUserStatistics handles GET /users/:id/stats
func (h *Handler) GetUserStatistics(c *gin.Context) {
	userID := c.Param("id")

	stats, err := h.Repo.GetUserStatistics(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve statistics"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"user_id": userID,
		"stats":   stats,
	})
}
