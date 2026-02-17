package models

import (
	"time"
	"github.com/golang-jwt/jwt/v5"
)

type User struct {
	ID             int       `json:"id" db:"id"`
	Username       string    `json:"username" db:"username"`
	Email          *string   `json:"email,omitempty" db:"email"`
	PasswordHash   *string   `json:"-" db:"password_hash"`
	Gold           int       `json:"gold" db:"gold"`
	IsGuest        bool      `json:"is_guest" db:"is_guest"`
	IsAdmin        bool      `json:"is_admin" db:"is_admin"`
	SelectedSkinID int       `json:"selected_skin_id" db:"selected_skin_id"`
	CreatedAt      time.Time `json:"created_at" db:"created_at"`
	LastLogin      *time.Time `json:"last_login,omitempty" db:"last_login"`
}

type Skin struct {
	ID             int             `json:"id" db:"id"`
	Name           string          `json:"name" db:"name"`
	Type           string          `json:"type" db:"type"`
	Price          int             `json:"price" db:"price"`
	BodyColor      string          `json:"body_color" db:"body_color"`
	HeadColor      string          `json:"head_color" db:"head_color"`
	FlagPattern    *map[string]interface{} `json:"flag_pattern,omitempty" db:"flag_pattern"`
	CountryCode    *string         `json:"country_code,omitempty" db:"country_code"`
	MinSnakeLength int             `json:"min_snake_length" db:"min_snake_length"`
}

type UserSkin struct {
	UserID       int       `json:"user_id" db:"user_id"`
	SkinID       int       `json:"skin_id" db:"skin_id"`
	PurchasedAt  time.Time `json:"purchased_at" db:"purchased_at"`
	Skin         *Skin     `json:"skin,omitempty"`
}

type Game struct {
	ID              string    `json:"id" db:"id"`
	Player1ID       *int      `json:"player1_id,omitempty" db:"player1_id"`
	Player2ID       *int      `json:"player2_id,omitempty" db:"player2_id"`
	WinnerID        *int      `json:"winner_id,omitempty" db:"winner_id"`
	Player1Score    int       `json:"player1_score" db:"player1_score"`
	Player2Score    int       `json:"player2_score" db:"player2_score"`
	GoldEarnedP1    int       `json:"gold_earned_p1" db:"gold_earned_p1"`
	GoldEarnedP2    int       `json:"gold_earned_p2" db:"gold_earned_p2"`
	DurationSeconds *int      `json:"duration_seconds,omitempty" db:"duration_seconds"`
	PlayedAt        time.Time `json:"played_at" db:"played_at"`
}

type LeaderboardEntry struct {
	ID       int    `json:"id" db:"id"`
	Username string `json:"username" db:"username"`
	Gold     int    `json:"gold" db:"gold"`
	Rank     int    `json:"rank" db:"rank"`
}

type Claims struct {
	UserID    int    `json:"user_id"`
	Username  string `json:"username"`
	IsGuest   bool   `json:"is_guest"`
	jwt.RegisteredClaims
}

// Request/Response types
type RegisterRequest struct {
	Username string `json:"username" binding:"required,min=3,max=32"`
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=6"`
}

type LoginRequest struct {
	UsernameOrEmail string `json:"username_or_email" binding:"required"`
	Password        string `json:"password" binding:"required"`
}

type GuestLoginRequest struct {
	Username string `json:"username" binding:"required,min=3,max=32"`
}

type AuthResponse struct {
	Token    string `json:"token"`
	User     User   `json:"user"`
	Message  string `json:"message,omitempty"`
}

type BuySkinRequest struct {
	SkinID int `json:"skin_id" binding:"required"`
}

type UpdateSkinRequest struct {
	SkinID int `json:"skin_id" binding:"required"`
}

// Admin types
type AdminUser struct {
	ID             int       `json:"id" db:"id"`
	Username       string    `json:"username" db:"username"`
	Email          *string   `json:"email,omitempty" db:"email"`
	Gold           int       `json:"gold" db:"gold"`
	IsGuest        bool      `json:"is_guest" db:"is_guest"`
	IsBanned       bool      `json:"is_banned" db:"is_banned"`
	IsAdmin        bool      `json:"is_admin" db:"is_admin"`
	SelectedSkinID int       `json:"selected_skin_id" db:"selected_skin_id"`
	CreatedAt      time.Time `json:"created_at" db:"created_at"`
	LastLogin      *time.Time `json:"last_login,omitempty" db:"last_login"`
}

type AdminAddGoldRequest struct {
	UserID int `json:"user_id" binding:"required"`
	Amount int `json:"amount" binding:"required"`
}

type AdminBanRequest struct {
	UserID int  `json:"user_id" binding:"required"`
	Ban    bool `json:"ban" binding:"required"`
}