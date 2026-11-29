import { defineConfig } from "@playwright/test";

export default defineConfig({
  testDir: "./tests/browser",
  outputDir: "test-results/browser",
  reporter: [
    ["list"],
    ["html", { outputFolder: "playwright-report/browser", open: "never" }],
    ["json", { outputFile: "playwright-report/browser/results.json" }],
  ],
  timeout: 60_000,
  fullyParallel: false,
  grepInvert:
    process.env.RUN_PERFORMANCE_TESTS === "1" ? undefined : /@performance/,
  workers: 2,
  use: {
    baseURL: "http://localhost:4321",
    channel: process.env.PLAYWRIGHT_CHANNEL || undefined,
    trace: "retain-on-failure",
    screenshot: "only-on-failure",
  },
  webServer: {
    // ハッシュ付きエンジン資材とPWA保存一覧まで生成してから配信する。
    command:
      process.env.PLAYWRIGHT_PREBUILT === "1"
        ? "node scripts/preview-pwa.mjs"
        : "npm run build && node scripts/preview-pwa.mjs",
    url: "http://localhost:4321",
    // 別ビルドを配信する既存サーバーで誤って検証しない。
    reuseExistingServer: false,
    timeout: 180_000,
    env: {
      ASTRO_TELEMETRY_DISABLED: "1",
      ASTRO_PREVIEW_BACKGROUND: "1",
      PUBLIC_SENTRY_DSN: "https://playwright@sentry.invalid/1",
    },
  },
});
