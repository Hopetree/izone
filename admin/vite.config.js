import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'

// Build output is embedded into the Go binary via //go:embed admin/dist.
// base '/admin/' lets the Go server mount the admin SPA under /admin.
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
    chunkSizeWarningLimit: 2000,
  },
})
