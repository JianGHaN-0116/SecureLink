package handler

import (
	"io"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/securelink/server/internal/application/file"
	"github.com/securelink/server/internal/application/group"
	"github.com/securelink/server/internal/application/message"
	"github.com/securelink/server/internal/pkg"
)

// ChatHandler 聊天处理器（消息、群组、文件）
type ChatHandler struct {
	msgService   *message.Service
	groupService *group.Service
	fileService  *file.Service
}

// NewChatHandler 创建聊天处理器
func NewChatHandler(msgService *message.Service, groupService *group.Service, fileService *file.Service) *ChatHandler {
	return &ChatHandler{
		msgService:   msgService,
		groupService: groupService,
		fileService:  fileService,
	}
}

// --- 群组相关 ---

// CreateGroup 创建群组
func (h *ChatHandler) CreateGroup(c *gin.Context) {
	var req struct {
		Name        string `json:"name" binding:"required,min=1,max=128"`
		Description string `json:"description"`
		MaxMembers  int    `json:"max_members"`
	}
	if err := pkg.BindJSON(c, &req); err != nil {
		return
	}

	userID, _ := uuid.Parse(c.GetString("user_id"))
	grp, err := h.groupService.CreateGroup(c.Request.Context(), userID, req.Name, req.Description, req.MaxMembers)
	if err != nil {
		handleAppError(c, err)
		return
	}

	pkg.Created(c, grp)
}

// GetUserGroups 获取用户群组列表
func (h *ChatHandler) GetUserGroups(c *gin.Context) {
	userID, _ := uuid.Parse(c.GetString("user_id"))
	groups, err := h.groupService.GetUserGroups(c.Request.Context(), userID)
	if err != nil {
		handleAppError(c, err)
		return
	}
	pkg.Success(c, groups)
}

// GetGroupMembers 获取群成员
func (h *ChatHandler) GetGroupMembers(c *gin.Context) {
	groupID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		pkg.BadRequest(c, "invalid group id")
		return
	}

	members, err := h.groupService.GetMembers(c.Request.Context(), groupID)
	if err != nil {
		handleAppError(c, err)
		return
	}

	pkg.Success(c, members)
}

// AddGroupMember 添加群成员
func (h *ChatHandler) AddGroupMember(c *gin.Context) {
	groupID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		pkg.BadRequest(c, "invalid group id")
		return
	}

	var req struct {
		UserID string `json:"user_id" binding:"required"`
		Role   string `json:"role"`
	}
	if err := pkg.BindJSON(c, &req); err != nil {
		return
	}

	memberID, err := uuid.Parse(req.UserID)
	if err != nil {
		pkg.BadRequest(c, "invalid user id")
		return
	}

	if err := h.groupService.AddMember(c.Request.Context(), groupID, memberID, req.Role); err != nil {
		handleAppError(c, err)
		return
	}

	pkg.Success(c, nil)
}

// RemoveGroupMember 移除群成员
func (h *ChatHandler) RemoveGroupMember(c *gin.Context) {
	groupID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		pkg.BadRequest(c, "invalid group id")
		return
	}

	memberID, err := uuid.Parse(c.Param("uid"))
	if err != nil {
		pkg.BadRequest(c, "invalid user id")
		return
	}

	if err := h.groupService.RemoveMember(c.Request.Context(), groupID, memberID); err != nil {
		handleAppError(c, err)
		return
	}

	pkg.Success(c, nil)
}

// --- 离线消息相关 ---

// GetOfflineMessages 获取离线消息
func (h *ChatHandler) GetOfflineMessages(c *gin.Context) {
	userID, _ := uuid.Parse(c.GetString("user_id"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "100"))

	messages, err := h.msgService.GetOfflineMessages(c.Request.Context(), userID, limit)
	if err != nil {
		handleAppError(c, err)
		return
	}

	pkg.Success(c, messages)
}

// MarkMessagesDelivered 标记消息已送达
func (h *ChatHandler) MarkMessagesDelivered(c *gin.Context) {
	var req struct {
		MessageIDs []string `json:"message_ids" binding:"required"`
	}
	if err := pkg.BindJSON(c, &req); err != nil {
		return
	}

	ids := make([]uuid.UUID, 0, len(req.MessageIDs))
	for _, idStr := range req.MessageIDs {
		id, err := uuid.Parse(idStr)
		if err != nil {
			pkg.BadRequest(c, "invalid message id: "+idStr)
			return
		}
		ids = append(ids, id)
	}

	if err := h.msgService.MarkDelivered(c.Request.Context(), ids); err != nil {
		handleAppError(c, err)
		return
	}

	pkg.Success(c, nil)
}

// --- 文件相关 ---

// InitFileUpload 初始化文件上传
func (h *ChatHandler) InitFileUpload(c *gin.Context) {
	var req file.InitUploadRequest
	if err := pkg.BindJSON(c, &req); err != nil {
		return
	}

	userID, _ := uuid.Parse(c.GetString("user_id"))
	meta, err := h.fileService.InitUpload(c.Request.Context(), userID, &req)
	if err != nil {
		handleAppError(c, err)
		return
	}

	pkg.Created(c, meta)
}

// UploadFileChunk 上传文件分块
func (h *ChatHandler) UploadFileChunk(c *gin.Context) {
	fileID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		pkg.BadRequest(c, "invalid file id")
		return
	}

	chunkIndex, err := strconv.Atoi(c.Param("chunk"))
	if err != nil {
		pkg.BadRequest(c, "invalid chunk index")
		return
	}

	chunkHash := c.GetHeader("X-Chunk-Hash")
	if chunkHash == "" {
		pkg.BadRequest(c, "missing X-Chunk-Hash header")
		return
	}

	reader := c.Request.Body
	if err := h.fileService.UploadChunk(c.Request.Context(), fileID, chunkIndex, chunkHash, reader, c.Request.ContentLength); err != nil {
		handleAppError(c, err)
		return
	}

	pkg.Success(c, nil)
}

// CompleteUpload 完成文件上传
func (h *ChatHandler) CompleteUpload(c *gin.Context) {
	fileID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		pkg.BadRequest(c, "invalid file id")
		return
	}

	if err := h.fileService.CompleteUpload(c.Request.Context(), fileID); err != nil {
		handleAppError(c, err)
		return
	}

	pkg.Success(c, nil)
}

// GetFileInfo 获取文件信息
func (h *ChatHandler) GetFileInfo(c *gin.Context) {
	fileID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		pkg.BadRequest(c, "invalid file id")
		return
	}

	meta, err := h.fileService.GetFile(c.Request.Context(), fileID)
	if err != nil {
		handleAppError(c, err)
		return
	}

	pkg.Success(c, meta)
}

// DownloadFileChunk 下载文件分块
func (h *ChatHandler) DownloadFileChunk(c *gin.Context) {
	fileID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		pkg.BadRequest(c, "invalid file id")
		return
	}

	chunkIndex, err := strconv.Atoi(c.Param("chunk"))
	if err != nil {
		pkg.BadRequest(c, "invalid chunk index")
		return
	}

	reader, err := h.fileService.DownloadChunk(c.Request.Context(), fileID, chunkIndex)
	if err != nil {
		handleAppError(c, err)
		return
	}
	defer reader.Close()

	c.Header("Content-Type", "application/octet-stream")
	io.Copy(c.Writer, reader)
}

// GetUserFiles 获取用户文件列表
func (h *ChatHandler) GetUserFiles(c *gin.Context) {
	userID, _ := uuid.Parse(c.GetString("user_id"))
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	size, _ := strconv.Atoi(c.DefaultQuery("size", "20"))
	if page < 1 {
		page = 1
	}
	if size < 1 || size > 100 {
		size = 20
	}

	offset := (page - 1) * size
	files, total, err := h.fileService.GetUserFiles(c.Request.Context(), userID, size, offset)
	if err != nil {
		handleAppError(c, err)
		return
	}

	pkg.PageSuccess(c, files, total, page, size)
}
