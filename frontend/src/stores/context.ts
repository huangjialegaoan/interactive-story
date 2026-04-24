import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import type { NarrativeContext, Action, NarrativeResult, Background } from '@/types'
import { useApi } from '@/composables/useApi'

export const useContextStore = defineStore('context', () => {
  // State
  const context = ref<NarrativeContext | null>(null)
  const currentResult = ref<NarrativeResult | null>(null)
  const isLoading = ref(false)
  const error = ref<string | null>(null)

  const api = useApi()

  // Getters
  const bioAgeYears = computed(() => {
    if (!context.value) return 0
    return Math.floor(context.value.bioAge / 365)
  })

  const literaryTags = computed(() => {
    if (!context.value) return []
    return context.value.tags.map(tagToProse)
  })

  // Actions
  async function startSession(storyId: number, background: Background) {
    isLoading.value = true
    error.value = null
    try {
      const resp = await api.post<any>(`/engine/${storyId}/sessions`, { background })
      return resp
    } catch (e: any) {
      error.value = e.message
      throw e
    } finally {
      isLoading.value = false
    }
  }

  async function fetchContext(sessionId: number) {
    isLoading.value = true
    error.value = null
    try {
      const resp = await api.get<any>(`/engine/sessions/${sessionId}/context`)
      context.value = resp
      return resp
    } catch (e: any) {
      error.value = e.message
      throw e
    } finally {
      isLoading.value = false
    }
  }

  async function processAction(sessionId: number, action: Action): Promise<NarrativeResult> {
    isLoading.value = true
    error.value = null
    try {
      const resp = await api.post<any>(`/engine/sessions/${sessionId}/action`, { action })
      currentResult.value = resp
      if (resp.stateSnapshot) {
        context.value = resp.stateSnapshot
      }
      return resp
    } catch (e: any) {
      error.value = e.message
      throw e
    } finally {
      isLoading.value = false
    }
  }

  async function exportStory(sessionId: number): Promise<string> {
    isLoading.value = true
    error.value = null
    try {
      const resp = await api.get<any>(`/engine/sessions/${sessionId}/export`)
      return resp.data || resp
    } catch (e: any) {
      error.value = e.message
      throw e
    } finally {
      isLoading.value = false
    }
  }

  // Literary tag mapping — converts internal tags to prose descriptions
  function tagToProse(tag: string): string {
    const literaryMap: Record<string, string> = {
      'Gambling_Addiction': '对赌局的渴望让你难以保持冷静',
      'Healthy': '身体健康，精力充沛',
      'Rich': '家财万贯，生活优渥',
      'Poor': '家境贫寒，艰难度日',
      'Chronic_Illness': '长期受病痛折磨',
      'Heart_Disease': '心脏不好，时常胸闷',
      '病态赌徒': '赌博已成病态，无法自拔',
      '彻底沉沦': '已经完全沉沦，失去自我',
      '正直': '品性正直，为人善良',
      '邪恶': '心术不正，为非作歹',
      'Arrogant': '傲慢自大，目中无人',
      'Debt': '债台高筑，度日如年',
      'Lucky': '运气极佳，事事顺遂',
      'Unlucky': '时运不济，厄运连连',
    }
    return literaryMap[tag] ?? tag
  }

  function reset() {
    context.value = null
    currentResult.value = null
    error.value = null
    isLoading.value = false
  }

  return {
    // State
    context,
    currentResult,
    isLoading,
    error,
    // Getters
    bioAgeYears,
    literaryTags,
    // Actions
    startSession,
    fetchContext,
    processAction,
    exportStory,
    reset,
    tagToProse,
  }
})
