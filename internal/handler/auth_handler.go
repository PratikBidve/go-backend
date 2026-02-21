package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"github.com/prateekbidve/go-backend/internal/dto"
	"github.com/prateekbidve/go-backend/internal/middleware"
	"github.com/prateekbidve/go-backend/internal/service"
	"github.com/prateekbidve/go-backend/pkg/utils"
)

type AuthHandler struct {
	authService service.AuthService
	logger      *zap.Logger
}

func NewAuthHandler(authService service.AuthService, logger *zap.Logger) *AuthHandler {
	return &AuthHandler{authService: authService, logger: logger}
}

func (h *AuthHandler) Register(c *gin.Context) {
	var req dto.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.RespondBadRequest(c, err.Error())
		return
	}

	resp, err := h.authService.Register(c.Request.Context(), req)
	if err != nil {
		switch err {
		case service.ErrUserAlreadyExists:
			utils.RespondError(c, http.StatusConflict, err.Error())
		default:
			h.logger.Error("register failed", zap.Error(err))
			utils.RespondInternalError(c, "failed to register user")
		}
		return
	}

	utils.RespondCreated(c, "user registered successfully", resp)
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req dto.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.RespondBadRequest(c, err.Error())
		return
	}

	resp, err := h.authService.Login(c.Request.Context(), req)
	if err != nil {
		switch err {
		case service.ErrInvalidCredentials:
			utils.RespondUnauthorized(c, err.Error())
		default:
			h.logger.Error("login failed", zap.Error(err))
			utils.RespondInternalError(c, "failed to login")
		}
		return
	}

	utils.RespondOK(c, "login successful", resp)
}

func (h *AuthHandler) RefreshToken(c *gin.Context) {
	var req dto.RefreshRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.RespondBadRequest(c, err.Error())
		return
	}

	resp, err := h.authService.RefreshToken(c.Request.Context(), req.RefreshToken)
	if err != nil {
		switch err {
		case service.ErrInvalidToken, service.ErrTokenBlacklisted:
			utils.RespondUnauthorized(c, err.Error())
		default:
			h.logger.Error("refresh token failed", zap.Error(err))
			utils.RespondInternalError(c, "failed to refresh token")
		}
		return
	}

	utils.RespondOK(c, "token refreshed", resp)
}

func (h *AuthHandler) Logout(c *gin.Context) {
	var req dto.RefreshRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.RespondBadRequest(c, err.Error())
		return
	}

	if err := h.authService.Logout(c.Request.Context(), req.RefreshToken); err != nil {
		h.logger.Error("logout failed", zap.Error(err))
		utils.RespondInternalError(c, "failed to logout")
		return
	}

	utils.RespondOK(c, "logged out successfully", nil)
}

func (h *AuthHandler) Me(c *gin.Context) {
	userID, ok := middleware.GetUserIDFromContext(c)
	if !ok {
		utils.RespondUnauthorized(c, "user not found in context")
		return
	}

	resp, err := h.authService.GetUserByID(c.Request.Context(), userID)
	if err != nil {
		switch err {
		case service.ErrUserNotFound:
			utils.RespondNotFound(c, err.Error())
		default:
			h.logger.Error("get user failed", zap.Error(err))
			utils.RespondInternalError(c, "failed to get user")
		}
		return
	}

	utils.RespondOK(c, "user profile", resp)
}
