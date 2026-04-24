<template>
  <div class="fixed inset-0 bg-black/50 flex items-center justify-center z-50" @click.self="$emit('close')">
    <div class="bg-white rounded-xl p-6 w-full max-w-md">
      <h3 class="text-lg font-bold mb-4">分享你的故事</h3>

      <div class="space-y-3">
        <button
          @click="downloadPNG"
          class="w-full bg-indigo-600 text-white py-3 rounded-lg hover:bg-indigo-700 transition"
        >
          下载连环画图片
        </button>

        <div class="flex items-center gap-2">
          <input
            :value="shareUrl"
            readonly
            class="flex-1 border rounded-lg px-3 py-2 text-sm text-gray-600"
          />
          <button
            @click="copyLink"
            class="bg-gray-200 px-4 py-2 rounded-lg hover:bg-gray-300 transition text-sm"
          >
            {{ copied ? '已复制' : '复制链接' }}
          </button>
        </div>
      </div>

      <button
        @click="$emit('close')"
        class="w-full mt-4 text-gray-500 py-2 hover:text-gray-700"
      >
        关闭
      </button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'

const props = defineProps<{
  targetRef?: HTMLElement
  shareUrl: string
}>()

defineEmits<{
  close: []
}>()

const copied = ref(false)

async function copyLink() {
  try {
    await navigator.clipboard.writeText(props.shareUrl)
    copied.value = true
    setTimeout(() => { copied.value = false }, 2000)
  } catch {
    // fallback
  }
}

async function downloadPNG() {
  if (!props.targetRef) return
  try {
    const html2canvas = (await import('html2canvas')).default
    const canvas = await html2canvas(props.targetRef)
    const link = document.createElement('a')
    link.download = 'comic-strip.png'
    link.href = canvas.toDataURL()
    link.click()
  } catch (e) {
    console.error('Failed to generate image:', e)
  }
}
</script>
