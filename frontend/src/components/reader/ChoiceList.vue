<template>
  <div class="flex flex-col gap-3">
    <!-- Preset skeleton choices -->
    <button
      v-for="choice in presetChoices"
      :key="`preset-${choice.id}`"
      @click="$emit('choose', choice.id)"
      class="w-full text-left px-6 py-4 bg-gray-800/60 hover:bg-indigo-600/30 border border-gray-700 hover:border-indigo-500 rounded-xl transition-all duration-200 hover:scale-[1.02]"
    >
      <span class="text-indigo-300 mr-2">{{ getChoiceNumber(choice.id) }}.</span>
      {{ choice.choiceText }}
    </button>

    <!-- AI-generated dynamic choices -->
    <button
      v-for="(choice, idx) in dynamicChoices"
      :key="`dynamic-${idx}`"
      @click="$emit('choose', choice.id)"
      class="w-full text-left px-6 py-4 bg-amber-900/30 hover:bg-amber-800/40 border border-amber-700/50 hover:border-amber-500 rounded-xl transition-all duration-200 hover:scale-[1.02]"
    >
      <span class="text-amber-300 mr-2">{{ getChoiceNumber(choice.id) }}.</span>
      {{ choice.text }}
    </button>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import type { StoryChoice } from '@/types'

interface DynamicChoice {
  id: number | string
  text: string
}

const props = defineProps<{
  choices: StoryChoice[]
  dynamicChoices?: DynamicChoice[]
}>()

defineEmits<{
  choose: [choiceId: number | string]
}>()

// Separate preset choices from dynamic ones
const presetChoices = computed(() => {
  return props.choices || []
})

// Get a stable number for each choice (regardless of source)
function getChoiceNumber(choiceId: number | string): number {
  const allIds = [
    ...presetChoices.value.map(c => c.id),
    ...(props.dynamicChoices || []).map(c => c.id)
  ]
  const idx = allIds.indexOf(choiceId)
  return idx >= 0 ? idx + 1 : 0
}
</script>
