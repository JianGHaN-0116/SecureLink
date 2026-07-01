package jwt

import (
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"time"

	jwtlib "github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/securelink/server/internal/config"
)

// Manager JWT管理器
type Manager struct {
	config      *config.JWTConfig
	secretKey   []byte
	privateKey  []byte
	publicKey   []byte
}

// NewManager 创建JWT管理器
func NewManager(cfg *config.JWTConfig) (*Manager, error) {
	secretKey := make([]byte, 64)
	if _, err := rand.Read(secretKey); err != nil {
		return nil, fmt.Errorf("failed to generate jwt secret: %w", err)
	}

	return &Manager{
		config:    cfg,
		secretKey: secretKey,
	}, nil
}

// GenerateAccessToken 生成访问令牌
func (m *Manager) GenerateAccessToken(userID, deviceID, role string) (string, time.Time, error) {
	now := time.Now()
	expiresAt := now.Add(m.config.AccessTokenTTL)

	claims := jwtlib.MapClaims{
		"sub":       userID,
		"device_id": deviceID,
		"role":      role,
		"type":      "access",
		"iat":       now.Unix(),
		"exp":       expiresAt.Unix(),
		"iss":       m.config.Issuer,
		"aud":       m.config.Audience,
		"jti":       uuid.New().String(),
	}

	token := jwtlib.NewWithClaims(jwtlib.SigningMethodHS512, claims)
	tokenString, err := token.SignedString(m.secretKey)
	if err != nil {
		return "", time.Time{}, fmt.Errorf("failed to sign access token: %w", err)
	}

	return tokenString, expiresAt, nil
}

// GenerateRefreshToken 生成刷新令牌
func (m *Manager) GenerateRefreshToken(userID, deviceID, role string) (string, time.Time, error) {
	now := time.Now()
	expiresAt := now.Add(m.config.RefreshTokenTTL)

	b := make([]byte, 48)
	if _, err := rand.Read(b); err != nil {
		return "", time.Time{}, fmt.Errorf("failed to generate refresh token: %w", err)
	}
	refreshToken := base64.URLEncoding.EncodeToString(b)

	claims := jwtlib.MapClaims{
		"sub":       userID,
		"device_id": deviceID,
		"role":      role,
		"type":      "refresh",
		"rt":        refreshToken,
		"iat":       now.Unix(),
		"exp":       expiresAt.Unix(),
		"iss":       m.config.Issuer,
		"jti":       uuid.New().String(),
	}

	token := jwtlib.NewWithClaims(jwtlib.SigningMethodHS512, claims)
	tokenString, err := token.SignedString(m.secretKey)
	if err != nil {
		return "", time.Time{}, fmt.Errorf("failed to sign refresh token: %w", err)
	}

	return tokenString, expiresAt, nil
}

// ValidateToken 验证令牌
func (m *Manager) ValidateToken(tokenString string) (*TokenClaims, error) {
	token, err := jwtlib.Parse(tokenString, func(token *jwtlib.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwtlib.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return m.secretKey, nil
	})

	if err != nil {
		return nil, fmt.Errorf("invalid token: %w", err)
	}

	claims, ok := token.Claims.(jwtlib.MapClaims)
	if !ok || !token.Valid {
		return nil, fmt.Errorf("invalid token claims")
	}

	userID, _ := claims["sub"].(string)
	deviceID, _ := claims["device_id"].(string)
	role, _ := claims["role"].(string)
	tokenType, _ := claims["type"].(string)

	return &TokenClaims{
		UserID:   userID,
		DeviceID: deviceID,
		Role:     role,
		Type:     tokenType,
	}, nil
}

// GetSecretKey 获取密钥（用于WebSocket认证）
func (m *Manager) GetSecretKey() []byte {
	return m.secretKey
}

// TokenClaims 令牌声明
type TokenClaims struct {
	UserID   string
	DeviceID string
	Role     string
	Type     string
}
