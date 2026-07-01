package domain

import (
	"time"

	"github.com/google/uuid"
)

// MessageType 消息类型
type MessageType string

const (
	MessageTypeText  MessageType = "text"
	MessageTypeFile  MessageType = "file"
	MessageTypeImage MessageType = "image"
	MessageTypeVideo MessageType = "video"
	MessageTypeAudio MessageType = "audio"
	MessageTypeSystem MessageType = "system"
)

// OfflineMessage 离线消息（仅存密文）
type OfflineMessage struct {
	ID             uuid.UUID   `json:"id" db:"id"`
	SenderID       uuid.UUID   `json:"sender_id" db:"sender_id"`
	RecipientID    uuid.UUID   `json:"recipient_id" db:"recipient_id"`
	GroupID        *uuid.UUID  `json:"group_id,omitempty" db:"group_id"`
	MessageType    MessageType `json:"message_type" db:"message_type"`
	Ciphertext     []byte      `json:"ciphertext" db:"ciphertext"`
	Signature      []byte      `json:"signature" db:"signature"`
	Nonce          []byte      `json:"nonce" db:"nonce"`
	SequenceNumber int64       `json:"sequence_number" db:"sequence_number"`
	Timestamp      int64       `json:"timestamp" db:"timestamp"`
	CreatedAt      time.Time   `json:"created_at" db:"created_at"`
	DeliveredAt    *time.Time  `json:"delivered_at,omitempty" db:"delivered_at"`
}

// ChatSession 聊天会话（密钥协商会话）
type ChatSession struct {
	ID           uuid.UUID `json:"id" db:"id"`
	UserID       uuid.UUID `json:"user_id" db:"user_id"`
	PeerID       uuid.UUID `json:"peer_id" db:"peer_id"`
	SessionKey   []byte    `json:"-" db:"session_key"`
	Status       string    `json:"status" db:"status"` // active, closed
	CreatedAt    time.Time `json:"created_at" db:"created_at"`
	ExpiresAt    time.Time `json:"expires_at" db:"expires_at"`
}
