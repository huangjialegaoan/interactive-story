package domain

// DynamicEvent represents a dynamically triggerable event in the story.
type DynamicEvent struct {
	ID                int64     `db:"id" json:"id"`
	StoryID           int64     `db:"story_id" json:"storyId"`
	EventType         string    `db:"event_type" json:"eventType"` // 'death', 'financial', 'health', 'relationship'
	TriggerTags       []string  `db:"trigger_tags" json:"triggerTags"`
	Weight            float64   `db:"weight" json:"weight"`
	NarrativeTemplate string    `db:"narrative_template" json:"narrativeTemplate,omitempty"`
	IsOptional        bool      `db:"is_optional" json:"isOptional"`
	IsMandatory       bool      `db:"is_mandatory" json:"isMandatory"`
	ResultTags        TagEffect `db:"result_tags" json:"resultTags"`
}

// TagEffect represents tag changes when an event fires.
type TagEffect struct {
	Add    []string `json:"add"`
	Remove []string `json:"remove"`
}

// Mutually exclusive tag pairs — if one is present, the other cannot be.
var MutexTags = [][]string{
	{"正直", "邪恶"},
	{"健康", "病态"},
}

// TagTier maps tag -> stacking tier for auto-upgrade detection.
var TagTier = map[string]int{
	"赌徒":     1,
	"病态赌徒":  2,
	"彻底沉沦":  3,
}

// DeathTagMultipliers apply to Gompertz death probability calculation.
var DeathTagMultipliers = map[string]float64{
	"Gambling_Addiction": 1.15,
	"Chronic_Illness":     1.30,
	"Healthy":            0.90,
	"病态赌徒":             1.50,
	"心脏病":              1.40,
}

// ApplyMutexAndTier applies mutex rules and tier upgrades to the current tag list.
// Returns the updated tag list after applying mutex exclusions and tier stacking.
func ApplyMutexAndTier(tags []string, newTags []string) []string {
	// Add new tags with mutex check
	for _, nt := range newTags {
		// Check mutex
		skip := false
		for _, mutexGroup := range MutexTags {
			for _, mt := range tags {
				if mt == nt {
					skip = true
					break
				}
				// If current tag is in mutex group with new tag, remove current tag
				for _, mg := range mutexGroup {
					if mt == mg && nt == mg {
						continue
					}
					if mt == mg {
						// Remove mt from tags
						for i, t := range tags {
							if t == mt {
								tags = append(tags[:i], tags[i+1:]...)
								break
							}
						}
					}
				}
			}
			if skip {
				break
			}
		}
		if skip {
			continue
		}
		tags = append(tags, nt)
	}

	// Check tier stacking: count same-tier tags and upgrade if threshold
	tierCounts := make(map[string]int)
	for _, t := range tags {
		if tier, ok := TagTier[t]; ok {
			key := t
			tierCounts[key]++
			if tierCounts[key] >= 2 && tier+1 <= 3 {
				// Upgrade to next tier
				// Find the tier+1 tag
				for upgradeTag, upgradeTier := range TagTier {
					if upgradeTier == tier+1 {
						// Remove old, add new
						for i, t2 := range tags {
							if t2 == t {
								tags = append(tags[:i], tags[i+1:]...)
								tags = append(tags, upgradeTag)
								break
							}
						}
					}
				}
			}
		}
	}

	return tags
}