package database

import (
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	. "github.com/Aesir-Development/ManwhaAPI/internal/models"
	"github.com/gin-gonic/gin"
)

func PullSync(c *gin.Context) {
	userID := c.GetUint("user_id")

	// Get user's library
	var libraryItems []Library
	DB.Where("user_id = ?", userID).Find(&libraryItems)

	library := make([]string, len(libraryItems))
	for i, item := range libraryItems {
		library[i] = item.ManhwaID
	}

	// Get user's progress
	var progressItems []Progress
	DB.Where("user_id = ?", userID).Find(&progressItems)

	progress := make([]RemoteProgress, len(progressItems))
	for i, item := range progressItems {
		progress[i] = RemoteProgress{
			ManhwaID:       item.ManhwaID,
			ChapterNumber:  item.ChapterNumber,
			CurrentPage:    item.CurrentPage,
			ScrollPosition: item.ScrollPosition,
			IsRead:         item.IsRead,
			LastReadAt:     item.LastReadAt,
			UpdatedAt:      item.UpdatedAt,
		}
	}

	c.JSON(http.StatusOK, SyncResponse{
		Library:  library,
		Progress: progress,
		LastSync: time.Now(),
	})
}

func PushProgress(c *gin.Context) {
	userID := c.GetUint("user_id")

	// Debug: Print the received JSON body
	body, _ := io.ReadAll(c.Request.Body)
	fmt.Printf("Received JSON: %s\n", string(body))
	c.Request.Body = io.NopCloser(strings.NewReader(string(body)))

	var updates []ProgressUpdate
	if err := c.ShouldBindJSON(&updates); err != nil {
		fmt.Printf("JSON binding error: %s\n", err.Error())
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: err.Error()})
		return
	}
	fmt.Printf("Parsed updates: %+v\n", updates)
	// Process each progress update
	for _, update := range updates {
		var progress Progress

		// Find existing progress or create new
		err := DB.Where("user_id = ? AND manhwa_id = ? AND chapter_number = ?",
			userID, update.ManhwaID, update.ChapterNumber).First(&progress).Error

		if err != nil {
			// Create new progress record
			progress = Progress{
				UserID:         userID,
				ManhwaID:       update.ManhwaID,
				ChapterNumber:  update.ChapterNumber,
				CurrentPage:    update.CurrentPage,
				ScrollPosition: update.ScrollPosition,
				IsRead:         update.IsRead,
				LastReadAt:     time.Now(),
			}
			DB.Create(&progress)
		} else {
			// Update existing progress
			progress.CurrentPage = update.CurrentPage
			progress.ScrollPosition = update.ScrollPosition
			progress.IsRead = update.IsRead
			progress.LastReadAt = time.Now()
			DB.Save(&progress)
		}
	}

	c.JSON(http.StatusOK, gin.H{"message": "Progress updated successfully"})
}

func SyncLibrary(c *gin.Context) {
	userID := c.GetUint("user_id")

	var req LibrarySyncRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: err.Error()})
		return
	}

	// Add manhwas to library
	for _, manhwaID := range req.Add {
		// Check if already in library
		var existing Library
		err := DB.Where("user_id = ? AND manhwa_id = ?", userID, manhwaID).First(&existing).Error

		if err != nil {
			// Not in library, add it
			library := Library{
				UserID:   userID,
				ManhwaID: manhwaID,
			}
			DB.Create(&library)
		}
	}

	// Remove manhwas from library
	for _, manhwaID := range req.Remove {
		DB.Where("user_id = ? AND manhwa_id = ?", userID, manhwaID).Delete(&Library{})
		// Also remove associated progress
		DB.Where("user_id = ? AND manhwa_id = ?", userID, manhwaID).Delete(&Progress{})
	}

	c.JSON(http.StatusOK, gin.H{"message": "Library synced successfully"})
}
