<template>
  <div class="min-h-screen bg-gray-50">
    <nav class="bg-white shadow">
      <div class="max-w-7xl mx-auto px-4 py-4 flex items-center justify-between">
        <h1 class="text-xl font-bold text-gray-900">故事管理</h1>
        <div class="flex items-center gap-4">
          <router-link to="/play" class="text-blue-600 hover:text-blue-800">切换到阅读端</router-link>
          <button @click="handleLogout" class="text-gray-500 hover:text-gray-700 text-sm">退出登录</button>
        </div>
      </div>
    </nav>
    <div class="max-w-7xl mx-auto px-4 py-8">
      <div class="flex items-center justify-between mb-6">
        <h2 class="text-2xl font-bold">我的故事</h2>
        <button
          @click="showCreate = true"
          class="bg-blue-600 text-white px-4 py-2 rounded-lg hover:bg-blue-700 transition"
        >
          创建新故事
        </button>
      </div>

      <!-- Create Story Modal -->
      <div v-if="showCreate" class="fixed inset-0 bg-black/50 flex items-center justify-center z-50">
        <div class="bg-white rounded-xl p-6 w-full max-w-md">
          <h3 class="text-lg font-bold mb-4">创建新故事</h3>
          <input
            v-model="newTitle"
            placeholder="故事标题"
            class="w-full border rounded-lg px-3 py-2 mb-3"
          />
          <textarea
            v-model="newDescription"
            placeholder="故事简介"
            class="w-full border rounded-lg px-3 py-2 mb-4 h-24"
          />
          <div class="flex gap-3 justify-end">
            <button @click="showCreate = false" class="px-4 py-2 text-gray-600 hover:text-gray-800">取消</button>
            <button @click="createStory" class="bg-blue-600 text-white px-4 py-2 rounded-lg hover:bg-blue-700">创建</button>
          </div>
        </div>
      </div>

      <!-- Stories Grid -->
      <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6">
        <div
          v-for="story in store.stories"
          :key="story.id"
          class="bg-white rounded-xl shadow hover:shadow-lg transition cursor-pointer"
          @click="$router.push(`/admin/stories/${story.id}/edit`)"
        >
          <div class="h-40 bg-gradient-to-br from-blue-400 to-purple-500 rounded-t-xl flex items-center justify-center">
            <span class="text-white text-4xl font-bold opacity-50">{{ story.title[0] }}</span>
          </div>
          <div class="p-4">
            <div class="flex items-center justify-between mb-2">
              <h3 class="font-bold text-lg">{{ story.title }}</h3>
              <span :class="statusClass(story.status)" class="text-xs px-2 py-1 rounded-full">
                {{ statusLabel(story.status) }}
              </span>
            </div>
            <p class="text-gray-500 text-sm line-clamp-2">{{ story.description || '暂无简介' }}</p>
          </div>
        </div>
      </div>

      <div v-if="store.stories.length === 0 && !store.loading" class="text-center py-20 text-gray-400">
        <p class="text-lg">还没有故事，点击上方按钮创建一个</p>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { useStoryStore } from '@/stores/story'
import { useAuthStore } from '@/stores/auth'

const router = useRouter()
const store = useStoryStore()
const auth = useAuthStore()
const showCreate = ref(false)
const newTitle = ref('')
const newDescription = ref('')

async function createStory() {
  if (!newTitle.value.trim()) return
  try {
    await store.createStory(newTitle.value, newDescription.value)
    showCreate.value = false
    newTitle.value = ''
    newDescription.value = ''
    await store.fetchStories()
  } catch (e) {
    console.error('Failed to create story:', e)
  }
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
    draft: '草稿',
    generating: '生成中',
    published: '已发布',
    archived: '已归档',
  }
  return map[status] || status
}

function handleLogout() {
  auth.logout()
  router.push('/admin/login')
}

onMounted(async () => {
  if (!auth.user) await auth.fetchMe()
  await store.fetchStories()
})
</script>
