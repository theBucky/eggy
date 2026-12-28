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
    // Lightning CSS folds `animation-timeline` into the `animation` shorthand, which WebKit rejects,
    // silently dropping every scroll-driven fade.
    cssMinify: false
  }
})
