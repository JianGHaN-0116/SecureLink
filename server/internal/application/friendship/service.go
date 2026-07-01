package friendship

import (
	"context"
	"database/sql"
	"time"

	"github.com/google/uuid"
	"github.com/securelink/server/internal/domain"
	"github.com/securelink/server/internal/pkg"
)

// Service 好友服务
type Service struct {
	db *sql.DB
}

// NewService 创建好友服务
func NewService(db *sql.DB) *Service {
	return &Service{db: db}
}

// SendRequest 发送好友请求
func (s *Service) SendRequest(ctx context.Context, userID, friendID uuid.UUID) error {
	if userID == friendID {
		return pkg.NewAppError(pkg.ErrCodeInvalidInput, "cannot add yourself as friend", nil)
	}

	// 检查目标用户是否存在
	var exists bool
	err := s.db.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM users WHERE id = $1)", friendID).Scan(&exists)
	if err != nil {
		return pkg.NewAppError(pkg.ErrCodeDatabaseError, "database error", err)
	}
	if !exists {
		return pkg.NewAppError(pkg.ErrCodeNotFound, "user not found", nil)
	}

	// 检查是否已存在好友关系
	err = s.db.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM friendships WHERE user_id = $1 AND friend_id = $2)", userID, friendID).Scan(&exists)
	if err != nil {
		return pkg.NewAppError(pkg.ErrCodeDatabaseError, "database error", err)
	}
	if exists {
		return pkg.NewAppError(pkg.ErrCodeUserExists, "friendship already exists", nil)
	}

	now := time.Now()
	_, err = s.db.ExecContext(ctx, `
		INSERT INTO friendships (id, user_id, friend_id, status, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6)
	`, uuid.New(), userID, friendID, string(domain.FriendshipPending), now, now)
	if err != nil {
		return pkg.NewAppError(pkg.ErrCodeDatabaseError, "failed to send friend request", err)
	}

	return nil
}

// AcceptRequest 接受好友请求
func (s *Service) AcceptRequest(ctx context.Context, userID, friendID uuid.UUID) error {
	result, err := s.db.ExecContext(ctx, `
		UPDATE friendships SET status = $1, updated_at = $2
		WHERE user_id = $3 AND friend_id = $4 AND status = $5
	`, string(domain.FriendshipAccepted), time.Now(), friendID, userID, string(domain.FriendshipPending))
	if err != nil {
		return pkg.NewAppError(pkg.ErrCodeDatabaseError, "failed to accept friend request", err)
	}

	rows, _ := result.RowsAffected()
	if rows == 0 {
		return pkg.NewAppError(pkg.ErrCodeNotFound, "friend request not found", nil)
	}

	// 创建反向好友关系
	now := time.Now()
	_, err = s.db.ExecContext(ctx, `
		INSERT INTO friendships (id, user_id, friend_id, status, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (user_id, friend_id) DO UPDATE SET status = $4, updated_at = $6
	`, uuid.New(), userID, friendID, string(domain.FriendshipAccepted), now, now)
	if err != nil {
		return pkg.NewAppError(pkg.ErrCodeDatabaseError, "failed to create reverse friendship", err)
	}

	return nil
}

// RejectRequest 拒绝好友请求
func (s *Service) RejectRequest(ctx context.Context, userID, friendID uuid.UUID) error {
	_, err := s.db.ExecContext(ctx, `
		DELETE FROM friendships
		WHERE user_id = $1 AND friend_id = $2 AND status = $3
	`, friendID, userID, string(domain.FriendshipPending))
	if err != nil {
		return pkg.NewAppError(pkg.ErrCodeDatabaseError, "failed to reject friend request", err)
	}
	return nil
}

// RemoveFriend 删除好友
func (s *Service) RemoveFriend(ctx context.Context, userID, friendID uuid.UUID) error {
	_, err := s.db.ExecContext(ctx, `
		DELETE FROM friendships
		WHERE (user_id = $1 AND friend_id = $2) OR (user_id = $2 AND friend_id = $1)
	`, userID, friendID)
	if err != nil {
		return pkg.NewAppError(pkg.ErrCodeDatabaseError, "failed to remove friend", err)
	}
	return nil
}

// BlockUser 拉黑用户
func (s *Service) BlockUser(ctx context.Context, userID, friendID uuid.UUID) error {
	_, err := s.db.ExecContext(ctx, `
		UPDATE friendships SET status = $1, updated_at = $2
		WHERE user_id = $3 AND friend_id = $4
	`, string(domain.FriendshipBlocked), time.Now(), userID, friendID)
	if err != nil {
		return pkg.NewAppError(pkg.ErrCodeDatabaseError, "failed to block user", err)
	}
	return nil
}

// GetFriends 获取好友列表
func (s *Service) GetFriends(ctx context.Context, userID uuid.UUID) ([]domain.User, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT u.id, u.username, u.email, u.public_key, u.sign_key, u.role, u.status, u.created_at, u.updated_at, COALESCE(u.last_login_at, u.created_at)
		FROM users u
		INNER JOIN friendships f ON u.id = f.friend_id
		WHERE f.user_id = $1 AND f.status = $2
		ORDER BY u.username
	`, userID, string(domain.FriendshipAccepted))
	if err != nil {
		return nil, pkg.NewAppError(pkg.ErrCodeDatabaseError, "database error", err)
	}
	defer rows.Close()

	var friends []domain.User
	for rows.Next() {
		var u domain.User
		if err := rows.Scan(&u.ID, &u.Username, &u.Email, &u.PublicKey, &u.SignKey,
			&u.Role, &u.Status, &u.CreatedAt, &u.UpdatedAt, &u.LastLoginAt); err != nil {
			return nil, pkg.NewAppError(pkg.ErrCodeDatabaseError, "database error", err)
		}
		friends = append(friends, u)
	}

	if friends == nil {
		friends = []domain.User{}
	}

	return friends, nil
}

// GetPendingRequests 获取待处理好友请求
func (s *Service) GetPendingRequests(ctx context.Context, userID uuid.UUID) ([]domain.User, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT u.id, u.username, u.email, u.public_key, u.sign_key, u.role, u.status, u.created_at, u.updated_at, COALESCE(u.last_login_at, u.created_at)
		FROM users u
		INNER JOIN friendships f ON u.id = f.user_id
		WHERE f.friend_id = $1 AND f.status = $2
		ORDER BY f.created_at DESC
	`, userID, string(domain.FriendshipPending))
	if err != nil {
		return nil, pkg.NewAppError(pkg.ErrCodeDatabaseError, "database error", err)
	}
	defer rows.Close()

	var requests []domain.User
	for rows.Next() {
		var u domain.User
		if err := rows.Scan(&u.ID, &u.Username, &u.Email, &u.PublicKey, &u.SignKey,
			&u.Role, &u.Status, &u.CreatedAt, &u.UpdatedAt, &u.LastLoginAt); err != nil {
			return nil, pkg.NewAppError(pkg.ErrCodeDatabaseError, "database error", err)
		}
		requests = append(requests, u)
	}

	if requests == nil {
		requests = []domain.User{}
	}

	return requests, nil
}
