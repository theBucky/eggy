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
    'no-console': 'error',
    'no-nested-ternary': 'error',
    'quality/no-known-value-widening': 'error',
    'quality/no-object-parameters': 'error',
    'typescript/no-unnecessary-condition': 'error',
    'unicorn/prefer-top-level-await': 'error'
  },
  overrides: [
    {
      files: ['**/*.svelte'],
      globals: {
        $derived: 'readonly',
        $effect: 'readonly',
        $props: 'readonly',
        $state: 'readonly'
      }
    }
  ]
})
