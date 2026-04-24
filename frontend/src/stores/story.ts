import { defineStore } from 'pinia'
import { ref } from 'vue'
import { useApi } from '@/composables/useApi'
import type { Story, StoryNode, StoryChoice, ApiResponse, PaginatedResponse } from '@/types'

export const useStoryStore = defineStore('story', () => {
  const api = useApi()

  const stories = ref<Story[]>([])
  const total = ref(0)
  const currentStory = ref<Story | null>(null)
  const nodes = ref<StoryNode[]>([])
  const choices = ref<StoryChoice[]>([])
  const loading = ref(false)

  async function fetchStories(page = 1, pageSize = 20, status?: string) {
    loading.value = true
    try {
      const params: any = { page, pageSize }
      if (status) params.status = status
      const res = await api.get<PaginatedResponse<Story[]>>('/stories', params)
      stories.value = res.data || []
      total.value = res.total || 0
    } finally {
      loading.value = false
    }
  }

  async function fetchStory(id: number) {
    loading.value = true
    try {
      const res = await api.get<ApiResponse<{ story: Story; nodes: StoryNode[]; choices: StoryChoice[] }>>(
        `/stories/${id}`
      )
      if (res.data) {
        currentStory.value = res.data.story
        nodes.value = res.data.nodes || []
        choices.value = res.data.choices || []
      }
    } finally {
      loading.value = false
    }
  }

  async function createStory(title: string, description: string): Promise<Story> {
    const res = await api.post<ApiResponse<Story>>('/stories', { title, description })
    return res.data!
  }

  async function updateStory(id: number, updates: Partial<Story>) {
    const res = await api.put<ApiResponse<Story>>(`/stories/${id}`, updates)
    if (res.data && currentStory.value?.id === id) {
      currentStory.value = res.data
    }
    return res.data!
  }

  async function deleteStory(id: number) {
    await api.delete(`/stories/${id}`)
    stories.value = stories.value.filter((s) => s.id !== id)
  }

  async function saveNodeGraph(storyId: number) {
    await api.put(`/stories/${storyId}/nodes`, {
      nodes: nodes.value,
      choices: choices.value,
    })
  }

  function updateNodesLocally(updated: StoryNode[]) {
    nodes.value = updated
  }

  function updateChoicesLocally(updated: StoryChoice[]) {
    choices.value = updated
  }

  function deleteNodeLocally(nodeId: number) {
    nodes.value = nodes.value.filter((n) => n.id !== nodeId)
    choices.value = choices.value.filter((c) => c.fromNodeId !== nodeId && c.toNodeId !== nodeId)
  }

  return {
    stories,
    total,
    currentStory,
    nodes,
    choices,
    loading,
    fetchStories,
    fetchStory,
    createStory,
    updateStory,
    deleteStory,
    saveNodeGraph,
    updateNodesLocally,
    updateChoicesLocally,
    deleteNodeLocally,
  }
})
