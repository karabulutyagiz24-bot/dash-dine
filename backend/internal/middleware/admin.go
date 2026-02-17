package middleware

import (
	"net/http"
	"dashdine/internal/database"

	"github.com/gin-gonic/gin"
)

func AdminMiddleware(db *database.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID := c.GetInt("userID")
		if userID == 0 {
			c.JSON(http.StatusForbidden, gin.H{"error": "Admin yetkisi gerekli"})
			c.Abort()
			return
		}

		// Database'den admin kontrolü
		user, err := db.GetUserByID(userID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Database error: " + err.Error()})
			c.Abort()
			return
		}
		if user == nil {
			c.JSON(http.StatusForbidden, gin.H{"error": "Kullanıcı bulunamadı"})
			c.Abort()
			return
		}

		// Admin kontrolü
		if !user.IsAdmin {
			c.JSON(http.StatusForbidden, gin.H{"error": "Admin yetkisi gerekli"})
			c.Abort()
			return
		}

		c.Next()
	}
}