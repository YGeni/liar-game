package logic

import (
	"time"

	"backend/internal/config"

	"github.com/golang-jwt/jwt/v4"
)

// signJwtToken 使用配置中的密钥签发 HS256 JWT，claims 包含 uid/nickname/role
func signJwtToken(c config.Config, uid, nickname, role string) (string, error) {
	now := time.Now().Unix()
	claims := jwt.MapClaims{
		"uid":      uid,
		"nickname": nickname,
		"role":     role,
		"iat":      now,
		"exp":      now + c.Auth.AccessExpire,
	}

	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).
		SignedString([]byte(c.Auth.AccessSecret))
}
