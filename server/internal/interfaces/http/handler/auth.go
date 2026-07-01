package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/securelink/server/internal/application/auth"
	"github.com/securelink/server/internal/pkg"
)

// AuthHandler 认证处理器
type AuthHandler struct {
	authService *auth.Service
}

// NewAuthHandler 创建认证处理器
func NewAuthHandler(authService *auth.Service) *AuthHandler {
	return &AuthHandler{authService: authService}
}

// Register 用户注册
// @Summary 用户注册
// @Tags Auth
// @Accept json
// @Produce json
// @Param body body auth.RegisterRequest true "注册信息"
// @Success 201 {object} pkg.APIResponse
// @Router /api/v1/auth/register [post]
func (h *AuthHandler) Register(c *gin.Context) {
	var req auth.RegisterRequest
	if err := pkg.BindJSON(c, &req); err != nil {
		return
	}

	resp, err := h.authService.Register(c.Request.Context(), &req, c.ClientIP(), c.GetHeader("User-Agent"))
	if err != nil {
		handleAppError(c, err)
		return
	}

	pkg.Created(c, resp)
}

// Login 用户登录
// @Summary 用户登录
// @Tags Auth
// @Accept json
// @Produce json
// @Param body body auth.LoginRequest true "登录信息"
// @Success 200 {object} pkg.APIResponse
// @Router /api/v1/auth/login [post]
func (h *AuthHandler) Login(c *gin.Context) {
	var req auth.LoginRequest
	if err := pkg.BindJSON(c, &req); err != nil {
		return
	}

	resp, err := h.authService.Login(c.Request.Context(), &req, c.ClientIP(), c.GetHeader("User-Agent"))
	if err != nil {
		handleAppError(c, err)
		return
	}

	pkg.Success(c, resp)
}

// RefreshToken 刷新Token
// @Summary 刷新Token
// @Tags Auth
// @Accept json
// @Produce json
// @Param body body map[string]string true "refresh_token"
// @Success 200 {object} pkg.APIResponse
// @Router /api/v1/auth/refresh [post]
func (h *AuthHandler) RefreshToken(c *gin.Context) {
	var req struct {
		RefreshToken string `json:"refresh_token" binding:"required"`
	}
	if err := pkg.BindJSON(c, &req); err != nil {
		return
	}

	tokenPair, err := h.authService.RefreshToken(c.Request.Context(), req.RefreshToken)
	if err != nil {
		handleAppError(c, err)
		return
	}

	pkg.Success(c, tokenPair)
}

// Logout 登出
// @Summary 登出
// @Tags Auth
// @Security BearerAuth
// @Success 200 {object} pkg.APIResponse
// @Router /api/v1/auth/logout [post]
func (h *AuthHandler) Logout(c *gin.Context) {
	userID := c.GetString("user_id")
	accessToken := c.GetString("access_token")

	if err := h.authService.Logout(c.Request.Context(), userID, accessToken); err != nil {
		handleAppError(c, err)
		return
	}

	pkg.Success(c, nil)
}

// handleAppError 统一处理应用错误
func handleAppError(c *gin.Context, err error) {
	if appErr, ok := err.(*pkg.AppError); ok {
		switch {
		case appErr.Code >= 50000:
			pkg.Error(c, http.StatusInternalServerError, appErr.Code, appErr.Message)
		case appErr.Code >= 40000 && appErr.Code < 50000:
			switch appErr.Code {
			case pkg.ErrCodeUnauthorized, pkg.ErrCodeTokenExpired, pkg.ErrCodeInvalidToken:
				pkg.Unauthorized(c, appErr.Message)
			case pkg.ErrCodeForbidden:
				pkg.Forbidden(c, appErr.Message)
			case pkg.ErrCodeNotFound:
				pkg.NotFound(c, appErr.Message)
			case pkg.ErrCodeUserExists, pkg.ErrCodeDeviceExists:
				pkg.Conflict(c, appErr.Message)
			case pkg.ErrCodeRateLimitExceeded:
				pkg.TooManyRequests(c, appErr.Message)
			default:
				pkg.BadRequest(c, appErr.Message)
			}
		default:
			pkg.InternalError(c, "internal server error")
		}
		return
	}
	pkg.InternalError(c, "internal server error")
}
