<template>
  <div class="p-4">
    <h3 class="font-bold text-lg mb-4">AI 生成故事</h3>

    <div v-if="!genStore.isGenerating && !genStore.message">
      <textarea
        v-model="premise"
        class="w-full border rounded-lg px-3 py-2 h-28 mb-3"
        placeholder="输入故事前提，例如：一个勇敢的少年在魔法森林中寻找失落的神器，途中会遇到各种挑战和选择..."
      />
      <button
        @click="startGenerate"
        :disabled="!premise.trim()"
        class="w-full bg-purple-600 text-white py-2 rounded-lg hover:bg-purple-700 transition disabled:opacity-50 disabled:cursor-not-allowed"
      >
        开始生成
      </button>
    </div>

    <div v-else-if="genStore.isGenerating">
      <div class="flex items-center gap-3 mb-4">
        <div class="w-6 h-6 border-2 border-purple-500 border-t-transparent rounded-full animate-spin"></div>
        <span class="text-sm text-gray-600">{{ genStore.message }}</span>
      </div>

      <!-- Image generation progress -->
      <div v-if="Object.keys(genStore.imageStatus).length > 0" class="space-y-2">
        <div
          v-for="(status, nodeKey) in genStore.imageStatus"
          :key="nodeKey"
          class="flex items-center gap-2 text-sm"
        >
          <span
            v-if="status.status === 'generating'"
            class="w-4 h-4 border-2 border-blue-500 border-t-transparent rounded-full animate-spin"
          ></span>
          <span v-else-if="status.status === 'done'" class="text-green-500">&#10003;</span>
          <span v-else class="text-red-500">&#10007;</span>
          <span class="text-gray-500">{{ nodeKey }}</span>
        </div>
      </div>
    </div>

    <div v-else>
      <p class="text-sm text-gray-600 mb-3">{{ genStore.message }}</p>
      <button
        @click="genStore.reset()"
        class="w-full bg-gray-200 text-gray-700 py-2 rounded-lg hover:bg-gray-300 transition"
      >
        再次生成
      </button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { useGenerationStore } from '@/stores/generation'

const props = defineProps<{
  storyId: number
}>()

const genStore = useGenerationStore()
const premise = ref('')

function startGenerate() {
  if (!premise.value.trim()) return
  genStore.startGeneration(props.storyId, premise.value)
}
</script>
