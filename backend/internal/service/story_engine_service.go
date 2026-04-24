package service

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"

	"interactive-story/internal/domain"
	"interactive-story/internal/repository"
	"interactive-story/pkg/llmclient"
)

// Background represents a character's starting background package.
type Background struct {
	Name string   `json:"name"`
	Age  int      `json:"age"` // age in days
	Tags []string `json:"tags"`
}

// StoryEngineService orchestrates story sessions using DynamicEngine and StoryRunner.
type StoryEngineService struct {
	storyRepo   repository.StoryRepository
	nodeRepo    repository.NodeRepository
	choiceRepo  repository.ChoiceRepository
	ctxRepo     repository.ContextRepository
	eventRepo   repository.DynamicEventRepository
	historyRepo repository.HistoryLogRepository
	sessionRepo repository.SessionRepository
	llm         llmclient.LLMClient
}

// NewStoryEngineService creates a new StoryEngineService.
func NewStoryEngineService(
	storyRepo repository.StoryRepository,
	nodeRepo repository.NodeRepository,
	choiceRepo repository.ChoiceRepository,
	ctxRepo repository.ContextRepository,
	eventRepo repository.DynamicEventRepository,
	historyRepo repository.HistoryLogRepository,
	sessionRepo repository.SessionRepository,
	llm llmclient.LLMClient,
) *StoryEngineService {
	return &StoryEngineService{
		storyRepo:   storyRepo,
		nodeRepo:    nodeRepo,
		choiceRepo:  choiceRepo,
		ctxRepo:     ctxRepo,
		eventRepo:   eventRepo,
		historyRepo: historyRepo,
		sessionRepo: sessionRepo,
		llm:         llm,
	}
}

// StartSession creates a new play session with initial context.
func (s *StoryEngineService) StartSession(storyID int64, background Background) (*domain.PlaySession, error) {
	// 1. Verify story exists (GetByID returns error if not found)
	_, err := s.storyRepo.GetByID(storyID)
	if err != nil {
		return nil, fmt.Errorf("story not found: %w", err)
	}

	// 2. Find root node for initial path history
	root, err := s.nodeRepo.GetRoot(storyID)
	if err != nil {
		return nil, fmt.Errorf("no root node found: %w", err)
	}

	// 3. Create play session using existing session repo
	token := generateSessionToken()
	pathHistory, _ := json.Marshal([]int64{root.ID})
	session := &domain.PlaySession{
		StoryID:       storyID,
		SessionToken:  token,
		CurrentNodeID: &root.ID,
		PathHistory:   pathHistory,
	}
	if err := s.sessionRepo.Create(session); err != nil {
		return nil, fmt.Errorf("failed to create session: %w", err)
	}

	// 4. Build node graph from story nodes and choices
	nodes, err := s.nodeRepo.ListByStory(storyID)
	if err != nil {
		return nil, fmt.Errorf("failed to get nodes: %w", err)
	}
	choices, err := s.choiceRepo.ListByStory(storyID)
	if err != nil {
		return nil, fmt.Errorf("failed to get choices: %w", err)
	}
	graph := &domain.NodeGraph{
		Nodes:   nodes,
		Choices: choices,
	}

	// 5. Create narrative context linked to session
	ctx := &domain.NarrativeContext{
		SessionID:          session.ID,
		BioAge:             background.Age,
		ChronoAge:          background.Age,
		Tags:               background.Tags,
		TensionScore:       0.0,
		StepsSinceConflict: 0,
		Metadata:           json.RawMessage(`{}`),
	}
	if err := s.ctxRepo.Create(ctx); err != nil {
		return nil, fmt.Errorf("failed to create context: %w", err)
	}

	// 6. Execute initial node to get starting narrative
	dynEngine := domain.NewDynamicEngine(s.eventRepo, s.ctxRepo, s.llm)
	runner := domain.NewStoryRunner(storyID, graph, dynEngine, ctx)

	// Execute root node (action type "start" triggers root node matching)
	result, err := runner.NextStep(domain.Action{Type: "start", Content: ""})
	if err != nil {
		// Log error but don't fail session creation
	} else {
		// Write initial narrative to history
		if result != nil && result.Content != "" {
			s.historyRepo.Append(session.ID, repository.SourceNode, result.Content, ctx)
		}
	}

	return session, nil
}

// ProcessAction handles a player action and returns the narrative result.
func (s *StoryEngineService) ProcessAction(sessionID int64, action domain.Action) (*domain.NarrativeResult, error) {
	// 1. Get session to find story ID
	session, err := s.sessionRepo.GetByID(sessionID)
	if err != nil {
		return nil, fmt.Errorf("session not found: %w", err)
	}

	// 2. Get context from DB
	ctx, err := s.ctxRepo.GetBySessionID(sessionID)
	if err != nil {
		return nil, fmt.Errorf("failed to get context: %w", err)
	}
	if ctx == nil {
		return nil, fmt.Errorf("context not found for session")
	}

	// 3. Build node graph
	nodes, err := s.nodeRepo.ListByStory(session.StoryID)
	if err != nil {
		return nil, fmt.Errorf("failed to get nodes: %w", err)
	}
	choices, err := s.choiceRepo.ListByStory(session.StoryID)
	if err != nil {
		return nil, fmt.Errorf("failed to get choices: %w", err)
	}
	graph := &domain.NodeGraph{
		Nodes:   nodes,
		Choices: choices,
	}

	// 4. Build dynamic engine
	dynEngine := domain.NewDynamicEngine(s.eventRepo, s.ctxRepo, s.llm)

	// 5. Build story runner
	runner := domain.NewStoryRunner(session.StoryID, graph, dynEngine, ctx)

	// 6. Execute next step
	result, err := runner.NextStep(action)
	if err != nil {
		return nil, fmt.Errorf("failed to execute step: %w", err)
	}

	// 6. Write to history log
	if result != nil {
		sourceType := repository.SourceType(result.SourceType)
		if err := s.historyRepo.Append(sessionID, sourceType, result.Content, ctx); err != nil {
			// Log error but don't fail the step
		}
	}

	// 7. Update context in DB
	if err := s.ctxRepo.Upsert(ctx); err != nil {
		// Log error but don't fail
	}

	return result, nil
}

// GetContext returns the current narrative context for a session.
func (s *StoryEngineService) GetContext(sessionID int64) (*domain.NarrativeContext, error) {
	return s.ctxRepo.GetBySessionID(sessionID)
}

// ExportStory returns the full story text with causality summary.
func (s *StoryEngineService) ExportStory(sessionID int64) (string, error) {
	// Get export text (concatenated narrative)
	text, err := s.historyRepo.GetExportText(sessionID)
	if err != nil {
		return "", fmt.Errorf("failed to get export text: %w", err)
	}

	// Get history logs for causality summary
	logs, err := s.historyRepo.GetBySessionID(sessionID)
	if err != nil {
		return text, nil // return without summary if error
	}

	// Generate causality summary
	summary := s.generateCausalitySummary(logs)
	if summary != "" {
		text = text + "\n\n" + summary
	}

	return text, nil
}

// generateCausalitySummary generates a one-paragraph summary of character's life.
func (s *StoryEngineService) generateCausalitySummary(logs []repository.HistoryLogEntry) string {
	if len(logs) == 0 || s.llm == nil {
		return ""
	}

	// Extract relevant info from logs for summary generation
	var logSummary []string
	for i, log := range logs {
		if i >= 20 {
			break // cap at 20 entries for prompt size
		}
		logSummary = append(logSummary, fmt.Sprintf("[%s] %s", log.SourceType, log.Content))
	}

	// Build prompt for AI to generate summary
	prompt := fmt.Sprintf(`根据以下故事记录，生成一段简洁的人生因果总结（2-3句中文）：
%v

要求：
- 概括角色从年轻到结局的人生轨迹
- 提到关键标签的获得和影响
- 有文学性和情感深度
- 只返回总结文字，不要"因果总结："这样的前缀`, logSummary)

	summary, err := s.llm.GenerateNodeNarrative(prompt)
	if err != nil {
		return ""
	}
	return "【因果总结】" + summary
}

// generateSessionToken generates a random session token.
func generateSessionToken() string {
	b := make([]byte, 16)
	rand.Read(b)
	return hex.EncodeToString(b)
}
