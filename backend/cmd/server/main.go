package main

import (
	"log"
	"net"

	"dashdine/internal/auth"
	"dashdine/internal/config"
	"dashdine/internal/database"
	"dashdine/internal/handlers"
	"dashdine/internal/middleware"
	"dashdine/internal/websocket"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

// getLocalIP local IP adresini döndürür
func getLocalIP() string {
	addrs, err := net.InterfaceAddrs()
	if err != nil {
		return "localhost"
	}
	for _, addr := range addrs {
		if ipnet, ok := addr.(*net.IPNet); ok && !ipnet.IP.IsLoopback() {
			if ipnet.IP.To4() != nil {
				return ipnet.IP.String()
			}
		}
	}
	return "localhost"
}

func main() {
	// Load configuration
	cfg := config.Load()

	// Initialize database
	db, err := database.New(cfg)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	// Run migrations
	if err := db.RunMigrations(); err != nil {
		log.Printf("Migration warning: %v", err)
	}

	// Create admin user
	if err := db.CreateAdminUser("ygzkrblt", "admin@dashdine.com", "7799872344tr"); err != nil {
		log.Printf("Admin user creation warning: %v", err)
	} else {
		log.Println("Admin user created/updated successfully")
	}

	// Initialize services
	authService := auth.NewService(cfg)

	// Initialize WebSocket hub
	hub := websocket.NewHub(db)
	go hub.Run()

	// Initialize handlers
	authHandler := handlers.NewAuthHandler(authService, db)
	userHandler := handlers.NewUserHandler(db)
	shopHandler := handlers.NewShopHandler(db)
	leaderboardHandler := handlers.NewLeaderboardHandler(db)
	adminHandler := handlers.NewAdminHandler(db)

	// Setup router
	gin.SetMode(gin.DebugMode)
	r := gin.Default()

	// CORS middleware
	config := cors.DefaultConfig()
	config.AllowAllOrigins = true
	config.AllowHeaders = []string{"Origin", "Content-Type", "Accept", "Authorization"}
	r.Use(cors.New(config))

	// Public routes
	r.POST("/api/auth/register", authHandler.Register)
	r.POST("/api/auth/login", authHandler.Login)
	r.POST("/api/auth/guest", authHandler.GuestLogin)
	r.GET("/api/leaderboard", leaderboardHandler.GetLeaderboard)
	r.GET("/api/shop/skins", shopHandler.GetSkins)

	// Protected routes
	authorized := r.Group("/api")
	authorized.Use(middleware.AuthMiddleware(authService, db))
	{
		authorized.GET("/user/profile", userHandler.GetProfile)
		authorized.GET("/user/gold", userHandler.GetGold)
		authorized.GET("/user/skins", userHandler.GetMySkins)
		authorized.PUT("/user/skin", userHandler.UpdateSkin)
		authorized.POST("/shop/buy", shopHandler.BuySkin)
	}

	// Admin routes
	admin := r.Group("/api/admin")
	admin.Use(middleware.AuthMiddleware(authService, db))
	admin.Use(middleware.AdminMiddleware(db))
	{
		admin.GET("/users", adminHandler.GetAllUsers)
		admin.GET("/users/:id", adminHandler.GetUserDetails)
		admin.DELETE("/users/:id", adminHandler.DeleteUser)
		admin.GET("/users/:id/games", adminHandler.GetUserGames)
		admin.POST("/users/gold", adminHandler.AddGold)
		admin.POST("/users/ban", adminHandler.BanUser)
	}

	// WebSocket endpoint
	r.GET("/ws/game", func(c *gin.Context) {
		// Use middleware to extract user info from token
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			// Try to get token from query parameter
			token := c.Query("token")
			if token != "" {
				c.Request.Header.Set("Authorization", "Bearer "+token)
			}
		}

		middleware.OptionalAuthMiddleware(authService, db)(c)

		// Check if user is authenticated
		if _, exists := c.Get("user"); !exists {
			c.JSON(401, gin.H{"error": "Authentication required"})
			return
		}

		hub.HandleWebSocket(c)
	})

	// Start server - 0.0.0.0 ile tüm ağ arayüzlerinden dinle
	log.Printf("Server starting on 0.0.0.0:%s (Local IP: http://%s:%s)", cfg.Port, getLocalIP(), cfg.Port)
	if err := r.Run("0.0.0.0:" + cfg.Port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
