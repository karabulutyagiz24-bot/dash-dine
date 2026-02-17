package handlers

import (
	"net/http"

	"dashdine/internal/database"

	"github.com/gin-gonic/gin"
)

type ShopHandler struct {
	db *database.DB
}

func NewShopHandler(db *database.DB) *ShopHandler {
	return &ShopHandler{db: db}
}

func (h *ShopHandler) GetSkins(c *gin.Context) {
	skins, err := h.db.GetAllSkins()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error fetching skins"})
		return
	}

	c.JSON(http.StatusOK, skins)
}

func (h *ShopHandler) BuySkin(c *gin.Context) {
	userID := c.GetInt("userID")
	isGuest := c.GetBool("isGuest")
	
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Not authenticated"})
		return
	}
	
	if isGuest {
		c.JSON(http.StatusForbidden, gin.H{"error": "Guest users cannot purchase skins"})
		return
	}

	var req struct {
		SkinID int `json:"skin_id" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Get skin info
	skin, err := h.db.GetSkinByID(req.SkinID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error fetching skin"})
		return
	}
	if skin == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Skin not found"})
		return
	}

	// Check if already owned
	hasSkin, err := h.db.HasUserSkin(userID, req.SkinID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error checking skin ownership"})
		return
	}
	if hasSkin {
		c.JSON(http.StatusConflict, gin.H{"error": "You already own this skin"})
		return
	}

	// Get current user data
	userData, err := h.db.GetUserByID(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error fetching user"})
		return
	}

	// Check gold
	if userData.Gold < skin.Price {
		c.JSON(http.StatusPaymentRequired, gin.H{"error": "Not enough gold"})
		return
	}

	// Deduct gold and add skin
	if err := h.db.AddGold(userID, -skin.Price); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error deducting gold"})
		return
	}

	if err := h.db.PurchaseSkin(userID, req.SkinID); err != nil {
		// Rollback gold
		h.db.AddGold(userID, skin.Price)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error purchasing skin"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Skin purchased successfully",
		"remaining_gold": userData.Gold - skin.Price,
	})
}