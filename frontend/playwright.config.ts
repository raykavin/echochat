import { defineConfig } from '@playwright/test'
export default defineConfig({
  testDir: './e2e',
  use: {
    baseURL: 'http://127.0.0.1:8080',
    launchOptions: { executablePath: process.env.CHROMIUM_PATH },
  },
  webServer: [
    {
      command: 'cd ../backend && go run ./cmd/api',
      url: 'http://127.0.0.1:3000/readyz',
      timeout: 120000,
    },
    { command: 'bun run dev', url: 'http://127.0.0.1:8080' },
  ],
})
