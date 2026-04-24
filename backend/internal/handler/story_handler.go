package handler

import (
	"fmt"
	"net/http"
	"strconv"

	"interactive-story/internal/domain"
	"interactive-story/internal/service"
	"interactive-story/pkg/httputil"

	"github.com/gin-gonic/gin"
)

type StoryHandler struct {
	svc       *service.StoryService
	engineSvc *service.StoryEngineService
}

func NewStoryHandler(svc *service.StoryService, engineSvc *service.StoryEngineService) *StoryHandler {
	return &StoryHandler{svc: svc, engineSvc: engineSvc}
}

func (h *StoryHandler) Create(c *gin.Context) {
	var req domain.CreateStoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httputil.Error(c, http.StatusBadRequest, "invalid request: "+err.Error())
		return
	}
	story, err := h.svc.CreateStory(req)
	if err != nil {
		httputil.Error(c, http.StatusInternalServerError, "failed to create story")
		return
	}
	httputil.Success(c, story)
}

func (h *StoryHandler) List(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "20"))
	status := c.Query("status")

	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}
	offset := (page - 1) * pageSize

	stories, total, err := h.svc.ListStories(offset, pageSize, status)
	if err != nil {
		httputil.Error(c, http.StatusInternalServerError, "failed to list stories")
		return
	}
	httputil.Paginated(c, stories, total, page, pageSize)
}

func (h *StoryHandler) Get(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		httputil.Error(c, http.StatusBadRequest, "invalid story id")
		return
	}
	story, err := h.svc.GetStory(id)
	if err != nil {
		httputil.Error(c, http.StatusNotFound, "story not found")
		return
	}
	httputil.Success(c, story)
}

func (h *StoryHandler) Update(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		httputil.Error(c, http.StatusBadRequest, "invalid story id")
		return
	}
	var req domain.UpdateStoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httputil.Error(c, http.StatusBadRequest, "invalid request: "+err.Error())
		return
	}
	story, err := h.svc.UpdateStory(id, req)
	if err != nil {
		httputil.Error(c, http.StatusInternalServerError, "failed to update story")
		return
	}
	httputil.Success(c, story)
}

func (h *StoryHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		httputil.Error(c, http.StatusBadRequest, "invalid story id")
		return
	}
	if err := h.svc.DeleteStory(id); err != nil {
		httputil.Error(c, http.StatusInternalServerError, "failed to delete story")
		return
	}
	httputil.Success(c, nil)
}

func (h *StoryHandler) GetNodes(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		httputil.Error(c, http.StatusBadRequest, "invalid story id")
		return
	}
	nodes, err := h.svc.GetNodes(id)
	if err != nil {
		httputil.Error(c, http.StatusInternalServerError, "failed to get nodes")
		return
	}
	httputil.Success(c, nodes)
}

func (h *StoryHandler) UpdateNodeGraph(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		httputil.Error(c, http.StatusBadRequest, "invalid story id")
		return
	}
	var update service.NodeGraphUpdate
	if err := c.ShouldBindJSON(&update); err != nil {
		httputil.Error(c, http.StatusBadRequest, "invalid request: "+err.Error())
		return
	}
	if err := h.svc.UpdateNodeGraph(id, update); err != nil {
		httputil.Error(c, http.StatusInternalServerError, "failed to update node graph: "+err.Error())
		return
	}
	httputil.Success(c, gin.H{"message": "graph updated"})
}

// StartEngineSession handles POST /api/v1/engine/:storyId/sessions
// Starts a new engine session for playing a story.
// Request body: {"background": {"name": "背景A", "age": 7300, "tags": ["赌徒", "健康"]}}
func (h *StoryHandler) StartEngineSession(c *gin.Context) {
	storyID, err := strconv.ParseInt(c.Param("storyId"), 10, 64)
	if err != nil {
		httputil.Error(c, http.StatusBadRequest, "invalid story ID")
		return
	}

	var req struct {
		Background service.Background `json:"background"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		httputil.Error(c, http.StatusBadRequest, "invalid request body")
		return
	}

	session, err := h.engineSvc.StartSession(storyID, req.Background)
	if err != nil {
		httputil.Error(c, http.StatusInternalServerError, fmt.Sprintf("failed to start session: %v", err))
		return
	}

	httputil.Success(c, session)
}

// ProcessEngineAction handles POST /api/v1/engine/sessions/:sessionId/action
// Processes a player action in an engine session.
// Request body: {"type": "choice", "content": "进入赌局"}
func (h *StoryHandler) ProcessEngineAction(c *gin.Context) {
	sessionID, err := strconv.ParseInt(c.Param("sessionId"), 10, 64)
	if err != nil {
		httputil.Error(c, http.StatusBadRequest, "invalid session ID")
		return
	}

	var req struct {
		Type    string                 `json:"type"`
		Content string                 `json:"content"`
		Params  map[string]interface{} `json:"params,omitempty"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		httputil.Error(c, http.StatusBadRequest, "invalid request body")
		return
	}

	action := domain.Action{
		Type:    req.Type,
		Content: req.Content,
		Params:  req.Params,
	}

	result, err := h.engineSvc.ProcessAction(sessionID, action)
	if err != nil {
		httputil.Error(c, http.StatusInternalServerError, fmt.Sprintf("failed to process action: %v", err))
		return
	}

	httputil.Success(c, result)
}

// GetEngineContext handles GET /api/v1/engine/sessions/:sessionId/context
// Returns the current narrative context for an engine session.
func (h *StoryHandler) GetEngineContext(c *gin.Context) {
	sessionID, err := strconv.ParseInt(c.Param("sessionId"), 10, 64)
	if err != nil {
		httputil.Error(c, http.StatusBadRequest, "invalid session ID")
		return
	}

	ctx, err := h.engineSvc.GetContext(sessionID)
	if err != nil {
		httputil.Error(c, http.StatusInternalServerError, fmt.Sprintf("failed to get context: %v", err))
		return
	}

	httputil.Success(c, ctx)
}

// ExportEngineStory handles GET /api/v1/engine/sessions/:sessionId/export
// Exports the complete story as text with causality summary.
func (h *StoryHandler) ExportEngineStory(c *gin.Context) {
	sessionID, err := strconv.ParseInt(c.Param("sessionId"), 10, 64)
	if err != nil {
		httputil.Error(c, http.StatusBadRequest, "invalid session ID")
		return
	}

	text, err := h.engineSvc.ExportStory(sessionID)
	if err != nil {
		httputil.Error(c, http.StatusInternalServerError, fmt.Sprintf("failed to export story: %v", err))
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "data": text})
}
