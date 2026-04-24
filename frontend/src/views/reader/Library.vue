<template>
  <div class="min-h-screen bg-gradient-to-br from-indigo-50 to-purple-50">
    <nav class="bg-white/80 backdrop-blur shadow-sm">
      <div class="max-w-5xl mx-auto px-4 py-4 flex items-center justify-between">
        <h1 class="text-2xl font-bold bg-gradient-to-r from-indigo-600 to-purple-600 bg-clip-text text-transparent">
          互动故事工坊
        </h1>
        <router-link to="/admin/stories" class="text-sm text-gray-500 hover:text-gray-700">管理端</router-link>
      </div>
    </nav>
    <div class="max-w-5xl mx-auto px-4 py-12">
      <h2 class="text-3xl font-bold text-center mb-2">选择一个故事开始冒险</h2>
      <p class="text-center text-gray-500 mb-10">每个选择都将改变你的命运</p>

      <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6">
        <router-link
          v-for="story in stories"
          :key="story.id"
          :to="`/play/${story.id}`"
          class="group bg-white rounded-2xl shadow-md hover:shadow-xl transition-all duration-300 overflow-hidden hover:-translate-y-1"
        >
          <div class="h-48 bg-gradient-to-br from-indigo-400 to-purple-500 flex items-center justify-center relative overflow-hidden">
            <img v-if="story.coverImageUrl" :src="story.coverImageUrl" class="w-full h-full object-cover" />
            <span v-else class="text-white text-6xl font-bold opacity-30">{{ story.title[0] }}</span>
          </div>
          <div class="p-5">
            <h3 class="font-bold text-lg mb-2 group-hover:text-indigo-600 transition">{{ story.title }}</h3>
            <p class="text-gray-500 text-sm line-clamp-2">{{ story.description || '一个充满选择的冒险故事' }}</p>
          </div>
        </router-link>
      </div>

      <div v-if="stories.length === 0 && !loading" class="text-center py-20">
        <p class="text-gray-400 text-lg">暂无可阅读的故事</p>
        <p class="text-gray-300 text-sm mt-2">请前往管理端创建并发布故事</p>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useApi } from '@/composables/useApi'
import type { Story, PaginatedResponse } from '@/types'

const api = useApi()
const stories = ref<Story[]>([])
const loading = ref(true)

async function fetchStories() {
  loading.value = true
  try {
    const res = await api.get<PaginatedResponse<Story[]>>('/stories', { status: 'published' })
    stories.value = res.data || []
  } catch {
    stories.value = []
  } finally {
    loading.value = false
  }
}

onMounted(fetchStories)
</script>
