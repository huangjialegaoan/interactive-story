package handler

import (
	"errors"
	"net/http"

	"interactive-story/internal/domain"
	"interactive-story/internal/service"
	"interactive-story/pkg/httputil"

	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	authSvc *service.AuthService
}

func NewAuthHandler(authSvc *service.AuthService) *AuthHandler {
	return &AuthHandler{authSvc: authSvc}
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req domain.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httputil.Error(c, http.StatusBadRequest, "invalid request: "+err.Error())
		return
	}

	resp, err := h.authSvc.Login(req)
	if err != nil {
		if errors.Is(err, service.ErrInvalidCredentials) {
			httputil.Error(c, http.StatusUnauthorized, "invalid username or password")
			return
		}
		httputil.Error(c, http.StatusInternalServerError, "login failed")
		return
	}

	httputil.Success(c, resp)
}

func (h *AuthHandler) Register(c *gin.Context) {
	var req domain.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httputil.Error(c, http.StatusBadRequest, "invalid request: "+err.Error())
		return
	}

	resp, err := h.authSvc.Register(req)
	if err != nil {
		if errors.Is(err, service.ErrUserExists) {
			httputil.Error(c, http.StatusConflict, "username already exists")
			return
		}
		httputil.Error(c, http.StatusInternalServerError, "registration failed")
		return
	}

	httputil.Success(c, resp)
}

func (h *AuthHandler) Me(c *gin.Context) {
	user, exists := c.Get("user")
	if !exists {
		httputil.Error(c, http.StatusUnauthorized, "not authenticated")
		return
	}
	httputil.Success(c, user)
}
