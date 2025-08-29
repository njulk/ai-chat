package services

import (
	"ai-chat-app/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type UserService struct {
	db *gorm.DB
}

func NewUserService(db *gorm.DB) *UserService {
	return &UserService{db: db}
}

func (s *UserService) GetUserProfile(c *gin.Context) {
	userID := c.GetUint("userID")

	var user models.User
	if err := s.db.Select("id", "username", "created_at", "updated_at").
		Where("id = ?", userID).
		First(&user).Error; err != nil {
		c.JSON(404, models.ErrorResponse{
			Success: false,
			Message: "User not found",
		})
		return
	}

	c.JSON(200, gin.H{
		"success": true,
		"data":    user,
	})
}
