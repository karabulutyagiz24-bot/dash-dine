package handlers

import (
	"log"
	"net/http"
	"strconv"

	"dashdine/internal/database"

	"github.com/gin-gonic/gin"
)

type AdminHandler struct {
	db *database.DB
}

func NewAdminHandler(db *database.DB) *AdminHandler {
	return &AdminHandler{db: db}
}

func (h *AdminHandler) GetAllUsers(c *gin.Context) {
	log.Println("Admin: GetAllUsers called")
	users, err := h.db.GetAllUsers()
	if err != nil {
		log.Printf("Admin: GetAllUsers error: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Kullanıcılar alınamadı: " + err.Error()})
		return
	}
	log.Printf("Admin: GetAllUsers success, found %d users", len(users))
	c.JSON(http.StatusOK, users)
}

func (h *AdminHandler) GetUserDetails(c *gin.Context) {
	userID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Geçersiz kullanıcı ID"})
		return
	}

	user, err := h.db.GetUserByID(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Kullanıcı alınamadı"})
		return
	}
	if user == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Kullanıcı bulunamadı"})
		return
	}

	skins, _ := h.db.GetUserSkins(userID)

	c.JSON(http.StatusOK, gin.H{
		"user":  user,
		"skins": skins,
	})
}

func (h *AdminHandler) AddGold(c *gin.Context) {
	var req struct {
		UserID int `json:"user_id" binding:"required"`
		Amount int `json:"amount" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.db.AddGold(req.UserID, req.Amount); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Altın eklenemedi"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Altın başarıyla eklendi"})
}

func (h *AdminHandler) BanUser(c *gin.Context) {
	var req struct {
		UserID int  `json:"user_id" binding:"required"`
		Ban    bool `json:"ban" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.db.BanUser(req.UserID, req.Ban); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "İşlem başarısız"})
		return
	}

	action := "yasağı kaldırıldı"
	if req.Ban {
		action = "yasaklandı"
	}
	c.JSON(http.StatusOK, gin.H{"message": "Kullanıcı " + action})
}

func (h *AdminHandler) DeleteUser(c *gin.Context) {
	userID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Geçersiz kullanıcı ID"})
		return
	}

	user, err := h.db.GetUserByID(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Kullanıcı alınamadı"})
		return
	}
	if user == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Kullanıcı bulunamadı"})
		return
	}

	if user.IsAdmin {
		c.JSON(http.StatusForbidden, gin.H{"error": "Admin kullanıcı silinemez"})
		return
	}

	if err := h.db.DeleteUser(userID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Kullanıcı silinemedi"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Kullanıcı başarıyla silindi"})
}

func (h *AdminHandler) GetUserGames(c *gin.Context) {
	userID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Geçersiz kullanıcı ID"})
		return
	}

	games, err := h.db.GetUserGames(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Oyunlar alınamadı"})
		return
	}

	c.JSON(http.StatusOK, games)
}
