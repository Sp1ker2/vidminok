import vue from '@vitejs/plugin-vue'
import { defineConfig } from 'vite'

// Relative addresses: the same build works in the root of a server and in a folder of GitHub Pages.
export default defineConfig({ base: './', plugins: [vue()], build: { assetsInlineLimit: 0 } })
