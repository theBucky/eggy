import cloudflare from '@cloudflare/oxlint-config'
import { defineConfig } from 'oxlint'

export default defineConfig({
  extends: [cloudflare],
  env: cloudflare.env,
  ignorePatterns: [
    ...cloudflare.ignorePatterns,
    'src/renderer/client/mygo.ts',
    'src/renderer/primitives/ui/**'
  ],
  jsPlugins: [{ name: 'boundaries', specifier: './tools/oxlint/boundaries/index.ts' }],
  rules: {
    'boundaries/imports': 'error',
    'no-nested-ternary': 'error',
    'typescript/no-unnecessary-condition': 'error'
  },
  overrides: [
    // Runes are compiler syntax, and one script block's names reach the other. Like the preset does
    // for TypeScript files, this leaves undefined names to the type checker.
    { files: ['**/*.svelte'], rules: { 'no-undef': 'off' } }
  ]
})
