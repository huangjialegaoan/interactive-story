# Dynamic Event Engine Design

**Date**: 2026-04-24
**Version**: 1.0
**Status**: Brainstorming Complete — Pending Implementation

---

## 1. Overview

The Dynamic Event Engine transforms events from simple "text triggers" into a sophisticated **narrative intervention system** where AI acts as a "director" making contextual decisions, and events have proper lifecycles, effects, and inter-relationships.

### Core Philosophy

> Events are not just text — they are **interventions into the story world state**. Each event has a lifecycle (Definition → Filtering → Competition → Hydration → Resolution), side effects (Tags, Age, Wealth), and relationships (chains, mutex groups, cooldown).

### Design Principles

1. **C-mode Hybrid AI** — AI provides semantic intent filtering, probability provides "divine randomness"
2. **Director Personality** — Events are filtered through a configurable "director profile" that shapes narrative tone
3. **Variable Injection** — Templates with placeholders reduce重复配置，让1个事件模板变出100种可能
4. **Phase-based Implementation** — Start simple, add sophistication iteratively

---

## 2. Core Model Extensions

### 2.1 Status & Scheduling

```sql
ALTER TABLE dynamic_events ADD COLUMN status ENUM('draft', 'active', 'paused', 'archived') DEFAULT 'draft';
ALTER TABLE dynamic_events ADD COLUMN start_at TIMESTAMP NULL;
ALTER TABLE dynamic_events ADD COLUMN end_at TIMESTAMP NULL;
```

**字段说明**：
- `status`: 事件状态（编辑中/投放中/暂停/存档）
- `start_at`, `end_at`: 支持限时活动，事件只在有效期内触发

### 2.2 Exclusivity & Cooling

```sql
ALTER TABLE dynamic_events ADD COLUMN category VARCHAR(64) DEFAULT '';       -- 事件分组标签，如 'world_disaster', 'economy_boost'
ALTER TABLE dynamic_events ADD COLUMN mutex_id VARCHAR(64) DEFAULT '';       -- 互斥组ID，同组事件同期只能触发一个
ALTER TABLE dynamic_events ADD COLUMN cooldown_seconds INT DEFAULT 0;         -- 冷却时间（秒）
ALTER TABLE dynamic_events ADD COLUMN last_triggered_at TIMESTAMP NULL;      -- 上次触发时间
```

**互斥逻辑**：
- 同一 `mutex_id` 的事件，在冷却期内只能触发一个
- 例如：`earthquake` 和 `tsunami` 属于同一 `mutex_id`，触发其中一个后，整个组进入冷却

### 2.3 Payload & Variables

```sql
ALTER TABLE dynamic_events ADD COLUMN template_vars JSON DEFAULT '{}';
```

**模板变量定义示例**：
```json
{
  "amount": {"min": 10, "max": 100, "type": "random_int"},
  "target": {"type": "entity", "entity_type": "npc", "filter": "alive"},
  "location": {"type": "constant", "value": "赌桌前"}
}
```

### 2.4 Sentiment Tag (for Director Decision)

```sql
ALTER TABLE dynamic_events ADD COLUMN sentiment ENUM('positive', 'negative', 'neutral') DEFAULT 'neutral';
ALTER TABLE dynamic_events ADD COLUMN sentiment_score FLOAT DEFAULT 0;  -- -1.0 到 1.0，精细化评分
```

---

## 3. Event Five-Stage Lifecycle

```
┌─────────────────────────────────────────────────────────────────────┐
│                     Event Lifecycle                                  │
├─────────────────────────────────────────────────────────────────────┤
│                                                                      │
│  1. Definition (注册)                                                │
│     Admin 定义事件原型、权重、互斥组、模板变量                        │
│     → 可视化表单、Tag 选择器                                          │
│                                                                      │
│  2. Filtering (筛选)                                                │
│     基于当前 Snapshot (Age, Tags, Location) 过滤                     │
│     → Dry Run 测试工具                                                │
│                                                                      │
│  3. Competition (竞争)                                               │
│     结合权重与冷却时间计算概率                                        │
│     → 概率分布直方图预览                                              │
│                                                                      │
│  4. Hydration (实例化)                                               │
│     填充变量 {target}、{amount}                                      │
│     → 模板实时渲染预览                                                │
│                                                                      │
│  5. Resolution (结算)                                               │
│     修改数据库 Tags，记录 history_log                                │
│     → 变更日志查看器                                                  │
│                                                                      │
└─────────────────────────────────────────────────────────────────────┘
```

---

## 4. AI Director System (C-Mode Hybrid)

### 4.1 Three-Layer Architecture

```
User Action
    │
    ▼
┌─────────────────────────────────────────────────────────────┐
│ Layer 1: Intent Layer (语义筛选层)                            │
│ AI 根据角色近况快照生成 Expected_Tags                         │
│ 输入: 最近3个事件总结 + 角色性格Tags                           │
│ 输出: 3-5个剧情关键词/倾向性标签                               │
│ 例如: [temptation, risky_investment]                         │
└─────────────────────────────────────────────────────────────┘
    │
    ▼
┌─────────────────────────────────────────────────────────────┐
│ Layer 2: Constraint Layer (规则过滤层)                        │
│ 从AI候选集中剔除:                                            │
│   - Cooldown 中的事件                                        │
│   - Mutex 冲突的事件                                        │
│   - Pre-condition 不满足的事件                               │
└─────────────────────────────────────────────────────────────┘
    │
    ▼
┌─────────────────────────────────────────────────────────────┐
│ Layer 3: Destiny Layer (概率结算层)                           │
│ 对精选集进行加权随机                                         │
│ 动态调权: AI觉得需要高潮时临时增加Weight_Multiplier           │
└─────────────────────────────────────────────────────────────┘
    │
    ▼
  Execute Event → Apply Effects → Log
```

### 4.2 Director Profile System

**表结构**:
```sql
CREATE TABLE IF NOT EXISTS director_profiles (
    id          BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    name        VARCHAR(128) NOT NULL,              -- "暗黑悲剧", "王道爽剧", "平淡现实"
    description TEXT,
    config_json JSON NOT NULL,                      -- 完整的导演配置
    is_default  TINYINT(1) DEFAULT 0,
    created_at  TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at  TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
);

ALTER TABLE stories ADD COLUMN director_profile_id BIGINT UNSIGNED NULL;
ALTER TABLE stories ADD COLUMN director_override_config JSON NULL;  -- Deep Merge 覆盖
```

**config_json 结构**:
```json
{
  "sentiment_weights": {
    "positive": 0.2,
    "negative": 0.8,
    "neutral": 0.0
  },
  "fatality_multiplier": 1.2,
  "vibe_keywords": ["Betrayal", "Tragedy", "Isolation"],
  "plot_points": [
    {"age": 18, "force_tag": "Adult_Choice"},
    {"progress": 0.6, "mood_shift": "low_point"}
  ],
  "emotional_buffer_threshold": 80,
  "喘息_event_type": "rest"
}
```

**运行时决策伪代码**:
```go
func (s *StoryRunner) loadDirectorConfig(storyID int64) DirectorConfig {
    config := GlobalDefault

    story := s.storyRepo.GetByID(storyID)
    if story.DirectorProfileID != nil {
        config = LoadProfile(*story.DirectorProfileID)
    }
    if story.DirectorOverrideConfig != nil {
        config = DeepMerge(config, *story.DirectorOverrideConfig)
    }
    return config
}
```

### 4.3 Emotional Buffer (情绪缓冲池)

**问题**: 如果AI导演最近选了太多负面事件，导致角色"压力值"爆表，玩家可能在剧情高潮前就被劝退。

**解决方案**:
```go
type EmotionalBuffer struct {
    pressureLevel float64  // 0-100
    threshold     float64  // 触发阈值，来自DirectorConfig
}

func (b *EmotionalBuffer) ShouldOverride() bool {
    return b.pressureLevel > b.threshold
}

func (b *EmotionalBuffer) Force喘息Event(ctx *NarrativeContext) {
    // 覆盖导演人格，强制插入一个"喘息事件"
    // 例如：意外收到一封信，朋友来访
}
```

---

## 5. Variable Injection System

### 5.1 Template Format

事件模板支持占位符：
```
"{subject} 在 {location} 丢失了 {amount} {unit}"
```

### 5.2 Variable Types

| Type | 配置示例 | 说明 |
|------|---------|------|
| random_int | `{"min": 10, "max": 100}` | 随机整数 |
| random_float | `{"min": 0.1, "max": 0.5}` | 随机浮点数 |
| constant | `{"value": "赌桌前"}` | 常量字符串 |
| entity | `{"type": "npc", "filter": "alive"}` | 动态检索实体 |
| context_var | `{"path": "tags[0]"}` | 从上下文读取 |

### 5.3 Injection Process

```
selectEvent() 选中事件
    ↓
Variable Generator 根据配置生成值
    ↓
Injector 替换字符串生成 final_text
    ↓
发送给前端或记录日志
```

---

## 6. Event Chain (事件链)

### 6.1 Post-Action Hook

在事件 effects 中增加：
```sql
ALTER TABLE dynamic_events ADD COLUMN next_event_id BIGINT UNSIGNED NULL;
ALTER TABLE dynamic_events ADD COLUMN delay_seconds INT DEFAULT 0;  -- 延迟触发
```

### 6.2 事件链触发示意

```
Event A 触发
    ↓
执行 Event A 的 effects
    ↓
检查 next_event_id
    ↓
等待 delay_seconds
    ↓
触发 Event B
```

**使用场景**: 地震(A) → 余震(B，delay_seconds=300) → 灾后疫病(C，delay_seconds=86400)

---

## 7. Pre-condition System

### 7.1 条件表达式

```sql
ALTER TABLE dynamic_events ADD COLUMN pre_condition JSON DEFAULT '{}';
```

**pre_condition 格式**:
```json
{
  "op": "AND",
  "conditions": [
    {"field": "bio_age", "op": ">=", "value": 18},
    {"field": "tags", "op": "contains", "value": "Rich"},
    {"field": "money", "op": "<", "value": 50}
  ]
}
```

**支持的 operators**: `AND`, `OR`, `>`, `<`, `>=`, `<=`, `==`, `!=`, `contains`, `not_contains`

---

## 8. Admin UI Design

### 8.1 可视化编辑器

- **JSON Schema Editor**: 编辑复杂配置，防止手动输入JSON出错
- **模板实时渲染预览**: 输入 `{subject} 在 {location}` 实时显示模拟渲染效果

### 8.2 配置继承视图

```
┌─────────────────────────────────────────────────────────┐
│ 故事: 赌局人生                                            │
│ 继承模板: "暗黑悲剧" (灰色，只读)                          │
│─────────────────────────────────────────────────────────│
│ 模板值          │ 覆盖值          │ 说明                  │
│─────────────────────────────────────────────────────────│
│ negative: 0.8   → 0.9            │ 更悲剧                │
│ fatality: 1.2   → (未覆盖)        │ 继承模板值            │
│ vibe: [...]

---

## 9. Implementation Phases

### Phase 1: Core Logic (优先级最高)
- [ ] Status, Cooldown 字段添加到 dynamic_events
- [ ] Mutex Group 过滤逻辑
- [ ] Pre-condition 解析与执行
- [ ] 基础加权随机选择

### Phase 2: Variable System
- [ ] template_vars 字段
- [ ] Variable Generator 实现
- [ ] 模板渲染预览 UI

### Phase 3: AI Director
- [ ] Director Profile 表与配置系统
- [ ] Intent Layer (AI 语义筛选)
- [ ] Emotional Buffer 实现

### Phase 4: Advanced Orchestration
- [ ] 事件链 (next_event_id + delay)
- [ ] Plot Points 剧情曲线
- [ ] Admin 压力测试模拟器

---

## 10. Database Schema Summary

### New Tables

1. `director_profiles` — 导演人格模板库
2. `event_variables` (可选) — 变量定义表

### Modified Tables

1. `stories` — 添加 `director_profile_id`, `director_override_config`
2. `dynamic_events` — 添加:
   - `status`, `start_at`, `end_at` (调度)
   - `category`, `mutex_id`, `cooldown_seconds`, `last_triggered_at` (互斥与冷却)
   - `template_vars` (变量)
   - `sentiment`, `sentiment_score` (极性标签)
   - `next_event_id`, `delay_seconds` (事件链)
   - `pre_condition` (前置条件)

---

## 11. Key Design Decisions

| Decision | Choice | Rationale |
|----------|--------|-----------|
| AI Mode | C-Mode Hybrid | 兼顾相关性和意外感，成本可控 |
| Director Config | Profile + Override | 低耦合高内聚，支持故事级定制 |
| Variable System | Placeholder + Generator | 减少重复配置，1模板→100变体 |
| Emotional Buffer | Override Mechanism | 防止玩家在高潮前被劝退 |
| Implementation | Phased | 先跑通核心循环，再逐步加入复杂功能 |

---

## 12. Open Questions

1. Embedding 向量搜索 vs 小模型提取 — 哪种用于 Intent Layer？
2. Event Chain 是否需要支持条件分支（if X then Y else Z）？
3. Director Profile 的配置项是否需要版本管理？

---

**End of Design Document**