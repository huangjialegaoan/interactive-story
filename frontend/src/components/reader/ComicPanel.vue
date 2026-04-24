<template>
  <div class="bg-white rounded-xl overflow-hidden shadow-md">
    <!-- Image -->
    <div class="w-full h-48 bg-gray-200">
      <img
        v-if="panel.imageUrl"
        :src="panel.imageUrl"
        :alt="`Panel ${panel.panelNumber}`"
        class="w-full h-full object-cover"
      />
      <div v-else class="w-full h-full flex items-center justify-center text-gray-400">
        <span class="text-3xl">{{ panel.panelNumber }}</span>
      </div>
    </div>
    <!-- Content -->
    <div class="p-4">
      <p class="text-sm leading-relaxed whitespace-pre-line">{{ panel.narrativeText }}</p>
      <p v-if="panel.choiceMade" class="mt-2 text-xs text-indigo-600 font-medium">
        选择: {{ panel.choiceMade }}
      </p>
    </div>
  </div>
</template>

<script setup lang="ts">
import type { ComicPanel } from '@/types'

defineProps<{
  panel: ComicPanel
}>()
</script>
