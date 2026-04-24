<template>
  <div class="p-4">
    <div class="flex items-center justify-between mb-4">
      <h3 class="font-bold text-lg">编辑选择</h3>
      <button @click="$emit('close')" class="text-gray-400 hover:text-gray-600 text-xl">&times;</button>
    </div>

    <div class="space-y-4">
      <div>
        <label class="block text-sm font-medium text-gray-700 mb-1">选择文本</label>
        <input
          :value="form.choiceText"
          @input="form.choiceText = ($event.target as HTMLInputElement).value"
          class="w-full border rounded-lg px-3 py-2"
          placeholder="比如：打开那扇门"
        />
      </div>

      <div class="flex gap-2 pt-2">
        <button @click="save" class="flex-1 bg-blue-600 text-white py-2 rounded-lg hover:bg-blue-700">保存</button>
        <button @click="remove" class="bg-red-100 text-red-600 px-4 py-2 rounded-lg hover:bg-red-200">删除</button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { reactive, watch } from 'vue'
import type { StoryChoice, StoryNode } from '@/types'

const props = defineProps<{
  choice: StoryChoice
  nodes: StoryNode[]
}>()

const emit = defineEmits<{
  save: [choice: StoryChoice]
  delete: [choiceId: number]
  close: []
}>()

const form = reactive({ ...props.choice })

watch(() => props.choice, (c) => Object.assign(form, c))

function save() {
  emit('save', { ...form } as StoryChoice)
}

function remove() {
  if (confirm('确定要删除这条连线吗？')) {
    emit('delete', props.choice.id)
  }
}
</script>
