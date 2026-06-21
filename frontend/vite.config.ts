import { defineConfig } from "vite"
import vue from "@vitejs/plugin-vue"
import tailwindcss from "@tailwindcss/vite"
import { resolve } from "path"

export default defineConfig({
  plugins: [vue(), tailwindcss()],
  resolve: {
    alias: {
      "@": resolve(__dirname, "src")
    }
  },
  server: {
    host: true,
    port: 3333,
    open: true,
    proxy: {
      "/api/v1": {
        target: "http://localhost:8080",
        changeOrigin: true
      }
    }
  }
})
