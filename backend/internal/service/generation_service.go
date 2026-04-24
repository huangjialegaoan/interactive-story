package service

import (
	"encoding/json"
	"fmt"
	"log"
	"strings"
	"sync"
	"time"

	"interactive-story/internal/domain"
	"interactive-story/internal/repository"
	"interactive-story/pkg/imageclient"
	"interactive-story/pkg/llmclient"
)

type GenerationService struct {
	storyRepo repository.StoryRepository
	nodeRepo  repository.NodeRepository
	choiceRepo repository.ChoiceRepository
	jobRepo   repository.GenerationRepository
	llm       llmclient.LLMClient
	img       imageclient.ImageClient

	// SSE subscribers per story
	mu          sync.RWMutex
	subscribers map[int64]map[chan GenerationEvent]struct{}
}

type GenerationEvent struct {
	Type    string      `json:"type"`    // "node", "image", "progress", "complete", "error"
	NodeKey string      `json:"nodeKey,omitempty"`
	Data    interface{} `json:"data,omitempty"`
}

func NewGenerationService(
	storyRepo repository.StoryRepository,
	nodeRepo repository.NodeRepository,
	choiceRepo repository.ChoiceRepository,
	jobRepo repository.GenerationRepository,
	llm llmclient.LLMClient,
	img imageclient.ImageClient,
) *GenerationService {
	return &GenerationService{
		storyRepo:   storyRepo,
		nodeRepo:    nodeRepo,
		choiceRepo:  choiceRepo,
		jobRepo:     jobRepo,
		llm:         llm,
		img:         img,
		subscribers: make(map[int64]map[chan GenerationEvent]struct{}),
	}
}

func (s *GenerationService) Subscribe(storyID int64) chan GenerationEvent {
	ch := make(chan GenerationEvent, 64)
	s.mu.Lock()
	if s.subscribers[storyID] == nil {
		s.subscribers[storyID] = make(map[chan GenerationEvent]struct{})
	}
	s.subscribers[storyID][ch] = struct{}{}
	s.mu.Unlock()
	return ch
}

func (s *GenerationService) Unsubscribe(storyID int64, ch chan GenerationEvent) {
	s.mu.Lock()
	delete(s.subscribers[storyID], ch)
	s.mu.Unlock()
	close(ch)
}

func (s *GenerationService) broadcast(storyID int64, event GenerationEvent) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for ch := range s.subscribers[storyID] {
		select {
		case ch <- event:
		default:
		}
	}
}

// GenerateFullStory generates a complete story from a premise using LLM + image generation.
func (s *GenerationService) GenerateFullStory(storyID int64, premise string) error {
	// Update story status to generating
	story, err := s.storyRepo.GetByID(storyID)
	if err != nil {
		return err
	}
	story.Status = domain.StoryStatusGenerating
	s.storyRepo.Update(story)

	s.broadcast(storyID, GenerationEvent{Type: "progress", Data: "正在生成故事结构..."})

	// Generate story outline via LLM
	outline, err := s.llm.GenerateStoryOutline(premise)
	if err != nil {
		story.Status = domain.StoryStatusDraft
		s.storyRepo.Update(story)
		s.broadcast(storyID, GenerationEvent{Type: "error", Data: err.Error()})
		return fmt.Errorf("LLM generation failed: %w", err)
	}

	// Create nodes from outline
	nodeKeyToID := make(map[string]int64)
	tempID := int64(-1)
	nodes := make([]domain.StoryNode, 0, len(outline.Nodes))
	for _, on := range outline.Nodes {
		n := domain.StoryNode{
			StoryID:     storyID,
			NodeKey:     on.NodeKey,
			Narrative:   cleanNarrative(on.Narrative),
			IsRoot:      on.IsRoot,
			ImagePrompt: on.ImagePrompt,
			PositionX:   100 + len(nodes)*200,
			PositionY:   100 + (len(nodes)%3)*150,
		}
		// Extract ending type from narrative prefix
		if meta := extractEndingMeta(on.Narrative); meta != nil {
			n.Metadata, _ = json.Marshal(meta)
		}
		nodes = append(nodes, n)
		nodeKeyToID[on.NodeKey] = tempID
		tempID--
	}

	// Bulk upsert nodes
	if err := s.nodeRepo.BulkUpsert(storyID, nodes); err != nil {
		story.Status = domain.StoryStatusDraft
		s.storyRepo.Update(story)
		s.broadcast(storyID, GenerationEvent{Type: "error", Data: "failed to save nodes"})
		return fmt.Errorf("failed to save nodes: %w", err)
	}

	// Rebuild nodeKeyToID with actual IDs
	nodeKeyToID = make(map[string]int64)
	for _, n := range nodes {
		nodeKeyToID[n.NodeKey] = n.ID
	}

	// Create choices from outline
	choices := make([]domain.StoryChoice, 0, len(outline.Choices))
	for _, oc := range outline.Choices {
		fromID, ok1 := nodeKeyToID[oc.FromNodeKey]
		toID, ok2 := nodeKeyToID[oc.ToNodeKey]
		if !ok1 || !ok2 {
			continue
		}
		choices = append(choices, domain.StoryChoice{
			StoryID:    storyID,
			FromNodeID: fromID,
			ToNodeID:   toID,
			ChoiceText: oc.ChoiceText,
			SortOrder:  oc.SortOrder,
		})
	}

	if err := s.choiceRepo.BulkReplace(storyID, choices); err != nil {
		story.Status = domain.StoryStatusDraft
		s.storyRepo.Update(story)
		s.broadcast(storyID, GenerationEvent{Type: "error", Data: "failed to save choices"})
		return fmt.Errorf("failed to save choices: %w", err)
	}

	// Report nodes done
	s.broadcast(storyID, GenerationEvent{Type: "progress", Data: "故事结构生成完成，开始生成插图..."})

	// Generate images concurrently with semaphore
	sem := make(chan struct{}, 3) // max 3 concurrent image generations
	var wg sync.WaitGroup
	for i := range nodes {
		if nodes[i].ImagePrompt == "" {
			continue
		}
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()

			n := &nodes[idx]
			s.broadcast(storyID, GenerationEvent{
				Type:    "image",
				NodeKey: n.NodeKey,
				Data:    "generating",
			})

			imgURL, err := s.img.GenerateImage(n.ImagePrompt)
			if err != nil {
				log.Printf("Image generation failed for node %s: %v", n.NodeKey, err)
				s.broadcast(storyID, GenerationEvent{
					Type:    "image",
					NodeKey: n.NodeKey,
					Data:    map[string]interface{}{"error": err.Error()},
				})
				return
			}

			n.ImageURL = imgURL
			s.nodeRepo.Update(n)
			s.broadcast(storyID, GenerationEvent{
				Type:    "image",
				NodeKey: n.NodeKey,
				Data:    map[string]interface{}{"imageUrl": imgURL},
			})
		}(i)
	}
	wg.Wait()

	// Mark story as published
	story.Status = domain.StoryStatusPublished
	s.storyRepo.Update(story)

	s.broadcast(storyID, GenerationEvent{Type: "complete", Data: "故事生成完成！"})
	return nil
}

func cleanNarrative(narrative string) string {
	// Remove ending type prefixes like [GOOD], [BAD], [NEUTRAL]
	n := narrative
	n = strings.TrimPrefix(n, "[GOOD] ")
	n = strings.TrimPrefix(n, "[BAD] ")
	n = strings.TrimPrefix(n, "[NEUTRAL] ")
	n = strings.TrimPrefix(n, "[GOOD]")
	n = strings.TrimPrefix(n, "[BAD]")
	n = strings.TrimPrefix(n, "[NEUTRAL]")
	return strings.TrimSpace(n)
}

func extractEndingMeta(narrative string) map[string]interface{} {
	if strings.HasPrefix(narrative, "[GOOD]") {
		return map[string]interface{}{"ending_type": "good"}
	}
	if strings.HasPrefix(narrative, "[BAD]") {
		return map[string]interface{}{"ending_type": "bad"}
	}
	if strings.HasPrefix(narrative, "[NEUTRAL]") {
		return map[string]interface{}{"ending_type": "neutral"}
	}
	return nil
}

// StreamEvents is used by the SSE handler to stream generation events.
func (s *GenerationService) StreamEvents(storyID int64, ch chan GenerationEvent, flush func()) {
	defer s.Unsubscribe(storyID, ch)
	for event := range ch {
		data, _ := json.Marshal(event)
		_ = data
		flush()
	}
}

// CreateGenerationJob persists a generation job record.
func (s *GenerationService) CreateGenerationJob(storyID int64, jobType domain.JobType, prompt string) (*domain.GenerationJob, error) {
	job := &domain.GenerationJob{
		StoryID: storyID,
		JobType: jobType,
		Status:  domain.JobStatusPending,
		Prompt:  prompt,
	}
	if err := s.jobRepo.Create(job); err != nil {
		return nil, err
	}
	return job, nil
}

// UpdateGenerationJob updates a generation job with result or error.
func (s *GenerationService) UpdateGenerationJob(job *domain.GenerationJob, status domain.JobStatus, result interface{}, errMsg string) {
	now := time.Now()
	job.Status = status
	job.ErrorMsg = errMsg
	if result != nil {
		job.Result, _ = json.Marshal(result)
	}
	if status == domain.JobStatusRunning && job.StartedAt == nil {
		job.StartedAt = &now
	}
	if status == domain.JobStatusCompleted || status == domain.JobStatusFailed {
		job.FinishedAt = &now
	}
	s.jobRepo.Update(job)
}
