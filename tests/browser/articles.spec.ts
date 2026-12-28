import { test, expect } from "../support/fixtures";
import { blockExternalServices } from "../support/browser-helpers";
import { articles } from "../../src/data/articles";

test.beforeEach(async ({ page }) => {
  await blockExternalServices(page);
});

test("記事はJavaScriptなしでも本文・日付を読め、canonicalと構造化データが一致する", async ({
  browser,
  diagnostics,
}) => {
  const context = await browser.newContext({
    javaScriptEnabled: false,
    viewport: { width: 375, height: 812 },
  });
  diagnostics.observe(context);
  const page = await context.newPage();
  await blockExternalServices(page);
  const links = new Set<string>();
  for (const article of articles) {
    const path = `/articles/${article.slug}`;
    const response = await page.request.get(path);
    expect(response.status()).toBe(200);
    const info = await page.evaluate(
      (html) => {
        const doc = new DOMParser().parseFromString(html, "text/html");
        return {
          title: doc.querySelector("h1")?.textContent,
          canonical: doc
            .querySelector('link[rel="canonical"]')
            ?.getAttribute("href"),
          jsonLd: JSON.parse(
            doc.querySelector('main script[type="application/ld+json"]')
              ?.textContent ?? "{}",
          ),
          dates: [...doc.querySelectorAll("article header time")].map((n) =>
            n.getAttribute("datetime"),
          ),
          links: [...doc.querySelectorAll('article a[href^="/"]')].map((n) =>
            n.getAttribute("href")!,
          ),
          relatedLinks: [
            ...doc.querySelectorAll('nav[aria-label="関連記事"] a'),
          ].map((n) => n.getAttribute("href")),
        };
      },
      await response.text(),
    );
    expect(info.title).toBe(article.title);
    expect(info.canonical).toBe(`https://kippu-navi.com${path}`);
    expect(info.dates).toEqual([
      info.jsonLd.datePublished,
      info.jsonLd.dateModified,
    ]);
    expect(info.dates).toEqual([article.published, article.updated]);
    expect(info.relatedLinks, path).toEqual(
      article.related.map((slug) => `/articles/${slug}`),
    );
    expect(info.relatedLinks, path).not.toContain(path);
    expect(new Set(info.relatedLinks).size, path).toBe(
      info.relatedLinks.length,
    );
    expect(info.relatedLinks.length, path).toBeGreaterThanOrEqual(2);
    expect(info.relatedLinks.length, path).toBeLessThanOrEqual(4);
    info.links.forEach((link) => links.add(link));
  }
  for (const href of links)
    expect((await page.request.get(href)).status()).toBe(200);
  await page.goto(`/articles/${articles[0].slug}`);
  await expect(page.getByRole("heading", { level: 1 })).toHaveText(
    articles[0].title,
  );
  await expect(
    page.locator("article .article-body").getByRole("heading").first(),
  ).toBeVisible();
  expect(
    await page.evaluate(
      () => document.documentElement.scrollWidth <= innerWidth,
    ),
  ).toBe(true);
  await page.goto("/split/auto/ticket");
  await expect(
    page.getByRole("complementary", { name: "計算の対象と条件" }),
  ).toBeVisible();
  await expect(
    page.locator('a[href="/articles/calculation-scope"]').first(),
  ).toBeVisible();
  await page.goto("/articles/popular-routes");
  const single = page.locator("#shinagawa");
  await expect(single.locator("details")).toHaveCount(0);
  await expect(single.getByRole("table")).toHaveCount(2);

  const multiple = page.locator("article section").filter({
    has: page.getByRole("heading", { name: "名古屋〜京都", exact: true }),
  });
  const first = multiple.locator("summary", { hasText: "検索結果1" });
  const second = multiple.locator("summary", { hasText: "検索結果2" });
  const tables = multiple.getByRole("table", { includeHidden: true });
  await expect(first.getByText("内訳を閉じる")).toBeVisible();
  await expect(tables.nth(0)).toBeVisible();
  await expect(second.getByText("内訳を見る")).toBeVisible();
  await expect(tables.nth(1)).toBeHidden();
  await second.click();
  await expect(second.getByText("内訳を閉じる")).toBeVisible();
  await expect(tables.nth(1)).toBeVisible();
  await expect(tables.nth(0)).toBeVisible();
  await first.press("Enter");
  await expect(first.getByText("内訳を見る")).toBeVisible();
  await expect(tables.nth(0)).toBeHidden();
  await expect(tables.nth(1)).toBeVisible();
  await second.press("Enter");
  await expect(second.getByText("内訳を見る")).toBeVisible();
  await expect(tables.nth(1)).toBeHidden();
  await context.close();
});

test("計算例のリンクから乗車駅・降車駅を復元する", async ({ page }) => {
  await page.goto("/articles/popular-routes");
  await page
    .locator("#shinagawa")
    .getByRole("link", { name: "この乗車駅・降車駅を計算機に入力する" })
    .click();
  await expect(page).toHaveURL(/from=.*&to=/);
  await expect(page.getByRole("combobox").first()).toHaveValue("東京");
  await expect(page.getByRole("combobox").nth(1)).toHaveValue("品川");
});

for (const width of [375, 1280]) {
  test(`${width}pxの記事導線と計算例の表示`, async ({ page }) => {
    await page.setViewportSize({ width, height: 900 });
    await page.goto("/articles");
    if (width === 375)
      await page.getByRole("button", { name: "メニューバーを開く" }).click();
    await expect(
      page
        .getByRole("banner")
        .getByRole("link", { name: "はじめての方へ", exact: true }),
    ).toBeVisible();
    await expect(
      page
        .getByRole("banner")
        .getByRole("link", { name: "解説記事", exact: true }),
    ).toHaveCount(0);
    await page
      .getByRole("banner")
      .getByRole("link", { name: "はじめての方へ", exact: true })
      .click();
    await page.getByRole("link", { name: "解説記事一覧", exact: true }).click();
    await expect(page).toHaveURL("/articles");
    await page.goto("/split/auto/ticket");
    await expect(page.getByRole("combobox").first()).toBeVisible();
    const inputBox = await page.getByRole("combobox").first().boundingBox();
    const scopeBox = await page
      .getByRole("complementary", { name: "計算の対象と条件" })
      .boundingBox();
    expect(scopeBox!.y).toBeGreaterThan(inputBox!.y + inputBox!.height);
    const resources = page.locator(
      'section[aria-labelledby="calculator-resources-title"]',
    );
    await expect(
      resources.getByRole("link", { name: /分割きっぷの仕組み/ }),
    ).toBeVisible();
    await resources.getByRole("link", { name: /実際の計算例/ }).click();
    await expect(page).toHaveURL("/articles/popular-routes");
    await expect(page.locator("table").first()).toBeVisible();
    expect(
      await page.evaluate(
        () => document.documentElement.scrollWidth <= innerWidth,
      ),
    ).toBe(true);
  });
}
