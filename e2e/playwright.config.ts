import { defineConfig } from '@playwright/test'

// Tests the real program: one file with the site inside.
const at = 'http://localhost:8251'
export default defineConfig({
  timeout: 30_000,
  fullyParallel: true,
  workers: 3,
  forbidOnly: !!process.env.CI,
  use: { channel: process.env.CHANNEL, launchOptions: { args: ['--mute-audio'] }, baseURL: at, viewport: { width: 1280, height: 800 }, trace: 'retain-on-failure' },
  webServer: { command: '../vidminok', url: `${at}/healthz`, env: { PORT: '8251', IP_HEADER: 'X-Test-Address', KEY_SECRET: 'only for the tests, 32 letters or more' }, reuseExistingServer: false },
})
