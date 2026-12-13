import { test, expect } from "../support/fixtures";
import { createServer } from "node:http";
import { existsSync, readFileSync } from "node:fs";
import { extname } from "node:path";
import { createHash } from "node:crypto";
import type { AddressInfo } from "node:net";

test("新版はすべての旧画面を閉じるまで待機し、次に開いた画面で反映される", async ({
  page,
  context,
}) => {
  test.setTimeout(180000);
  const script = readFileSync("dist/sw.js", "utf8");
  const release = JSON.parse(readFileSync("dist/pwa-assets.json", "utf8"));
  const originalHtml = readFileSync("dist/about.html", "utf8");
  // テスト用サーバーはビルド済みの資材だけを配信し、リクエストから外部通信しない。
  const staticAssets = new Map<string, { body: Buffer; contentType: string }>();
  const mime: Record<string, string> = {
    ".html": "text/html",
    ".js": "text/javascript",
    ".css": "text/css",
    ".json": "application/json",
    ".wasm": "application/wasm",
    ".woff2": "font/woff2",
    ".png": "image/png",
    ".webp": "image/webp",
    ".svg": "image/svg+xml",
    ".ico": "image/x-icon",
  };
  for (const asset of release.assets as { url: string }[]) {
    const base = `dist/${asset.url === "/" ? "index.html" : decodeURIComponent(asset.url.slice(1))}`;
    const file = existsSync(`${base}.html`) ? `${base}.html` : base;
    staticAssets.set(asset.url, {
      body: readFileSync(file),
      contentType: mime[extname(file)] || "application/octet-stream",
    });
  }
  const newHtml = originalHtml.replace(
    "<html",
    '<html data-test-release="new"',
  );
  const nextRelease = {
    ...release,
    version: `${release.version}-test-update`,
    assets: release.assets.map((asset: { url: string }) =>
      asset.url === "/about"
        ? {
            ...asset,
            size: Buffer.byteLength(newHtml),
            sha256: createHash("sha256").update(newHtml).digest("hex"),
          }
        : asset,
    ),
  };
  // 失敗版の取得先は、正常な新版の公開後も旧HTMLを返す。
  const brokenAssetUrl = "/about?test-broken-update";
  const brokenRelease = {
    ...nextRelease,
    version: `${nextRelease.version}-broken`,
    assets: nextRelease.assets.map((asset: { url: string }) =>
      asset.url === "/about" ? { ...asset, url: brokenAssetUrl } : asset,
    ),
  };
  // 最終配信データと両版の一覧で、フォント・WASMのURLと内容が同一であることを確認する。
  const unchanged = release.assets.filter((asset: { url: string }) =>
    /\.(woff2|wasm)$/.test(asset.url),
  );
  expect(
    unchanged.some((asset: { url: string }) => asset.url.endsWith(".woff2")),
  ).toBe(true);
  expect(
    unchanged.some((asset: { url: string }) => asset.url.endsWith(".wasm")),
  ).toBe(true);
  expect(
    nextRelease.assets.filter((asset: { url: string }) =>
      /\.(woff2|wasm)$/.test(asset.url),
    ),
  ).toEqual(unchanged);
  for (const asset of unchanged) {
    expect(
      createHash("sha256")
        .update(staticAssets.get(asset.url)!.body)
        .digest("hex"),
    ).toBe(asset.sha256);
  }
  const assetRequests: string[] = [];
  let releaseDownload!: () => void;
  const downloadReady = new Promise<void>((resolve) => {
    releaseDownload = resolve;
  });
  let publish = false;
  let broken = false;
  const server = createServer(async (req, res) => {
    try {
      if (
        !req.url?.startsWith("/") ||
        req.url.startsWith("//") ||
        req.url.includes("\\")
      ) {
        res.writeHead(400);
        res.end();
        return;
      }
      const path = new URL(req.url, "http://localhost").pathname;
      if (path === "/sw.js") {
        res.writeHead(200, {
          "Content-Type": "text/javascript",
          "Cache-Control": "no-store",
          "Service-Worker-Allowed": "/",
        });
        res.end(
          req.url === "/sw.js?release=new" || broken
            ? `const RELEASE = ${JSON.stringify(broken ? brokenRelease : nextRelease)};\n${script.slice(script.indexOf("\n") + 1)}`
            : script,
        );
        return;
      }
      if (req.url === brokenAssetUrl) {
        res.writeHead(200, {
          "Content-Type": "text/html",
          "Cache-Control": "no-store",
        });
        res.end(originalHtml);
        return;
      }
      if (publish && req.headers["x-kippu-exact-asset"] === "1")
        assetRequests.push(path);
      if (path === "/about" && publish) {
        await downloadReady;
        res.writeHead(200, {
          "Content-Type": "text/html",
          "Cache-Control": "no-store",
        });
        res.end(newHtml);
        return;
      }
      const asset = staticAssets.get(path);
      if (!asset) {
        res.writeHead(404);
        res.end();
        return;
      }
      res.writeHead(200, { "Content-Type": asset.contentType });
      res.end(asset.body);
    } catch {
      res.writeHead(500);
      res.end();
    }
  });
  await new Promise<void>((resolve) => server.listen(0, "127.0.0.1", resolve));
  const origin = `http://127.0.0.1:${(server.address() as AddressInfo).port}`;
  // 実際の広告・監視通信がWorkerの切り替えに干渉しないよう、テスト用の配信元だけを許可する。
  await context.route("**/*", (route) => {
    const url = new URL(route.request().url());
    return url.origin === origin ? route.continue() : route.abort();
  });
  try {
    // 各タブの自動更新と競合しないよう、通常ブラウザで登録と各版の更新を明示的に開始する。
    await page.goto(`${origin}/about`);
    await page.evaluate(async () => {
      await navigator.serviceWorker.register("/sw.js", {
        scope: "/",
        updateViaCache: "none",
      });
    });
    await expect
      .poll(
        () =>
          page.evaluate(
            async () =>
              (await navigator.serviceWorker.getRegistration())?.active?.state,
          ),
        { timeout: 60000 },
      )
      .toBe("activated");
    await page.reload();
    await expect(page.locator("[data-pwa-storage]")).toHaveText("保存済み");
    const other = await context.newPage();
    await other.goto(`${origin}/fare/ticket`);
    // 新版の取得を始める前に、両方の画面が旧版の制御下にあることを確認する。
    for (const client of [page, other]) {
      await expect
        .poll(
          () =>
            client.evaluate(() => navigator.serviceWorker.controller?.state),
          {
            message: `${client.url()} が旧版のService Workerに制御される`,
          },
        )
        .toBe("activated");
    }
    broken = true;
    await page.evaluate(async () => {
      await (await navigator.serviceWorker.getRegistration())!.update();
    });
    await expect(page.locator("[data-pwa-state]")).toHaveText(
      "新版の保存に失敗しました",
      { timeout: 60000 },
    );
    await expect(page.locator("[data-pwa-error]")).toContainText("整合性検証");
    await expect(page.locator("[data-pwa-error]")).toContainText("/about");
    await expect(page.locator("[data-pwa-error]")).toContainText(
      "SHA-256が一致しません",
    );
    await expect(page.getByRole("button", { name: "今すぐ更新" })).toBeHidden();
    expect(
      await page.locator("html").getAttribute("data-test-release"),
    ).toBeNull();
    await expect
      .poll(
        () =>
          page.evaluate(async () => {
            const registration =
              await navigator.serviceWorker.getRegistration();
            return (
              registration?.installing === null && registration.waiting === null
            );
          }),
        { message: "失敗版のインストールが終了する" },
      )
      .toBe(true);
    broken = false;
    publish = true;
    // 登録の完了を待つ間にも保存進捗を確認し、保留中のダウンロードを再開する。
    await Promise.all([
      page.evaluate(async () => {
        await navigator.serviceWorker.register("/sw.js?release=new", {
          scope: "/",
          updateViaCache: "none",
        });
      }),
      expect(page.locator("[data-pwa-storage]"))
        .toHaveText(/保存中（[1-9]\d?%）/, { timeout: 30000 })
        .finally(releaseDownload),
    ]);
    await expect(page.locator("[data-pwa-state]")).toHaveText(
      "次回起動で反映予定",
      { timeout: 60000 },
    );
    await expect(page.locator("[data-pwa-error]")).toBeEmpty();
    expect(
      await page.locator("html").getAttribute("data-test-release"),
    ).toBeNull();
    await expect(page.getByRole("button", { name: "今すぐ更新" })).toHaveCount(
      0,
    );
    await expect(
      page.getByRole("button", { name: "アップデートを確認" }),
    ).toHaveCount(0);
    const waitingVersion = await page.evaluate(async () => {
      const registration = await navigator.serviceWorker.getRegistration();
      const worker = registration?.waiting;
      if (!worker) throw new Error("待機中のService Workerがありません");
      return new Promise<string>((resolve, reject) => {
        const channel = new MessageChannel();
        const timeout = setTimeout(() => {
          channel.port1.close();
          reject(
            new Error("待機中のService WorkerからPWA_STATUSの応答がありません"),
          );
        }, 10000);
        channel.port1.onmessage = (event) => {
          clearTimeout(timeout);
          channel.port1.close();
          resolve(event.data.version);
        };
        worker.postMessage({ type: "PWA_STATUS" }, [channel.port2]);
      });
    });
    expect(waitingVersion).toBe(nextRelease.version);
    expect(assetRequests).toEqual(["/about"]);
    const workers = context.serviceWorkers();
    const versions = await Promise.all(
      workers.map((worker) => worker.evaluate<string>("RELEASE.version")),
    );
    const waitingWorker = workers[versions.indexOf(waitingVersion)];
    expect(waitingWorker).toBeDefined();
    await page.goto("about:blank");
    // 別画面が旧版を使っている間は、新版を有効化しない。
    expect(
      await other.evaluate(
        async () =>
          (await navigator.serviceWorker.getRegistration())?.waiting?.state,
      ),
    ).toBe("installed");
    await other.close();
    await expect
      .poll(() =>
        waitingWorker.evaluate<boolean>(
          'self.registration.waiting === null && self.registration.active?.state === "activated"',
        ),
      )
      .toBe(true);
    await page.goto(`${origin}/about`);
    await expect(page.locator("html")).toHaveAttribute(
      "data-test-release",
      "new",
      { timeout: 30000 },
    );
    await expect(page.getByRole("button", { name: "今すぐ更新" })).toBeHidden();
    await context.setOffline(true);
    await page.reload();
    await expect(page.locator("html")).toHaveAttribute(
      "data-test-release",
      "new",
    );
    await expect(page.locator("[data-pwa-storage]")).toHaveText("保存済み");
    // 状態問い合わせだけを無応答にしても、有効なWorkerは停止しない。
    await page.evaluate(() => {
      const postMessage = ServiceWorker.prototype.postMessage;
      ServiceWorker.prototype.postMessage = function (message, ...args) {
        if (message?.type === "PWA_STATUS") return;
        return Reflect.apply(postMessage, this, [message, ...args]);
      };
      window.dispatchEvent(new Event("offline"));
    });
    await expect(page.locator("[data-pwa-error]")).toContainText(
      "応答がありません",
      { timeout: 15000 },
    );
    expect(
      await page.evaluate(() => navigator.serviceWorker.controller?.state),
    ).toBe("activated");
    await page.reload();
    await expect(page.locator("[data-pwa-storage]")).toHaveText("保存済み");
    await expect(page.locator("[data-pwa-error]")).toBeEmpty();
  } finally {
    releaseDownload();
    await context.setOffline(false);
    await page.close();
    server.closeAllConnections();
    await new Promise<void>((resolve, reject) =>
      server.close((error) => (error ? reject(error) : resolve())),
    );
  }
});

test("Workerの登録失敗を詳細付きで表示する", async ({ page }) => {
  await page.addInitScript(() => {
    Object.defineProperty(navigator, "standalone", { value: true });
    navigator.serviceWorker.register = async () => {
      throw new TypeError("Service Worker script unavailable");
    };
  });
  await page.goto("/about");
  await expect(page.locator("[data-pwa-state]")).toHaveText(
    "更新確認に失敗しました",
  );
  await expect(page.locator("[data-pwa-error]")).toContainText(
    "処理: 更新確認",
  );
  await expect(page.locator("[data-pwa-error]")).toContainText(
    "TypeError: Service Worker script unavailable",
  );
  await expect(page.getByRole("button", { name: "今すぐ更新" })).toBeHidden();
});
