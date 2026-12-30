import { test, expect } from "../support/fixtures";

for (const [month, route] of [
  [1, "東京[東北]盛岡[いわて銀河]目時[青い森鉄道]青森"],
  [6, "河原田[伊勢鉄道線]津"],
  [1, "鶴橋[近鉄大阪線]伊勢中川"],
  [3, "伊勢中川[近鉄山田線]松阪"],
  [6, "福知山[京丹後宮福]宮津"],
  [3, "西舞鶴[京丹後宮津]豊岡"],
] as const) {
  {
    test(`定期券${month}箇月で会社線を計算前に拒否する: ${route}`, async ({
      page,
    }) => {
      await page.route("**/*", (route) => {
        const url = new URL(route.request().url());
        if (
          !["localhost", "127.0.0.1"].includes(url.hostname) ||
          url.pathname.startsWith("/ingest/")
        )
          return route.abort();
        return route.continue();
      });
      await page.addInitScript(() => {
        const OriginalWorker = window.Worker;
        const requests: { type: string }[] = [];
        Object.assign(window, { validationTestRequests: requests });
        window.Worker = class extends OriginalWorker {
          postMessage(message: { type: string }) {
            requests.push(message);
            super.postMessage(message);
          }
        };
      });
      await page.goto(
        `/fare/pass?${new URLSearchParams({ route, months: String(month) })}`,
      );
      await expect(
        page.getByText("定期券の計算で会社線は選択できません").first(),
      ).toBeVisible();
      await expect(
        page.getByRole("button", { name: "運賃計算をする", exact: true }),
      ).toBeDisabled();
      const requests = await page.evaluate(
        () =>
          (window as unknown as { validationTestRequests: { type: string }[] })
            .validationTestRequests,
      );
      expect(
        requests.filter((request) => request.type.startsWith("calculate")),
      ).toEqual([]);
      await page.getByRole("button", { name: "乗車券", exact: true }).click();
      await expect(
        page.getByText("定期券の計算で会社線は選択できません"),
      ).toHaveCount(0);
      await expect(
        page.getByRole("button", { name: "運賃計算をする", exact: true }),
      ).toBeEnabled();
      await page.getByRole("button", { name: "定期券", exact: true }).click();
      await expect(
        page.getByText("定期券の計算で会社線は選択できません").first(),
      ).toBeVisible();
      await expect(
        page.getByRole("button", { name: "運賃計算をする", exact: true }),
      ).toBeDisabled();
    });
  }
}
