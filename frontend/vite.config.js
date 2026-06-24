import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'

export default defineConfig({
  // 启用 Vue 插件，这样 Vite 就能看懂 .vue 文件了
  plugins: [vue()],
  
  // 顺便在这里配置允许外部 IP 访问，以后 npm run dev 就不需要加 --host 了
  server: {
    host: '0.0.0.0',
    port: 5173
  }
})
