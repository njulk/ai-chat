package services

import (
	"ai-chat-app/config"
	"ai-chat-app/models"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type ChatService struct {
	db  *gorm.DB
	cfg *config.Config
}

func NewChatService(db *gorm.DB, cfg *config.Config) *ChatService {
	return &ChatService{db: db, cfg: cfg}
}

func (s *ChatService) CreateConversation(c *gin.Context) {
	userID := c.GetUint("userID")
	var req models.CreateConversationRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, models.ErrorResponse{
			Success: false,
			Message: "Invalid request format",
		})
		return
	}

	title := req.Title
	if title == "" {
		title = "新会话"
	}

	conversation := models.Conversation{
		UserID: userID,
		Title:  title,
	}

	if err := s.db.Create(&conversation).Error; err != nil {
		c.JSON(500, models.ErrorResponse{
			Success: false,
			Message: "Failed to create conversation",
		})
		return
	}

	c.JSON(200, gin.H{
		"success":         true,
		"conversation_id": conversation.ID,
	})
}

func (s *ChatService) GetConversations(c *gin.Context) {
	userID := c.GetUint("userID")

	var conversations []models.Conversation
	if err := s.db.Where("user_id = ?", userID).
		Order("updated_at DESC").
		Find(&conversations).Error; err != nil {
		c.JSON(500, models.ErrorResponse{
			Success: false,
			Message: "Failed to fetch conversations",
		})
		return
	}

	c.JSON(200, gin.H{
		"success": true,
		"data":    conversations,
	})
}

func (s *ChatService) DeleteConversation(c *gin.Context) {
	userID := c.GetUint("userID")
	conversationID := c.Param("id")

	// 先检查会话是否存在且属于该用户
	var conversation models.Conversation
	if err := s.db.Where("id = ? AND user_id = ?", conversationID, userID).
		First(&conversation).Error; err != nil {
		c.JSON(404, models.ErrorResponse{
			Success: false,
			Message: "Conversation not found",
		})
		return
	}

	// 删除会话及其所有消息
	tx := s.db.Begin()
	if err := tx.Where("conversation_id = ?", conversationID).Delete(&models.Message{}).Error; err != nil {
		tx.Rollback()
		c.JSON(500, models.ErrorResponse{
			Success: false,
			Message: "Failed to delete messages",
		})
		return
	}

	if err := tx.Delete(&conversation).Error; err != nil {
		tx.Rollback()
		c.JSON(500, models.ErrorResponse{
			Success: false,
			Message: "Failed to delete conversation",
		})
		return
	}

	tx.Commit()
	c.JSON(200, gin.H{
		"success": true,
		"message": "Conversation deleted successfully",
	})
}

func (s *ChatService) SendMessage(c *gin.Context) {
	userID := c.GetUint("userID")
	conversationID := c.Param("id")

	var req models.SendMessageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, models.ErrorResponse{
			Success: false,
			Message: "Invalid request format",
		})
		return
	}

	// 验证会话属于该用户
	var conversation models.Conversation
	if err := s.db.Where("id = ? AND user_id = ?", conversationID, userID).
		First(&conversation).Error; err != nil {
		c.JSON(404, models.ErrorResponse{
			Success: false,
			Message: "Conversation not found",
		})
		return
	}

	// 保存用户消息
	userMessage := models.Message{
		ConversationID: conversation.ID,
		Role:           "user",
		Content:        req.Message,
	}
	if err := s.db.Create(&userMessage).Error; err != nil {
		c.JSON(500, models.ErrorResponse{
			Success: false,
			Message: "Failed to save message",
		})
		return
	}

	// 获取对话历史
	var messages []models.Message
	if err := s.db.Where("conversation_id = ?", conversationID).
		Order("created_at ASC").
		Find(&messages).Error; err != nil {
		c.JSON(500, models.ErrorResponse{
			Success: false,
			Message: "Failed to fetch chat history",
		})
		return
	}

	// 调用元宝AI接口
	aiResponse, err := s.callYuanBaoAI(messages, req.Message)
	if err != nil {
		c.JSON(500, models.ErrorResponse{
			Success: false,
			Message: "AI service unavailable",
		})
		return
	}

	// 保存AI回复
	aiMessage := models.Message{
		ConversationID: conversation.ID,
		Role:           "assistant",
		Content:        aiResponse,
	}
	if err := s.db.Create(&aiMessage).Error; err != nil {
		c.JSON(500, models.ErrorResponse{
			Success: false,
			Message: "Failed to save AI response",
		})
		return
	}

	// 更新会话更新时间
	s.db.Model(&conversation).Update("updated_at", time.Now())

	c.JSON(200, models.AIResponse{
		Response: aiResponse,
	})
}

func (s *ChatService) GetChatHistory(c *gin.Context) {
	userID := c.GetUint("userID")
	conversationID := c.Param("id")

	// 验证会话属于该用户
	var conversation models.Conversation
	if err := s.db.Where("id = ? AND user_id = ?", conversationID, userID).
		First(&conversation).Error; err != nil {
		c.JSON(404, models.ErrorResponse{
			Success: false,
			Message: "Conversation not found",
		})
		return
	}

	var messages []models.Message
	if err := s.db.Where("conversation_id = ?", conversationID).
		Order("created_at ASC").
		Find(&messages).Error; err != nil {
		c.JSON(500, models.ErrorResponse{
			Success: false,
			Message: "Failed to fetch chat history",
		})
		return
	}

	c.JSON(200, gin.H{
		"success": true,
		"data":    messages,
	})
}

func (s *ChatService) callYuanBaoAI(messages []models.Message, currentMessage string) (string, error) {
	// 构建请求消息格式
	var chatMessages []map[string]string
	for _, msg := range messages {
		chatMessages = append(chatMessages, map[string]string{
			"role":    msg.Role,
			"content": msg.Content,
		})
	}
	chatMessages = append(chatMessages, map[string]string{
		"role":    "user",
		"content": currentMessage,
	})

	// 构建请求体
	requestBody := map[string]interface{}{
		"model":       "yuanbao-chat",
		"messages":    chatMessages,
		"temperature": 0.7,
		"max_tokens":  1000,
	}

	jsonData, err := json.Marshal(requestBody)
	if err != nil {
		return "", err
	}

	// 创建HTTP请求
	req, err := http.NewRequest("POST", s.cfg.YuanBaoBaseURL+"/chat/completions", strings.NewReader(string(jsonData)))
	if err != nil {
		return "", err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+s.cfg.YuanBaoAPIKey)

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("AI API returned status: %d", resp.StatusCode)
	}

	// 解析响应
	var response struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
		return "", err
	}

	if len(response.Choices) == 0 {
		return "", fmt.Errorf("no response from AI")
	}

	return response.Choices[0].Message.Content, nil
}
