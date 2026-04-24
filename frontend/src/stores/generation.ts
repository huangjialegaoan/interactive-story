import { defineStore } from 'pinia'
import { ref } from 'vue'
import { useApi } from '@/composables/useApi'
import { useSSE, type SSEEvent } from '@/composables/useSSE'
import type { ApiResponse } from '@/types'

export interface GenerationProgress {
  nodeKey: string
  status: 'pending' | 'generating' | 'done' | 'error'
  imageUrl?: string
  error?: string
}

export const useGenerationStore = defineStore('generation', () => {
  const api = useApi()

  const isGenerating = ref(false)
  const message = ref('')
  const progress = ref<GenerationProgress[]>([])
  const imageStatus = ref<Record<string, GenerationProgress>>({})

  let sse: ReturnType<typeof useSSE> | null = null

  async function startGeneration(storyId: number, premise: string) {
    isGenerating.value = true
    message.value = '正在启动生成...'
    progress.value = []
    imageStatus.value = {}

    try {
      await api.post<ApiResponse>(`/stories/${storyId}/generate`, { premise })
    } catch (e: any) {
      isGenerating.value = false
      message.value = '启动失败: ' + (e.message || '未知错误')
      return
    }

    // Connect to SSE stream
    sse = useSSE(`/api/v1/stories/${storyId}/generate/stream`)
    sse.connect()

    // Watch for events
    const checkInterval = setInterval(() => {
      if (!sse) return

      // 检查 SSE 连接状态
      if (sse.error.value) {
        clearInterval(checkInterval)
        // SSE 断线了，但可能是暂时网络问题，继续等待
        // 如果 5 秒后还是断线状态，则视为失败
        setTimeout(() => {
          if (isGenerating.value && sse?.error.value) {
            isGenerating.value = false
            message.value = '连接中断，请重试'
            sse?.disconnect()
          }
        }, 5000)
        return
      }

      const latest = sse.latestEvent.value
      if (!latest) return

      handleEvent(latest)

      if (latest.type === 'complete' || latest.type === 'error') {
        clearInterval(checkInterval)
        isGenerating.value = false
        sse.disconnect()
      }
    }, 200)

    // 超时保护：3 分钟没完成视为失败
    setTimeout(() => {
      if (isGenerating.value) {
        clearInterval(checkInterval)
        isGenerating.value = false
        message.value = '生成超时，请重试'
        sse?.disconnect()
      }
    }, 180000)
  }

  function handleEvent(event: SSEEvent) {
    switch (event.type) {
      case 'progress':
        message.value = typeof event.data === 'string' ? event.data : JSON.stringify(event.data)
        break
      case 'image':
        if (event.nodeKey) {
          if (event.data === 'generating') {
            imageStatus.value[event.nodeKey] = { nodeKey: event.nodeKey, status: 'generating' }
          } else if (event.data?.imageUrl) {
            imageStatus.value[event.nodeKey] = {
              nodeKey: event.nodeKey,
              status: 'done',
              imageUrl: event.data.imageUrl,
            }
          } else if (event.data?.error) {
            imageStatus.value[event.nodeKey] = {
              nodeKey: event.nodeKey,
              status: 'error',
              error: event.data.error,
            }
          }
        }
        break
      case 'complete':
        message.value = typeof event.data === 'string' ? event.data : '生成完成'
        break
      case 'error':
        message.value = '错误: ' + (typeof event.data === 'string' ? event.data : '未知错误')
        break
    }
  }

  function reset() {
    isGenerating.value = false
    message.value = ''
    progress.value = []
    imageStatus.value = {}
    sse?.disconnect()
    sse = null
  }

  return {
    isGenerating,
    message,
    progress,
    imageStatus,
    startGeneration,
    reset,
  }
})
