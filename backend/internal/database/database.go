package database

import (
	"database/sql"
	"fmt"
	"io/ioutil"
	"log"
	"strings"

	"dashdine/internal/config"
	"dashdine/internal/models"

	_ "github.com/lib/pq"
	"golang.org/x/crypto/bcrypt"
)

type DB struct {
	*sql.DB
}

func New(cfg *config.Config) (*DB, error) {
	db, err := sql.Open("postgres", cfg.DatabaseURL)
	if err != nil {
		return nil, fmt.Errorf("error opening database: %w", err)
	}

	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("error pinging database: %w", err)
	}

	log.Println("✅ Connected to database")
	return &DB{db}, nil
}

func (db *DB) RunMigrations() error {
	content, err := ioutil.ReadFile("migrations/001_init.sql")
	if err != nil {
		return fmt.Errorf("error reading migration file: %w", err)
	}

	statements := strings.Split(string(content), ";")
	for _, stmt := range statements {
		stmt = strings.TrimSpace(stmt)
		if stmt == "" {
			continue
		}
		if _, err := db.Exec(stmt); err != nil {
			// Ignore errors for "already exists" cases
			if !strings.Contains(err.Error(), "already exists") && !strings.Contains(err.Error(), "duplicate") {
				log.Printf("Migration statement error (non-fatal): %v", err)
			}
		}
	}

	// Eksik kolonları ekle
	log.Println("Checking for missing columns...")

	// is_banned kolonu
	var hasBanned bool
	err = db.QueryRow(`
		SELECT EXISTS (
			SELECT 1 FROM information_schema.columns 
			WHERE table_name='users' AND column_name='is_banned'
		)
	`).Scan(&hasBanned)
	if err != nil {
		log.Printf("Error checking is_banned column: %v", err)
	} else if !hasBanned {
		_, err = db.Exec(`ALTER TABLE users ADD COLUMN is_banned BOOLEAN DEFAULT FALSE`)
		if err != nil {
			log.Printf("Error adding is_banned column: %v", err)
		} else {
			log.Println("Added is_banned column")
		}
	}

	// is_admin kolonu
	var hasAdmin bool
	err = db.QueryRow(`
		SELECT EXISTS (
			SELECT 1 FROM information_schema.columns 
			WHERE table_name='users' AND column_name='is_admin'
		)
	`).Scan(&hasAdmin)
	if err != nil {
		log.Printf("Error checking is_admin column: %v", err)
	} else if !hasAdmin {
		_, err = db.Exec(`ALTER TABLE users ADD COLUMN is_admin BOOLEAN DEFAULT FALSE`)
		if err != nil {
			log.Printf("Error adding is_admin column: %v", err)
		} else {
			log.Println("Added is_admin column")
		}
	}

	// Skin fiyatlarını güncelle
	db.Exec(`UPDATE skins SET price = 300 WHERE type = 'color' AND price = 75`)
	db.Exec(`UPDATE skins SET price = 1000 WHERE type = 'flag' AND price = 300`)

	log.Println("Migrations completed")
	return nil
}

func (db *DB) GetUserByUsername(username string) (*models.User, error) {
	var user models.User
	err := db.QueryRow(`
		SELECT id, username, email, password_hash, gold, is_guest, is_admin, selected_skin_id, created_at, last_login
		FROM users WHERE username = $1
	`, username).Scan(&user.ID, &user.Username, &user.Email, &user.PasswordHash, &user.Gold, &user.IsGuest, &user.IsAdmin, &user.SelectedSkinID, &user.CreatedAt, &user.LastLogin)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		log.Printf("GetUserByUsername error for '%s': %v", username, err)
		return nil, fmt.Errorf("database error: %w", err)
	}
	return &user, nil
}

func (db *DB) GetUserByEmail(email string) (*models.User, error) {
	var user models.User
	err := db.QueryRow(`
		SELECT id, username, email, password_hash, gold, is_guest, is_admin, selected_skin_id, created_at, last_login
		FROM users WHERE email = $1
	`, email).Scan(&user.ID, &user.Username, &user.Email, &user.PasswordHash, &user.Gold, &user.IsGuest, &user.IsAdmin, &user.SelectedSkinID, &user.CreatedAt, &user.LastLogin)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (db *DB) GetUserByID(id int) (*models.User, error) {
	var user models.User
	err := db.QueryRow(`
		SELECT id, username, email, password_hash, gold, is_guest, is_admin, selected_skin_id, created_at, last_login
		FROM users WHERE id = $1
	`, id).Scan(&user.ID, &user.Username, &user.Email, &user.PasswordHash, &user.Gold, &user.IsGuest, &user.IsAdmin, &user.SelectedSkinID, &user.CreatedAt, &user.LastLogin)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (db *DB) CreateUser(username, email, passwordHash string, isGuest bool) (*models.User, error) {
	var user models.User
	var err error

	if isGuest {
		err = db.QueryRow(`
			INSERT INTO users (username, is_guest, selected_skin_id)
			VALUES ($1, $2, 1)
			RETURNING id, username, email, gold, is_guest, selected_skin_id, created_at, last_login
		`, username, isGuest).Scan(&user.ID, &user.Username, &user.Email, &user.Gold, &user.IsGuest, &user.SelectedSkinID, &user.CreatedAt, &user.LastLogin)
	} else {
		err = db.QueryRow(`
			INSERT INTO users (username, email, password_hash, is_guest, selected_skin_id)
			VALUES ($1, $2, $3, $4, 1)
			RETURNING id, username, email, gold, is_guest, selected_skin_id, created_at, last_login
		`, username, email, passwordHash, isGuest).Scan(&user.ID, &user.Username, &user.Email, &user.Gold, &user.IsGuest, &user.SelectedSkinID, &user.CreatedAt, &user.LastLogin)
	}

	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (db *DB) UpdateLastLogin(userID int) error {
	_, err := db.Exec(`UPDATE users SET last_login = NOW() WHERE id = $1`, userID)
	return err
}

func (db *DB) AddGold(userID int, amount int) error {
	_, err := db.Exec(`UPDATE users SET gold = gold + $1 WHERE id = $2`, amount, userID)
	return err
}

func (db *DB) UpdateSelectedSkin(userID, skinID int) error {
	_, err := db.Exec(`UPDATE users SET selected_skin_id = $1 WHERE id = $2`, skinID, userID)
	return err
}

func (db *DB) GetSkinByID(id int) (*models.Skin, error) {
	var skin models.Skin
	var pattern sql.NullString

	err := db.QueryRow(`
		SELECT id, name, type, price, body_color, head_color, flag_pattern, country_code, min_snake_length
		FROM skins WHERE id = $1
	`, id).Scan(&skin.ID, &skin.Name, &skin.Type, &skin.Price, &skin.BodyColor, &skin.HeadColor, &pattern, &skin.CountryCode, &skin.MinSnakeLength)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	return &skin, nil
}

func (db *DB) GetAllSkins() ([]models.Skin, error) {
	rows, err := db.Query(`
		SELECT id, name, type, price, body_color, head_color, flag_pattern, country_code, min_snake_length
		FROM skins ORDER BY type, price
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var skins []models.Skin
	for rows.Next() {
		var skin models.Skin
		var pattern sql.NullString
		err := rows.Scan(&skin.ID, &skin.Name, &skin.Type, &skin.Price, &skin.BodyColor, &skin.HeadColor, &pattern, &skin.CountryCode, &skin.MinSnakeLength)
		if err != nil {
			return nil, err
		}
		skins = append(skins, skin)
	}
	return skins, nil
}

func (db *DB) GetUserSkins(userID int) ([]models.UserSkin, error) {
	rows, err := db.Query(`
		SELECT us.user_id, us.skin_id, us.purchased_at,
		       s.id, s.name, s.type, s.price, s.body_color, s.head_color, s.flag_pattern, s.country_code, s.min_snake_length
		FROM user_skins us
		JOIN skins s ON us.skin_id = s.id
		WHERE us.user_id = $1
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var userSkins []models.UserSkin
	for rows.Next() {
		var us models.UserSkin
		var skin models.Skin
		var pattern sql.NullString
		err := rows.Scan(&us.UserID, &us.SkinID, &us.PurchasedAt,
			&skin.ID, &skin.Name, &skin.Type, &skin.Price, &skin.BodyColor, &skin.HeadColor, &pattern, &skin.CountryCode, &skin.MinSnakeLength)
		if err != nil {
			return nil, err
		}
		us.Skin = &skin
		userSkins = append(userSkins, us)
	}
	return userSkins, nil
}

func (db *DB) HasUserSkin(userID, skinID int) (bool, error) {
	var count int
	err := db.QueryRow(`SELECT COUNT(*) FROM user_skins WHERE user_id = $1 AND skin_id = $2`, userID, skinID).Scan(&count)
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

func (db *DB) PurchaseSkin(userID, skinID int) error {
	_, err := db.Exec(`INSERT INTO user_skins (user_id, skin_id) VALUES ($1, $2)`, userID, skinID)
	return err
}

func (db *DB) GetLeaderboard() ([]models.LeaderboardEntry, error) {
	rows, err := db.Query(`
		SELECT id, username, gold, rank
		FROM leaderboard
		ORDER BY rank
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var entries []models.LeaderboardEntry
	for rows.Next() {
		var entry models.LeaderboardEntry
		if err := rows.Scan(&entry.ID, &entry.Username, &entry.Gold, &entry.Rank); err != nil {
			return nil, err
		}
		entries = append(entries, entry)
	}
	return entries, nil
}

func (db *DB) RefreshLeaderboard() error {
	_, err := db.Exec(`SELECT refresh_leaderboard()`)
	return err
}

func (db *DB) SaveGame(game *models.Game) error {
	_, err := db.Exec(`
		INSERT INTO games (id, player1_id, player2_id, winner_id, player1_score, player2_score, gold_earned_p1, gold_earned_p2, duration_seconds)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
	`, game.ID, game.Player1ID, game.Player2ID, game.WinnerID, game.Player1Score, game.Player2Score, game.GoldEarnedP1, game.GoldEarnedP2, game.DurationSeconds)
	return err
}

// Admin functions
func (db *DB) GetAllUsers() ([]models.AdminUser, error) {
	rows, err := db.Query(`
		SELECT id, username, email, gold, is_guest, is_banned, is_admin, selected_skin_id, created_at, last_login
		FROM users
		ORDER BY id DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []models.AdminUser
	for rows.Next() {
		var user models.AdminUser
		err := rows.Scan(&user.ID, &user.Username, &user.Email, &user.Gold, &user.IsGuest, &user.IsBanned, &user.IsAdmin, &user.SelectedSkinID, &user.CreatedAt, &user.LastLogin)
		if err != nil {
			return nil, err
		}
		users = append(users, user)
	}
	return users, nil
}

func (db *DB) BanUser(userID int, ban bool) error {
	_, err := db.Exec(`UPDATE users SET is_banned = $1 WHERE id = $2`, ban, userID)
	return err
}

func (db *DB) DeleteUser(userID int) error {
	_, err := db.Exec(`DELETE FROM users WHERE id = $1`, userID)
	return err
}

func (db *DB) GetUserGames(userID int) ([]models.Game, error) {
	rows, err := db.Query(`
		SELECT id, player1_id, player2_id, winner_id, player1_score, player2_score, gold_earned_p1, gold_earned_p2, duration_seconds, played_at
		FROM games
		WHERE player1_id = $1 OR player2_id = $1
		ORDER BY played_at DESC
		LIMIT 50
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var games []models.Game
	for rows.Next() {
		var game models.Game
		err := rows.Scan(&game.ID, &game.Player1ID, &game.Player2ID, &game.WinnerID, &game.Player1Score, &game.Player2Score, &game.GoldEarnedP1, &game.GoldEarnedP2, &game.DurationSeconds, &game.PlayedAt)
		if err != nil {
			return nil, err
		}
		games = append(games, game)
	}
	return games, nil
}

// CreateAdminUser - Admin kullanıcısı oluştur (yoksa)
func (db *DB) CreateAdminUser(username, email, password string) error {
	log.Printf("Creating admin user: %s", username)

	// Önce kullanıcı var mı kontrol et
	var exists bool
	err := db.QueryRow("SELECT EXISTS(SELECT 1 FROM users WHERE username = $1)", username).Scan(&exists)
	if err != nil {
		log.Printf("Error checking user existence: %v", err)
		return err
	}

	// Şifreyi hashle
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		log.Printf("Error hashing password: %v", err)
		return err
	}

	if exists {
		// Kullanıcı zaten var, admin yap ve şifreyi güncelle
		_, err = db.Exec("UPDATE users SET is_admin = true, password_hash = $1 WHERE username = $2", string(hash), username)
		if err != nil {
			log.Printf("Error updating admin user: %v", err)
			return err
		}
		log.Printf("Admin user updated: %s", username)
	} else {
		// Admin kullanıcı oluştur
		_, err = db.Exec(`
			INSERT INTO users (username, email, password_hash, is_guest, is_admin, selected_skin_id)
			VALUES ($1, $2, $3, false, true, 1)
		`, username, email, string(hash))
		if err != nil {
			log.Printf("Error creating admin user: %v", err)
			return err
		}
		log.Printf("Admin user created: %s", username)
	}

	return nil
}
