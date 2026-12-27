import { readFileSync } from 'node:fs'
import react from '@vitejs/plugin-react'
import { defineConfig } from 'vite'
import { pages } from './build/pages.ts'

function readReleaseVersion(): string {
  const xml = readFileSync(new URL('./public/appcast.xml', import.meta.url), 'utf8')
  const match = xml.match(/<sparkle:shortVersionString>([^<]+)<\/sparkle:shortVersionString>/)
  const version = match?.[1]?.trim()
  if (!version) {
    throw new Error('Could not read <sparkle:shortVersionString> from public/appcast.xml')
  }
  return version
}

const appVersion = readReleaseVersion()

// https://vite.dev/config/
export default defineConfig({
  plugins: [react(), pages(appVersion)],
  define: {
    __APP_VERSION__: JSON.stringify(appVersion),
  },
  // The site is at the root of fetchup.dev, and locally too. Without a custom
  // domain GitHub Pages serves it from /<repo>/, and the deploy workflow sets
  // BASE_PATH to whichever is in use.
  base: process.env.BASE_PATH ?? '/',
})
