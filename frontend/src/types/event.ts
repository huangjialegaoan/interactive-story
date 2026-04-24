// Event types for the Dynamic Story Engine

export interface TagEffect {
  add: string[]
  remove: string[]
}

export interface DynamicEvent {
  id: number
  storyId: number
  eventType: 'death' | 'financial' | 'health' | 'relationship' | 'dramatic' | 'revelation' | 'encounter' | 'internal' | 'threat'
  triggerTags: string[]
  weight: number
  narrativeTemplate?: string
  isOptional: boolean
  isMandatory: boolean
  resultTags: TagEffect
}
