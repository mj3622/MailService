package auth

import (
	"fmt"
	"log"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

type APIKeyAuth struct {
	apiKeys map[string]bool
}

func NewAPIKeyAuth(apiKeys []string) *APIKeyAuth {
	keyMap := make(map[string]bool)
	for _, key := range apiKeys {
		// 清理 API Key（去除首尾空格和换行符）
		cleanedKey := strings.TrimSpace(key)
		if cleanedKey != "" {
			keyMap[cleanedKey] = true
			log.Printf("[API Key 初始化] 加载 API Key: %s (长度: %d)", maskAPIKey(cleanedKey), len(cleanedKey))
		}
	}
	log.Printf("[API Key 初始化] 共加载 %d 个 API Key", len(keyMap))
	return &APIKeyAuth{apiKeys: keyMap}
}

func (a *APIKeyAuth) ValidateAPIKey(apiKey string) bool {
	return a.apiKeys[apiKey]
}

// maskAPIKey 掩码 API Key，只显示前后几位（用于日志）
func maskAPIKey(key string) string {
	if len(key) <= 8 {
		return "****"
	}
	return fmt.Sprintf("%s...%s", key[:4], key[len(key)-4:])
}

// getMaskedAPIKeys 获取所有掩码后的 API Keys（用于日志）
func (a *APIKeyAuth) getMaskedAPIKeys() []string {
	masked := make([]string, 0, len(a.apiKeys))
	for key := range a.apiKeys {
		masked = append(masked, maskAPIKey(key))
	}
	return masked
}

// getFullAPIKeys 获取所有完整的 API Keys（用于调试）
func (a *APIKeyAuth) getFullAPIKeys() []string {
	keys := make([]string, 0, len(a.apiKeys))
	for key := range a.apiKeys {
		keys = append(keys, fmt.Sprintf("%q", key))
	}
	return keys
}

// getAPIKeysBytes 获取所有 API Keys 的字节表示（用于调试）
func (a *APIKeyAuth) getAPIKeysBytes() []string {
	result := make([]string, 0, len(a.apiKeys))
	for key := range a.apiKeys {
		result = append(result, fmt.Sprintf("%q: %v", key, []byte(key)))
	}
	return result
}

// HTTP中间件：验证API Key
func (a *APIKeyAuth) HTTPMiddleware() func(c *gin.Context) {
	return func(c *gin.Context) {
		apiKey := c.GetHeader("X-API-Key")
		if apiKey == "" {
			apiKey = c.Query("api_key")
		}

		// 清理 API Key（去除首尾空格和换行符）
		apiKey = strings.TrimSpace(apiKey)

		// 打印接收到的 API Key（用于调试）
		if apiKey != "" {
			log.Printf("[API Key 验证] 接收到的 API Key (掩码): %s", maskAPIKey(apiKey))
			log.Printf("[API Key 验证] 接收到的 API Key (完整): %q (长度: %d)", apiKey, len(apiKey))
			log.Printf("[API Key 验证] 接收到的 API Key (字节): %v", []byte(apiKey))
		} else {
			log.Printf("[API Key 验证] 未接收到 API Key")
		}

		// 打印仓库中的所有 API Key（用于调试）
		log.Printf("[API Key 验证] 仓库中的 API Keys (掩码): %v", a.getMaskedAPIKeys())
		log.Printf("[API Key 验证] 仓库中的 API Keys (完整): %v", a.getFullAPIKeys())
		log.Printf("[API Key 验证] 仓库中的 API Keys (字节): %v", a.getAPIKeysBytes())

		if apiKey == "" || !a.ValidateAPIKey(apiKey) {
			log.Printf("[API Key 验证] 验证失败")
			// 详细对比每个存储的 API Key
			if apiKey != "" {
				for storedKey := range a.apiKeys {
					cleanedStoredKey := strings.TrimSpace(storedKey)
					if cleanedStoredKey == apiKey {
						log.Printf("[API Key 验证] 发现匹配（去除空格后）")
						c.Next()
						return
					}
					// 显示差异位置
					if len(apiKey) == len(cleanedStoredKey) {
						diffs := []int{}
						for i := 0; i < len(apiKey) && i < len(cleanedStoredKey); i++ {
							if apiKey[i] != cleanedStoredKey[i] {
								diffs = append(diffs, i)
							}
						}
						if len(diffs) > 0 {
							log.Printf("[API Key 验证] 差异位置: %v (前10个差异位置)", diffs[:min(10, len(diffs))])
							log.Printf("[API Key 验证] 接收到的字符: %q", apiKey[min(diffs[0], len(apiKey)-1):min(diffs[0]+10, len(apiKey))])
							log.Printf("[API Key 验证] 仓库中的字符: %q", cleanedStoredKey[min(diffs[0], len(cleanedStoredKey)-1):min(diffs[0]+10, len(cleanedStoredKey))])
						}
					} else {
						log.Printf("[API Key 验证] 长度不匹配: 接收到的长度=%d, 仓库中的长度=%d", len(apiKey), len(cleanedStoredKey))
					}
				}
			}
			c.JSON(401, gin.H{"error": "未授权: 无效的API Key"})
			c.Abort()
			return
		}

		log.Printf("[API Key 验证] 验证成功")
		c.Next()
	}
}

// JWT认证（可选）
type JWTClaims struct {
	SystemName string `json:"system_name"`
	jwt.RegisteredClaims
}

func ValidateJWT(tokenString, secret string) (*JWTClaims, error) {
	claims := &JWTClaims{}
	token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
		return []byte(secret), nil
	})

	if err != nil {
		return nil, err
	}

	if !token.Valid {
		return nil, jwt.ErrSignatureInvalid
	}

	return claims, nil
}

// min 辅助函数
func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
