package mail

import (
	"crypto/tls"
	"fmt"
	"log"
	"mailservice/config"
	"mailservice/internal/template"
	"net/smtp"

	"github.com/jordan-wright/email"
)

type Sender struct {
	config   *config.MailConfig
	template *template.Manager
}

func NewSender(cfg *config.MailConfig, tmplMgr *template.Manager) *Sender {
	return &Sender{
		config:   cfg,
		template: tmplMgr,
	}
}

type SendRequest struct {
	To          []string               `json:"to"`
	Subject     string                 `json:"subject"`
	Template    string                 `json:"template"`
	Data        map[string]interface{} `json:"data"`
	SystemName  string                 `json:"system_name"`
	CC          []string               `json:"cc,omitempty"`
	BCC         []string               `json:"bcc,omitempty"`
	Attachments []string               `json:"attachments,omitempty"`
}

func (s *Sender) Send(req *SendRequest) error {
	// 准备模板数据，包含系统名
	templateData := make(map[string]interface{})
	for k, v := range req.Data {
		templateData[k] = v
	}
	templateData["SystemName"] = req.SystemName

	// 渲染邮件内容
	htmlContent, textContent, err := s.template.Render(req.Template, templateData)
	if err != nil {
		return fmt.Errorf("渲染模板失败: %w", err)
	}

	// 创建邮件
	e := email.NewEmail()
	// 使用 system_name 作为发送者名称，支持多个服务使用同一个邮箱
	e.From = fmt.Sprintf("%s <%s>", req.SystemName, s.config.FromEmail)
	e.To = req.To
	e.Cc = req.CC
	e.Bcc = req.BCC
	e.Subject = req.Subject
	e.HTML = []byte(htmlContent)
	e.Text = []byte(textContent)

	// 添加附件
	for _, attPath := range req.Attachments {
		if _, err := e.AttachFile(attPath); err != nil {
			return fmt.Errorf("添加附件失败: %w", err)
		}
	}

	// 发送邮件
	addr := fmt.Sprintf("%s:%d", s.config.SMTPHost, s.config.SMTPPort)
	auth := smtp.PlainAuth("", s.config.SMTPUsername, s.config.SMTPPassword, s.config.SMTPHost)

	log.Printf("正在连接SMTP服务器: %s", addr)

	// 端口 465 使用 SSL/TLS，其他端口（如587）使用 STARTTLS
	if s.config.SMTPPort == 465 {
		// SSL/TLS 连接（端口465）
		err = e.SendWithTLS(addr, auth, &tls.Config{
			ServerName: s.config.SMTPHost,
		})
	} else {
		// STARTTLS 连接（端口587等）
		err = e.SendWithStartTLS(addr, auth, &tls.Config{
			ServerName: s.config.SMTPHost,
		})
	}

	if err != nil {
		return fmt.Errorf("发送邮件失败: %w", err)
	}

	log.Printf("邮件发送成功: %v", req.To)
	return nil

}
