package config

import (
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Server   ServerConfig   `yaml:"server"`
	Mail     MailConfig     `yaml:"mail"`
	Security SecurityConfig `yaml:"security"`
}

type ServerConfig struct {
	HTTPPort int `yaml:"http_port"`
}

type MailConfig struct {
	SMTPHost     string `yaml:"smtp_host"`
	SMTPPort     int    `yaml:"smtp_port"`
	SMTPUsername string `yaml:"smtp_username"`
	SMTPPassword string `yaml:"smtp_password"`
	FromEmail    string `yaml:"from_email"`
	FromName     string `yaml:"from_name"`
}

type SecurityConfig struct {
	APIKeys    []string `yaml:"api_keys"`
	JWTSecret  string   `yaml:"jwt_secret"`
	EnableTLS  bool     `yaml:"enable_tls"`
	TLSCert    string   `yaml:"tls_cert"`
	TLSKey     string   `yaml:"tls_key"`
}

var GlobalConfig *Config

// LoadConfig 加载配置文件，支持多种路径查找方式
// 1. 如果path为空，会尝试从环境变量 CONFIG_PATH 读取
// 2. 如果path是绝对路径，直接使用
// 3. 否则尝试多个可能的相对路径
func LoadConfig(path string) (*Config, error) {
	// 如果路径为空，尝试从环境变量读取
	if path == "" {
		path = os.Getenv("CONFIG_PATH")
		if path == "" {
			path = "config/config.yaml" // 默认路径
		}
	}

	// 如果路径是绝对路径，直接使用
	if filepath.IsAbs(path) {
		return loadConfigFile(path)
	}

	// 尝试多个可能的路径
	possiblePaths := []string{
		path,                                    // 原始路径（相对于当前工作目录）
		filepath.Join(".", path),                // 当前目录
		filepath.Join("config", "config.yaml"),  // 项目根目录下的config目录
	}

	// 获取可执行文件所在目录
	if exePath, err := os.Executable(); err == nil {
		exeDir := filepath.Dir(exePath)
		possiblePaths = append(possiblePaths,
			filepath.Join(exeDir, path),
			filepath.Join(exeDir, "config", "config.yaml"),
		)
	}

	// 尝试每个可能的路径
	for _, p := range possiblePaths {
		if config, err := loadConfigFile(p); err == nil {
			return config, nil
		}
	}

	return nil, fmt.Errorf("无法找到配置文件，已尝试以下路径: %v", possiblePaths)
}

// loadConfigFile 从指定路径加载配置文件
func loadConfigFile(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("读取配置文件失败: %w", err)
	}

	var config Config
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("解析配置文件失败: %w", err)
	}

	GlobalConfig = &config
	return &config, nil
}
