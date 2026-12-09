import { defineConfig } from 'vite'
import { svelte } from '@sveltejs/vite-plugin-svelte'

// https://vite.dev/config/
export default defineConfig({
  plugins: [svelte()],
  base: './',
  server: {
    // в dev-режиме API отдаёт Go-сервер (make run-dev)
    proxy: {
      '/api': 'http://localhost:1551',
    },
  },
})
