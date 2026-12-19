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
    rollupOptions: {
      output: {
        manualChunks(id) {
          if (!id.includes('node_modules')) return
          if (id.includes('@ant-design/icons-vue') || id.includes('@ant-design/icons-svg')) return 'icons'
          if (id.includes('/vue/') || id.includes('@vue/') || id.includes('/vue-router/')) return 'vue'
          return 'vendor'
        },
      },
    },
  },
})
