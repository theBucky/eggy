import { defineConfig } from 'mygo-cli'

export default defineConfig({
  name: 'eggy',
  identifier: 'com.revolt.eggy',
  version: '1.0.0',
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
