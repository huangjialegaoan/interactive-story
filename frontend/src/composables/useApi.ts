import axios, { type AxiosInstance } from 'axios'

const api: AxiosInstance = axios.create({
  baseURL: '/api/v1',
  timeout: 30000,
  headers: {
    'Content-Type': 'application/json',
  },
})

api.interceptors.request.use((config) => {
  const token = localStorage.getItem('auth_token')
  if (token) {
    config.headers.Authorization = `Bearer ${token}`
  }
  return config
})

api.interceptors.response.use(
  (response) => response,
  (error) => {
    if (error.response?.status === 401) {
      localStorage.removeItem('auth_token')
      if (window.location.pathname.startsWith('/admin')) {
        window.location.href = '/admin/login'
      }
    }
    console.error('API Error:', error.response?.data || error.message)
    return Promise.reject(error)
  }
)

export function useApi() {
  return {
    get: <T = any>(url: string, params?: any) =>
      api.get<T>(url, { params }).then((r) => r.data),
    post: <T = any>(url: string, data?: any) =>
      api.post<T>(url, data).then((r) => r.data),
    put: <T = any>(url: string, data?: any) =>
      api.put<T>(url, data).then((r) => r.data),
    delete: <T = any>(url: string) =>
      api.delete<T>(url).then((r) => r.data),
  }
}
