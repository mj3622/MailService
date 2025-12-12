package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

// HTTP客户端示例
func main() {
	// 发送验证码邮件
	sendVerificationCode()

	// 发送欢迎邮件
	sendWelcomeEmail()
}

func sendVerificationCode() {
	url := "http://localhost:8080/api/v1/mail/send"
	apiKey := "your-api-key-1"

	payload := map[string]interface{}{
		"to":          []string{"minjer@foxmail.com"},
		"subject":     "验证码",
		"template":    "verification_code",
		"system_name": "我的系统",
		"data": map[string]interface{}{
			"Code":          "123456",
			"ExpireMinutes": "10",
		},
	}

	jsonData, _ := json.Marshal(payload)
	req, _ := http.NewRequest("POST", url, bytes.NewBuffer(jsonData))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-API-Key", apiKey)

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		fmt.Printf("请求失败: %v\n", err)
		return
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	fmt.Printf("响应: %s\n", string(body))
}

func sendWelcomeEmail() {
	url := "http://localhost:8080/api/v1/mail/send"
	apiKey := "your-api-key-1"

	payload := map[string]interface{}{
		"to":          []string{"minjer@foxmail.com"},
		"subject":     "欢迎注册",
		"template":    "welcome",
		"system_name": "我的系统",
		"data": map[string]interface{}{
			"Username":       "张三",
			"ActivationLink": "https://example.com/activate?token=abc123",
		},
	}

	jsonData, _ := json.Marshal(payload)
	req, _ := http.NewRequest("POST", url, bytes.NewBuffer(jsonData))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-API-Key", apiKey)

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		fmt.Printf("请求失败: %v\n", err)
		return
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	fmt.Printf("响应: %s\n", string(body))
}
