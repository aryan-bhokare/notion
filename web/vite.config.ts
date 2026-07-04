import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'

export default defineConfig({
  plugins: [react()],
  server: {
    // Proxy: any request to /api on localhost:5173 is forwarded to the Go server.
    // Why: the browser only ever talks to one origin (5173), so there's no CORS issue.
    // This also matches production where Nginx proxies /api to the Go backend.
    proxy: {
      '/api': {
        target: 'http://localhost:8080',
        changeOrigin: true,
      },
    },
  },
})
