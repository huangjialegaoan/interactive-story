export interface Story {
  id: number
  title: string
  description: string
  coverImageUrl: string
  status: 'draft' | 'generating' | 'published' | 'archived'
  createdAt: string
  updatedAt: string
}

export interface StoryNode {
  id: number
  storyId: number
  nodeKey: string
  narrative: string
  imageUrl: string
  imagePrompt: string
  isRoot: boolean
  positionX: number
  positionY: number
  metadata: Record<string, any> | null
  createdAt: string
  updatedAt: string
}

export interface StoryChoice {
  id: number
  storyId: number
  fromNodeId: number
  toNodeId: number
  choiceText: string
  sortOrder: number
  createdAt: string
}

export interface PlaySession {
  id: number
  storyId: number
  sessionToken: string
  currentNodeId: number | null
  pathHistory: number[] | null
  startedAt: string
  completedAt: string | null
}

export interface GenerationJob {
  id: number
  storyId: number
  nodeId: number | null
  jobType: 'text' | 'image' | 'full_node'
  status: 'pending' | 'running' | 'completed' | 'failed'
  prompt: string
  result: Record<string, any> | null
  errorMsg: string
  createdAt: string
  startedAt: string | null
  finishedAt: string | null
}

export interface ApiResponse<T = any> {
  code: number
  message: string
  data?: T
}

export interface PaginatedResponse<T = any> extends ApiResponse<T> {
  total: number
  page: number
  pageSize: number
}

export interface NodeWithChoices {
  node: StoryNode
  choices: StoryChoice[]
}

export interface PlayState {
  session: PlaySession
  currentNode: StoryNode
  choices: StoryChoice[]
  isComplete: boolean
  endingType?: string
}

export interface ComicPanel {
  panelNumber: number
  imageUrl: string
  narrativeText: string
  choiceMade: string
}

export interface ComicData {
  storyTitle: string
  endingType: string
  panels: ComicPanel[]
}

export interface User {
  id: number
  username: string
  role: 'admin' | 'reader'
  createdAt: string
}

export interface LoginResponse {
  token: string
  user: User
}

// Event types for the Dynamic Story Engine
export type { TagEffect, DynamicEvent } from './event'

// Context types for the Dynamic Story Engine blackboard
export type { NarrativeContext, Action, AIStateUpdate, NarrativeResult, Background } from './context'
