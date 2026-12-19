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
    chunkSizeWarningLimit: 1200,
    rollupOptions: {
      output: {
        manualChunks(id) {
          if (!id.includes('node_modules')) return
          if (id.includes('@ant-design/pro-')) return 'pro-vendor'
          if (id.includes('/antd/')) return 'antd-core'
          if (
            id.includes('/@ant-design/') ||
            id.includes('/rc-') ||
            id.includes('/@rc-component/')
          ) return 'antd-common'
          if (id.includes('/dayjs/')) return 'dayjs'
          if (
            id.includes('/react/') ||
            id.includes('/react-dom/') ||
            id.includes('/react-router') ||
            id.includes('/scheduler/') ||
            id.includes('/@remix-run/')
          ) return 'react-vendor'
          return 'vendor'
        },
      },
    },
  },
})
