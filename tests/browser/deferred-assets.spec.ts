import { test, expect } from "../support/fixtures";
import { blockExternalServices } from "../support/browser-helpers";

test.beforeEach(async ({ page }) => {
  await blockExternalServices(page);
});

test("スマホでは計算画面への遷移と復帰を通して広告を取得しない", async ({
  page,
}) => {
  await page.setViewportSize({ width: 390, height: 900 });
  const adRequests: string[] = [];
  page.on("request", (request) => {
    const host = new URL(request.url()).hostname;
    if (host === "ads.kippu-navi.com" || host.endsWith(".shinobi.jp"))
      adRequests.push(request.url());
  });
  await page.goto("/");
  await page.getByRole("link", { name: "経路自動検索" }).first().click();
  await expect(page).toHaveURL(/\/split\/auto\/ticket/);
  await expect(page.locator("[data-calculator-ready]")).toHaveAttribute(
    "data-calculator-ready",
    "true",
  );
  await page.goBack();
  await expect(page.getByRole("heading", { level: 1 })).toHaveText(
    "きっぷナビへようこそ",
  );
  expect(adRequests).toEqual([]);
});

test("1280pxから左右の広告が路線一覧に重ならずに表示される", async ({
  page,
}) => {
  await page.route("https://ads.kippu-navi.com/**", (route) =>
    route.fulfill({ contentType: "text/html", body: "" }),
  );
  await page.setViewportSize({ width: 1279, height: 900 });
  await page.goto("/data/lines");
  const frames = page.locator("desktop-ads iframe");
  await expect(frames).toHaveCount(0);

  await page.setViewportSize({ width: 1280, height: 900 });
  await expect(frames).toHaveCount(2);
  const table = page.getByRole("region", { name: "路線一覧" });
  const left = (await frames.first().boundingBox())!;
  const right = (await frames.last().boundingBox())!;
  const content = (await table.boundingBox())!;
  expect(left.x + left.width).toBeLessThan(content.x);
  expect(right.x).toBeGreaterThan(content.x + content.width);

  await page.setViewportSize({ width: 1279, height: 900 });
  await expect(frames).toHaveCount(0);
});
