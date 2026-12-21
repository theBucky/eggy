import { defineConfig } from 'vitest/config'

const gitDefaults = { GIT_CONFIG_GLOBAL: '/dev/null', GIT_CONFIG_SYSTEM: '/dev/null' }

export default defineConfig({
  test: {
    projects: [
      // The oxlint rule tester allocates more memory at once than Electron allows, so lint rules run
      // apart from the app's own code, which runs on the Node that Electron ships.
      { test: { name: 'lint', include: ['tools/oxlint/boundaries/*.test.ts'] } },
      {
        resolve: { tsconfigPaths: true },
        test: {
          name: 'app',
          include: ['src/**/*.test.ts'],
          env: { SHELL: '/bin/sh', ...gitDefaults },
          testTimeout: 30_000
        }
      },
      {
        test: {
          name: 'e2e',
          include: ['e2e/*.test.ts'],
          env: gitDefaults,
          testTimeout: 90_000,
          hookTimeout: 30_000
        }
      }
    ]
  }
})
