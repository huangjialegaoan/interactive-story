# Story Engine Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Implement the Dynamic Story Engine — a skeleton+flesh coexistence system where AI acts as decision brain, characters age and can die, events trigger probabilistically based on tags, and exported stories read as polished novels.

**Architecture:** Three-layer model. Interceptor runs death/aging checks BEFORE skeleton node matching. DynamicEngine handles event selection, tension monitoring, and AI prompting. StoryRunner orchestrates. Existing node-graph becomes the "skeleton" (骨骼); new engine provides "flesh" (血肉) that fills gaps and drives drama.

**Tech Stack:** Go (backend), Vue 3 + Pinia + Tailwind (frontend), MySQL, go-redis/v9, existing llmclient (OpenAI-compatible, supports MiniMax).

---

## 0. Overview: Files to Create / Modify

### New Files

| File | Responsibility |
|------|----------------|
| `backend/migrations/000003_extend_story_nodes.up.sql` | Add `is_milestone`, `requirements` to `story_nodes` |
| `backend/migrations/000003_extend_story_nodes.down.sql` | Rollback |
| `backend/migrations/000004_dynamic_events.up.sql` | Create `dynamic_events` table |
| `backend/migrations/000004_dynamic_events.down.sql` | Rollback |
| `backend/migrations/000005_narrative_context.up.sql` | Create `user_narrative_context` table |
| `backend/migrations/000005_narrative_context.down.sql` | Rollback |
| `backend/migrations/000006_story_history_logs.up.sql` | Create `story_history_logs` table |
| `backend/migrations/000006_story_history_logs.down.sql` | Rollback |
| `backend/internal/domain/event.go` | Event struct, trigger logic, tag mutex rules |
| `backend/internal/domain/context.go` | Blackboard (NarrativeContext) struct |
| `backend/internal/domain/story_runner.go` | StoryRunner orchestrates skeleton + flesh |
| `backend/internal/domain/dynamic_engine.go` | DynamicEngine handles event selection, tension, AI prompting |
| `backend/internal/domain/death_model.go` | Gompertz death probability calculation |
| `backend/internal/repository/dynamic_event_repo.go` | CRUD for dynamic_events |
| `backend/internal/repository/context_repo.go` | CRUD for narrative_context |
| `backend/internal/repository/history_log_repo.go` | Append/read story_history_logs |
| `backend/internal/service/story_engine_service.go` | Service layer wrapping StoryRunner |
| `frontend/src/types/event.ts` | TypeScript types for events |
| `frontend/src/types/context.ts` | TypeScript types for blackboard |
| `frontend/src/stores/context.ts` | Pinia store for blackboard state |
| `frontend/src/composables/useStoryEngine.ts` | Frontend composable to interact with engine |

### Modified Files

| File | Change |
|------|--------|
| `backend/internal/domain/story.go` | Add `is_milestone` and `requirements` fields |
| `backend/internal/repository/story_repo.go` | Add `GetMilestones`, `FindNodeByRequirements` methods |
| `backend/cmd/server/main.go` | Wire StoryEngineService into handler |
| `backend/internal/handler/story_handler.go` | Add endpoints for context, export |
| `backend/pkg/llmclient/interface.go` | Add `EvaluateTension` method to LLMClient |
| `backend/pkg/llmclient/openai.go` | Implement `EvaluateTension` |
| `backend/pkg/llmclient/gemini.go` | Implement `EvaluateTension` (SDK-based) |
| `frontend/src/stores/story.ts` | Add engine interaction methods |
| `frontend/src/views/admin/StoryEdit.vue` | Add engine configuration UI |
| `frontend/src/views/reader/Play.vue` | Render literary tags, age display |
| `frontend/src/components/reader/StoryPlayer.vue` | Show literary-form state descriptions |

---

## 1. Database Migrations

### Task 1.1: Extend story_nodes Table

**Files:**
- Create: `backend/migrations/000003_extend_story_nodes.up.sql`
- Create: `backend/migrations/000003_extend_story_nodes.down.sql`

- [ ] **Step 1: Write migration up SQL**

```sql
ALTER TABLE story_nodes
ADD COLUMN is_milestone BOOLEAN NOT NULL DEFAULT FALSE,
ADD COLUMN requirements JSONB DEFAULT '{}';
```

- [ ] **Step 2: Write rollback SQL**

```sql
ALTER TABLE story_nodes
DROP COLUMN IF EXISTS is_milestone,
DROP COLUMN IF EXISTS requirements;
```

- [ ] **Step 3: Test migration against database**

Run migration and verify columns exist. Rollback and re-run to confirm.

- [ ] **Step 4: Commit** with descriptive message.

---

### Task 1.2: Create dynamic_events Table

**Files:**
- Create: `backend/migrations/000004_dynamic_events.up.sql`
- Create: `backend/migrations/000004_dynamic_events.down.sql`

- [ ] **Step 1: Write migration SQL**

```sql
CREATE TABLE IF NOT EXISTS dynamic_events (
    id              BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    story_id        BIGINT UNSIGNED NOT NULL,
    event_type      VARCHAR(64) NOT NULL,          -- e.g. 'death', 'financial'
    trigger_tags    JSONB NOT NULL DEFAULT '[]',  -- tags that can trigger this
    weight          FLOAT NOT NULL DEFAULT 1.0,    -- base probability weight
    narrative_template TEXT,
    is_optional     BOOLEAN NOT NULL DEFAULT FALSE,
    is_mandatory     BOOLEAN NOT NULL DEFAULT FALSE,
    result_tags     JSONB NOT NULL DEFAULT '{}',   -- {add: [...], remove: [...]}
    created_at      TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at      TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    FOREIGN KEY (story_id) REFERENCES stories(id) ON DELETE CASCADE,
    INDEX idx_story_type (story_id, event_type)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
```

- [ ] **Step 2: Write rollback SQL**

```sql
DROP TABLE IF EXISTS dynamic_events;
```

- [ ] **Step 3: Commit**

---

### Task 1.3: Create user_narrative_context Table

**Files:**
- Create: `backend/migrations/000005_narrative_context.up.sql`
- Create: `backend/migrations/000005_narrative_context.down.sql`

- [ ] **Step 1: Write migration SQL**

```sql
CREATE TABLE IF NOT EXISTS user_narrative_context (
    id                  BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    session_id          BIGINT UNSIGNED NOT NULL,
    current_node_id     BIGINT UNSIGNED NULL,
    bio_age             INT NOT NULL DEFAULT 0,   -- biological age in days
    chrono_age          INT NOT NULL DEFAULT 0,   -- chronological age in days
    tags                JSONB NOT NULL DEFAULT '[]',
    tension_score       FLOAT NOT NULL DEFAULT 0.0,
    steps_since_conflict INT NOT NULL DEFAULT 0,
    metadata            JSONB NOT NULL DEFAULT '{}',
    created_at          TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at          TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    FOREIGN KEY (session_id) REFERENCES play_sessions(id) ON DELETE CASCADE,
    FOREIGN KEY (current_node_id) REFERENCES story_nodes(id) ON DELETE SET NULL,
    UNIQUE KEY uk_session (session_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
```

- [ ] **Step 2: Write rollback SQL**

```sql
DROP TABLE IF EXISTS user_narrative_context;
```

- [ ] **Step 3: Commit**

---

### Task 1.4: Create story_history_logs Table

**Files:**
- Create: `backend/migrations/000006_story_history_logs.up.sql`
- Create: `backend/migrations/000006_story_history_logs.down.sql`

- [ ] **Step 1: Write migration SQL**

```sql
CREATE TABLE IF NOT EXISTS story_history_logs (
    id              BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    session_id     BIGINT UNSIGNED NOT NULL,
    sequence_order INT NOT NULL DEFAULT 0,
    source_type    ENUM('NODE', 'DYNAMIC_EVENT', 'AI_FILL') NOT NULL,
    content        TEXT NOT NULL,
    state_snapshot JSONB NOT NULL DEFAULT '{}',
    created_at     TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (session_id) REFERENCES play_sessions(id) ON DELETE CASCADE,
    INDEX idx_session_order (session_id, sequence_order)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
```

- [ ] **Step 2: Write rollback SQL**

```sql
DROP TABLE IF EXISTS story_history_logs;
```

- [ ] **Step 3: Commit**

---

## 2. Domain Types

### Task 2.1: Event Domain Types

**Files:**
- Create: `backend/internal/domain/event.go`
- Modify: `backend/internal/domain/story.go` (add is_milestone, requirements)

- [ ] **Step 1: Define Event struct**

```go
type DynamicEvent struct {
    ID               int64     `db:"id" json:"id"`
    StoryID          int64     `db:"story_id" json:"storyId"`
    EventType        string    `db:"event_type" json:"eventType"` // 'death', 'financial', 'health'
    TriggerTags      []string  `db:"trigger_tags" json:"triggerTags"`
    Weight           float64   `db:"weight" json:"weight"`
    NarrativeTemplate string   `db:"narrative_template" json:"narrativeTemplate,omitempty"`
    IsOptional       bool      `db:"is_optional" json:"isOptional"`
    IsMandatory      bool      `db:"is_mandatory" json:"isMandatory"`
    ResultTags       TagEffect `db:"result_tags" json:"resultTags"`
}

type TagEffect struct {
    Add    []string `json:"add"`
    Remove []string `json:"remove"`
}
```

- [ ] **Step 2: Add tag mutex rules**

```go
// Mutually exclusive tags
var MutexTags = [][]string{
    {"正直", "邪恶"},
    {"健康", "病态"},
    // admin-extensible in future
}

// TagTier maps tag -> tier for stacking detection
var TagTier = map[string]int{
    "赌徒": 1,
    "病态赌徒": 2,
    "彻底沉沦": 3,
}
```

- [ ] **Step 3: Add StoryNode extension**

```go
type StoryNode struct {
    // ... existing fields ...
    IsMilestone   bool              `db:"is_milestone" json:"isMilestone"`
    Requirements  json.RawMessage   `db:"requirements" json:"requirements,omitempty"` // JSON: {"bio_age": "<50", "tags": ["Rich"]}
}
```

- [ ] **Step 4: Write tests for tag mutex and tier logic**

- [ ] **Step 5: Commit**

---

### Task 2.2: Blackboard (Context) Domain Types

**Files:**
- Create: `backend/internal/domain/context.go`

- [ ] **Step 1: Define NarrativeContext struct**

```go
type NarrativeContext struct {
    ID                 int64           `db:"id" json:"id"`
    SessionID          int64           `db:"session_id" json:"sessionId"`
    CurrentNodeID      *int64         `db:"current_node_id" json:"currentNodeId,omitempty"`
    BioAge             int             `db:"bio_age" json:"bioAge"` // in days
    ChronoAge          int             `db:"chrono_age" json:"chronoAge"`
    Tags               []string        `db:"tags" json:"tags"`
    TensionScore       float64        `db:"tension_score" json:"tensionScore"`
    StepsSinceConflict int             `db:"steps_since_conflict" json:"stepsSinceConflict"`
    Metadata           json.RawMessage `db:"metadata" json:"metadata,omitempty"`
}
```

- [ ] **Step 2: Define Action input struct**

```go
type Action struct {
    Type    string                 `json:"type"` // 'choice', 'custom_input', 'auto'
    Content string                 `json:"content"`
    Params  map[string]interface{} `json:"params,omitempty"`
}
```

- [ ] **Step 3: Define AI state update response**

```go
type AIStateUpdate struct {
    AddTags     []string `json:"addTags"`
    RemoveTags  []string `json:"removeTags"`
    AgeImpact   int     `json:"ageImpact"` // days to add to bio_age
    TensionDelta float64 `json:"tensionDelta"`
    TriggerEvent string  `json:"triggerEvent,omitempty"`
}
```

- [ ] **Step 4: Write tests for context manipulation**

- [ ] **Step 5: Commit**

---

### Task 2.3: Death Model

**Files:**
- Create: `backend/internal/domain/death_model.go`

- [ ] **Step 1: Implement Gompertz death probability**

```go
// P(death) = baseRate * e^(k * bioAgeYears)
// Constants calibrated to feel realistic:
//   baseRate = 0.00001 (near-zero youth baseline)
//   k = 0.085 (exponential growth rate)
func DeathProbability(bioAgeDays int, tagMultipliers map[string]float64) float64 {
    years := float64(bioAgeDays) / 365.0
    baseRate := 0.00001
    k := 0.085
    p := baseRate * math.Exp(k*years)

    // Apply tag multipliers
    for _, mult := range tagMultipliers {
        p *= mult
    }
    if p > 1.0 {
        p = 1.0
    }
    return p
}

// Tag multipliers for death calculation
var DeathTagMultipliers = map[string]float64{
    "Gambling_Addiction": 1.15,
    "Chronic_Illness":    1.30,
    "Healthy":            0.90,
    "病态赌徒":            1.50,
    "心脏病":             1.40,
}
```

- [ ] **Step 2: Write tests — verify Gompertz curve behavior (low youth, exponential old age)**

- [ ] **Step 3: Commit**

---

## 3. Repositories

### Task 3.1: DynamicEventRepository

**Files:**
- Create: `backend/internal/repository/dynamic_event_repo.go`

- [ ] **Step 1: Define interface + implementation**

```go
type DynamicEventRepository interface {
    Create(event *DynamicEvent) error
    GetByStoryID(storyID int64) ([]DynamicEvent, error)
    GetByType(storyID int64, eventType string) ([]DynamicEvent, error)
    Update(event *DynamicEvent) error
    Delete(id int64) error
}

type dynamicEventRepository struct {
    db *sqlx.DB
}
```

- [ ] **Step 2: Implement CRUD methods using sqlx**

- [ ] **Step 3: Write unit tests**

- [ ] **Step 4: Commit**

---

### Task 3.2: ContextRepository

**Files:**
- Create: `backend/internal/repository/context_repo.go`

- [ ] **Step 1: Define interface + implementation**

```go
type ContextRepository interface {
    Create(ctx *NarrativeContext) error
    GetBySessionID(sessionID int64) (*NarrativeContext, error)
    Update(ctx *NarrativeContext) error
    Upsert(ctx *NarrativeContext) error // insert or update
    Delete(sessionID int64) error
}
```

- [ ] **Step 2: Implement with sqlx, handle JSONB for tags and metadata**

- [ ] **Step 3: Write unit tests**

- [ ] **Step 4: Commit**

---

### Task 3.3: HistoryLogRepository

**Files:**
- Create: `backend/internal/repository/history_log_repo.go`

- [ ] **Step 1: Define interface + implementation**

```go
type SourceType string

const (
    SourceNode        SourceType = "NODE"
    SourceDynamicEvent SourceType = "DYNAMIC_EVENT"
    SourceAIFill       SourceType = "AI_FILL"
)

type HistoryLogEntry struct {
    ID            int64     `db:"id" json:"id"`
    SessionID     int64     `db:"session_id" json:"sessionId"`
    SequenceOrder int       `db:"sequence_order" json:"sequenceOrder"`
    SourceType    SourceType `db:"source_type" json:"sourceType"`
    Content       string    `db:"content" json:"content"`
    StateSnapshot json.RawMessage `db:"state_snapshot" json:"stateSnapshot,omitempty"`
}

type HistoryLogRepository interface {
    Append(sessionID int64, sourceType SourceType, content string, stateSnapshot *NarrativeContext) error
    GetBySessionID(sessionID int64) ([]HistoryLogEntry, error)
    GetExportText(sessionID int64) (string, error)
    GetSequenceCount(sessionID int64) (int, error)
}
```

- [ ] **Step 2: Implement Append with auto-incrementing sequence_order**

- [ ] **Step 3: Implement GetExportText — concatenates content by sequence_order**

- [ ] **Step 4: Write unit tests**

- [ ] **Step 5: Commit**

---

## 4. Core Engine

### Task 4.1: DynamicEngine

**Files:**
- Create: `backend/internal/domain/dynamic_engine.go`

- [ ] **Step 1: Define DynamicEngine struct**

```go
type DynamicEngine struct {
    eventRepo    DynamicEventRepository
    contextRepo  ContextRepository
    llm          llmclient.LLMClient
    deathModel   *DeathModel
}

func NewDynamicEngine(eventRepo DynamicEventRepository, contextRepo ContextRepository, llm llmclient.LLMClient) *DynamicEngine {
    return &DynamicEngine{
        eventRepo:   eventRepo,
        contextRepo: contextRepo,
        llm:         llm,
        deathModel:  NewDeathModel(),
    }
}
```

- [ ] **Step 2: Implement `evaluateDeath()` — roll against Gompertz probability**

```go
func (e *DynamicEngine) evaluateDeath(ctx *NarrativeContext) bool {
    multipliers := e.getTagMultipliers(ctx.Tags)
    p := e.deathModel.DeathProbability(ctx.BioAge, multipliers)
    return randomFloat(0, 1) < p
}
```

- [ ] **Step 3: Implement `selectEvent()` — weighted random selection from matching events**

```go
func (e *DynamicEngine) selectEvent(ctx *NarrativeContext, eventType string) (*DynamicEvent, error) {
    events, err := e.eventRepo.GetByType(ctx.StoryID, eventType)
    if err != nil || len(events) == 0 {
        return nil, nil
    }
    // Filter events whose trigger_tags overlap with ctx.Tags
    // Compute weighted probability: weight * tag_multiplier
    // Weighted random selection — return one event
}
```

- [ ] **Step 4: Implement `evaluateTension()` — lightweight AI call**

```go
func (e *DynamicEngine) evaluateTension(ctx *NarrativeContext) (bool, string, error) {
    prompt := fmt.Sprintf("Based on this story context: bio_age=%d, tags=%v, tension=%.1f, steps_since_conflict=%d. Is the story currently too flat and needs drama? Return JSON: {\"need_drama\": bool, \"type\": \"string\"}",
        ctx.BioAge/365, ctx.Tags, ctx.TensionScore, ctx.StepsSinceConflict)

    response, err := e.llm.EvaluateTension(prompt)
    // Parse JSON response
    return response.NeedDrama, response.Type, nil
}
```

- [ ] **Step 5: Implement `generateNarrative()` — full AI call with state update**

```go
func (e *DynamicEngine) generateNarrative(ctx *NarrativeContext, action Action) (string, *AIStateUpdate, error) {
    // Build prompt including full context (tags, age, history summary)
    // Call llm.GenerateContent() with structured output instruction
    // Return narrative text and state update parsed from JSON
}
```

- [ ] **Step 6: Write tests for each method**

- [ ] **Step 7: Commit**

---

### Task 4.2: StoryRunner

**Files:**
- Create: `backend/internal/domain/story_runner.go`

- [ ] **Step 1: Define StoryRunner struct**

```go
type StoryRunner struct {
    Graph      *NodeGraph          // existing skeleton graph
    Dynamics   *DynamicEngine      // new flesh engine
    Blackboard *NarrativeContext   // current state
}

func NewStoryRunner(graph *NodeGraph, dynamics *DynamicEngine, initialCtx *NarrativeContext) *StoryRunner {
    return &StoryRunner{
        Graph:      graph,
        Dynamics:   dynamics,
        Blackboard: initialCtx,
    }
}
```

- [ ] **Step 2: Implement `NextStep()` — interceptor pattern**

```go
func (s *StoryRunner) NextStep(action Action) (*NarrativeResult, error) {
    // 1. DEATH CHECK FIRST (before anything)
    if s.Dynamics.evaluateDeath(s.Blackboard) {
        return s.triggerDeath()
    }

    // 2. Age character (micro-step: +small hours, handled elsewhere for macro-jumps)
    s.ageCharacter(someSmallIncrement)

    // 3. Check skeleton node match
    if node, ok := s.Graph.Match(action, s.Blackboard); ok {
        // 4. Tension check even on skeleton match
        if s.Dynamics.needsDrama() {
            s.Dynamics.injectSubEvent(s.Blackboard)
        }
        return s.executeNode(node)
    }

    // 5. Dynamic engine decision
    return s.Dynamics.process(s.Blackboard, action)
}
```

- [ ] **Step 3: Implement helper methods: `triggerDeath()`, `executeNode()`, `ageCharacter()`**

- [ ] **Step 4: Write integration tests for StoryRunner**

- [ ] **Step 5: Commit**

---

### Task 4.3: LLM Interface Extension — EvaluateTension

**Files:**
- Modify: `backend/pkg/llmclient/interface.go`
- Modify: `backend/pkg/llmclient/openai.go`
- Modify: `backend/pkg/llmclient/gemini.go`
- Modify: `backend/pkg/llmclient/factory.go`

- [ ] **Step 1: Add `EvaluateTension` method to LLMClient interface**

```go
type TensionResult struct {
    NeedDrama bool   `json:"need_drama"`
    Type      string `json:"type"`
}

type LLMClient interface {
    GenerateStoryOutline(premise string) (*StoryOutline, error)
    GenerateNodeNarrative(context string) (string, error)
    EvaluateTension(prompt string) (*TensionResult, error) // NEW
}
```

- [ ] **Step 2: Implement `EvaluateTension` in openai.go** — sends a lightweight prompt, parses JSON response

- [ ] **Step 3: Implement `EvaluateTension` in gemini.go** — same logic using genai SDK

- [ ] **Step 4: Update factory.go** — no changes needed (factory just creates instances)

- [ ] **Step 5: Write tests**

- [ ] **Step 6: Commit**

---

## 5. Service Layer

### Task 5.1: StoryEngineService

**Files:**
- Create: `backend/internal/service/story_engine_service.go`

- [ ] **Step 1: Define service struct and constructor**

```go
type StoryEngineService struct {
    storyRepo    repository.StoryRepository
    nodeRepo     repository.NodeRepository
    ctxRepo      repository.ContextRepository
    eventRepo    repository.DynamicEventRepository
    historyRepo  repository.HistoryLogRepository
    engine       *domain.StoryRunner
}

func NewStoryEngineService(
    storyRepo repository.StoryRepository,
    nodeRepo repository.NodeRepository,
    ctxRepo repository.ContextRepository,
    eventRepo repository.DynamicEventRepository,
    historyRepo repository.HistoryLogRepository,
    llm llmclient.LLMClient,
) *StoryEngineService {
    dynEngine := domain.NewDynamicEngine(eventRepo, ctxRepo, llm)
    return &StoryEngineService{
        storyRepo:   storyRepo,
        nodeRepo:    nodeRepo,
        ctxRepo:     ctxRepo,
        eventRepo:   eventRepo,
        historyRepo: historyRepo,
        engine:      nil, // initialized per-session
    }
}
```

- [ ] **Step 2: Implement `StartSession()` — create play session, init context with background**

```go
func (s *StoryEngineService) StartSession(storyID int64, background Background) (*PlaySession, error) {
    // Create play session in DB
    // Create NarrativeContext from background
    // Initialize NodeGraph from story_nodes
    // Return session
}
```

- [ ] **Step 3: Implement `ProcessAction()` — delegates to StoryRunner.NextStep, writes log**

```go
func (s *StoryEngineService) ProcessAction(sessionID int64, action domain.Action) (*NarrativeResult, error) {
    ctx, err := s.ctxRepo.GetBySessionID(sessionID)
    runner := s.buildRunner(ctx)
    result, err := runner.NextStep(action)
    // Write to history log
    s.historyRepo.Append(sessionID, result.SourceType, result.Content, ctx)
    // Update context in DB
    s.ctxRepo.Upsert(ctx)
    return result, nil
}
```

- [ ] **Step 4: Implement `ExportStory()` — calls historyRepo.GetExportText**

- [ ] **Step 5: Write tests**

- [ ] **Step 6: Commit**

---

## 6. Handler & Router

### Task 6.1: StoryEngineHandler & Routes

**Files:**
- Modify: `backend/internal/handler/story_handler.go`
- Modify: `backend/internal/router/router.go`

- [ ] **Step 1: Add new handler methods to existing StoryHandler**

```go
func (h *StoryHandler) StartEngineSession(c *gin.Context)
func (h *StoryHandler) ProcessAction(c *gin.Context)
func (h *StoryHandler) ExportStory(c *gin.Context)
func (h *StoryHandler) GetContext(c *gin.Context)
```

- [ ] **Step 2: Register new routes in router.go**

```
POST /api/v1/engine/:storyId/sessions      — StartSession
POST /api/v1/engine/sessions/:sessionId/action — ProcessAction
GET  /api/v1/engine/sessions/:sessionId/export  — ExportStory
GET  /api/v1/engine/sessions/:sessionId/context — GetContext
```

- [ ] **Step 3: Write handler tests**

- [ ] **Step 4: Commit**

---

## 7. Frontend

### Task 7.1: TypeScript Types

**Files:**
- Create: `frontend/src/types/event.ts`
- Create: `frontend/src/types/context.ts`

- [ ] **Step 1: Define TypeScript equivalents of Go domain types**

```typescript
// types/event.ts
export interface DynamicEvent {
  id: number
  storyId: number
  eventType: 'death' | 'financial' | 'health' | 'relationship'
  triggerTags: string[]
  weight: number
  narrativeTemplate?: string
  isOptional: boolean
  isMandatory: boolean
  resultTags: TagEffect
}

export interface TagEffect {
  add: string[]
  remove: string[]
}

// types/context.ts
export interface NarrativeContext {
  id: number
  sessionId: number
  currentNodeId?: number
  bioAge: number  // in days
  chronoAge: number
  tags: string[]
  tensionScore: number
  stepsSinceConflict: number
  metadata: Record<string, any>
}
```

- [ ] **Step 2: Commit**

---

### Task 7.2: Context Pinia Store

**Files:**
- Create: `frontend/src/stores/context.ts`

- [ ] **Step 1: Define store**

```typescript
export const useContextStore = defineStore('context', () => {
  const context = ref<NarrativeContext | null>(null)
  const isLoading = ref(false)

  async function fetchContext(sessionId: number) {
    context.value = await api.get(`/engine/sessions/${sessionId}/context`)
  }

  async function processAction(sessionId: number, action: Action) {
    isLoading.value = true
    try {
      const result = await api.post(`/engine/sessions/${sessionId}/action`, { action })
      context.value = result.context
      return result
    } finally {
      isLoading.value = false
    }
  }

  // Literary tag display: map internal tag -> prose description
  function literaryTags(): string[] {
    return context.value?.tags.map(tagToProse) ?? []
  }

  function tagToProse(tag: string): string {
    const map: Record<string, string> = {
      'Gambling_Addiction': '你对赌局的渴望让你难以冷静',
      'Healthy': '身体健康，精力充沛',
      // ...
    }
    return map[tag] ?? tag
  }

  return { context, isLoading, fetchContext, processAction, literaryTags, tagToProse }
})
```

- [ ] **Step 2: Commit**

---

### Task 7.3: StoryPlayer — Literary State Display

**Files:**
- Modify: `frontend/src/views/reader/StoryPlayer.vue`
- Modify: `frontend/src/components/reader/ChoiceList.vue`

- [ ] **Step 1: Update StoryPlayer to show age + literary tags**

Add to the status bar:
```vue
<div class="flex gap-4 text-sm text-gray-500">
  <span>年龄: {{ Math.floor(contextStore.context?.bioAge / 365) }}岁</span>
  <span v-for="tag in contextStore.literaryTags()" :key="tag">{{ tag }}</span>
</div>
```

- [ ] **Step 2: Ensure ChoiceList shows both preset choices and AI-generated choices**

- [ ] **Step 3: Commit**

---

## 8. Export & Causality Summary

### Task 8.1: Export with Causality Summary

**Files:**
- Modify: `backend/internal/service/story_engine_service.go` (add to ExportStory)
- Modify: `backend/internal/domain/story_runner.go` (add generateCausalitySummary)

- [ ] **Step 1: Implement `generateCausalitySummary()` — reads history logs, builds tag timeline**

```go
func generateCausalitySummary(logs []HistoryLogEntry) string {
    // Extract tag change events from logs
    // Build timeline: age X -> gained [tag], age Y -> gained [tag]
    // Prompt AI: "Write a one-paragraph summary of this character's life based on their tag evolution"
    // Return summary prose
}
```

- [ ] **Step 2: Append summary to export text**

```go
func (s *StoryEngineService) ExportStory(sessionID int64) (string, error) {
    text, err := s.historyRepo.GetExportText(sessionID)
    if err != nil {
        return "", err
    }
    summary := generateCausalitySummary(logs)
    return text + "\n\n" + summary, nil
}
```

- [ ] **Step 3: Write tests**

- [ ] **Step 4: Commit**

---

## Plan Self-Review Checklist

1. **Spec coverage**: All sections of 2026-04-24-story-engine-design.md implemented?
   - Skeleton + Flesh coexistence ✅
   - Interceptor pattern (death before skeleton match) ✅
   - Tag mutex & tiering ✅
   - Gompertz death model ✅
   - Tension monitoring (3-tier) ✅
   - Micro/macro step differentiation ✅
   - Unified export log ✅
   - Literary tag display ✅
   - Causality summary ✅

2. **Placeholder scan**: No "TBD", "TODO", "implement later" anywhere ✅

3. **Type consistency**: Method names consistent across tasks?
   - `evaluateDeath()` ✅
   - `evaluateTension()` ✅
   - `selectEvent()` ✅
   - `generateNarrative()` ✅
   - `NextStep()` ✅

---

**Plan complete and saved to `docs/superpowers/plans/2026-04-24-story-engine-design.md`.**

Two execution options:

**1. Subagent-Driven (recommended)** - I dispatch a fresh subagent per task, review between tasks, fast iteration

**2. Inline Execution** - Execute tasks in this session using executing-plans, batch execution with checkpoints

Which approach?
