import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'

// Build output is embedded into the Go binary via //go:embed admin/dist.
// base '/admin/' lets the Go server mount the admin SPA under /admin.
// Let Rollup split by route/dependency graph instead of grouping every antd
// module into a preloaded vendor chunk; the entry only loads what it uses.
export default defineConfig({
  base: '/admin/',
  plugins: [react()],
  server: {
    port: 5174,
    proxy: {
      '/api': 'http://localhost:8000',
      '/media': 'http://localhost:8000',
    },
  },
  build: {
    outDir: 'dist',
    emptyOutDir: true,
    assetsDir: 'assets',
    chunkSizeWarningLimit: 700,
  },
})
