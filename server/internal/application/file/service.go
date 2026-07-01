package file

import (
	"context"
	"database/sql"
	"io"
	"strconv"
	"time"

	"github.com/google/uuid"
	"github.com/securelink/server/internal/domain"
	"github.com/securelink/server/internal/infrastructure/minio"
	"github.com/securelink/server/internal/pkg"
)

// Service 文件服务
type Service struct {
	db    *sql.DB
	minio *minio.Client
}

// NewService 创建文件服务
func NewService(db *sql.DB, minioClient *minio.Client) *Service {
	return &Service{
		db:    db,
		minio: minioClient,
	}
}

// InitUploadRequest 初始化上传请求
type InitUploadRequest struct {
	FileName     string `json:"file_name" binding:"required"`
	OriginalName string `json:"original_name" binding:"required"`
	MimeType     string `json:"mime_type" binding:"required"`
	FileSize     int64  `json:"file_size" binding:"required"`
	ChunkSize    int64  `json:"chunk_size" binding:"required"`
	TotalChunks  int    `json:"total_chunks" binding:"required"`
	SHA256Hash   string `json:"sha256_hash" binding:"required"`
}

// InitUpload 初始化文件上传
func (s *Service) InitUpload(ctx context.Context, ownerID uuid.UUID, req *InitUploadRequest) (*domain.FileMetadata, error) {
	// 检查秒传（相同Hash的文件是否已存在）
	var existingID uuid.UUID
	err := s.db.QueryRowContext(ctx, `
		SELECT id FROM file_metadata WHERE sha256_hash = $1 AND status = 'completed' LIMIT 1
	`, req.SHA256Hash).Scan(&existingID)

	if err == nil {
		// 文件已存在，实现秒传
		meta := &domain.FileMetadata{
			ID:           uuid.New(),
			OwnerID:      ownerID,
			FileName:     req.FileName,
			OriginalName: req.OriginalName,
			MimeType:     req.MimeType,
			FileSize:     req.FileSize,
			ChunkSize:    req.ChunkSize,
			TotalChunks:  req.TotalChunks,
			SHA256Hash:   req.SHA256Hash,
			StoragePath:  existingID.String(),
			Status:       "completed",
			UploadedAt:   time.Now(),
		}

		_, err = s.db.ExecContext(ctx, `
			INSERT INTO file_metadata (id, owner_id, file_name, original_name, mime_type, file_size, chunk_size, total_chunks, sha256_hash, storage_path, status, uploaded_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
		`, meta.ID, meta.OwnerID, meta.FileName, meta.OriginalName, meta.MimeType,
			meta.FileSize, meta.ChunkSize, meta.TotalChunks, meta.SHA256Hash, meta.StoragePath, meta.Status, meta.UploadedAt)

		if err != nil {
			return nil, pkg.NewAppError(pkg.ErrCodeDatabaseError, "failed to create file metadata", err)
		}

		return meta, nil
	}

	// 新文件上传
	fileID := uuid.New()
	storagePath := fileID.String()

	meta := &domain.FileMetadata{
		ID:           fileID,
		OwnerID:      ownerID,
		FileName:     req.FileName,
		OriginalName: req.OriginalName,
		MimeType:     req.MimeType,
		FileSize:     req.FileSize,
		ChunkSize:    req.ChunkSize,
		TotalChunks:  req.TotalChunks,
		SHA256Hash:   req.SHA256Hash,
		StoragePath:  storagePath,
		Status:       "uploading",
		UploadedAt:   time.Now(),
	}

	_, err = s.db.ExecContext(ctx, `
		INSERT INTO file_metadata (id, owner_id, file_name, original_name, mime_type, file_size, chunk_size, total_chunks, sha256_hash, storage_path, status, uploaded_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
	`, meta.ID, meta.OwnerID, meta.FileName, meta.OriginalName, meta.MimeType,
		meta.FileSize, meta.ChunkSize, meta.TotalChunks, meta.SHA256Hash, meta.StoragePath, meta.Status, meta.UploadedAt)

	if err != nil {
		return nil, pkg.NewAppError(pkg.ErrCodeDatabaseError, "failed to create file metadata", err)
	}

	return meta, nil
}

// UploadChunk 上传文件分块
func (s *Service) UploadChunk(ctx context.Context, fileID uuid.UUID, chunkIndex int, chunkHash string, reader io.Reader, chunkSize int64) error {
	// 检查分块是否已上传
	var exists bool
	err := s.db.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM file_chunks WHERE file_id = $1 AND chunk_index = $2 AND status = 'completed')", fileID, chunkIndex).Scan(&exists)
	if err != nil {
		return pkg.NewAppError(pkg.ErrCodeDatabaseError, "database error", err)
	}
	if exists {
		return nil // 分块已上传，支持断点续传
	}

	// 上传到MinIO
	objectName := fileID.String() + "/chunk_" + strconv.Itoa(chunkIndex)
	if err := s.minio.Upload(ctx, objectName, reader, chunkSize, "application/octet-stream"); err != nil {
		return pkg.NewAppError(pkg.ErrCodeFileError, "failed to upload chunk", err)
	}

	// 记录分块
	chunkID := uuid.New()
	_, err = s.db.ExecContext(ctx, `
		INSERT INTO file_chunks (id, file_id, chunk_index, chunk_size, chunk_hash, status)
		VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (file_id, chunk_index) DO UPDATE SET chunk_size = $4, chunk_hash = $5, status = $6
	`, chunkID, fileID, chunkIndex, chunkSize, chunkHash, "completed")

	if err != nil {
		return pkg.NewAppError(pkg.ErrCodeDatabaseError, "failed to record chunk", err)
	}

	return nil
}

// CompleteUpload 完成文件上传
func (s *Service) CompleteUpload(ctx context.Context, fileID uuid.UUID) error {
	// 检查所有分块是否已完成
	var totalChunks, completedChunks int
	err := s.db.QueryRowContext(ctx, "SELECT total_chunks FROM file_metadata WHERE id = $1", fileID).Scan(&totalChunks)
	if err != nil {
		return pkg.NewAppError(pkg.ErrCodeNotFound, "file not found", err)
	}

	err = s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM file_chunks WHERE file_id = $1 AND status = 'completed'", fileID).Scan(&completedChunks)
	if err != nil {
		return pkg.NewAppError(pkg.ErrCodeDatabaseError, "database error", err)
	}

	if completedChunks < totalChunks {
		return pkg.NewAppError(pkg.ErrCodeInvalidInput, "not all chunks uploaded", nil)
	}

	_, err = s.db.ExecContext(ctx, "UPDATE file_metadata SET status = 'completed' WHERE id = $1", fileID)
	if err != nil {
		return pkg.NewAppError(pkg.ErrCodeDatabaseError, "failed to complete upload", err)
	}

	return nil
}

// GetFile 获取文件元数据
func (s *Service) GetFile(ctx context.Context, fileID uuid.UUID) (*domain.FileMetadata, error) {
	var meta domain.FileMetadata
	err := s.db.QueryRowContext(ctx, `
		SELECT id, owner_id, file_name, original_name, mime_type, file_size, chunk_size, total_chunks, sha256_hash, storage_path, status, uploaded_at, COALESCE(expires_at, NOW())
		FROM file_metadata WHERE id = $1
	`, fileID).Scan(&meta.ID, &meta.OwnerID, &meta.FileName, &meta.OriginalName, &meta.MimeType,
		&meta.FileSize, &meta.ChunkSize, &meta.TotalChunks, &meta.SHA256Hash, &meta.StoragePath, &meta.Status, &meta.UploadedAt, &meta.ExpiresAt)

	if err == sql.ErrNoRows {
		return nil, pkg.NewAppError(pkg.ErrCodeNotFound, "file not found", nil)
	}
	if err != nil {
		return nil, pkg.NewAppError(pkg.ErrCodeDatabaseError, "database error", err)
	}

	return &meta, nil
}

// DownloadChunk 下载文件分块
func (s *Service) DownloadChunk(ctx context.Context, fileID uuid.UUID, chunkIndex int) (io.ReadCloser, error) {
	objectName := fileID.String() + "/chunk_" + strconv.Itoa(chunkIndex)
	return s.minio.Download(ctx, objectName)
}

// GetUserFiles 获取用户文件列表
func (s *Service) GetUserFiles(ctx context.Context, userID uuid.UUID, limit, offset int) ([]domain.FileMetadata, int64, error) {
	var total int64
	err := s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM file_metadata WHERE owner_id = $1", userID).Scan(&total)
	if err != nil {
		return nil, 0, pkg.NewAppError(pkg.ErrCodeDatabaseError, "database error", err)
	}

	rows, err := s.db.QueryContext(ctx, `
		SELECT id, owner_id, file_name, original_name, mime_type, file_size, chunk_size, total_chunks, sha256_hash, storage_path, status, uploaded_at, COALESCE(expires_at, NOW())
		FROM file_metadata WHERE owner_id = $1
		ORDER BY uploaded_at DESC LIMIT $2 OFFSET $3
	`, userID, limit, offset)
	if err != nil {
		return nil, 0, pkg.NewAppError(pkg.ErrCodeDatabaseError, "database error", err)
	}
	defer rows.Close()

	var files []domain.FileMetadata
	for rows.Next() {
		var f domain.FileMetadata
		if err := rows.Scan(&f.ID, &f.OwnerID, &f.FileName, &f.OriginalName, &f.MimeType,
			&f.FileSize, &f.ChunkSize, &f.TotalChunks, &f.SHA256Hash, &f.StoragePath, &f.Status, &f.UploadedAt, &f.ExpiresAt); err != nil {
			return nil, 0, pkg.NewAppError(pkg.ErrCodeDatabaseError, "database error", err)
		}
		files = append(files, f)
	}

	if files == nil {
		files = []domain.FileMetadata{}
	}

	return files, total, nil
}
