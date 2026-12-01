import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'

// In development the API gateway runs on :8080; requests to /api are proxied
// so the Mini App and the API share one origin (as behind nginx in production).
export default defineConfig({
  plugins: [react()],
  server: {
    port: 5173,
    host: true,
    proxy: {
      '/api': 'http://localhost:8080',
      '/media': 'http://localhost:8080',
    },
  },
  build: {
    target: 'es2020',
  },
})
