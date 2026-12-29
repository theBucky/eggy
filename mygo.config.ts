import { defineConfig } from 'mygo-cli'
import pkg from './package.json' with { type: 'json' }

export default defineConfig({
  name: pkg.name,
  identifier: 'com.revolt.eggy',
  version: pkg.version,
  devUrl: 'http://localhost:5173',
  devCommand: 'pnpm dev:web',
  buildCommand: 'pnpm build:web',
  frontendDist: 'out',
  bindings: 'src/renderer/client/mygo.ts',
  macos: {
    minimumSystemVersion: '26.0',
    icon: 'build/AppIcon.icon',
    signingIdentity: 'Local Development Code Signing',
    entitlements: 'build/entitlements.plist',
    infoPlist: {
      NSDocumentsFolderUsageDescription:
        "Application requests access to the user's Documents folder.",
      NSDownloadsFolderUsageDescription:
        "Application requests access to the user's Downloads folder.",
      NSAppleEventsUsageDescription:
        'eggy asks System Events for your login items to find ones whose apps are gone.'
    }
  }
})
