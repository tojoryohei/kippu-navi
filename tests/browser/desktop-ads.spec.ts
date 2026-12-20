import { expect, test } from "../support/fixtures";
import { blockExternalServices } from "../support/browser-helpers";

test("PC幅で左右のi-mobile広告を初期化し、狭い画面では読み込まない", async ({
  page,
}) => {
  await blockExternalServices(page);
  // 本番ホストの判定を含めてビルド済みページを検証し、外部へは送信しない。
  await page.route("https://kippu-navi.com/**", async (route) => {
    const { pathname, search } = new URL(route.request().url());
    if (/^\/(ingest|monitoring)(\/|$)/.test(pathname)) return route.fallback();
    const response = await route.fetch({
      url: "http://localhost:4321" + pathname + search,
      maxRedirects: 0,
    });
    await route.fulfill({ response });
  });
  let loads = 0;
  await page.route("https://imp-adedge.i-mobile.co.jp/**", (route) => {
    loads++;
    return route.fulfill({
      contentType: "application/javascript",
      body: `
      for (const spot of window.adsbyimobile.splice(0)) {
        document.getElementById(spot.elementid).textContent = String(spot.asid);
      }`,
    });
  });
  await page.setViewportSize({ width: 1279, height: 900 });
  await page.goto("https://kippu-navi.com/guide");
  await page.evaluate(() =>
    customElements.whenDefined("desktop-ads").then(() => true),
  );
  const slots = page.locator("desktop-ads aside");
  await expect(slots.first()).toBeHidden();
  expect(loads).toBe(0);
  await page.setViewportSize({ width: 1280, height: 900 });
  await expect(slots).toHaveText(["1958106", "1958105"]);
  expect(loads).toBe(1);
  // 広告が表示されても、ClientRouter のスクリプト実行が残っている場合がある。
  await page.evaluate(() => {
    document.addEventListener(
      "astro:page-load",
      () => {
        document.body.dataset.pageLoaded = "true";
      },
      { once: true },
    );
  });
  await page.locator('header a[href="/"]').first().click();
  await expect(page).toHaveURL("https://kippu-navi.com/");
  await expect(page.locator("body")).toHaveAttribute(
    "data-page-loaded",
    "true",
  );
  await expect(slots).toHaveText(["1958106", "1958105"]);
  expect(loads).toBe(2);
  await page.setViewportSize({ width: 390, height: 844 });
  await expect(slots).toHaveText(["", ""]);
  expect(loads).toBe(2);
});
