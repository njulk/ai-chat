package main

import (
	"ai-chat-app/config"
	"ai-chat-app/database"
	"ai-chat-app/routes"
	"log"

	"github.com/gin-gonic/gin"
)

func main() {
	// 加载配置
	cfg := config.LoadConfig()

	// 初始化数据库
	db, err := database.InitDB(cfg)
	if err != nil {
		log.Fatal("Failed to initialize database:", err)
	}

	// 创建Gin实例
	router := gin.Default()

	// 设置路由
	routes.SetupRoutes(router, db, cfg)

	// 启动服务器
	log.Printf("Server starting on port %s", cfg.ServerPort)
	if err := router.Run(":" + cfg.ServerPort); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}