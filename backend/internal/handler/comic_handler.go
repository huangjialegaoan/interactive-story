package handler

import (
	"net/http"
	"strconv"

	"interactive-story/internal/service"
	"interactive-story/pkg/httputil"

	"github.com/gin-gonic/gin"
)

type ComicHandler struct {
	svc *service.ComicService
}

func NewComicHandler(svc *service.ComicService) *ComicHandler {
	return &ComicHandler{svc: svc}
}

func (h *ComicHandler) GetComic(c *gin.Context) {
	sessionID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		httputil.Error(c, http.StatusBadRequest, "invalid session id")
		return
	}
	comic, err := h.svc.GetComic(sessionID)
	if err != nil {
		httputil.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	httputil.Success(c, comic)
}
