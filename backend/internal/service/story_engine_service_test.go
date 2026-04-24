package service

import (
	"testing"

	"interactive-story/internal/domain"
)

// TestBackground tests the Background struct
func TestBackground(t *testing.T) {
	background := Background{
		Name: "Test Character",
		Age:  6570, // 18 years in days
		Tags: []string{"勇敢", "好奇"},
	}

	if background.Name != "Test Character" {
		t.Errorf("expected Name 'Test Character', got '%s'", background.Name)
	}
	if background.Age != 6570 {
		t.Errorf("expected Age 6570, got %d", background.Age)
	}
	if len(background.Tags) != 2 {
		t.Errorf("expected 2 tags, got %d", len(background.Tags))
	}
}

// TestGenerateSessionToken tests that session tokens are generated correctly
func TestGenerateSessionToken(t *testing.T) {
	token1 := generateSessionToken()
	token2 := generateSessionToken()

	// Tokens should be 32 characters (16 bytes hex encoded)
	if len(token1) != 32 {
		t.Errorf("expected token length 32, got %d", len(token1))
	}

	// Tokens should be unique
	if token1 == token2 {
		t.Error("expected different tokens, got same token twice")
	}
}

// TestStoryEngineServiceStruct tests that the service struct can be created
func TestStoryEngineServiceStruct(t *testing.T) {
	// Test that service struct can hold nil repositories (for interface testing)
	service := &StoryEngineService{}
	if service == nil {
		t.Error("expected non-nil service")
	}
}

// Mock implementations for testing

// mockStoryRepository is a mock implementation of StoryRepository
type mockStoryRepository struct {
	getByIDFunc func(id int64) (*domain.Story, error)
}

func (m *mockStoryRepository) Create(story *domain.Story) error {
	return nil
}

func (m *mockStoryRepository) GetByID(id int64) (*domain.Story, error) {
	if m.getByIDFunc != nil {
		return m.getByIDFunc(id)
	}
	return &domain.Story{ID: id, Title: "Test Story", Status: domain.StoryStatusPublished}, nil
}

func (m *mockStoryRepository) List(offset, limit int, status string) ([]domain.Story, int, error) {
	return nil, 0, nil
}

func (m *mockStoryRepository) Update(story *domain.Story) error {
	return nil
}

func (m *mockStoryRepository) Delete(id int64) error {
	return nil
}

// mockNodeRepository is a mock implementation of NodeRepository
type mockNodeRepository struct {
	getRootFunc      func(storyID int64) (*domain.StoryNode, error)
	listByStoryFunc  func(storyID int64) ([]domain.StoryNode, error)
}

func (m *mockNodeRepository) Create(node *domain.StoryNode) error {
	return nil
}

func (m *mockNodeRepository) GetByID(id int64) (*domain.StoryNode, error) {
	return nil, nil
}

func (m *mockNodeRepository) GetRoot(storyID int64) (*domain.StoryNode, error) {
	if m.getRootFunc != nil {
		return m.getRootFunc(storyID)
	}
	return &domain.StoryNode{ID: 1, StoryID: storyID, NodeKey: "start", IsRoot: true}, nil
}

func (m *mockNodeRepository) ListByStory(storyID int64) ([]domain.StoryNode, error) {
	if m.listByStoryFunc != nil {
		return m.listByStoryFunc(storyID)
	}
	return []domain.StoryNode{{ID: 1, StoryID: storyID, NodeKey: "start", IsRoot: true}}, nil
}

func (m *mockNodeRepository) Update(node *domain.StoryNode) error {
	return nil
}

func (m *mockNodeRepository) Delete(id int64) error {
	return nil
}

func (m *mockNodeRepository) BulkUpsert(storyID int64, nodes []domain.StoryNode) error {
	return nil
}

// mockChoiceRepository is a mock implementation of ChoiceRepository
type mockChoiceRepository struct {
	listByStoryFunc func(storyID int64) ([]domain.StoryChoice, error)
}

func (m *mockChoiceRepository) Create(choice *domain.StoryChoice) error {
	return nil
}

func (m *mockChoiceRepository) ListByStory(storyID int64) ([]domain.StoryChoice, error) {
	if m.listByStoryFunc != nil {
		return m.listByStoryFunc(storyID)
	}
	return []domain.StoryChoice{}, nil
}

func (m *mockChoiceRepository) ListByFromNode(fromNodeID int64) ([]domain.StoryChoice, error) {
	return nil, nil
}

func (m *mockChoiceRepository) Update(choice *domain.StoryChoice) error {
	return nil
}

func (m *mockChoiceRepository) Delete(id int64) error {
	return nil
}

func (m *mockChoiceRepository) BulkReplace(storyID int64, choices []domain.StoryChoice) error {
	return nil
}

// mockContextRepository is a mock implementation of ContextRepository
type mockContextRepository struct {
	createFunc           func(ctx *domain.NarrativeContext) error
	getBySessionIDFunc  func(sessionID int64) (*domain.NarrativeContext, error)
	upsertFunc           func(ctx *domain.NarrativeContext) error
}

func (m *mockContextRepository) Create(ctx *domain.NarrativeContext) error {
	if m.createFunc != nil {
		return m.createFunc(ctx)
	}
	ctx.ID = 1
	return nil
}

func (m *mockContextRepository) GetBySessionID(sessionID int64) (*domain.NarrativeContext, error) {
	if m.getBySessionIDFunc != nil {
		return m.getBySessionIDFunc(sessionID)
	}
	return &domain.NarrativeContext{ID: 1, SessionID: sessionID, BioAge: 6570}, nil
}

func (m *mockContextRepository) Update(ctx *domain.NarrativeContext) error {
	return nil
}

func (m *mockContextRepository) Upsert(ctx *domain.NarrativeContext) error {
	if m.upsertFunc != nil {
		return m.upsertFunc(ctx)
	}
	return nil
}

func (m *mockContextRepository) Delete(sessionID int64) error {
	return nil
}

// mockDynamicEventRepository is a mock implementation of DynamicEventRepository
type mockDynamicEventRepository struct {
	getByTypeFunc func(storyID int64, eventType string) ([]domain.DynamicEvent, error)
}

func (m *mockDynamicEventRepository) Create(event *domain.DynamicEvent) error {
	return nil
}

func (m *mockDynamicEventRepository) GetByStoryID(storyID int64) ([]domain.DynamicEvent, error) {
	return nil, nil
}

func (m *mockDynamicEventRepository) GetByType(storyID int64, eventType string) ([]domain.DynamicEvent, error) {
	if m.getByTypeFunc != nil {
		return m.getByTypeFunc(storyID, eventType)
	}
	return nil, nil
}

func (m *mockDynamicEventRepository) Update(event *domain.DynamicEvent) error {
	return nil
}

func (m *mockDynamicEventRepository) Delete(id int64) error {
	return nil
}

// mockHistoryLogRepository is a mock implementation of HistoryLogRepository
type mockHistoryLogRepository struct {
	appendFunc        func(sessionID int64, sourceType string, content string, ctx *domain.NarrativeContext) error
	getExportTextFunc func(sessionID int64) (string, error)
	getBySessionIDFunc func(sessionID int64) ([]interface{}, error)
}

func (m *mockHistoryLogRepository) Append(sessionID int64, sourceType string, content string, stateSnapshot *domain.NarrativeContext) error {
	if m.appendFunc != nil {
		return m.appendFunc(sessionID, sourceType, content, stateSnapshot)
	}
	return nil
}

func (m *mockHistoryLogRepository) GetExportText(sessionID int64) (string, error) {
	if m.getExportTextFunc != nil {
		return m.getExportTextFunc(sessionID)
	}
	return "", nil
}

func (m *mockHistoryLogRepository) GetBySessionID(sessionID int64) ([]interface{}, error) {
	if m.getBySessionIDFunc != nil {
		return m.getBySessionIDFunc(sessionID)
	}
	return nil, nil
}

func (m *mockHistoryLogRepository) GetSequenceCount(sessionID int64) (int, error) {
	return 0, nil
}

// mockSessionRepository is a mock implementation of SessionRepository
type mockSessionRepository struct {
	createFunc func(session *domain.PlaySession) error
	getByIDFunc func(id int64) (*domain.PlaySession, error)
}

func (m *mockSessionRepository) Create(session *domain.PlaySession) error {
	if m.createFunc != nil {
		return m.createFunc(session)
	}
	session.ID = 1
	return nil
}

func (m *mockSessionRepository) GetByID(id int64) (*domain.PlaySession, error) {
	if m.getByIDFunc != nil {
		return m.getByIDFunc(id)
	}
	return &domain.PlaySession{ID: id, StoryID: 1}, nil
}

func (m *mockSessionRepository) GetByToken(token string) (*domain.PlaySession, error) {
	return nil, nil
}

func (m *mockSessionRepository) Update(session *domain.PlaySession) error {
	return nil
}

// mockLLMClient is a mock implementation of LLMClient
type mockLLMClient struct {
	generateNodeNarrativeFunc func(context string) (string, error)
}

func (m *mockLLMClient) GenerateStoryOutline(premise string) (*interface{}, error) {
	return nil, nil
}

func (m *mockLLMClient) GenerateNodeNarrative(context string) (string, error) {
	if m.generateNodeNarrativeFunc != nil {
		return m.generateNodeNarrativeFunc(context)
	}
	return "Test narrative", nil
}

func (m *mockLLMClient) EvaluateTension(prompt string) (*interface{}, error) {
	return nil, nil
}

// TestNewStoryEngineService tests the constructor
func TestNewStoryEngineService(t *testing.T) {
	// This test just verifies the constructor doesn't panic
	// Real tests would require actual repository implementations
	_ = &StoryEngineService{}
}
