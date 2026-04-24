package service

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"time"

	"interactive-story/internal/domain"
	"interactive-story/internal/repository"
)

type PlayService struct {
	storyRepo  repository.StoryRepository
	nodeRepo   repository.NodeRepository
	choiceRepo repository.ChoiceRepository
	sessionRepo repository.SessionRepository
}

func NewPlayService(
	storyRepo repository.StoryRepository,
	nodeRepo repository.NodeRepository,
	choiceRepo repository.ChoiceRepository,
	sessionRepo repository.SessionRepository,
) *PlayService {
	return &PlayService{
		storyRepo:   storyRepo,
		nodeRepo:    nodeRepo,
		choiceRepo:  choiceRepo,
		sessionRepo: sessionRepo,
	}
}

type PlayResult struct {
	Session   *domain.PlaySession `json:"session"`
	Node      *domain.StoryNode   `json:"currentNode"`
	Choices   []domain.StoryChoice `json:"choices"`
	IsComplete bool               `json:"isComplete"`
	EndingType string             `json:"endingType,omitempty"`
}

func (s *PlayService) StartSession(storyID int64) (*PlayResult, error) {
	// Verify story exists and is published
	story, err := s.storyRepo.GetByID(storyID)
	if err != nil {
		return nil, fmt.Errorf("story not found: %w", err)
	}
	if story.Status != domain.StoryStatusPublished {
		return nil, fmt.Errorf("story is not published")
	}

	// Find root node
	root, err := s.nodeRepo.GetRoot(storyID)
	if err != nil {
		return nil, fmt.Errorf("no root node found: %w", err)
	}

	// Create session
	token := generateToken()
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

	// Get choices for root node
	choices, err := s.choiceRepo.ListByFromNode(root.ID)
	if err != nil {
		return nil, err
	}

	return &PlayResult{
		Session:   session,
		Node:      root,
		Choices:   choices,
		IsComplete: len(choices) == 0,
		EndingType: getEndingType(root),
	}, nil
}

func (s *PlayService) MakeChoice(sessionID int64, choiceID int64) (*PlayResult, error) {
	session, err := s.sessionRepo.GetByID(sessionID)
	if err != nil {
		return nil, fmt.Errorf("session not found: %w", err)
	}
	if session.CompletedAt != nil {
		return nil, fmt.Errorf("session already completed")
	}

	// Validate choice belongs to current node
	choice, err := s.getChoiceFromNode(choiceID, session.CurrentNodeID)
	if err != nil {
		return nil, fmt.Errorf("invalid choice: %w", err)
	}

	// Advance to target node
	targetNode, err := s.nodeRepo.GetByID(choice.ToNodeID)
	if err != nil {
		return nil, fmt.Errorf("target node not found: %w", err)
	}

	// Update path history
	var pathHistory []int64
	json.Unmarshal(session.PathHistory, &pathHistory)
	pathHistory = append(pathHistory, targetNode.ID)
	session.PathHistory, _ = json.Marshal(pathHistory)
	session.CurrentNodeID = &targetNode.ID

	// Check if terminal node (no outgoing choices)
	choices, err := s.choiceRepo.ListByFromNode(targetNode.ID)
	if err != nil {
		return nil, err
	}

	isComplete := len(choices) == 0
	if isComplete {
		now := time.Now()
		session.CompletedAt = &now
	}

	if err := s.sessionRepo.Update(session); err != nil {
		return nil, fmt.Errorf("failed to update session: %w", err)
	}

	return &PlayResult{
		Session:   session,
		Node:      targetNode,
		Choices:   choices,
		IsComplete: isComplete,
		EndingType: getEndingType(targetNode),
	}, nil
}

func (s *PlayService) GetSession(sessionID int64) (*PlayResult, error) {
	session, err := s.sessionRepo.GetByID(sessionID)
	if err != nil {
		return nil, fmt.Errorf("session not found: %w", err)
	}

	if session.CurrentNodeID == nil {
		return nil, fmt.Errorf("session has no current node")
	}

	node, err := s.nodeRepo.GetByID(*session.CurrentNodeID)
	if err != nil {
		return nil, err
	}

	choices, err := s.choiceRepo.ListByFromNode(*session.CurrentNodeID)
	if err != nil {
		return nil, err
	}

	return &PlayResult{
		Session:   session,
		Node:      node,
		Choices:   choices,
		IsComplete: session.CompletedAt != nil,
		EndingType: getEndingType(node),
	}, nil
}

func (s *PlayService) getChoiceFromNode(choiceID int64, fromNodeID *int64) (*domain.StoryChoice, error) {
	if fromNodeID == nil {
		return nil, fmt.Errorf("no current node")
	}
	choices, err := s.choiceRepo.ListByFromNode(*fromNodeID)
	if err != nil {
		return nil, err
	}
	for _, c := range choices {
		if c.ID == choiceID {
			return &c, nil
		}
	}
	return nil, fmt.Errorf("choice not found on current node")
}

func generateToken() string {
	b := make([]byte, 16)
	rand.Read(b)
	return hex.EncodeToString(b)
}

func getEndingType(node *domain.StoryNode) string {
	if node.Metadata == nil {
		return ""
	}
	var meta map[string]interface{}
	if err := json.Unmarshal(node.Metadata, &meta); err != nil {
		return ""
	}
	if t, ok := meta["ending_type"].(string); ok {
		return t
	}
	return ""
}
