<template>
  <div class="min-h-screen bg-gray-900 text-white flex flex-col">
    <!-- Loading -->
    <div v-if="loading" class="flex-1 flex items-center justify-center">
      <div class="text-center">
        <div class="w-12 h-12 border-4 border-indigo-500 border-t-transparent rounded-full animate-spin mx-auto mb-4"></div>
        <p class="text-gray-400">正在加载故事...</p>
      </div>
    </div>

    <!-- Story Player -->
    <StoryPlayer
      v-else-if="playState && !playState.isComplete"
      :play-state="playState"
      @choice="makeChoice"
    />

    <!-- Ending Screen -->
    <div v-else-if="playState?.isComplete" class="flex-1 flex items-center justify-center">
      <div class="text-center max-w-md">
        <h2 class="text-4xl font-bold mb-4">
          {{ endingTitle }}
        </h2>
        <p class="text-gray-400 mb-8">{{ endingDescription }}</p>
        <div class="flex gap-4 justify-center">
          <button
            @click="restart"
            class="bg-gray-700 text-white px-6 py-3 rounded-xl hover:bg-gray-600 transition"
          >
            重新开始
          </button>
          <router-link
            :to="`/play/${storyId}/comic/${playState.session.id}`"
            class="bg-indigo-600 text-white px-6 py-3 rounded-xl hover:bg-indigo-700 transition"
          >
            查看连环画
          </router-link>
        </div>
      </div>
    </div>

    <!-- Error -->
    <div v-else class="flex-1 flex items-center justify-center">
      <div class="text-center">
        <p class="text-gray-400 mb-4">故事加载失败</p>
        <router-link to="/play" class="text-indigo-400 hover:text-indigo-300">返回书架</router-link>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, watch } from 'vue'
import { useRoute } from 'vue-router'
import { useApi } from '@/composables/useApi'
import { useStoryStore } from '@/stores/story'
import { useContextStore } from '@/stores/context'
import type { PlayState, ApiResponse } from '@/types'
import StoryPlayer from '@/components/reader/StoryPlayer.vue'

const route = useRoute()
const api = useApi()
const storyStore = useStoryStore()
const contextStore = useContextStore()
const storyId = route.params.storyId as string

const loading = ref(true)
const playState = ref<PlayState | null>(null)
const useEngine = ref(false)

const endingTitle = computed(() => {
  const type = playState.value?.endingType
  if (type === 'good') return '光明结局'
  if (type === 'bad') return '黑暗结局'
  if (type === 'neutral') return '平凡结局'
  return '故事结束'
})

const endingDescription = computed(() => {
  const type = playState.value?.endingType
  if (type === 'good') return '你的选择引领你走向了最好的结局'
  if (type === 'bad') return '命运走向了令人遗憾的方向...'
  if (type === 'neutral') return '一切归于平静'
  return '感谢你的阅读'
})

async function startStory() {
  loading.value = true
  try {
    // Check if story has engine configuration
    const storyRes = await api.get<ApiResponse<{ story: any; hasEngine: boolean; background?: any }>>(`/stories/${storyId}`)
    const storyData = storyRes.data

    if (storyData?.hasEngine && storyData?.background) {
      // Use the new engine-based system
      useEngine.value = true
      const sessionResp = await contextStore.startSession(Number(storyId), storyData.background)
      const sessionId = sessionResp?.data?.id || sessionResp?.id

      if (sessionId) {
        await contextStore.fetchContext(sessionId)
        // Build initial play state from context
        playState.value = buildPlayStateFromContext(sessionId)
      }
    } else {
      // Use the old skeleton-based system
      useEngine.value = false
      const res = await api.post<ApiResponse<PlayState>>(`/play/start/${storyId}`)
      playState.value = res.data || null
    }
  } catch (e) {
    console.error('Failed to start story:', e)
  } finally {
    loading.value = false
  }
}

function buildPlayStateFromContext(sessionId: number | undefined): PlayState {
  const ctx = contextStore.context
  const result = contextStore.currentResult

  return {
    session: {
      id: sessionId || 0,
      storyId: Number(storyId),
      sessionToken: '',
      currentNodeId: ctx?.currentNodeId || null,
      pathHistory: [],
      startedAt: new Date().toISOString(),
      completedAt: null
    },
    currentNode: {
      id: ctx?.currentNodeId || 0,
      storyId: Number(storyId),
      nodeKey: 'engine_node',
      narrative: result?.content || ctx?.metadata?.narrative || '...',
      imageUrl: '',
      imagePrompt: '',
      isRoot: false,
      positionX: 0,
      positionY: 0,
      metadata: null,
      createdAt: new Date().toISOString(),
      updatedAt: new Date().toISOString()
    },
    choices: [],
    isComplete: result?.isEnd || false,
    endingType: result?.isDeath ? 'bad' : 'neutral'
  }
}

async function makeChoice(choiceId: number | string) {
  if (!playState.value) return

  try {
    if (useEngine.value) {
      // Use the new engine-based system
      const result = await contextStore.processAction(playState.value.session.id, {
        type: 'choice',
        content: String(choiceId)
      })

      // Update play state from context
      const ctx = contextStore.context
      playState.value = {
        ...playState.value,
        session: {
          ...playState.value.session,
          currentNodeId: ctx?.currentNodeId || playState.value.session.currentNodeId,
          pathHistory: [...(playState.value.session.pathHistory || []), ctx?.currentNodeId || 0]
        },
        currentNode: {
          ...playState.value.currentNode,
          id: ctx?.currentNodeId || 0,
          narrative: result.content || ctx?.metadata?.narrative || '...'
        },
        choices: [], // Engine will provide choices dynamically
        isComplete: result.isEnd,
        endingType: result.isDeath ? 'bad' : result.isEnd ? 'neutral' : undefined
      }
    } else {
      // Use the old skeleton-based system
      const res = await api.post<ApiResponse<PlayState>>(`/play/session/${playState.value.session.id}/choice`, {
        choiceId: Number(choiceId),
      })
      if (res.data) {
        playState.value = res.data
      }
    }
  } catch (e) {
    console.error('Failed to make choice:', e)
  }
}

async function restart() {
  playState.value = null
  contextStore.reset()
  await startStory()
}

onMounted(startStory)
</script>
