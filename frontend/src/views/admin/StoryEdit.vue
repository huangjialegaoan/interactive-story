<template>
  <div class="min-h-screen bg-gray-50">
    <nav class="bg-white shadow">
      <div class="max-w-7xl mx-auto px-4 py-4 flex items-center justify-between">
        <div class="flex items-center gap-4">
          <router-link to="/admin/stories" class="text-gray-500 hover:text-gray-700">&larr; 返回</router-link>
          <h1 class="text-xl font-bold text-gray-900">{{ store.currentStory?.title || '编辑故事' }}</h1>
          <span v-if="store.currentStory" :class="statusClass(store.currentStory.status)" class="text-xs px-2 py-1 rounded-full">
            {{ statusLabel(store.currentStory.status) }}
          </span>
        </div>
        <div class="flex gap-2">
          <button
            v-if="store.currentStory?.status === 'draft'"
            @click="showGenerate = !showGenerate"
            class="bg-purple-600 text-white px-4 py-2 rounded-lg hover:bg-purple-700 transition"
          >
            AI 生成
          </button>
          <button @click="saveGraph" class="bg-blue-600 text-white px-4 py-2 rounded-lg hover:bg-blue-700 transition">
            保存
          </button>
          <button
            v-if="store.currentStory?.status === 'draft'"
            @click="publishStory"
            class="bg-green-600 text-white px-4 py-2 rounded-lg hover:bg-green-700 transition"
          >
            发布
          </button>
        </div>
      </div>
    </nav>
    <div class="flex h-[calc(100vh-64px)]">
      <!-- Graph Canvas -->
      <div class="flex-1 bg-gray-100">
        <GraphCanvas
          :nodes="store.nodes"
          :choices="store.choices"
          @node-click="onNodeClick"
          @edge-click="onEdgeClick"
          @update:nodes="store.updateNodesLocally"
          @update:choices="store.updateChoicesLocally"
        />
      </div>
      <!-- Detail Panel -->
      <div class="w-96 bg-white shadow-lg overflow-y-auto">
        <GenerationPanel
          v-if="showGenerate"
          :story-id="storyId"
        />
        <NodeEditor
          v-else-if="selectedNode"
          :node="selectedNode"
          @save="onNodeSave"
          @delete="onNodeDelete"
          @close="selectedNode = null"
        />
        <ChoiceEditor
          v-else-if="selectedChoice"
          :choice="selectedChoice"
          :nodes="store.nodes"
          @save="onChoiceSave"
          @delete="onChoiceDelete"
          @close="selectedChoice = null"
        />
        <div v-else class="p-6 text-center text-gray-400">
          <p>点击节点或连线进行编辑</p>
          <p class="text-sm mt-2">拖拽节点调整位置，从节点把手拖出创建新连线</p>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useRoute } from 'vue-router'
import { useStoryStore } from '@/stores/story'
import type { StoryNode, StoryChoice } from '@/types'
import GraphCanvas from '@/components/admin/GraphCanvas.vue'
import NodeEditor from '@/components/admin/NodeEditor.vue'
import ChoiceEditor from '@/components/admin/ChoiceEditor.vue'
import GenerationPanel from '@/components/admin/GenerationPanel.vue'

const route = useRoute()
const store = useStoryStore()
const storyId = Number(route.params.id)

const selectedNode = ref<StoryNode | null>(null)
const selectedChoice = ref<StoryChoice | null>(null)
const showGenerate = ref(false)

async function saveGraph() {
  try {
    await store.saveNodeGraph(storyId)
    alert('保存成功')
  } catch (e) {
    console.error('Failed to save graph:', e)
    alert('保存失败')
  }
}

async function publishStory() {
  try {
    await store.updateStory(storyId, { status: 'published' })
    alert('发布成功')
  } catch (e) {
    console.error('Failed to publish:', e)
  }
}

function onNodeClick(node: StoryNode) {
  selectedNode.value = { ...node }
  selectedChoice.value = null
}

function onEdgeClick(choice: StoryChoice) {
  selectedChoice.value = { ...choice }
  selectedNode.value = null
}

function onNodeSave(node: StoryNode) {
  const idx = store.nodes.findIndex((n) => n.id === node.id)
  if (idx >= 0) {
    const updated = [...store.nodes]
    updated[idx] = node
    store.updateNodesLocally(updated)
  }
  selectedNode.value = null
}

function onNodeDelete(nodeId: number) {
  store.deleteNodeLocally(nodeId)
  selectedNode.value = null
}

function onChoiceSave(choice: StoryChoice) {
  const idx = store.choices.findIndex((c) => c.id === choice.id)
  if (idx >= 0) {
    const updated = [...store.choices]
    updated[idx] = choice
    store.updateChoicesLocally(updated)
  }
  selectedChoice.value = null
}

function onChoiceDelete(choiceId: number) {
  store.updateChoicesLocally(store.choices.filter((c) => c.id !== choiceId))
  selectedChoice.value = null
}

function statusClass(status: string) {
  const map: Record<string, string> = {
    draft: 'bg-gray-100 text-gray-600',
    generating: 'bg-yellow-100 text-yellow-600',
    published: 'bg-green-100 text-green-600',
    archived: 'bg-red-100 text-red-600',
  }
  return map[status] || 'bg-gray-100 text-gray-600'
}

function statusLabel(status: string) {
  const map: Record<string, string> = {
    draft: '草稿', generating: '生成中', published: '已发布', archived: '已归档',
  }
  return map[status] || status
}

onMounted(() => store.fetchStory(storyId))
</script>
