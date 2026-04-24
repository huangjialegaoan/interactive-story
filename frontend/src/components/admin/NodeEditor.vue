<template>
  <div class="p-4">
    <div class="flex items-center justify-between mb-4">
      <h3 class="font-bold text-lg">编辑节点</h3>
      <button @click="$emit('close')" class="text-gray-400 hover:text-gray-600 text-xl">&times;</button>
    </div>

    <div class="space-y-4">
      <div>
        <label class="block text-sm font-medium text-gray-700 mb-1">节点标识</label>
        <input
          :value="form.nodeKey"
          @input="form.nodeKey = ($event.target as HTMLInputElement).value"
          class="w-full border rounded-lg px-3 py-2"
        />
      </div>

      <div>
        <label class="block text-sm font-medium text-gray-700 mb-1">故事文本</label>
        <textarea
          :value="form.narrative"
          @input="form.narrative = ($event.target as HTMLTextAreaElement).value"
          class="w-full border rounded-lg px-3 py-2 h-32"
          placeholder="输入这个节点的故事内容..."
        />
      </div>

      <div>
        <label class="block text-sm font-medium text-gray-700 mb-1">图片URL</label>
        <input
          :value="form.imageUrl"
          @input="form.imageUrl = ($event.target as HTMLInputElement).value"
          class="w-full border rounded-lg px-3 py-2"
          placeholder="https://..."
        />
      </div>

      <div class="flex items-center gap-2">
        <input
          type="checkbox"
          :checked="form.isRoot"
          @change="form.isRoot = ($event.target as HTMLInputElement).checked"
          id="isRoot"
        />
        <label for="isRoot" class="text-sm text-gray-700">作为起始节点</label>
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
import type { StoryNode } from '@/types'

const props = defineProps<{
  node: StoryNode
}>()

const emit = defineEmits<{
  save: [node: StoryNode]
  delete: [nodeId: number]
  close: []
}>()

const form = reactive({ ...props.node })

watch(() => props.node, (n) => Object.assign(form, n))

function save() {
  emit('save', { ...form } as StoryNode)
}

function remove() {
  if (confirm('确定要删除这个节点吗？')) {
    emit('delete', props.node.id)
  }
}
</script>
