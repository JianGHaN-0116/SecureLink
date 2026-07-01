package user

import (
	"context"
	"database/sql"
	"time"

	"github.com/google/uuid"
	"github.com/securelink/server/internal/domain"
	"github.com/securelink/server/internal/pkg"
)

// Service 用户服务
type Service struct {
	db *sql.DB
}

// NewService 创建用户服务
func NewService(db *sql.DB) *Service {
	return &Service{db: db}
}

// GetByID 根据ID获取用户
func (s *Service) GetByID(ctx context.Context, id uuid.UUID) (*domain.User, error) {
	var user domain.User
	err := s.db.QueryRowContext(ctx, `
		SELECT id, username, email, public_key, sign_key, role, status, created_at, updated_at, COALESCE(last_login_at, created_at)
		FROM users WHERE id = $1
	`, id).Scan(&user.ID, &user.Username, &user.Email, &user.PublicKey, &user.SignKey,
		&user.Role, &user.Status, &user.CreatedAt, &user.UpdatedAt, &user.LastLoginAt)

	if err == sql.ErrNoRows {
		return nil, pkg.NewAppError(pkg.ErrCodeNotFound, "user not found", nil)
	}
	if err != nil {
		return nil, pkg.NewAppError(pkg.ErrCodeDatabaseError, "database error", err)
	}

	return &user, nil
}

// GetByUsername 根据用户名获取用户
func (s *Service) GetByUsername(ctx context.Context, username string) (*domain.User, error) {
	var user domain.User
	err := s.db.QueryRowContext(ctx, `
		SELECT id, username, email, public_key, sign_key, role, status, created_at, updated_at, COALESCE(last_login_at, created_at)
		FROM users WHERE username = $1
	`, username).Scan(&user.ID, &user.Username, &user.Email, &user.PublicKey, &user.SignKey,
		&user.Role, &user.Status, &user.CreatedAt, &user.UpdatedAt, &user.LastLoginAt)

	if err == sql.ErrNoRows {
		return nil, pkg.NewAppError(pkg.ErrCodeNotFound, "user not found", nil)
	}
	if err != nil {
		return nil, pkg.NewAppError(pkg.ErrCodeDatabaseError, "database error", err)
	}

	return &user, nil
}

// SearchUsers 搜索用户
func (s *Service) SearchUsers(ctx context.Context, query string, limit, offset int) ([]domain.User, int64, error) {
	var total int64
	err := s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM users WHERE username ILIKE $1 OR email ILIKE $1", "%"+query+"%").Scan(&total)
	if err != nil {
		return nil, 0, pkg.NewAppError(pkg.ErrCodeDatabaseError, "database error", err)
	}

	rows, err := s.db.QueryContext(ctx, `
		SELECT id, username, email, public_key, sign_key, role, status, created_at, updated_at, COALESCE(last_login_at, created_at)
		FROM users WHERE username ILIKE $1 OR email ILIKE $1
		ORDER BY username LIMIT $2 OFFSET $3
	`, "%"+query+"%", limit, offset)
	if err != nil {
		return nil, 0, pkg.NewAppError(pkg.ErrCodeDatabaseError, "database error", err)
	}
	defer rows.Close()

	var users []domain.User
	for rows.Next() {
		var u domain.User
		if err := rows.Scan(&u.ID, &u.Username, &u.Email, &u.PublicKey, &u.SignKey,
			&u.Role, &u.Status, &u.CreatedAt, &u.UpdatedAt, &u.LastLoginAt); err != nil {
			return nil, 0, pkg.NewAppError(pkg.ErrCodeDatabaseError, "database error", err)
		}
		users = append(users, u)
	}

	return users, total, nil
}

// UpdatePublicKey 更新公钥
func (s *Service) UpdatePublicKey(ctx context.Context, userID uuid.UUID, publicKey, signKey string) error {
	_, err := s.db.ExecContext(ctx, `
		UPDATE users SET public_key = $2, sign_key = $3, updated_at = $4 WHERE id = $1
	`, userID, publicKey, signKey, time.Now())
	if err != nil {
		return pkg.NewAppError(pkg.ErrCodeDatabaseError, "failed to update public key", err)
	}
	return nil
}

// GetDevices 获取用户设备列表
func (s *Service) GetDevices(ctx context.Context, userID uuid.UUID) ([]domain.Device, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, user_id, device_name, device_type, fingerprint, user_agent, ip_address, is_trusted, last_seen_at, created_at
		FROM devices WHERE user_id = $1 ORDER BY last_seen_at DESC
	`, userID)
	if err != nil {
		return nil, pkg.NewAppError(pkg.ErrCodeDatabaseError, "database error", err)
	}
	defer rows.Close()

	var devices []domain.Device
	for rows.Next() {
		var d domain.Device
		if err := rows.Scan(&d.ID, &d.UserID, &d.DeviceName, &d.DeviceType, &d.Fingerprint,
			&d.UserAgent, &d.IPAddress, &d.IsTrusted, &d.LastSeenAt, &d.CreatedAt); err != nil {
			return nil, pkg.NewAppError(pkg.ErrCodeDatabaseError, "database error", err)
		}
		devices = append(devices, d)
	}

	return devices, nil
}

// RevokeDevice 撤销设备
func (s *Service) RevokeDevice(ctx context.Context, userID, deviceID uuid.UUID) error {
	_, err := s.db.ExecContext(ctx, "DELETE FROM devices WHERE id = $1 AND user_id = $2", deviceID, userID)
	if err != nil {
		return pkg.NewAppError(pkg.ErrCodeDatabaseError, "failed to revoke device", err)
	}

	_, _ = s.db.ExecContext(ctx, "UPDATE sessions SET revoked_at = NOW() WHERE user_id = $1 AND device_id = $2", userID, deviceID)

	return nil
}
