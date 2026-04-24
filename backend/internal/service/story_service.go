package service

import (
	"interactive-story/internal/domain"
	"interactive-story/internal/repository"
)

type StoryService struct {
	storyRepo  repository.StoryRepository
	nodeRepo   repository.NodeRepository
	choiceRepo repository.ChoiceRepository
}

func NewStoryService(
	storyRepo repository.StoryRepository,
	nodeRepo repository.NodeRepository,
	choiceRepo repository.ChoiceRepository,
) *StoryService {
	return &StoryService{
		storyRepo:  storyRepo,
		nodeRepo:   nodeRepo,
		choiceRepo: choiceRepo,
	}
}

func (s *StoryService) CreateStory(req domain.CreateStoryRequest) (*domain.Story, error) {
	story := &domain.Story{
		Title:       req.Title,
		Description: req.Description,
		Status:      domain.StoryStatusDraft,
	}
	if err := s.storyRepo.Create(story); err != nil {
		return nil, err
	}
	return story, nil
}

func (s *StoryService) GetStory(id int64) (*domain.StoryWithGraph, error) {
	story, err := s.storyRepo.GetByID(id)
	if err != nil {
		return nil, err
	}
	nodes, err := s.nodeRepo.ListByStory(id)
	if err != nil {
		return nil, err
	}
	choices, err := s.choiceRepo.ListByStory(id)
	if err != nil {
		return nil, err
	}
	return &domain.StoryWithGraph{
		Story:   *story,
		Nodes:   nodes,
		Choices: choices,
	}, nil
}

func (s *StoryService) ListStories(offset, limit int, status string) ([]domain.Story, int, error) {
	return s.storyRepo.List(offset, limit, status)
}

func (s *StoryService) UpdateStory(id int64, req domain.UpdateStoryRequest) (*domain.Story, error) {
	story, err := s.storyRepo.GetByID(id)
	if err != nil {
		return nil, err
	}
	if req.Title != nil {
		story.Title = *req.Title
	}
	if req.Description != nil {
		story.Description = *req.Description
	}
	if req.CoverImageURL != nil {
		story.CoverImageURL = *req.CoverImageURL
	}
	if req.Status != nil {
		story.Status = domain.StoryStatus(*req.Status)
	}
	if err := s.storyRepo.Update(story); err != nil {
		return nil, err
	}
	return story, nil
}

func (s *StoryService) DeleteStory(id int64) error {
	return s.storyRepo.Delete(id)
}

func (s *StoryService) GetNodes(storyID int64) ([]domain.StoryNode, error) {
	return s.nodeRepo.ListByStory(storyID)
}

type NodeGraphUpdate struct {
	Nodes   []domain.StoryNode  `json:"nodes"`
	Choices []domain.StoryChoice `json:"choices"`
}

func (s *StoryService) UpdateNodeGraph(storyID int64, update NodeGraphUpdate) error {
	// Build a map of temp negative IDs → real IDs from the upsert result.
	// BulkUpsert updates node IDs in place: new nodes (id <= 0) get their
	// real DB ID via LastInsertId, existing nodes keep their ID.
	// We need to track the original temp IDs before upsert to remap choices.

	// Snapshot original temp IDs before upsert mutates them
	tempToNodeKey := make(map[int64]string)
	for _, n := range update.Nodes {
		if n.ID <= 0 {
			tempToNodeKey[n.ID] = n.NodeKey
		}
	}

	if err := s.nodeRepo.BulkUpsert(storyID, update.Nodes); err != nil {
		return err
	}

	// Build nodeKey → real ID mapping from the upserted nodes
	nodeKeyToID := make(map[string]int64)
	for _, n := range update.Nodes {
		nodeKeyToID[n.NodeKey] = n.ID
	}

	// Remap temp negative IDs in choices to real DB IDs
	for i := range update.Choices {
		c := &update.Choices[i]
		c.StoryID = storyID
		if c.FromNodeID < 0 {
			if key, ok := tempToNodeKey[c.FromNodeID]; ok {
				c.FromNodeID = nodeKeyToID[key]
			}
		}
		if c.ToNodeID < 0 {
			if key, ok := tempToNodeKey[c.ToNodeID]; ok {
				c.ToNodeID = nodeKeyToID[key]
			}
		}
	}

	return s.choiceRepo.BulkReplace(storyID, update.Choices)
}
