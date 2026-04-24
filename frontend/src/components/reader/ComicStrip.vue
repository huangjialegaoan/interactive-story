<template>
  <div ref="stripRef" class="max-w-2xl mx-auto">
    <!-- Header -->
    <div class="bg-gradient-to-r from-indigo-600 to-purple-600 rounded-t-2xl p-6 text-white text-center">
      <h2 class="text-2xl font-bold">{{ comic.storyTitle }}</h2>
      <p class="text-indigo-200 mt-1">
        {{ endingLabel }}
      </p>
    </div>

    <!-- Panels -->
    <div class="bg-gray-50 p-4 space-y-4">
      <div
        v-for="panel in comic.panels"
        :key="panel.panelNumber"
        class="relative"
      >
        <!-- Connector arrow -->
        <div v-if="panel.panelNumber > 1" class="flex justify-center py-1">
          <div class="w-0.5 h-6 bg-gray-300"></div>
        </div>
        <ComicPanel :panel="panel" />
      </div>
    </div>

    <!-- Footer -->
    <div class="bg-gray-800 rounded-b-2xl p-4 text-center text-gray-400 text-xs">
      互动故事工坊 - 你的选择，你的故事
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import type { ComicData } from '@/types'
import ComicPanel from './ComicPanel.vue'

const props = defineProps<{
  comic: ComicData
}>()

const endingLabel = computed(() => {
  const map: Record<string, string> = {
    good: '光明结局',
    bad: '黑暗结局',
    neutral: '平凡结局',
  }
  return map[props.comic.endingType] || '故事结束'
})
</script>
