import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'

export default defineConfig({
  plugins: [react()],
  server: {
    host: process.env.ECHOCHAT_DEVCONTAINER === 'true' ? '0.0.0.0' : '127.0.0.1',
    port: 8080,
    strictPort: true,
    proxy: {
      '/api': {
        target: 'http://127.0.0.1:3000',
        ws: true,
        changeOrigin: false,
      },
    },
  },
})
