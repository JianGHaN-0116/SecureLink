package domain

import (
	"time"

	"github.com/google/uuid"
)

// FileMetadata 文件元数据
type FileMetadata struct {
	ID            uuid.UUID `json:"id" db:"id"`
	OwnerID       uuid.UUID `json:"owner_id" db:"owner_id"`
	FileName      string    `json:"file_name" db:"file_name"`
	OriginalName  string    `json:"original_name" db:"original_name"`
	MimeType      string    `json:"mime_type" db:"mime_type"`
	FileSize      int64     `json:"file_size" db:"file_size"`
	ChunkSize     int64     `json:"chunk_size" db:"chunk_size"`
	TotalChunks   int       `json:"total_chunks" db:"total_chunks"`
	SHA256Hash    string    `json:"sha256_hash" db:"sha256_hash"`
	EncryptionKey []byte    `json:"-" db:"encryption_key"`
	StoragePath   string    `json:"storage_path" db:"storage_path"`
	Status        string    `json:"status" db:"status"` // uploading, completed, failed
	UploadedAt    time.Time `json:"uploaded_at" db:"uploaded_at"`
	ExpiresAt     time.Time `json:"expires_at" db:"expires_at"`
}

// FileChunk 文件分块
type FileChunk struct {
	ID         uuid.UUID `json:"id" db:"id"`
	FileID     uuid.UUID `json:"file_id" db:"file_id"`
	ChunkIndex int       `json:"chunk_index" db:"chunk_index"`
	ChunkSize  int64     `json:"chunk_size" db:"chunk_size"`
	ChunkHash  string    `json:"chunk_hash" db:"chunk_hash"`
	Status     string    `json:"status" db:"status"`
}

// AuditLog 审计日志
type AuditLog struct {
	ID         uuid.UUID `json:"id" db:"id"`
	UserID     uuid.UUID `json:"user_id" db:"user_id"`
	Action     string    `json:"action" db:"action"`
	Resource   string    `json:"resource" db:"resource"`
	ResourceID string    `json:"resource_id" db:"resource_id"`
	IPAddress  string    `json:"ip_address" db:"ip_address"`
	UserAgent  string    `json:"user_agent" db:"user_agent"`
	Details    string    `json:"details" db:"details"`
	CreatedAt  time.Time `json:"created_at" db:"created_at"`
}

// AuditAction 审计动作
type AuditAction string

const (
	AuditLogin        AuditAction = "login"
	AuditLogout       AuditAction = "logout"
	AuditTokenRefresh AuditAction = "token_refresh"
	AuditConnection   AuditAction = "connection"
	AuditFileUpload   AuditAction = "file_upload"
	AuditFileDownload AuditAction = "file_download"
	AuditPermission   AuditAction = "permission_change"
	AuditAdminOp      AuditAction = "admin_operation"
	AuditSystemError  AuditAction = "system_error"
)

// SecurityEvent 安全事件
type SecurityEvent struct {
	ID        uuid.UUID `json:"id" db:"id"`
	UserID    uuid.UUID `json:"user_id" db:"user_id"`
	EventType string    `json:"event_type" db:"event_type"`
	Severity  string    `json:"severity" db:"severity"`
	SourceIP  string    `json:"source_ip" db:"source_ip"`
	Details   string    `json:"details" db:"details"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}
