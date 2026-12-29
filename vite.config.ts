import { svelte } from '@sveltejs/vite-plugin-svelte'
import tailwindcss from '@tailwindcss/vite'
import { defineConfig } from 'vite'

export default defineConfig({
  root: 'src/renderer',
  resolve: { tsconfigPaths: true },
  plugins: [svelte({ configFile: false }), tailwindcss()],
  server: { port: 5173, strictPort: true },
  build: {
    outDir: '../../out',
    emptyOutDir: true,
    // WebKit rejects the animation shorthand Lightning CSS emits for animation-timeline.
    cssMinify: false
  }
})
