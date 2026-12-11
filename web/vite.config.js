import { fileURLToPath, URL } from 'node:url'
import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'

export default defineConfig({
  base: '/',
  plugins: [vue()],
  resolve: {
    alias: { '@': fileURLToPath(new URL('./src', import.meta.url)) },
  },
  build: {
    outDir: 'dist',      // 产物落在 web/dist,由 Go 二进制内嵌
    assetsDir: 'spa',    // 静态资源放 /spa,避开读者上传目录 /assets
    emptyOutDir: true,
    rollupOptions: {
      output: {
        // 拆成多个块,HTTP/1.1 下浏览器并发下载,慢速隧道总吞吐更高
        manualChunks(id) {
          if (!id.includes('node_modules')) return
          // Quill 只被两个动态导入的文章编辑器使用;交给 Rollup 自动分包,
          // 否则会被归进读者端首屏也会加载的 vendor.
          if (id.includes('quill') || id.includes('@vueup')) return undefined
          if (id.includes('element-plus')) return 'element-plus'
          if (id.includes('vue') || id.includes('pinia') || id.includes('@intlify') || id.includes('vue-demi')) return 'vue-vendor'
          return 'vendor'
        },
      },
    },
  },
  server: {
    port: 5173,
    proxy: {
      '/api': 'http://127.0.0.1:8888',
      '/admin/api': 'http://127.0.0.1:8888',
      '/assets': 'http://127.0.0.1:8888',
    },
  },
})
