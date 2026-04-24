# Interactive Story Engine Design

**Date**: 2026-04-24
**Version**: 1.0
**Status**: Approved for Implementation

---

## 1. Overview

### 1.1 Project Context

This is the next-generation design for the interactive story app (互动故事工坊). The existing system uses a simple node-graph with preset choices. The new system introduces a **Dynamic Story Engine** that simulates character state, triggers events probabilistically, and lets AI act as the "decision brain" for story progression.

The system is not a replacement but an **extension** — the existing node-graph becomes the "skeleton" (骨骼) while the new engine provides "flesh" (血肉) to fill the gaps between nodes.

### 1.2 Design Goals

- Characters have persistent state (age, tags, relationships) that evolves over story time
- AI acts as the story's decision engine, not just text generator
- Events are probabilistic but constrained by causality (no random lottery win without buying a ticket)
- Death is real — characters can die mid-story based on age and accumulated tags
- Story pacing is dynamically controlled via tension monitoring
- Exported stories read like polished novels with no architectural artifacts visible

---

## 2. Architecture

### 2.1 Coexistence Model: Skeleton + Flesh

| Layer | Description | Role |
|-------|-------------|------|
| **Skeleton** (骨骼) | Preset node-graph (DAG) | Defines "destiny's inevitability" — key plot milestones the story must pass through |
| **Flesh** (血肉) | Dynamic Event Engine | Defines "life's contingency" — fills the space between skeleton nodes with plausible events |

Both layers share the same database and are transparent to the reader. When exporting, the reader sees only a coherent linear story.

### 2.2 Three-Layer Execution Model

```
Reader Action
    │
    ▼
[ Interceptor ]  ←── First: death/aging check BEFORE node matching
    │
    ├─► [ Skeleton Match? ] ──► Execute preset node
    │         │
    │         ▼
    │    [ Tension Check ] ──► AI generates sub-event if too flat
    │
    └─► [ No Skeleton Match ] ──► Dynamic Engine decides
              │
              ├─► [ Death Roll? ] ──► Trigger death event
              ├─► [ Tension Roll? ] ──► Trigger dramatic sub-event
              └─► [ Normal ] ──► Generate transition narrative
```

Key principle: **Even when a skeleton node is matched, the interceptor runs first**. This enables dramatic last-minute twists (e.g., a 95-year-old character dying before reaching the final gambling hall).

### 2.3 AI as Decision Brain

AI is invoked in two modes:

| Mode | When | Purpose |
|------|------|---------|
| **Tension Evaluation** (lightweight) | Every step | Determines if current story is too flat; returns `{ "need_drama": bool, "type": "xxx" }` |
| **Narrative Generation** (full) | Only when needed | Generates actual story text + state updates |

This two-tier approach avoids calling the large model unnecessarily, keeping costs and latency manageable.

---

## 3. Data Model

### 3.1 Database Tables

#### 3.1.1 Skeleton Extension: `story_nodes` (existing, extended)

| Column | Type | Description |
|--------|------|-------------|
| `is_milestone` | bool | True if this is a required checkpoint (骨架锚点) |
| `requirements` | jsonb | JSON object specifying state thresholds to enter this node (e.g., `{"bio_age": "<50", "tags": ["Rich"]}`) |

#### 3.1.2 Flesh Library: `dynamic_events` (new)

| Column | Type | Description |
|--------|------|-------------|
| `id` | bigint | Primary key |
| `story_id` | bigint | FK to stories |
| `event_type` | string | Event group name (e.g., `death`, `health`, `financial`, `relationship`) |
| `trigger_tags` | jsonb | Array of tags that can trigger this event (e.g., `["Gambling_Addiction"]`) |
| `weight` | float | Base probability weight for this event |
| `narrative_template` | text | Narrative template or empty if AI-generated |
| `is_optional` | bool | True if reader can choose whether to trigger |
| `is_mandatory` | bool | True if this event always fires when triggered |
| `result_tags` | jsonb | Tags to add/remove when this event fires |

#### 3.1.3 Blackboard: `user_narrative_context` (new)

| Column | Type | Description |
|--------|------|-------------|
| `id` | bigint | Primary key |
| `session_id` | bigint | FK to play_sessions |
| `current_node_id` | bigint | Current skeleton node (null if in free-flow mode) |
| `bio_age` | int | Biological age in days (drives death probability) |
| `chrono_age` | int | Chronological age in days |
| `tags` | jsonb | Array of strings, e.g., `["Gambling_Addiction", "Debt"]` |
| `tension_score` | float | Cumulative tension score |
| `steps_since_conflict` | int | Steps since last conflict event |
| `last_updated` | timestamp | |
| `metadata` | jsonb | Additional context (relationships, inventory, etc.) |

**Tag Mutex & Tiering Rules:**
- Tags can be declared **mutually exclusive** (e.g., `[正直]` excludes `[邪恶]`)
- Same tag can stack: multiple `[赌徒]` entries auto-upgrade to `[病态赌徒]`
- Tier upgrades trigger multiplier effects (e.g., `death_weight *= 1.5`)

#### 3.1.4 Narrative Log: `story_history_logs` (new)

| Column | Type | Description |
|--------|------|-------------|
| `id` | bigint | Primary key |
| `session_id` | bigint | FK to play_sessions |
| `sequence_order` | int | Order within the story (used for export) |
| `source_type` | enum | `NODE` / `DYNAMIC_EVENT` / `AI_FILL` |
| `content` | text | Narrative text (generated or from template) |
| `state_snapshot` | jsonb | State at this point (tags, age, etc.) |
| `created_at` | timestamp | |

### 3.2 Tag System

Tags are stored as a **list** and evolve throughout the story.

**Initialization:**
- Admin defines background packages (初始背景包) when creating a story
- Example: Background A: `{Age: 20, Tags: ["Poor", "Healthy"]}`, Background B: `{Age: 45, Tags: ["Rich", "Gambling_Addiction"]}`
- Reader selects a background at story start

**Evolution:**
- AI returns `state_update` JSON with optional `add_tag`, `remove_tag`, `age_impact`
- Example: `{"add_tag": "Arrogant", "age_impact": 5}` means add the tag and age the character 5 days

**Display:**
- Tags are **not** shown as technical labels to the reader
- Instead, tags are displayed in literary form: "The yearning for gambling makes you unable to stay calm"

---

## 4. Execution Logic

### 4.1 Step Processing (StoryRunner)

```
func (s *StoryRunner) NextStep(action Action) {
    // 1. Death/Aging Check FIRST (before anything else)
    if s.evaluateDeath() {
        s.triggerDeathEvent()
        return
    }
    s.ageCharacter()

    // 2. Skeleton Node Match
    if node, ok := s.Graph.Match(action, s.Blackboard); ok {
        // 3. Tension Evaluation (even if matched)
        if s.needsDrama() {
            s.DynamicEngine.injectSubEvent()
        }
        s.ExecuteNode(node)
    } else {
        // 4. Dynamic Engine Decision
        s.DynamicEngine.process(s.Blackboard)
    }

    // 5. Write to narrative log
    s.writeToLog()
}
```

### 4.2 Death Model (Gompertz Law)

Death probability follows exponential growth based on biological age:

```
P(death) = Base_Rate * e^(k * Bio_Age)
```

- **Youth (under 30)**: Near-zero base probability (death mainly from accidents/external events)
- **Middle age**: Slow rise
- **Seniority (50+)**: Steep exponential climb

Tags modify the death probability as **multipliers**:
- `Gambling_Addiction`: +15% death weight
- `Chronic_Illness`: +30%
- `Healthy`: -10%

### 4.3 Tension Monitoring

Three-tier filtering to decide if AI should intervene:

| Tier | Check | Fast? | Action |
|------|-------|-------|--------|
| 1 | Steps since last conflict (`S > threshold`) | Yes | Continue if false |
| 2 | Probability roll (`P = f(S)`) | Yes | Continue if false |
| 3 | AI tension evaluation (lightweight model) | No | Returns `{ need_drama: bool }` |

Only if all three tiers pass does the system call the full narrative model to generate a dramatic sub-event.

### 4.4 Time Progression

**Dynamic step length** — not uniform:

| Context | Time Impact |
|--------|-------------|
| Micro-step (within same scene, e.g., drinking at a bar) | Hours to a few days added to `bio_age` |
| Macro-jump (between skeleton nodes) | AI narrative includes "Several years passed..." — system directly updates `bio_age` to match |

This keeps detailed scenes feeling detailed while allowing the story to span a lifetime.

### 4.5 Event Triggering

When the Dynamic Engine decides to inject an event:

1. **Collect candidate events**: Scan `dynamic_events` for events whose `trigger_tags` overlap with current character tags
2. **Weight calculation**: `final_weight = base_weight * tag_multiplier * tension_bonus`
3. **Single selection**: Weighted random selection selects **one** event group
4. **Execution**: Run the selected event, apply effects (state changes, tag updates, age impact)
5. **AI narrative**: If the event has no `narrative_template`, call AI to generate the scene

---

## 5. AI Integration

### 5.1 MiniMax API Mode

For this project, we use **MiniMax** as the AI provider. The integration pattern:

- **OpenAI-compatible endpoint** — set `base_url` to MiniMax's API gateway
- **Provider**: `openai` (the existing factory handles MiniMax since it's OpenAI-compatible)

### 5.2 AI Response Schema

AI is instructed to return structured JSON for state updates:

```json
{
  "narrative": "The character walked into the gambling hall, heart pounding...",
  "state_update": {
    "add_tags": ["Arrogant"],
    "remove_tags": [],
    "age_impact": 0,
    "tension_delta": +10,
    "trigger_event": null
  }
}
```

For tension evaluation (lightweight):
```json
{
  "need_drama": true,
  "type": "sudden_revelation",
  "reason": "Three consecutive chapters of peaceful travel with no conflict"
}
```

### 5.3 Streaming

Narrative generation uses **streaming responses** so readers don't feel blocked waiting for text to appear.

---

## 6. Export

### 6.1 Story Export

When a story session ends (via skeleton endpoint reached or death):

```sql
SELECT content FROM story_history_logs
WHERE session_id = ?
ORDER BY sequence_order;
```

Concatenate all content lines — this is the exported story. No distinction between skeleton vs. dynamic content.

### 6.2 Causality Summary (Bonus Feature)

At the end of the exported story, append a **causality summary** showing the character's tag evolution:

```
他原本是一个 [正直的人]，但在 35 岁获得 [意外之财] 后，逐渐陷入 [赌博成瘾]，
最终在 52 岁因 [过度兴奋] 猝死。
```

Generated by AI based on tag history from `story_history_logs`.

---

## 7. Frontend Display

### 7.1 Reader-Facing UI

| Element | Display |
|---------|---------|
| Current narrative | Shown as flowing text (AI generated) |
| Action/choices | Shown as clickable options below narrative |
| Character age | Visible (e.g., "Age: 52") to provide time pressure |
| Character tags | Shown in **literary form**, not as technical labels |
| State (health, wealth) | Shown as descriptive prose, not raw numbers |

### 7.2 Admin UI

Existing node-graph editor remains for defining the skeleton (骨骼). Additional UI needed for:
- Defining initial background packages
- Managing `dynamic_events` library
- Viewing `user_narrative_context` state snapshots

---

## 8. Key Design Decisions

| Decision | Choice | Rationale |
|----------|--------|-----------|
| Skeleton + Flesh coexistence | Yes | Gives authors control over story direction while AI fills gaps |
| Interceptor before skeleton match | Yes | Enables dramatic last-minute twists (death before climax) |
| Tag mutex & tiering | Yes | Prevents logical contradictions, enables meaningful progression |
| Gompertz death model | Yes | Exponential death probability feels more real than linear |
| Micro/macro step differentiation | Yes | Allows detailed scenes without making stories too long |
| Two-tier AI (eval + generate) | Yes | Cost and latency management |
| Unified export log | Yes | Reader sees only a polished novel, no architectural artifacts |
| Causality summary at export | Yes | Adds emotional resonance to story endings |

---

## 9. Implementation Notes

### 9.1 Backend (Go)

New packages to add:
- `internal/engine/` — `StoryRunner`, `DynamicEngine`, `Blackboard`
- `internal/domain/event.go` — Event definitions, trigger logic
- `internal/domain/context.go` — Blackboard state

Existing packages to extend:
- `internal/repository/` — Add `dynamic_event_repo`, `context_repo`, `history_log_repo`
- `internal/service/` — Add `StoryEngineService`
- `pkg/llmclient/` — Already supports OpenAI-compatible APIs (MiniMax); no changes needed for AI integration

### 9.2 Database Migrations

Three new tables + schema extensions:
- `story_nodes` — add `is_milestone`, `requirements`
- `dynamic_events`
- `user_narrative_context`
- `story_history_logs`

### 9.3 Configuration

All config via `local.conf` (already implemented):
```ini
[llm]
provider = openai
base_url = https://your-minimax-api.com/v1
api_key = your-key
model = your-model
```

---

## 10. Out of Scope (V1)

The following are noted but deferred to future versions:
- Multi-character support (multiple agents interacting)
- Reader input custom actions (beyond preset choices)
- Save/load story progress
- Character relationships (beyond tags)

---

## 11. Open Questions

None — all key questions resolved in brainstorming session.

---

**End of Design Document**
