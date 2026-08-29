import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'

// 开发环境下将 /api 请求代理到后端服务（go-zero, 端口 8888）
export default defineConfig({
  plugins: [vue()],
  server: {
    port: 5173,
    proxy: {
      '/api': {
        target: 'http://127.0.0.1:8888',
        changeOrigin: true,
        ws: true // WebSocket 同样走代理
      }
    }
  }
})
