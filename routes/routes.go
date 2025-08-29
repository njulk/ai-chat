package routes

import (
	"ai-chat-app/config"
	"ai-chat-app/middleware"
	"ai-chat-app/services"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func SetupRoutes(router *gin.Engine, db *gorm.DB, cfg *config.Config) {
	// 初始化服务
	authService := services.NewAuthService(db, cfg)
	chatService := services.NewChatService(db, cfg)
	userService := services.NewUserService(db)

	// API路由组
	api := router.Group("/api/v1")

	// 用户认证路由
	api.POST("/user/register", authService.Register)
	api.POST("/user/login", authService.Login)
	api.POST("/user/logout", middleware.JWTAuth(cfg.JWTSecret), authService.Logout)

	// 需要认证的路由
	authGroup := api.Group("")
	authGroup.Use(middleware.JWTAuth(cfg.JWTSecret))

	// 会话管理路由
	authGroup.POST("/chat/new", chatService.CreateConversation)
	authGroup.GET("/chat/list", chatService.GetConversations)
	authGroup.DELETE("/chat/:id", chatService.DeleteConversation)

	// 对话路由
	authGroup.POST("/chat/:id/message", chatService.SendMessage)
	authGroup.GET("/chat/:id/history", chatService.GetChatHistory)

	// 健康检查
	api.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status":    "OK",
			"timestamp": gin.H{"iso": "2025-08-29T18:00:00+08:00"},
		})
	})
}