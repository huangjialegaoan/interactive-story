package domain

// DynamicEventRepository defines operations on dynamic_events table.
type DynamicEventRepository interface {
	Create(event *DynamicEvent) error
	GetByStoryID(storyID int64) ([]DynamicEvent, error)
	GetByType(storyID int64, eventType string) ([]DynamicEvent, error)
	Update(event *DynamicEvent) error
	Delete(id int64) error
}

// ContextRepository defines operations on user_narrative_context table.
type ContextRepository interface {
	Create(ctx *NarrativeContext) error
	GetBySessionID(sessionID int64) (*NarrativeContext, error)
	Update(ctx *NarrativeContext) error
	Upsert(ctx *NarrativeContext) error
	Delete(sessionID int64) error
}
