import { defineConfig } from 'vite'
import { svelte } from '@sveltejs/vite-plugin-svelte'

// Порты dev-сервера и бекенда задаются переменными окружения (по умолчанию 5173 и 1551):
// VITE_PORT, MAKER_BACKEND_URL.
const port = Number(process.env.VITE_PORT) || 5173
const backend = process.env.MAKER_BACKEND_URL || 'http://localhost:1551'

// https://vite.dev/config/
export default defineConfig({
  plugins: [svelte()],
  base: './',
  server: {
    port,
    // в dev-режиме API отдаёт Go-сервер (make run-dev)
    proxy: {
      '/api': backend,
    },
  },
})
