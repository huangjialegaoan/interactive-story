import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import { useApi } from '@/composables/useApi'
import type { User, ApiResponse, LoginResponse } from '@/types'

export const useAuthStore = defineStore('auth', () => {
  const api = useApi()
  const token = ref(localStorage.getItem('auth_token') || '')
  const user = ref<User | null>(null)

  const isLoggedIn = computed(() => !!token.value)
  const isAdmin = computed(() => user.value?.role === 'admin')

  async function login(username: string, password: string) {
    const res = await api.post<ApiResponse<LoginResponse>>('/auth/login', {
      username,
      password,
    })
    if (res.data) {
      token.value = res.data.token
      user.value = res.data.user
      localStorage.setItem('auth_token', res.data.token)
    }
  }

  async function register(username: string, password: string) {
    const res = await api.post<ApiResponse<LoginResponse>>('/auth/register', {
      username,
      password,
    })
    if (res.data) {
      token.value = res.data.token
      user.value = res.data.user
      localStorage.setItem('auth_token', res.data.token)
    }
  }

  async function fetchMe() {
    if (!token.value) return
    try {
      const res = await api.get<ApiResponse<User>>('/auth/me')
      user.value = res.data || null
    } catch {
      logout()
    }
  }

  function logout() {
    token.value = ''
    user.value = null
    localStorage.removeItem('auth_token')
  }

  return { token, user, isLoggedIn, isAdmin, login, register, fetchMe, logout }
})
