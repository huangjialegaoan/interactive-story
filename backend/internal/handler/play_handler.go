package handler

import (
	"net/http"
	"strconv"

	"interactive-story/internal/service"
	"interactive-story/pkg/httputil"

	"github.com/gin-gonic/gin"
)

type PlayHandler struct {
	svc *service.PlayService
}

func NewPlayHandler(svc *service.PlayService) *PlayHandler {
	return &PlayHandler{svc: svc}
}

func (h *PlayHandler) Start(c *gin.Context) {
	storyID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		httputil.Error(c, http.StatusBadRequest, "invalid story id")
		return
	}
	result, err := h.svc.StartSession(storyID)
	if err != nil {
		httputil.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	httputil.Success(c, result)
}

func (h *PlayHandler) Choice(c *gin.Context) {
	sessionID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		httputil.Error(c, http.StatusBadRequest, "invalid session id")
		return
	}
	var req struct {
		ChoiceID int64 `json:"choiceId"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		httputil.Error(c, http.StatusBadRequest, "invalid request: "+err.Error())
		return
	}
	result, err := h.svc.MakeChoice(sessionID, req.ChoiceID)
	if err != nil {
		httputil.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	httputil.Success(c, result)
}

func (h *PlayHandler) GetSession(c *gin.Context) {
	sessionID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		httputil.Error(c, http.StatusBadRequest, "invalid session id")
		return
	}
	result, err := h.svc.GetSession(sessionID)
	if err != nil {
		httputil.Error(c, http.StatusNotFound, err.Error())
		return
	}
	httputil.Success(c, result)
}
