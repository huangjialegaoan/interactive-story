import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'
import tailwindcss from '@tailwindcss/vite'
import { fileURLToPath, URL } from 'node:url'

export default defineConfig({
  plugins: [vue(), tailwindcss()],
  resolve: {
    alias: {
      '@': fileURLToPath(new URL('./src', import.meta.url)),
    },
  },
  server: {
    port: 5173,
    proxy: {
      '/api': {
        target: 'http://localhost:8080',
        changeOrigin: true,
        // SSE 需要禁用 webSocket 否则会有问题
        configure: (proxy) => {
          proxy.on('proxyReq', (proxyReq) => {
            // 确保 SSE 请求不会被代理超时断开
          })
        },
      },
    },
  },
})
