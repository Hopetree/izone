import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'

// Build output is embedded into the Go binary via //go:embed web/dist.
export default defineConfig({
  plugins: [vue()],
  server: {
    port: 5173,
    proxy: {
      '/api': 'http://localhost:8000',
      '/media': 'http://localhost:8000',
      '/feed': 'http://localhost:8000',
      '/sitemap.xml': 'http://localhost:8000',
      '/robots.txt': 'http://localhost:8000',
    },
  },
  build: {
    outDir: 'dist',
    emptyOutDir: true,
    assetsDir: 'assets',
  },
})
