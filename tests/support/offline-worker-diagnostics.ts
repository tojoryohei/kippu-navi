import { readFileSync } from "node:fs";
import { test } from "./fixtures";

// オフライン計算のE2EだけでWorkerの生存期間を観測する。
export const offlineTest = test.extend<{ offlineDiagnostics: void }>({
  offlineDiagnostics: [
    async ({ page }, use, testInfo) => {
      const events: unknown[] = [];
      const binding = "recordOfflineWorkerEvent";
      await page.exposeFunction(binding, (event: unknown) =>
        events.push(event),
      );
      await page.addInitScript((bindingName) => {
        const record = (
          window as unknown as Record<string, (event: unknown) => Promise<void>>
        )[bindingName];
        let sequence = 0;
        const log = (event: string, fields = {}) => {
          void record({
            time: performance.timeOrigin + performance.now(),
            page: location.pathname,
            event,
            ...fields,
          }).catch(() => {});
        };
        window.addEventListener("pagehide", () => log("pagehide"));
        window.Worker = class extends Worker {
          private readonly identity;
          constructor(url: string | URL, options?: WorkerOptions) {
            super(url, options);
            this.identity = {
              document: performance.timeOrigin,
              id: ++sequence,
              name: options?.name,
              url: String(url),
            };
            log("created", this.identity);
            this.addEventListener("message", ({ data }) => {
              if (
                data?.type === "initialization_progress" ||
                data?.type === "initialization_error" ||
                data?.type === "runtime_error" ||
                data?.type === "ready"
              ) {
                log(data.type, {
                  ...this.identity,
                  stage: data.diagnostics?.workerBootstrapStage,
                  error: data.error,
                  capability: data.capability,
                });
              }
            });
            this.addEventListener("error", (event) =>
              log("error", { ...this.identity, error: event.message }),
            );
          }
          override terminate() {
            // 呼び出し元を残して、検索完了・画面破棄・再初期化を切り分ける。
            log("terminate", { ...this.identity, stack: new Error().stack });
            super.terminate();
          }
        };
      }, binding);
      await use();
      if (testInfo.status === testInfo.expectedStatus) return;

      const release = JSON.parse(readFileSync("dist/pwa-assets.json", "utf8"));
      const urls = release.assets
        .map((asset: { url: string }) => asset.url)
        .filter((url: string) => /\/split(?:-engine|\.worker)-/.test(url));
      const snapshot = await page
        .evaluate(
          async ({ version, urls }: { version: string; urls: string[] }) => {
            const cacheName = "kippu-pwa-" + version;
            const names = await caches.keys();
            const cache = names.includes(cacheName)
              ? await caches.open(cacheName)
              : undefined;
            const assets = await Promise.all(
              urls.map(async (url) => ({
                url,
                cached: Boolean(await cache?.match(url)),
              })),
            );
            const controller = navigator.serviceWorker.controller;
            return {
              url: location.href,
              online: navigator.onLine,
              controller: controller?.scriptURL,
              state: controller?.state,
              cacheName,
              names,
              assets,
            };
          },
          { version: release.version, urls },
        )
        .catch((error) => ({ unavailable: String(error) }));
      await testInfo.attach("offline-worker-diagnostics", {
        body: JSON.stringify({ events, snapshot }, null, 2),
        contentType: "application/json",
      });
    },
    { auto: true },
  ],
});
