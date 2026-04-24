<template>
  <div class="w-full h-full relative">
    <VueFlow
      v-model:nodes="flowNodes"
      v-model:edges="flowEdges"
      :default-viewport="{ zoom: 1, x: 0, y: 0 }"
      :min-zoom="0.2"
      :max-zoom="4"
      fit-view-on-init
      class="bg-gray-100"
      @node-click="onNodeClick"
      @edge-click="onEdgeClick"
      @nodes-change="onNodesChange"
      @connect="onConnect"
    >
      <Background />
      <Controls />
      <MiniMap />
      <Panel position="top-left">
        <button
          @click="addNode"
          class="bg-blue-600 text-white px-3 py-2 rounded-lg text-sm hover:bg-blue-700 shadow"
        >
          + 添加节点
        </button>
      </Panel>
    </VueFlow>
  </div>
</template>

<script setup lang="ts">
import { ref, watch, computed } from 'vue'
import { VueFlow, Panel, type Node, type Edge, type Connection, type NodeChange, applyNodeChanges, type EdgeChange, applyEdgeChanges } from '@vue-flow/core'
import { Background } from '@vue-flow/background'
import { Controls } from '@vue-flow/controls'
import { MiniMap } from '@vue-flow/minimap'
import type { StoryNode, StoryChoice } from '@/types'

const props = defineProps<{
  nodes: StoryNode[]
  choices: StoryChoice[]
}>()

const emit = defineEmits<{
  'node-click': [node: StoryNode]
  'edge-click': [choice: StoryChoice]
  'update:nodes': [nodes: StoryNode[]]
  'update:choices': [choices: StoryChoice[]]
}>()

let tempIdCounter = -1

const flowNodes = ref<Node[]>([])
const flowEdges = ref<Edge[]>([])

// Convert StoryNode[] to Vue Flow nodes
function toFlowNodes(snodes: StoryNode[]): Node[] {
  return snodes.map((n) => ({
    id: String(n.id),
    position: { x: n.positionX, y: n.positionY },
    data: { label: n.nodeKey, node: n },
    type: n.isRoot ? 'input' : 'default',
  }))
}

// Convert StoryChoice[] to Vue Flow edges
function toFlowEdges(schoices: StoryChoice[]): Edge[] {
  return schoices.map((c) => ({
    id: String(c.id),
    source: String(c.fromNodeId),
    target: String(c.toNodeId),
    label: c.choiceText,
    data: c,
    animated: true,
  }))
}

watch(
  () => [props.nodes, props.choices],
  () => {
    flowNodes.value = toFlowNodes(props.nodes)
    flowEdges.value = toFlowEdges(props.choices)
  },
  { immediate: true, deep: true }
)

function addNode() {
  const newId = tempIdCounter--
  const newNode: StoryNode = {
    id: newId,
    storyId: props.nodes[0]?.storyId || 0,
    nodeKey: `node_${Math.abs(newId)}`,
    narrative: '',
    imageUrl: '',
    imagePrompt: '',
    isRoot: props.nodes.length === 0,
    positionX: 250 + Math.random() * 200,
    positionY: 100 + Math.random() * 200,
    metadata: null,
    createdAt: new Date().toISOString(),
    updatedAt: new Date().toISOString(),
  }
  emit('update:nodes', [...props.nodes, newNode])
}

function onNodeClick(event: { node: Node }) {
  const storyNode = props.nodes.find((n) => String(n.id) === event.node.id)
  if (storyNode) emit('node-click', storyNode)
}

function onEdgeClick(event: { edge: Edge }) {
  const choice = props.choices.find((c) => String(c.id) === event.edge.id)
  if (choice) emit('edge-click', choice)
}

function onNodesChange(changes: NodeChange[]) {
  // @ts-ignore - Vue Flow types are complex
  flowNodes.value = applyNodeChanges(changes, flowNodes.value)
  // Sync positions back
  const updated = props.nodes.map((n) => {
    const fn = flowNodes.value.find((f: any) => f.id === String(n.id))
    if (fn) {
      return { ...n, positionX: (fn as any).position.x, positionY: (fn as any).position.y }
    }
    return n
  })
  emit('update:nodes', updated)
}

function onConnect(connection: Connection) {
  const newId = tempIdCounter--
  const newChoice: StoryChoice = {
    id: newId,
    storyId: props.nodes[0]?.storyId || 0,
    fromNodeId: Number(connection.source),
    toNodeId: Number(connection.target),
    choiceText: '新的选择',
    sortOrder: 0,
    createdAt: new Date().toISOString(),
  }
  emit('update:choices', [...props.choices, newChoice])
}
</script>

<style>
@import '@vue-flow/core/dist/style.css';
@import '@vue-flow/core/dist/theme-default.css';
@import '@vue-flow/controls/dist/style.css';
@import '@vue-flow/minimap/dist/style.css';
</style>
