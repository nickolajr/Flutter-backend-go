package models

import (
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// Models
type User struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	Email     string    `json:"email" gorm:"unique;not null"`
	Password  string    `json:"-" gorm:"not null"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Progress struct {
	ID             uint      `json:"id" gorm:"primaryKey"`
	UserID         uint      `json:"user_id" gorm:"not null"`
	ManhwaID       string    `json:"manhwa_id" gorm:"not null"`
	ChapterNumber  float64   `json:"chapter_number" gorm:"not null"`
	CurrentPage    int       `json:"current_page" gorm:"default:0"`
	ScrollPosition float64   `json:"scroll_position" gorm:"default:0"`
	IsRead         bool      `json:"is_read" gorm:"default:false"`
	LastReadAt     time.Time `json:"last_read_at"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
	User           User      `json:"-" gorm:"foreignKey:UserID"`
}

type Library struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	UserID    uint      `json:"user_id" gorm:"not null"`
	ManhwaID  string    `json:"manhwa_id" gorm:"not null"`
	CreatedAt time.Time `json:"created_at"`
	User      User      `json:"-" gorm:"foreignKey:UserID"`
}

// Request/Response DTOs
type RegisterRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=6"`
}

type LoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

type AuthResponse struct {
	Token string `json:"token"`
	User  User   `json:"user"`
}

type ProgressUpdate struct {
	ManhwaID       string  `json:"manhwaId" binding:"required"`
	ChapterNumber  float64 `json:"chapterNumber" binding:"min=0"`
	CurrentPage    int     `json:"currentPage"`
	ScrollPosition float64 `json:"scrollPosition"`
	IsRead         bool    `json:"isRead"`
}

type SyncResponse struct {
	Library  []string         `json:"library"`
	Progress []RemoteProgress `json:"progress"`
	LastSync time.Time        `json:"lastSync"`
}

type RemoteProgress struct {
	ManhwaID       string    `json:"manhwaId"`
	ChapterNumber  float64   `json:"chapterNumber"`
	CurrentPage    int       `json:"currentPage"`
	ScrollPosition float64   `json:"scrollPosition"`
	IsRead         bool      `json:"isRead"`
	LastReadAt     time.Time `json:"lastReadAt"`
	UpdatedAt      time.Time `json:"updatedAt"`
}

type LibrarySyncRequest struct {
	Add    []string `json:"add"`
	Remove []string `json:"remove"`
}

type ErrorResponse struct {
	Error string `json:"error"`
}

// JWT Claims
type Claims struct {
	UserID uint   `json:"user_id"`
	Email  string `json:"email"`
	jwt.RegisteredClaims
}
