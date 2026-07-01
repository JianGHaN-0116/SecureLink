package handler

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/securelink/server/internal/application/friendship"
	"github.com/securelink/server/internal/application/user"
	"github.com/securelink/server/internal/pkg"
)

// UserHandler 用户处理器
type UserHandler struct {
	userService       *user.Service
	friendshipService *friendship.Service
}

// NewUserHandler 创建用户处理器
func NewUserHandler(userService *user.Service, friendshipService *friendship.Service) *UserHandler {
	return &UserHandler{
		userService:       userService,
		friendshipService: friendshipService,
	}
}

// GetProfile 获取当前用户信息
// @Summary 获取个人信息
// @Tags User
// @Security BearerAuth
// @Success 200 {object} pkg.APIResponse
// @Router /api/v1/user/profile [get]
func (h *UserHandler) GetProfile(c *gin.Context) {
	userID, _ := uuid.Parse(c.GetString("user_id"))
	u, err := h.userService.GetByID(c.Request.Context(), userID)
	if err != nil {
		handleAppError(c, err)
		return
	}
	pkg.Success(c, u)
}

// GetUser 根据ID获取用户信息
// @Summary 获取用户信息
// @Tags User
// @Security BearerAuth
// @Param id path string true "用户ID"
// @Success 200 {object} pkg.APIResponse
// @Router /api/v1/user/{id} [get]
func (h *UserHandler) GetUser(c *gin.Context) {
	userID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		pkg.BadRequest(c, "invalid user id")
		return
	}

	u, err := h.userService.GetByID(c.Request.Context(), userID)
	if err != nil {
		handleAppError(c, err)
		return
	}
	pkg.Success(c, u)
}

// SearchUsers 搜索用户
// @Summary 搜索用户
// @Tags User
// @Security BearerAuth
// @Param q query string true "搜索关键词"
// @Param page query int false "页码"
// @Param size query int false "每页大小"
// @Success 200 {object} pkg.PageResponse
// @Router /api/v1/user/search [get]
func (h *UserHandler) SearchUsers(c *gin.Context) {
	query := c.Query("q")
	if query == "" {
		pkg.BadRequest(c, "query is required")
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	size, _ := strconv.Atoi(c.DefaultQuery("size", "20"))
	if page < 1 {
		page = 1
	}
	if size < 1 || size > 100 {
		size = 20
	}

	offset := (page - 1) * size
	users, total, err := h.userService.SearchUsers(c.Request.Context(), query, size, offset)
	if err != nil {
		handleAppError(c, err)
		return
	}

	pkg.PageSuccess(c, users, total, page, size)
}

// GetDevices 获取设备列表
// @Summary 获取设备列表
// @Tags User
// @Security BearerAuth
// @Success 200 {object} pkg.APIResponse
// @Router /api/v1/user/devices [get]
func (h *UserHandler) GetDevices(c *gin.Context) {
	userID, _ := uuid.Parse(c.GetString("user_id"))
	devices, err := h.userService.GetDevices(c.Request.Context(), userID)
	if err != nil {
		handleAppError(c, err)
		return
	}
	pkg.Success(c, devices)
}

// RevokeDevice 撤销设备
// @Summary 撤销设备
// @Tags User
// @Security BearerAuth
// @Param id path string true "设备ID"
// @Success 200 {object} pkg.APIResponse
// @Router /api/v1/user/devices/{id} [delete]
func (h *UserHandler) RevokeDevice(c *gin.Context) {
	userID, _ := uuid.Parse(c.GetString("user_id"))
	deviceID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		pkg.BadRequest(c, "invalid device id")
		return
	}

	if err := h.userService.RevokeDevice(c.Request.Context(), userID, deviceID); err != nil {
		handleAppError(c, err)
		return
	}

	pkg.Success(c, nil)
}

// UpdateKeys 更新密钥对（用于设备切换或密钥丢失时自动恢复）
// @Summary 更新密钥
// @Tags User
// @Security BearerAuth
// @Param body body map[string]string true "public_key, sign_key"
// @Success 200 {object} pkg.APIResponse
// @Router /api/v1/user/keys [put]
func (h *UserHandler) UpdateKeys(c *gin.Context) {
	var req struct {
		PublicKey string `json:"public_key" binding:"required"`
		SignKey   string `json:"sign_key" binding:"required"`
	}
	if err := pkg.BindJSON(c, &req); err != nil {
		return
	}

	userID, _ := uuid.Parse(c.GetString("user_id"))
	if err := h.userService.UpdatePublicKey(c.Request.Context(), userID, req.PublicKey, req.SignKey); err != nil {
		handleAppError(c, err)
		return
	}

	pkg.Success(c, nil)
}

// SendFriendRequest 发送好友请求
// @Summary 发送好友请求
// @Tags Friends
// @Security BearerAuth
// @Param body body map[string]string true "friend_id"
// @Success 200 {object} pkg.APIResponse
// @Router /api/v1/friends/request [post]
func (h *UserHandler) SendFriendRequest(c *gin.Context) {
	var req struct {
		FriendID string `json:"friend_id" binding:"required"`
	}
	if err := pkg.BindJSON(c, &req); err != nil {
		return
	}

	userID, _ := uuid.Parse(c.GetString("user_id"))
	friendID, err := uuid.Parse(req.FriendID)
	if err != nil {
		pkg.BadRequest(c, "invalid friend id")
		return
	}

	if err := h.friendshipService.SendRequest(c.Request.Context(), userID, friendID); err != nil {
		handleAppError(c, err)
		return
	}

	pkg.Success(c, nil)
}

// AcceptFriendRequest 接受好友请求
// @Summary 接受好友请求
// @Tags Friends
// @Security BearerAuth
// @Param body body map[string]string true "friend_id"
// @Success 200 {object} pkg.APIResponse
// @Router /api/v1/friends/accept [post]
func (h *UserHandler) AcceptFriendRequest(c *gin.Context) {
	var req struct {
		FriendID string `json:"friend_id" binding:"required"`
	}
	if err := pkg.BindJSON(c, &req); err != nil {
		return
	}

	userID, _ := uuid.Parse(c.GetString("user_id"))
	friendID, err := uuid.Parse(req.FriendID)
	if err != nil {
		pkg.BadRequest(c, "invalid friend id")
		return
	}

	if err := h.friendshipService.AcceptRequest(c.Request.Context(), userID, friendID); err != nil {
		handleAppError(c, err)
		return
	}

	pkg.Success(c, nil)
}

// RejectFriendRequest 拒绝好友请求
// @Summary 拒绝好友请求
// @Tags Friends
// @Security BearerAuth
// @Param body body map[string]string true "friend_id"
// @Success 200 {object} pkg.APIResponse
// @Router /api/v1/friends/reject [post]
func (h *UserHandler) RejectFriendRequest(c *gin.Context) {
	var req struct {
		FriendID string `json:"friend_id" binding:"required"`
	}
	if err := pkg.BindJSON(c, &req); err != nil {
		return
	}

	userID, _ := uuid.Parse(c.GetString("user_id"))
	friendID, err := uuid.Parse(req.FriendID)
	if err != nil {
		pkg.BadRequest(c, "invalid friend id")
		return
	}

	if err := h.friendshipService.RejectRequest(c.Request.Context(), userID, friendID); err != nil {
		handleAppError(c, err)
		return
	}

	pkg.Success(c, nil)
}

// RemoveFriend 删除好友
// @Summary 删除好友
// @Tags Friends
// @Security BearerAuth
// @Param id path string true "好友ID"
// @Success 200 {object} pkg.APIResponse
// @Router /api/v1/friends/{id} [delete]
func (h *UserHandler) RemoveFriend(c *gin.Context) {
	userID, _ := uuid.Parse(c.GetString("user_id"))
	friendID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		pkg.BadRequest(c, "invalid friend id")
		return
	}

	if err := h.friendshipService.RemoveFriend(c.Request.Context(), userID, friendID); err != nil {
		handleAppError(c, err)
		return
	}

	pkg.Success(c, nil)
}

// GetFriends 获取好友列表
// @Summary 获取好友列表
// @Tags Friends
// @Security BearerAuth
// @Success 200 {object} pkg.APIResponse
// @Router /api/v1/friends [get]
func (h *UserHandler) GetFriends(c *gin.Context) {
	userID, _ := uuid.Parse(c.GetString("user_id"))
	friends, err := h.friendshipService.GetFriends(c.Request.Context(), userID)
	if err != nil {
		handleAppError(c, err)
		return
	}

	pkg.Success(c, friends)
}

// GetPendingRequests 获取待处理好友请求
// @Summary 获取待处理好友请求
// @Tags Friends
// @Security BearerAuth
// @Success 200 {object} pkg.APIResponse
// @Router /api/v1/friends/pending [get]
func (h *UserHandler) GetPendingRequests(c *gin.Context) {
	userID, _ := uuid.Parse(c.GetString("user_id"))
	requests, err := h.friendshipService.GetPendingRequests(c.Request.Context(), userID)
	if err != nil {
		handleAppError(c, err)
		return
	}

	pkg.Success(c, requests)
}
