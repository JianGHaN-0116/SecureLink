package auth

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/securelink/server/internal/config"
	"github.com/securelink/server/internal/domain"
	"github.com/securelink/server/internal/infrastructure/hash"
	"github.com/securelink/server/internal/infrastructure/jwt"
	"github.com/securelink/server/internal/infrastructure/redis"
	"github.com/securelink/server/internal/pkg"
)

// Service 认证服务
type Service struct {
	db      *sql.DB
	redis   *redis.Client
	jwt     *jwt.Manager
	hasher  *hash.Hasher
	config  *config.Config
}

// NewService 创建认证服务
func NewService(db *sql.DB, redis *redis.Client, jwtMgr *jwt.Manager, hasher *hash.Hasher, cfg *config.Config) *Service {
	return &Service{
		db:     db,
		redis:  redis,
		jwt:    jwtMgr,
		hasher: hasher,
		config: cfg,
	}
}

// RegisterRequest 注册请求
type RegisterRequest struct {
	Username  string `json:"username" binding:"required,min=3,max=64"`
	Email     string `json:"email" binding:"required,email,max=256"`
	Password  string `json:"password" binding:"required,min=8,max=128"`
	PublicKey string `json:"public_key" binding:"required"`
	SignKey   string `json:"sign_key" binding:"required"`
}

// RegisterResponse 注册响应
type RegisterResponse struct {
	User       domain.User   `json:"user"`
	TokenPair  domain.TokenPair `json:"token_pair"`
}

// Register 用户注册
func (s *Service) Register(ctx context.Context, req *RegisterRequest, ip, userAgent string) (*RegisterResponse, error) {
	// 检查用户名是否存在
	var exists bool
	err := s.db.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM users WHERE username = $1)", req.Username).Scan(&exists)
	if err != nil {
		return nil, pkg.NewAppError(pkg.ErrCodeDatabaseError, "database error", err)
	}
	if exists {
		return nil, pkg.NewAppError(pkg.ErrCodeUserExists, "username already exists", nil)
	}

	// 检查邮箱是否存在
	err = s.db.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM users WHERE email = $1)", req.Email).Scan(&exists)
	if err != nil {
		return nil, pkg.NewAppError(pkg.ErrCodeDatabaseError, "database error", err)
	}
	if exists {
		return nil, pkg.NewAppError(pkg.ErrCodeUserExists, "email already exists", nil)
	}

	// 哈希密码
	passwordHash, salt, err := s.hasher.HashPassword(req.Password)
	if err != nil {
		return nil, pkg.NewAppError(pkg.ErrCodeInternalError, "failed to hash password", err)
	}

	// 创建用户
	userID := uuid.New()
	now := time.Now()

	_, err = s.db.ExecContext(ctx, `
		INSERT INTO users (id, username, email, password_hash, salt, public_key, sign_key, role, status, created_at, updated_at, last_login_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
	`, userID, req.Username, req.Email, passwordHash, salt, req.PublicKey, req.SignKey, string(domain.RoleUser), string(domain.StatusActive), now, now, now)

	if err != nil {
		return nil, pkg.NewAppError(pkg.ErrCodeDatabaseError, "failed to create user", err)
	}

	// 创建设备
	device := &domain.Device{
		ID:          uuid.New(),
		UserID:      userID,
		DeviceName:  "Web Browser",
		DeviceType:  "browser",
		Fingerprint: generateFingerprint(userID.String(), userAgent),
		UserAgent:   userAgent,
		IPAddress:   ip,
		IsTrusted:   true,
		LastSeenAt:  now,
		CreatedAt:   now,
	}

	_, err = s.db.ExecContext(ctx, `
		INSERT INTO devices (id, user_id, device_name, device_type, fingerprint, user_agent, ip_address, is_trusted, last_seen_at, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
	`, device.ID, device.UserID, device.DeviceName, device.DeviceType, device.Fingerprint, device.UserAgent, device.IPAddress, device.IsTrusted, device.LastSeenAt, device.CreatedAt)

	if err != nil {
		return nil, pkg.NewAppError(pkg.ErrCodeDatabaseError, "failed to create device", err)
	}

	// 生成TokenPair
	tokenPair, err := s.generateTokenPair(userID.String(), device.ID.String(), string(domain.RoleUser))
	if err != nil {
		return nil, err
	}

	// 保存Session
	_, err = s.db.ExecContext(ctx, `
		INSERT INTO sessions (id, user_id, device_id, access_token, refresh_token, expires_at, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`, uuid.New(), userID, device.ID, tokenPair.AccessToken, tokenPair.RefreshToken, time.Now().Add(s.config.JWT.RefreshTokenTTL), now)

	if err != nil {
		return nil, pkg.NewAppError(pkg.ErrCodeDatabaseError, "failed to create session", err)
	}

	user := domain.User{
		ID:        userID,
		Username:  req.Username,
		Email:     req.Email,
		PublicKey: req.PublicKey,
		SignKey:   req.SignKey,
		Role:      string(domain.RoleUser),
		Status:    string(domain.StatusActive),
		CreatedAt: now,
		UpdatedAt: now,
	}

	return &RegisterResponse{
		User:      user,
		TokenPair: *tokenPair,
	}, nil
}

// LoginRequest 登录请求
type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// LoginResponse 登录响应
type LoginResponse struct {
	User      domain.User      `json:"user"`
	TokenPair domain.TokenPair `json:"token_pair"`
}

// Login 用户登录
func (s *Service) Login(ctx context.Context, req *LoginRequest, ip, userAgent string) (*LoginResponse, error) {
	var user domain.User
	err := s.db.QueryRowContext(ctx, `
		SELECT id, username, email, password_hash, salt, public_key, sign_key, role, status, created_at, updated_at, COALESCE(last_login_at, NOW())
		FROM users WHERE username = $1
	`, req.Username).Scan(&user.ID, &user.Username, &user.Email, &user.PasswordHash, &user.Salt,
		&user.PublicKey, &user.SignKey, &user.Role, &user.Status, &user.CreatedAt, &user.UpdatedAt, &user.LastLoginAt)

	if err == sql.ErrNoRows {
		return nil, pkg.NewAppError(pkg.ErrCodeUnauthorized, "invalid username or password", nil)
	}
	if err != nil {
		return nil, pkg.NewAppError(pkg.ErrCodeDatabaseError, "database error", err)
	}

	// 检查账户状态
	if user.Status == string(domain.StatusDisabled) {
		return nil, pkg.NewAppError(pkg.ErrCodeForbidden, "account is disabled", nil)
	}
	if user.Status == string(domain.StatusLocked) {
		return nil, pkg.NewAppError(pkg.ErrCodeForbidden, "account is locked", nil)
	}

	// 验证密码
	if !s.hasher.VerifyPassword(req.Password, user.PasswordHash, user.Salt) {
		return nil, pkg.NewAppError(pkg.ErrCodeUnauthorized, "invalid username or password", nil)
	}

	// 创建或更新设备
	device := &domain.Device{
		ID:          uuid.New(),
		UserID:      user.ID,
		DeviceName:  "Web Browser",
		DeviceType:  "browser",
		Fingerprint: generateFingerprint(user.ID.String(), userAgent),
		UserAgent:   userAgent,
		IPAddress:   ip,
		IsTrusted:   false,
		LastSeenAt:  time.Now(),
		CreatedAt:   time.Now(),
	}

	_, err = s.db.ExecContext(ctx, `
		INSERT INTO devices (id, user_id, device_name, device_type, fingerprint, user_agent, ip_address, is_trusted, last_seen_at, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		ON CONFLICT DO NOTHING
	`, device.ID, device.UserID, device.DeviceName, device.DeviceType, device.Fingerprint, device.UserAgent, device.IPAddress, device.IsTrusted, device.LastSeenAt, device.CreatedAt)

	if err != nil {
		return nil, pkg.NewAppError(pkg.ErrCodeDatabaseError, "failed to create device", err)
	}

	// 生成TokenPair
	tokenPair, err := s.generateTokenPair(user.ID.String(), device.ID.String(), user.Role)
	if err != nil {
		return nil, err
	}

	// 保存Session
	_, err = s.db.ExecContext(ctx, `
		INSERT INTO sessions (id, user_id, device_id, access_token, refresh_token, expires_at, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`, uuid.New(), user.ID, device.ID, tokenPair.AccessToken, tokenPair.RefreshToken, time.Now().Add(s.config.JWT.RefreshTokenTTL), time.Now())

	if err != nil {
		return nil, pkg.NewAppError(pkg.ErrCodeDatabaseError, "failed to create session", err)
	}

	// 更新最后登录时间
	_, _ = s.db.ExecContext(ctx, "UPDATE users SET last_login_at = NOW() WHERE id = $1", user.ID)

	// 清除密码哈希
	user.PasswordHash = ""
	user.Salt = ""

	return &LoginResponse{
		User:      user,
		TokenPair: *tokenPair,
	}, nil
}

// RefreshToken 刷新Token
func (s *Service) RefreshToken(ctx context.Context, refreshToken string) (*domain.TokenPair, error) {
	claims, err := s.jwt.ValidateToken(refreshToken)
	if err != nil {
		return nil, pkg.NewAppError(pkg.ErrCodeInvalidToken, "invalid refresh token", err)
	}

	if claims.Type != "refresh" {
		return nil, pkg.NewAppError(pkg.ErrCodeInvalidToken, "invalid token type", nil)
	}

	// 检查会话是否存在
	var sessionExists bool
	err = s.db.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM sessions WHERE refresh_token = $1 AND revoked_at IS NULL)", refreshToken).Scan(&sessionExists)
	if err != nil || !sessionExists {
		return nil, pkg.NewAppError(pkg.ErrCodeInvalidToken, "session not found or revoked", nil)
	}

	// 撤销旧会话
	_, _ = s.db.ExecContext(ctx, "UPDATE sessions SET revoked_at = NOW() WHERE refresh_token = $1", refreshToken)

	// 生成新TokenPair
	tokenPair, err := s.generateTokenPair(claims.UserID, claims.DeviceID, claims.Role)
	if err != nil {
		return nil, err
	}

	// 保存新会话
	userID, _ := uuid.Parse(claims.UserID)
	deviceID, _ := uuid.Parse(claims.DeviceID)
	_, err = s.db.ExecContext(ctx, `
		INSERT INTO sessions (id, user_id, device_id, access_token, refresh_token, expires_at, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`, uuid.New(), userID, deviceID, tokenPair.AccessToken, tokenPair.RefreshToken, time.Now().Add(s.config.JWT.RefreshTokenTTL), time.Now())

	if err != nil {
		return nil, pkg.NewAppError(pkg.ErrCodeDatabaseError, "failed to create session", err)
	}

	return tokenPair, nil
}

// Logout 登出
func (s *Service) Logout(ctx context.Context, userID string, accessToken string) error {
	uid, err := uuid.Parse(userID)
	if err != nil {
		return pkg.NewAppError(pkg.ErrCodeInvalidInput, "invalid user id", err)
	}

	_, err = s.db.ExecContext(ctx, "UPDATE sessions SET revoked_at = NOW() WHERE user_id = $1 AND access_token = $2", uid, accessToken)
	if err != nil {
		return pkg.NewAppError(pkg.ErrCodeDatabaseError, "failed to revoke session", err)
	}

	return nil
}

// ValidateAccessToken 验证访问令牌
func (s *Service) ValidateAccessToken(tokenString string) (*jwt.TokenClaims, error) {
	claims, err := s.jwt.ValidateToken(tokenString)
	if err != nil {
		return nil, err
	}
	if claims.Type != "access" {
		return nil, pkg.NewAppError(pkg.ErrCodeInvalidToken, "invalid token type", nil)
	}
	return claims, nil
}

func (s *Service) generateTokenPair(userID, deviceID, role string) (*domain.TokenPair, error) {
	accessToken, _, err := s.jwt.GenerateAccessToken(userID, deviceID, role)
	if err != nil {
		return nil, pkg.NewAppError(pkg.ErrCodeInternalError, "failed to generate access token", err)
	}

	refreshToken, _, err := s.jwt.GenerateRefreshToken(userID, deviceID, role)
	if err != nil {
		return nil, pkg.NewAppError(pkg.ErrCodeInternalError, "failed to generate refresh token", err)
	}

	return &domain.TokenPair{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		TokenType:    "Bearer",
		ExpiresIn:    int64(s.config.JWT.AccessTokenTTL.Seconds()),
	}, nil
}

func generateFingerprint(userID, userAgent string) string {
	return fmt.Sprintf("%s:%s:%d", userID, userAgent, time.Now().UnixNano())
}
