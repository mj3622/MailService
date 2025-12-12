package main

import (
	"flag"
	"log"
	"mailservice/config"
	"mailservice/internal/auth"
	"mailservice/internal/mail"
	"mailservice/internal/server"
	"mailservice/internal/template"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	// 支持命令行参数指定配置文件路径
	configPath := flag.String("config", "config/config.yaml", "配置文件路径")
	flag.Parse()

	// 加载配置
	cfg, err := config.LoadConfig(*configPath)
	if err != nil {
		log.Fatalf("加载配置失败: %v", err)
	}

	// 初始化模板管理器
	templateMgr, err := template.NewManager("templates")
	if err != nil {
		log.Fatalf("初始化模板管理器失败: %v", err)
	}

	// 初始化邮件发送器
	mailSender := mail.NewSender(&cfg.Mail, templateMgr)

	// 初始化认证
	apiKeyAuth := auth.NewAPIKeyAuth(cfg.Security.APIKeys)

	// 启动HTTP服务器
	httpServer := server.NewHTTPServer(mailSender, apiKeyAuth)
	go func() {
		if err := httpServer.Start(&cfg.Server); err != nil {
			log.Fatalf("HTTP服务器启动失败: %v", err)
		}
	}()

	log.Printf("邮件服务已启动，监听端口: %d", cfg.Server.HTTPPort)
	log.Println("按 Ctrl+C 停止服务")

	// 等待中断信号
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)
	<-sigChan

	log.Println("正在关闭服务器...")
}

