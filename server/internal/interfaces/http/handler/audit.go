package handler

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/securelink/server/internal/application/audit"
	"github.com/securelink/server/internal/pkg"
)

// AuditHandler 审计处理器
type AuditHandler struct {
	auditService *audit.Service
}

// NewAuditHandler 创建审计处理器
func NewAuditHandler(auditService *audit.Service) *AuditHandler {
	return &AuditHandler{auditService: auditService}
}

// GetAuditLogs 获取审计日志
// @Summary 获取审计日志
// @Tags Audit
// @Security BearerAuth
// @Param page query int false "页码"
// @Param size query int false "每页大小"
// @Param action query string false "动作类型"
// @Param user_id query string false "用户ID"
// @Success 200 {object} pkg.PageResponse
// @Router /api/v1/audit/logs [get]
func (h *AuditHandler) GetAuditLogs(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	size, _ := strconv.Atoi(c.DefaultQuery("size", "20"))
	if page < 1 {
		page = 1
	}
	if size < 1 || size > 100 {
		size = 20
	}

	action := c.Query("action")
	userIDStr := c.Query("user_id")

	var userID *uuid.UUID
	if userIDStr != "" {
		uid, err := uuid.Parse(userIDStr)
		if err != nil {
			pkg.BadRequest(c, "invalid user_id")
			return
		}
		userID = &uid
	}

	offset := (page - 1) * size
	logs, total, err := h.auditService.GetAuditLogs(c.Request.Context(), userID, action, size, offset)
	if err != nil {
		handleAppError(c, err)
		return
	}

	pkg.PageSuccess(c, logs, total, page, size)
}

// GetSecurityEvents 获取安全事件
// @Summary 获取安全事件
// @Tags Audit
// @Security BearerAuth
// @Success 200 {object} pkg.APIResponse
// @Router /api/v1/audit/security-events [get]
func (h *AuditHandler) GetSecurityEvents(c *gin.Context) {
	// 安全事件查看需要管理员权限
	role := c.GetString("role")
	if role != "admin" {
		pkg.Forbidden(c, "admin access required")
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
	// 使用空userID获取所有安全事件
	logs, total, err := h.auditService.GetAuditLogs(c.Request.Context(), nil, "", size, offset)
	if err != nil {
		handleAppError(c, err)
		return
	}

	pkg.PageSuccess(c, logs, total, page, size)
}
