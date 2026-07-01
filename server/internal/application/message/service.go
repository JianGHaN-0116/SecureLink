package message

import (
	"context"
	"database/sql"
	"time"

	"github.com/google/uuid"
	"github.com/securelink/server/internal/domain"
	"github.com/securelink/server/internal/pkg"
)

// Service 消息服务（离线消息管理，服务器只存密文）
type Service struct {
	db *sql.DB
}

// NewService 创建消息服务
func NewService(db *sql.DB) *Service {
	return &Service{db: db}
}

// StoreOfflineMessage 存储离线消息（仅密文）
func (s *Service) StoreOfflineMessage(ctx context.Context, msg *domain.OfflineMessage) error {
	msg.ID = uuid.New()
	msg.CreatedAt = time.Now()

	_, err := s.db.ExecContext(ctx, `
		INSERT INTO offline_messages (id, sender_id, recipient_id, group_id, message_type, ciphertext, signature, nonce, sequence_number, timestamp, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
	`, msg.ID, msg.SenderID, msg.RecipientID, msg.GroupID, msg.MessageType,
		msg.Ciphertext, msg.Signature, msg.Nonce, msg.SequenceNumber, msg.Timestamp, msg.CreatedAt)

	if err != nil {
		return pkg.NewAppError(pkg.ErrCodeDatabaseError, "failed to store offline message", err)
	}

	return nil
}

// GetOfflineMessages 获取用户的离线消息
func (s *Service) GetOfflineMessages(ctx context.Context, userID uuid.UUID, limit int) ([]domain.OfflineMessage, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, sender_id, recipient_id, group_id, message_type, ciphertext, signature, nonce, sequence_number, timestamp, created_at, COALESCE(delivered_at, '1970-01-01'::timestamptz)
		FROM offline_messages
		WHERE (recipient_id = $1 OR group_id IN (SELECT group_id FROM group_members WHERE user_id = $1))
		AND delivered_at IS NULL
		ORDER BY sequence_number ASC
		LIMIT $2
	`, userID, limit)
	if err != nil {
		return nil, pkg.NewAppError(pkg.ErrCodeDatabaseError, "database error", err)
	}
	defer rows.Close()

	var messages []domain.OfflineMessage
	for rows.Next() {
		var m domain.OfflineMessage
		if err := rows.Scan(&m.ID, &m.SenderID, &m.RecipientID, &m.GroupID, &m.MessageType,
			&m.Ciphertext, &m.Signature, &m.Nonce, &m.SequenceNumber, &m.Timestamp, &m.CreatedAt, &m.DeliveredAt); err != nil {
			return nil, pkg.NewAppError(pkg.ErrCodeDatabaseError, "database error", err)
		}
		messages = append(messages, m)
	}

	if messages == nil {
		messages = []domain.OfflineMessage{}
	}

	return messages, nil
}

// MarkDelivered 标记消息为已送达
func (s *Service) MarkDelivered(ctx context.Context, messageIDs []uuid.UUID) error {
	for _, id := range messageIDs {
		_, err := s.db.ExecContext(ctx, "UPDATE offline_messages SET delivered_at = NOW() WHERE id = $1", id)
		if err != nil {
			return pkg.NewAppError(pkg.ErrCodeDatabaseError, "failed to mark message as delivered", err)
		}
	}
	return nil
}

// CheckReplay 防重放检查
func (s *Service) CheckReplay(ctx context.Context, senderID, recipientID uuid.UUID, nonce []byte, sequenceNumber int64) (bool, error) {
	var exists bool
	err := s.db.QueryRowContext(ctx, `
		SELECT EXISTS(
			SELECT 1 FROM offline_messages
			WHERE sender_id = $1 AND recipient_id = $2 AND sequence_number = $3
		)
	`, senderID, recipientID, sequenceNumber).Scan(&exists)
	if err != nil {
		return false, pkg.NewAppError(pkg.ErrCodeDatabaseError, "database error", err)
	}
	return exists, nil
}

// GetNextSequenceNumber 获取下一个序列号
func (s *Service) GetNextSequenceNumber(ctx context.Context, senderID, recipientID uuid.UUID) (int64, error) {
	var maxSeq sql.NullInt64
	err := s.db.QueryRowContext(ctx, `
		SELECT MAX(sequence_number) FROM offline_messages
		WHERE sender_id = $1 AND recipient_id = $2
	`, senderID, recipientID).Scan(&maxSeq)
	if err != nil {
		return 1, nil
	}
	if maxSeq.Valid {
		return maxSeq.Int64 + 1, nil
	}
	return 1, nil
}
