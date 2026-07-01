package group

import (
	"context"
	"database/sql"
	"time"

	"github.com/google/uuid"
	"github.com/securelink/server/internal/domain"
	"github.com/securelink/server/internal/pkg"
)

// Service 群组服务
type Service struct {
	db *sql.DB
}

// NewService 创建群组服务
func NewService(db *sql.DB) *Service {
	return &Service{db: db}
}

// CreateGroup 创建群组
func (s *Service) CreateGroup(ctx context.Context, ownerID uuid.UUID, name, description string, maxMembers int) (*domain.Group, error) {
	if maxMembers <= 0 {
		maxMembers = 200
	}

	now := time.Now()
	group := &domain.Group{
		ID:          uuid.New(),
		Name:        name,
		OwnerID:     ownerID,
		Description: description,
		MaxMembers:  maxMembers,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, pkg.NewAppError(pkg.ErrCodeDatabaseError, "failed to begin transaction", err)
	}
	defer tx.Rollback()

	_, err = tx.ExecContext(ctx, `
		INSERT INTO groups (id, name, owner_id, description, max_members, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`, group.ID, group.Name, group.OwnerID, group.Description, group.MaxMembers, group.CreatedAt, group.UpdatedAt)
	if err != nil {
		return nil, pkg.NewAppError(pkg.ErrCodeDatabaseError, "failed to create group", err)
	}

	// 将创建者添加为owner
	_, err = tx.ExecContext(ctx, `
		INSERT INTO group_members (id, group_id, user_id, role, joined_at)
		VALUES ($1, $2, $3, $4, $5)
	`, uuid.New(), group.ID, ownerID, string(domain.GroupOwner), now)
	if err != nil {
		return nil, pkg.NewAppError(pkg.ErrCodeDatabaseError, "failed to add owner to group", err)
	}

	if err := tx.Commit(); err != nil {
		return nil, pkg.NewAppError(pkg.ErrCodeDatabaseError, "failed to commit transaction", err)
	}

	return group, nil
}

// AddMember 添加群成员
func (s *Service) AddMember(ctx context.Context, groupID, userID uuid.UUID, role string) error {
	// 检查群组是否存在
	var maxMembers int
	var currentCount int
	err := s.db.QueryRowContext(ctx, "SELECT max_members FROM groups WHERE id = $1", groupID).Scan(&maxMembers)
	if err == sql.ErrNoRows {
		return pkg.NewAppError(pkg.ErrCodeNotFound, "group not found", nil)
	}
	if err != nil {
		return pkg.NewAppError(pkg.ErrCodeDatabaseError, "database error", err)
	}

	err = s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM group_members WHERE group_id = $1", groupID).Scan(&currentCount)
	if err != nil {
		return pkg.NewAppError(pkg.ErrCodeDatabaseError, "database error", err)
	}

	if currentCount >= maxMembers {
		return pkg.NewAppError(pkg.ErrCodeInvalidInput, "group is full", nil)
	}

	if role == "" {
		role = string(domain.GroupMemberRole)
	}

	_, err = s.db.ExecContext(ctx, `
		INSERT INTO group_members (id, group_id, user_id, role, joined_at)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (group_id, user_id) DO NOTHING
	`, uuid.New(), groupID, userID, role, time.Now())
	if err != nil {
		return pkg.NewAppError(pkg.ErrCodeDatabaseError, "failed to add member", err)
	}

	return nil
}

// RemoveMember 移除群成员
func (s *Service) RemoveMember(ctx context.Context, groupID, userID uuid.UUID) error {
	_, err := s.db.ExecContext(ctx, "DELETE FROM group_members WHERE group_id = $1 AND user_id = $2", groupID, userID)
	if err != nil {
		return pkg.NewAppError(pkg.ErrCodeDatabaseError, "failed to remove member", err)
	}
	return nil
}

// GetMembers 获取群成员列表
func (s *Service) GetMembers(ctx context.Context, groupID uuid.UUID) ([]domain.GroupMember, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, group_id, user_id, role, joined_at
		FROM group_members WHERE group_id = $1
		ORDER BY joined_at ASC
	`, groupID)
	if err != nil {
		return nil, pkg.NewAppError(pkg.ErrCodeDatabaseError, "database error", err)
	}
	defer rows.Close()

	var members []domain.GroupMember
	for rows.Next() {
		var m domain.GroupMember
		if err := rows.Scan(&m.ID, &m.GroupID, &m.UserID, &m.Role, &m.JoinedAt); err != nil {
			return nil, pkg.NewAppError(pkg.ErrCodeDatabaseError, "database error", err)
		}
		members = append(members, m)
	}

	if members == nil {
		members = []domain.GroupMember{}
	}

	return members, nil
}

// GetUserGroups 获取用户所在的群组
func (s *Service) GetUserGroups(ctx context.Context, userID uuid.UUID) ([]domain.Group, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT g.id, g.name, g.owner_id, g.description, g.avatar_url, g.max_members, g.created_at, g.updated_at
		FROM groups g
		INNER JOIN group_members gm ON g.id = gm.group_id
		WHERE gm.user_id = $1
		ORDER BY g.updated_at DESC
	`, userID)
	if err != nil {
		return nil, pkg.NewAppError(pkg.ErrCodeDatabaseError, "database error", err)
	}
	defer rows.Close()

	var groups []domain.Group
	for rows.Next() {
		var g domain.Group
		if err := rows.Scan(&g.ID, &g.Name, &g.OwnerID, &g.Description, &g.AvatarURL, &g.MaxMembers, &g.CreatedAt, &g.UpdatedAt); err != nil {
			return nil, pkg.NewAppError(pkg.ErrCodeDatabaseError, "database error", err)
		}
		groups = append(groups, g)
	}

	if groups == nil {
		groups = []domain.Group{}
	}

	return groups, nil
}
