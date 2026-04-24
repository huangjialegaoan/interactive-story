// Context types for the Dynamic Story Engine blackboard

export interface NarrativeContext {
  id: number
  sessionId: number
  currentNodeId?: number
  bioAge: number   // in days
  chronoAge: number
  tags: string[]
  tensionScore: number
  stepsSinceConflict: number
  metadata: Record<string, any>
}

export interface Action {
  type: 'choice' | 'custom_input' | 'auto'
  content: string
  params?: Record<string, any>
}

export interface AIStateUpdate {
  addTags: string[]
  removeTags: string[]
  ageImpact: number   // days to add to bio_age
  tensionDelta: number
  triggerEvent?: string
}

export interface NarrativeResult {
  content: string
  sourceType: 'NODE' | 'DYNAMIC_EVENT' | 'AI_FILL'
  stateSnapshot?: NarrativeContext
  isDeath: boolean
  isEnd: boolean
}

export interface Background {
  name: string
  age: number  // in days
  tags: string[]
}
