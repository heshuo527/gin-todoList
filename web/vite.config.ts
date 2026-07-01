import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'

// https://vite.dev/config/
export default defineConfig({
  plugins: [react()],
  server: {
    host: 'localhost',
    port: 3001,
    proxy: {
      '/api': {
        target: 'localhost:8080',
        changeOrigin: true
      }
    }
  }
})
