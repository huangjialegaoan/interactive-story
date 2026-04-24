package handler

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"

	"interactive-story/internal/service"
	"interactive-story/pkg/httputil"

	"github.com/gin-gonic/gin"
)

type GenerationHandler struct {
	svc *service.GenerationService
}

func NewGenerationHandler(svc *service.GenerationService) *GenerationHandler {
	return &GenerationHandler{svc: svc}
}

func (h *GenerationHandler) Generate(c *gin.Context) {
	storyID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		httputil.Error(c, http.StatusBadRequest, "invalid story id")
		return
	}
	var req struct {
		Premise string `json:"premise" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		httputil.Error(c, http.StatusBadRequest, "invalid request: "+err.Error())
		return
	}

	// Run generation in background
	go func() {
		if err := h.svc.GenerateFullStory(storyID, req.Premise); err != nil {
			fmt.Printf("Generation failed for story %d: %v\n", storyID, err)
		}
	}()

	httputil.Success(c, gin.H{"message": "generation started"})
}

func (h *GenerationHandler) Stream(c *gin.Context) {
	storyID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.Status(http.StatusBadRequest)
		return
	}

	c.Header("Content-Type", "text/event-stream")
	c.Header("Cache-Control", "no-cache")
	c.Header("Connection", "keep-alive")
	c.Header("Access-Control-Allow-Origin", "*")

	ch := h.svc.Subscribe(storyID)
	flusher, ok := c.Writer.(http.Flusher)
	if !ok {
		c.Status(http.StatusInternalServerError)
		return
	}

	c.Stream(func(w io.Writer) bool {
		select {
		case event, ok := <-ch:
			if !ok {
				return false
			}
			data, _ := json.Marshal(event)
			fmt.Fprintf(w, "data: %s\n\n", string(data))
			flusher.Flush()
			return true
		case <-c.Request.Context().Done():
			h.svc.Unsubscribe(storyID, ch)
			return false
		}
	})
}
