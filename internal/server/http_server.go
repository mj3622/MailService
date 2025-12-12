package server

import (
	"fmt"
	"log"
	"mailservice/config"
	"mailservice/internal/auth"
	"mailservice/internal/mail"
	"net/http"

	"github.com/gin-gonic/gin"
)

type HTTPServer struct {
	mailSender *mail.Sender
	auth       *auth.APIKeyAuth
}

func NewHTTPServer(mailSender *mail.Sender, auth *auth.APIKeyAuth) *HTTPServer {
	return &HTTPServer{
		mailSender: mailSender,
		auth:       auth,
	}
}

type SendMailRequest struct {
	To          []string               `json:"to" binding:"required"`
	Subject     string                 `json:"subject" binding:"required"`
	Template    string                 `json:"template" binding:"required"`
	Data        map[string]interface{} `json:"data" binding:"required"`
	SystemName  string                 `json:"system_name" binding:"required"`
	CC          []string               `json:"cc,omitempty"`
	BCC         []string               `json:"bcc,omitempty"`
	Attachments []string               `json:"attachments,omitempty"`
}

func (s *HTTPServer) sendMail(c *gin.Context) {
	var req SendMailRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的请求参数: " + err.Error()})
		return
	}

	mailReq := &mail.SendRequest{
		To:          req.To,
		Subject:     req.Subject,
		Template:    req.Template,
		Data:        req.Data,
		SystemName:  req.SystemName,
		CC:          req.CC,
		BCC:         req.BCC,
		Attachments: req.Attachments,
	}

	if err := s.mailSender.Send(mailReq); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "发送邮件失败: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "邮件发送成功",
	})
}

func (s *HTTPServer) healthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":  "healthy",
		"service": "mail-service",
	})
}

func (s *HTTPServer) Start(cfg *config.ServerConfig) error {
	router := gin.Default()

	// 健康检查（不需要认证）
	router.GET("/health", s.healthCheck)

	// API路由组（需要认证）
	api := router.Group("/api/v1")
	api.Use(s.auth.HTTPMiddleware())
	{
		api.POST("/mail/send", s.sendMail)
	}

	addr := fmt.Sprintf(":%d", cfg.HTTPPort)
	log.Printf("HTTP服务器监听地址: http://localhost%s", addr)
	
	return router.Run(addr)
}
