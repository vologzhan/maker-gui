import { defineConfig } from 'vite'
import { svelte } from '@sveltejs/vite-plugin-svelte'

const port = Number(process.env.VITE_PORT) || 5173
const backend = process.env.MAKER_BACKEND_URL || 'http://localhost:1551'

export default defineConfig({
  plugins: [svelte()],
  base: './',
  server: {
    port,
    proxy: {
      '/api': backend,
    },
  },
})
