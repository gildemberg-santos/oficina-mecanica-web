import { defineConfig } from '@playwright/test'

const port = 5199

// A API precisa estar no ar (API_PROXY_TARGET) com o usuário de E2E_EMAIL/E2E_PASSWORD
// em um banco descartável.
export default defineConfig({
  testDir: 'e2e',
  timeout: 60_000,
  use: { baseURL: `http://localhost:${port}`, trace: 'retain-on-failure' },
  webServer: { command: `pnpm dev --port ${port} --strictPort`, port, reuseExistingServer: false },
})
