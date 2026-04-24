<template>
  <div class="min-h-screen bg-gray-100 py-8 px-4">
    <!-- Loading -->
    <div v-if="loading" class="flex items-center justify-center min-h-[50vh]">
      <div class="text-center">
        <div class="w-12 h-12 border-4 border-indigo-500 border-t-transparent rounded-full animate-spin mx-auto mb-4"></div>
        <p class="text-gray-500">正在生成连环画...</p>
      </div>
    </div>

    <!-- Error -->
    <div v-else-if="error" class="flex items-center justify-center min-h-[50vh]">
      <div class="text-center">
        <p class="text-gray-500 mb-4">{{ error }}</p>
        <router-link to="/play" class="text-indigo-600 hover:text-indigo-500">返回书架</router-link>
      </div>
    </div>

    <!-- Comic -->
    <div v-else-if="comicData">
      <ComicStrip ref="stripRef" :comic="comicData" />

      <div class="max-w-2xl mx-auto mt-6 flex gap-4 justify-center">
        <button
          @click="showShare = true"
          class="bg-indigo-600 text-white px-6 py-3 rounded-xl hover:bg-indigo-700 transition"
        >
          分享故事
        </button>
        <router-link
          to="/play"
          class="bg-gray-200 text-gray-700 px-6 py-3 rounded-xl hover:bg-gray-300 transition"
        >
          返回书架
        </router-link>
      </div>

      <ShareDialog
        v-if="showShare"
        :target-ref="stripRef?.$el"
        :share-url="shareUrl"
        @close="showShare = false"
      />
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useRoute } from 'vue-router'
import { useApi } from '@/composables/useApi'
import type { ComicData, ApiResponse } from '@/types'
import ComicStrip from '@/components/reader/ComicStrip.vue'
import ShareDialog from '@/components/reader/ShareDialog.vue'

const route = useRoute()
const api = useApi()
const sessionId = route.params.sessionId as string

const loading = ref(true)
const error = ref('')
const comicData = ref<ComicData | null>(null)
const showShare = ref(false)
const stripRef = ref<InstanceType<typeof ComicStrip> | null>(null)

const shareUrl = computed(() => window.location.href)

async function fetchComic() {
  loading.value = true
  try {
    const res = await api.get<ApiResponse<ComicData>>(`/play/session/${sessionId}/comic`)
    comicData.value = res.data || null
  } catch (e: any) {
    error.value = e.response?.data?.error || '加载连环画失败'
  } finally {
    loading.value = false
  }
}

onMounted(fetchComic)
</script>
