import { cwd } from 'node:process'
import { defineConfig } from 'vitest/config'
import react from '@vitejs/plugin-react'
import tailwindcss from '@tailwindcss/vite'
import { loadEnv } from 'vite'

export default defineConfig(({ mode }) => ({
  server: {
    proxy: {
      '/api/': loadEnv(mode, cwd(), 'API_').API_PROXY_TARGET || 'http://127.0.0.1:8080',
    },
  },
  test: {
    environment: 'jsdom',
    setupFiles: './src/test/setup.js',
    clearMocks: true,
  },
  plugins: [react(), tailwindcss()],
}))
