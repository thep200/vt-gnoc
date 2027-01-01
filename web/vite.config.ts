import vue from '@vitejs/plugin-vue'
import { defineConfig, loadEnv } from 'vite'

export default defineConfig(({ mode }) => {
  const env = loadEnv(mode, process.cwd(), '')
  const auth = env.AUTH_URL || 'http://127.0.0.1:4001'
  const serviceRequest = env.SR_URL || 'http://127.0.0.1:4101'
  return {
    plugins: [vue()],
    server: {
      port: 5173,
      proxy: {
        '/api/v1': { target: auth, changeOrigin: true },
        '/sr/api/v1': { target: serviceRequest, changeOrigin: true, rewrite: (p) => p.replace(/^\/sr/, '') },
      },
    },
  }
})
