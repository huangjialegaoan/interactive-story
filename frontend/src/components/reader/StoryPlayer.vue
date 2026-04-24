<template>
  <div class="flex-1 flex flex-col items-center justify-center px-4 py-8">
    <div class="max-w-2xl w-full">
      <!-- Status Bar -->
      <div class="story-status-bar flex items-center gap-4 text-sm text-gray-500 mb-4 p-3 bg-gray-800/50 rounded-lg">
        <span class="font-medium">年龄: {{ contextStore.bioAgeYears }}岁</span>
        <span v-if="(contextStore.context?.stepsSinceConflict ?? 0) > 3" class="text-orange-400">
          平静的日子让你有些不安...
        </span>
        <span class="flex gap-2 ml-auto">
          <span
            v-for="(tag, idx) in contextStore.literaryTags"
            :key="idx"
            class="px-2 py-0.5 bg-amber-900/50 text-amber-300 rounded text-xs"
          >
            {{ tag }}
          </span>
        </span>
      </div>

      <!-- Node Image -->
      <div class="w-full h-64 md:h-80 bg-gray-800 rounded-2xl mb-6 overflow-hidden">
        <img
          v-if="playState.currentNode.imageUrl"
          :src="playState.currentNode.imageUrl"
          :alt="playState.currentNode.nodeKey"
          class="w-full h-full object-cover"
        />
        <div v-else class="w-full h-full flex items-center justify-center text-gray-600 text-4xl">
          ?
        </div>
      </div>

      <!-- Narrative -->
      <div class="bg-gray-800/50 rounded-2xl p-6 mb-6 backdrop-blur">
        <p class="text-lg leading-relaxed whitespace-pre-line">{{ playState.currentNode.narrative }}</p>
      </div>

      <!-- Choices -->
      <ChoiceList
        :choices="playState.choices"
        :dynamic-choices="engineChoices"
        @choose="(id) => $emit('choice', id)"
      />
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import type { PlayState } from '@/types'
import ChoiceList from './ChoiceList.vue'
import { useContextStore } from '@/stores/context'

defineProps<{
  playState: PlayState
}>()

defineEmits<{
  choice: [choiceId: number | string]
}>()

const contextStore = useContextStore()

const hasContext = computed(() => contextStore.context !== null)

// Extract dynamic choices from engine result or context metadata
interface DynamicChoice {
  id: number | string
  text: string
}

const engineChoices = computed<DynamicChoice[]>(() => {
  const result = contextStore.currentResult
  const ctx = contextStore.context

  // Try to get choices from result content or metadata
  if (result && typeof result === 'object') {
    // Check if result contains generated choices
    const content = result as any
    if (content.choices && Array.isArray(content.choices)) {
      return content.choices.map((c: any, idx: number) => ({
        id: c.id || `dynamic-${idx}`,
        text: c.text || c.choiceText || c.content || String(c)
      }))
    }
  }

  // Check context metadata for choices
  if (ctx?.metadata?.choices && Array.isArray(ctx.metadata.choices)) {
    return ctx.metadata.choices.map((c: any, idx: number) => ({
      id: c.id || `dynamic-${idx}`,
      text: c.text || c.choiceText || String(c)
    }))
  }

  return []
})
</script>
