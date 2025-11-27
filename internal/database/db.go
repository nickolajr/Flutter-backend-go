package database

import (
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"

	. "github.com/Aesir-Development/ManwhaAPI/internal/models"
)

var DB *gorm.DB

func InitDB() {
	var err error
	DB, err = gorm.Open(sqlite.Open("manhwa_api.db"), &gorm.Config{})
	if err != nil {
		panic("Failed to connect to database")
	}

	// Auto-migrate schemas - this creates tables if they don't exist
	err = DB.AutoMigrate(&User{}, &Progress{}, &Library{})
	if err != nil {
		panic("Failed to auto-migrate database: " + err.Error())
	}

	// Create indexes for better performance - only if they don't exist
	DB.Exec("CREATE INDEX IF NOT EXISTS idx_progress_user_manhwa ON progress(user_id, manhwa_id)")
	DB.Exec("CREATE INDEX IF NOT EXISTS idx_progress_updated_at ON progress(updated_at)")
	DB.Exec("CREATE INDEX IF NOT EXISTS idx_library_user_manhwa ON library(user_id, manhwa_id)")
	
	println("Database initialized successfully!")
}