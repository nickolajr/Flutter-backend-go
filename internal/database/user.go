package database

import (
	"net/http"
	"time"

	. "github.com/Aesir-Development/ManwhaAPI/internal/models"
	"github.com/gin-gonic/gin"
)

func GetUserStats(c *gin.Context) {
	userID := c.GetUint("user_id")

	var libraryCount int64
	var progressCount int64
	var completedChapters int64

	DB.Model(&Library{}).Where("user_id = ?", userID).Count(&libraryCount)
	DB.Model(&Progress{}).Where("user_id = ?", userID).Count(&progressCount)
	DB.Model(&Progress{}).Where("user_id = ? AND is_read = ?", userID, true).Count(&completedChapters)

	c.JSON(http.StatusOK, gin.H{
		"library_count":      libraryCount,
		"total_progress":     progressCount,
		"completed_chapters": completedChapters,
		"last_sync":          time.Now(),
	})
}
