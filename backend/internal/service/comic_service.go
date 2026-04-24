package service

import (
	"encoding/json"
	"fmt"
	"time"

	"interactive-story/internal/domain"
	"interactive-story/internal/repository"
)

type ComicService struct {
	storyRepo   repository.StoryRepository
	nodeRepo    repository.NodeRepository
	choiceRepo  repository.ChoiceRepository
	sessionRepo repository.SessionRepository
}

func NewComicService(
	storyRepo repository.StoryRepository,
	nodeRepo repository.NodeRepository,
	choiceRepo repository.ChoiceRepository,
	sessionRepo repository.SessionRepository,
) *ComicService {
	return &ComicService{
		storyRepo:   storyRepo,
		nodeRepo:    nodeRepo,
		choiceRepo:  choiceRepo,
		sessionRepo: sessionRepo,
	}
}

type ComicPanelData struct {
	PanelNumber int    `json:"panelNumber"`
	ImageURL    string `json:"imageUrl"`
	Narrative   string `json:"narrative"`
	ChoiceMade  string `json:"choiceMade"`
}

type ComicData struct {
	StoryTitle  string           `json:"storyTitle"`
	EndingType  string           `json:"endingType"`
	CompletedAt string           `json:"completedAt"`
	Panels      []ComicPanelData `json:"panels"`
}

func (s *ComicService) GetComic(sessionID int64) (*ComicData, error) {
	session, err := s.sessionRepo.GetByID(sessionID)
	if err != nil {
		return nil, fmt.Errorf("session not found: %w", err)
	}
	if session.CompletedAt == nil {
		return nil, fmt.Errorf("session not completed yet")
	}

	story, err := s.storyRepo.GetByID(session.StoryID)
	if err != nil {
		return nil, err
	}

	// Parse path history
	var nodeIDs []int64
	if err := json.Unmarshal(session.PathHistory, &nodeIDs); err != nil {
		return nil, fmt.Errorf("invalid path history: %w", err)
	}

	// Load all nodes and choices for lookup
	allNodes, err := s.nodeRepo.ListByStory(session.StoryID)
	if err != nil {
		return nil, err
	}
	nodeMap := make(map[int64]*domain.StoryNode)
	for i := range allNodes {
		nodeMap[allNodes[i].ID] = &allNodes[i]
	}

	allChoices, err := s.choiceRepo.ListByStory(session.StoryID)
	if err != nil {
		return nil, err
	}

	// Build panels
	panels := make([]ComicPanelData, 0, len(nodeIDs))
	for i, nodeID := range nodeIDs {
		node, ok := nodeMap[nodeID]
		if !ok {
			continue
		}

		choiceMade := ""
		if i > 0 {
			// Find the choice that led to this node from the previous node
			prevID := nodeIDs[i-1]
			for _, c := range allChoices {
				if c.FromNodeID == prevID && c.ToNodeID == nodeID {
					choiceMade = c.ChoiceText
					break
				}
			}
		}

		panels = append(panels, ComicPanelData{
			PanelNumber: i + 1,
			ImageURL:    node.ImageURL,
			Narrative:   node.Narrative,
			ChoiceMade:  choiceMade,
		})
	}

	// Determine ending type from last node
	endingType := ""
	lastID := nodeIDs[len(nodeIDs)-1]
	if lastNode, ok := nodeMap[lastID]; ok {
		endingType = getEndingType(lastNode)
	}

	return &ComicData{
		StoryTitle:  story.Title,
		EndingType:  endingType,
		CompletedAt: session.CompletedAt.Format(time.RFC3339),
		Panels:      panels,
	}, nil
}
