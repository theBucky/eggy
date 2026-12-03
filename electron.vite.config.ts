import { defineConfig } from 'electron-vite'
import { svelte } from '@sveltejs/vite-plugin-svelte'
import tailwindcss from '@tailwindcss/vite'

const resolve = { tsconfigPaths: true }

export default defineConfig({
  main: {
    resolve,
    // Electron's own module, which Node's built-in list leaves out.
    build: { rolldownOptions: { external: ['original-fs'] } }
  },
  preload: {
    resolve,
    // A sandboxed renderer loads its preload as CommonJS only.
    build: { rolldownOptions: { output: { format: 'cjs' } } }
  },
  renderer: {
    resolve,
    plugins: [svelte({ configFile: false }), tailwindcss()],
    build: {
      minify: true,
      // Lightning CSS folds `animation-timeline` into the `animation` shorthand, which Chromium
      // rejects, silently dropping every scroll-driven fade.
      cssMinify: false
    }
  }
})
