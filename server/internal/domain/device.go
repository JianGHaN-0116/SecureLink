package domain

import (
	"time"

	"github.com/google/uuid"
)

// Device 设备实体
type Device struct {
	ID           uuid.UUID `json:"id" db:"id"`
	UserID       uuid.UUID `json:"user_id" db:"user_id"`
	DeviceName   string    `json:"device_name" db:"device_name"`
	DeviceType   string    `json:"device_type" db:"device_type"`
	Fingerprint  string    `json:"fingerprint" db:"fingerprint"`
	UserAgent    string    `json:"user_agent" db:"user_agent"`
	IPAddress    string    `json:"ip_address" db:"ip_address"`
	IsTrusted    bool      `json:"is_trusted" db:"is_trusted"`
	LastSeenAt   time.Time `json:"last_seen_at" db:"last_seen_at"`
	CreatedAt    time.Time `json:"created_at" db:"created_at"`
}

// Session 会话实体
type Session struct {
	ID           uuid.UUID `json:"id" db:"id"`
	UserID       uuid.UUID `json:"user_id" db:"user_id"`
	DeviceID     uuid.UUID `json:"device_id" db:"device_id"`
	AccessToken  string    `json:"access_token" db:"access_token"`
	RefreshToken string    `json:"refresh_token" db:"refresh_token"`
	ExpiresAt    time.Time `json:"expires_at" db:"expires_at"`
	CreatedAt    time.Time `json:"created_at" db:"created_at"`
	RevokedAt    *time.Time `json:"revoked_at,omitempty" db:"revoked_at"`
}

// TokenPair JWT双Token
type TokenPair struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	TokenType    string `json:"token_type"`
	ExpiresIn    int64  `json:"expires_in"`
}

// TokenClaims JWT Claims
type TokenClaims struct {
	UserID   string `json:"user_id"`
	DeviceID string `json:"device_id"`
	Role     string `json:"role"`
	Type     string `json:"type"` // access or refresh
}
