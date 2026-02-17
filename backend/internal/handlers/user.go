package handlers

import (
	"net/http"

	"dashdine/internal/database"
	"dashdine/internal/models"

	"github.com/gin-gonic/gin"
)

type UserHandler struct {
	db *database.DB
}

func NewUserHandler(db *database.DB) *UserHandler {
	return &UserHandler{db: db}
}

func (h *UserHandler) GetProfile(c *gin.Context) {
	user, exists := c.Get("user")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Not authenticated"})
		return
	}

	u := user.(*models.User)
	c.JSON(http.StatusOK, u)
}

func (h *UserHandler) GetGold(c *gin.Context) {
	user, exists := c.Get("user")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Not authenticated"})
		return
	}

	u := user.(*models.User)
	c.JSON(http.StatusOK, gin.H{"gold": u.Gold})
}

func (h *UserHandler) GetMySkins(c *gin.Context) {
	user, exists := c.Get("user")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Not authenticated"})
		return
	}

	u := user.(*models.User)
	skins, err := h.db.GetUserSkins(u.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error fetching skins"})
		return
	}

	c.JSON(http.StatusOK, skins)
}

func (h *UserHandler) UpdateSkin(c *gin.Context) {
	user, exists := c.Get("user")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Not authenticated"})
		return
	}

	u := user.(*models.User)
	var req models.UpdateSkinRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Gri yılan (ID 1) herkese ücretsiz verildiği için sahiplik kontrolü yapmaya gerek yok
	// Diğer skinler için sahiplik kontrolü yap
	if req.SkinID != 1 {
		hasSkin, err := h.db.HasUserSkin(u.ID, req.SkinID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Error checking skin ownership"})
			return
		}
		if !hasSkin {
			c.JSON(http.StatusForbidden, gin.H{"error": "You don't own this skin"})
			return
		}
	}

	// Update selected skin
	if err := h.db.UpdateSelectedSkin(u.ID, req.SkinID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error updating skin"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Skin updated successfully"})
}