// web-gin-service/utils/jwt.go
package utils

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// 实际生产中应从配置读取，这里为了大作业方便暂时写死
var jwtSecret = []byte("your_super_secret_key_change_in_prod")

// MyCustomClaims 自定义 JWT 载荷内容
type MyCustomClaims struct {
	UserID int64  `json:"user_id"`
	Role   string `json:"role"`
	jwt.RegisteredClaims
}

// GenerateToken 签发 JWT 令牌
func GenerateToken(userID int64, role string) (string, error) {
	// 设置 2 小时过期，符合 PRD 要求
	expirationTime := time.Now().Add(2 * time.Hour)

	claims := MyCustomClaims{
		UserID: userID,
		Role:   role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expirationTime),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			Issuer:    "recruitment-gateway",
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(jwtSecret)
}

// ParseToken 解析并校验 JWT 令牌
func ParseToken(tokenString string) (*MyCustomClaims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &MyCustomClaims{}, func(token *jwt.Token) (interface{}, error) {
		return jwtSecret, nil // 使用同样的密钥解密
	})

	if err != nil {
		return nil, err
	}

	// 校验 token 是否有效，并且提取载荷
	if claims, ok := token.Claims.(*MyCustomClaims); ok && token.Valid {
		return claims, nil
	}

	return nil, errors.New("invalid token")
}
