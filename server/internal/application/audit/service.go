package audit

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/securelink/server/internal/domain"
	"github.com/securelink/server/internal/pkg"
)

// Service 审计服务
type Service struct {
	db *sql.DB
}

// NewService 创建审计服务
func NewService(db *sql.DB) *Service {
	return &Service{db: db}
}

// Log 记录审计日志
func (s *Service) Log(ctx context.Context, userID uuid.UUID, action domain.AuditAction, resource, resourceID, ipAddress, userAgent, details string) error {
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO audit_logs (id, user_id, action, resource, resource_id, ip_address, user_agent, details, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
	`, uuid.New(), userID, string(action), resource, resourceID, ipAddress, userAgent, details, time.Now())
	if err != nil {
		return pkg.NewAppError(pkg.ErrCodeDatabaseError, "failed to log audit event", err)
	}
	return nil
}

// LogSecurityEvent 记录安全事件
func (s *Service) LogSecurityEvent(ctx context.Context, userID *uuid.UUID, eventType, severity, sourceIP, details string) error {
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO security_events (id, user_id, event_type, severity, source_ip, details, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`, uuid.New(), userID, eventType, severity, sourceIP, details, time.Now())
	if err != nil {
		return pkg.NewAppError(pkg.ErrCodeDatabaseError, "failed to log security event", err)
	}
	return nil
}

// GetAuditLogs 获取审计日志列表
func (s *Service) GetAuditLogs(ctx context.Context, userID *uuid.UUID, action string, limit, offset int) ([]domain.AuditLog, int64, error) {
	baseWhere := ""
	baseArgs := []interface{}{}

	if userID != nil {
		baseWhere = " WHERE user_id = $1"
		baseArgs = append(baseArgs, *userID)
		if action != "" {
			baseWhere = " WHERE user_id = $1 AND action = $2"
			baseArgs = append(baseArgs, action)
		}
	} else if action != "" {
		baseWhere = " WHERE action = $1"
		baseArgs = append(baseArgs, action)
	}

	var total int64
	countQuery := "SELECT COUNT(*) FROM audit_logs" + baseWhere
	if len(baseArgs) > 0 {
		if err := s.db.QueryRowContext(ctx, countQuery, baseArgs...).Scan(&total); err != nil {
			return nil, 0, pkg.NewAppError(pkg.ErrCodeDatabaseError, "database error", err)
		}
	} else {
		if err := s.db.QueryRowContext(ctx, countQuery).Scan(&total); err != nil {
			return nil, 0, pkg.NewAppError(pkg.ErrCodeDatabaseError, "database error", err)
		}
	}

	paramOffset := len(baseArgs)
	dataQuery := "SELECT id, user_id, action, resource, resource_id, ip_address, user_agent, details, created_at FROM audit_logs" + baseWhere +
		" ORDER BY created_at DESC LIMIT $" + fmt.Sprintf("%d", paramOffset+1) + " OFFSET $" + fmt.Sprintf("%d", paramOffset+2)
	dataArgs := append(baseArgs, limit, offset)

	rows, err := s.db.QueryContext(ctx, dataQuery, dataArgs...)
	if err != nil {
		return nil, 0, pkg.NewAppError(pkg.ErrCodeDatabaseError, "database error", err)
	}
	defer rows.Close()

	var logs []domain.AuditLog
	for rows.Next() {
		var l domain.AuditLog
		if err := rows.Scan(&l.ID, &l.UserID, &l.Action, &l.Resource, &l.ResourceID, &l.IPAddress, &l.UserAgent, &l.Details, &l.CreatedAt); err != nil {
			return nil, 0, pkg.NewAppError(pkg.ErrCodeDatabaseError, "database error", err)
		}
		logs = append(logs, l)
	}

	if logs == nil {
		logs = []domain.AuditLog{}
	}

	return logs, total, nil
}
