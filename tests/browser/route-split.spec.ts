import { test, expect, type Page } from "../support/fixtures";
import { blockExternalServices } from "../support/browser-helpers";

async function localCalculationOnly(
  page: Page,
  apiResponses: Record<string, unknown> = {},
) {
  const apiCalls: string[] = [];
  await page.route("**/*", (route) => {
    const url = new URL(route.request().url());
    if (
      !["localhost", "127.0.0.1"].includes(url.hostname) ||
      url.pathname.startsWith("/ingest/")
    )
      return route.abort();
    if (url.pathname.startsWith("/api/")) {
      if (url.pathname in apiResponses)
        return route.fulfill({ json: apiResponses[url.pathname] });
      apiCalls.push(url.pathname);
      return route.abort();
    }
    return route.continue();
  });
  await page.addInitScript(() => {
    const OriginalWorker = window.Worker;
    const replies: Record<string, unknown>[] = [];
    const requests: {
      type: string;
      payload?: { noSplitStations?: string[] };
    }[] = [];
    Object.assign(window, {
      routeTestReplies: replies,
      routeTestRequests: requests,
    });
    window.Worker = class extends OriginalWorker {
      postMessage(message: (typeof requests)[number]) {
        requests.push(message);
        super.postMessage(message);
      }
      constructor(url: string | URL, options?: WorkerOptions) {
        super(url, options);
        this.addEventListener("message", (event) => replies.push(event.data));
      }
    };
  });
  return apiCalls;
}

async function routeRequests(page: Page) {
  return page.evaluate(() =>
    (
      window as unknown as {
        routeTestRequests: {
          type: string;
          payload?: { noSplitStations?: string[] };
        }[];
      }
    ).routeTestRequests.filter(
      (message) =>
        message.type === "getRouteSplitCandidates" ||
        message.type.startsWith("calculateRoute"),
    ),
  );
}

async function lastResult(page: Page, type: string) {
  await expect
    .poll(() =>
      page.evaluate((type) => {
        const replies = (
          window as unknown as {
            routeTestReplies: { type: string; result?: unknown }[];
          }
        ).routeTestReplies;
        return replies.some((reply) => reply.type === type);
      }, type),
    )
    .toBe(true);
  if (type.startsWith("success_route_split_")) {
    const phases = await page.evaluate(() =>
      (
        window as unknown as {
          routeTestReplies: { type: string; phase?: string }[];
        }
      ).routeTestReplies
        .filter((reply) => reply.type === "progress")
        .map((reply) => reply.phase),
    );
    expect(phases).toContain("calculating");
    expect(phases).toContain("organizing");
  }
  return page.evaluate((type) => {
    const replies = (
      window as unknown as {
        routeTestReplies: { type: string; result?: unknown }[];
      }
    ).routeTestReplies;
    return replies.filter((reply) => reply.type === type).at(-1)?.result;
  }, type) as Promise<{
    time: number;
    data: {
      fare: number;
      totalAmount: number;
      barrierFreeFee: number;
      charge: number;
      replacements?: { from: string; to: string; status: string }[];
      normal: { fare: number };
      results: { totalFare: number; segments: unknown[] }[];
    };
  }>;
}

// 条件の網羅はGo統合テスト、入力展開→WASM→画面の接続は代表経路で検証する。
for (const mode of ["normal"]) {
  test(`新幹線展開・控除後に残る重複を運賃・分割ページで拒否する ${mode}`, async ({
    page,
  }) => {
    const calls = await localCalculationOnly(page);
    for (const route of ["新下関[新幹線]小倉[鹿児島線]門司"]) {
      for (const path of ["/fare/ticket", "/split/route/ticket"]) {
        await page.goto(`${path}?${new URLSearchParams({ route, mode })}`);
        await expect(
          page.getByText("経路が重複しています。", { exact: true }),
        ).toBeVisible();
        await expect(
          page.getByRole("heading", { name: "計算結果", exact: true }),
        ).toHaveCount(0);
        const replies = await page.evaluate(
          () =>
            (
              window as unknown as {
                routeTestReplies: { type: string; error?: string }[];
              }
            ).routeTestReplies,
        );
        expect(
          replies.some(
            (reply) =>
              reply.type === "error" &&
              reply.error === "経路が重複しています。",
          ),
        ).toBe(true);
        expect(
          replies.some(
            (reply) =>
              reply.type === "success_route_ticket" ||
              reply.type === "success_route_split_ticket",
          ),
        ).toBe(false);
      }
    }
    expect(calls).toEqual([]);
  });
}

for (const mode of ["normal"]) {
  test(`第43条の2の適用経路を検証用展開後も計算できる ${mode}`, async ({
    page,
  }) => {
    const calls = await localCalculationOnly(page);
    for (const route of ["新下関[新幹線]博多[鹿児島線]吉塚[篠栗線]柚須"]) {
      const query = new URLSearchParams({ route, mode, maxSplits: "1" });
      await page.goto(`/fare/ticket?${query}`);
      const fare = await lastResult(page, "success_route_ticket");
      await page.goto(`/split/route/ticket?${query}`);
      const split = await lastResult(page, "success_route_split_ticket");
      expect(split.data.normal.fare).toBe(fare.data.fare);
      await page.getByText("詳細オプション", { exact: true }).click();
      for (const name of ["幡生", "下関", "門司", "黒崎", "折尾", "香椎"]) {
        await expect(
          page.getByRole("checkbox", { name, exact: true }),
        ).toHaveCount(0);
      }
    }
    expect(calls).toEqual([]);
  });
}

test("経路入力検索分割: 本物のWASMで計算し運賃ページと比較する", async ({
  page,
}) => {
  const apiCalls = await localCalculationOnly(page);
  const query = new URLSearchParams({
    route: "新茂原[外房]茂原",
    mode: "normal",
  });
  await page.goto(`/fare/ticket?${query}`);
  const fare = await lastResult(page, "success_route_ticket");
  await expect(
    page.getByRole("region", { name: "計算モードの違い", exact: true }),
  ).toHaveCount(0);
  await page.goto(`/split/route/ticket?${query}`);
  await expect(page.getByRole("heading", { level: 1 })).toHaveText(
    "分割乗車券計算（経路入力検索）",
  );
  const modeDescription = page.getByRole("region", {
    name: "計算モードの違い",
    exact: true,
  });
  await expect(modeDescription).toHaveCount(1);
  await expect(modeDescription.getByRole("term")).toHaveText([
    "通常",
    "最安",
    "補正禁止",
  ]);
  await expect(modeDescription.getByRole("definition")).toHaveCount(3);
  const split = await lastResult(page, "success_route_split_ticket");
  expect(split.data.normal.fare).toBe(fare.data.fare);
  expect(split.data.results).toHaveLength(1);
  expect(split.data.results[0].segments).toHaveLength(1);
  expect(split.data.results[0].totalFare).toBe(fare.data.fare);
  await expect(
    page.getByRole("heading", { name: "分割前の乗車券", exact: true }),
  ).toBeVisible();
  await expect(page.getByRole("combobox").first()).toHaveValue("新茂原");
  await page.reload();
  await lastResult(page, "success_route_split_ticket");
  await expect(page.getByRole("combobox").first()).toHaveValue("新茂原");
  await page.getByRole("button", { name: "経路を逆転", exact: true }).click();
  await expect(page.getByRole("combobox").first()).toHaveValue("茂原");
  await page.getByRole("button", { name: "乗車券を計算", exact: true }).click();
  await expect(page).toHaveURL(
    (url) => url.searchParams.has("route") && !url.searchParams.has("mode"),
  );
  await expect(
    page.getByRole("heading", { name: "計算結果", exact: true }),
  ).toBeVisible();
  expect(new URL(page.url()).searchParams.get("route")).toBe(
    "茂原[外房]新茂原",
  );
  await page.getByRole("radio", { name: /^最安 / }).check();
  await expect(page).toHaveURL(/mode=cheapest/);
  await expect(
    page.getByRole("heading", { name: "計算結果", exact: true }),
  ).toBeVisible();
  await expect(page.getByRole("combobox").first()).toHaveValue("茂原");
  expect(apiCalls).toEqual([]);
});

test("全最安パターンの展開・折りたたみと画面遷移", async ({ page }) => {
  const apiCalls = await localCalculationOnly(page);
  const errors: string[] = [];
  page.on("pageerror", (error) => errors.push(error.message));
  await page.goto(
    `/split/route/ticket?${new URLSearchParams({ route: "東京[新幹線]名古屋", mode: "normal" })}`,
  );
  const result = await lastResult(page, "success_route_split_ticket");
  expect(result.data.results.length).toBeGreaterThan(1);
  const expand = page.getByRole("button", {
    name: `他の${result.data.results.length - 1}パターンを表示`,
    exact: true,
  });
  await expect(
    page.getByRole("heading", { name: /^最安分割パターン/ }),
  ).toHaveCount(1);
  await expect(expand).toHaveAttribute("aria-expanded", "false");
  await expect(expand).toBeVisible();
  await expand.focus();
  await page.keyboard.press("Enter");
  const close = page.getByRole("button", {
    name: "他のパターンを閉じる",
    exact: true,
  });
  await expect(close.first()).toHaveAttribute("aria-expanded", "true");
  await expect(
    page.getByRole("heading", { name: /^最安分割パターン/ }),
  ).toHaveCount(result.data.results.length);
  await close.first().focus();
  await page.keyboard.press("Space");
  await expect(expand).toHaveAttribute("aria-expanded", "false");
  await expand.click();
  await close.last().click();
  await expect(expand).toBeFocused();
  await expect(
    page.getByRole("heading", { name: /^最安分割パターン/ }),
  ).toHaveCount(1);
  await expect(expand).toBeVisible();
  await page.getByRole("link", { name: "経路自動検索", exact: false }).click();
  await expect(page).toHaveURL(/\/split\/auto\/ticket$/);
  await expect(page.getByRole("heading", { level: 1 })).toHaveText(
    "分割乗車券計算（経路自動検索）",
  );
  await page.goBack();
  await expect(
    page.getByRole("heading", { name: "計算結果", exact: true }),
  ).toBeVisible();
  expect(apiCalls).toEqual([]);
  expect(errors).toEqual([]);
});

test("経路入力検索定期券 6箇月 normal: 運賃計算と同じ金額をWASMで返す", async ({
  page,
}) => {
  const month = 6;
  const mode = "normal";
  const apiCalls = await localCalculationOnly(page);
  const query = new URLSearchParams({
    route: "新茂原[外房]茂原",
    month: String(month),
    mode,
  });
  await page.goto(`/fare/pass?${query}`);
  const fare = await lastResult(page, "success_route_pass");
  await expect(
    page.getByRole("region", { name: "計算モードの違い", exact: true }),
  ).toHaveCount(0);
  await page.goto(`/split/route/pass?${query}`);
  const result = await lastResult(page, "success_route_split_pass");
  expect(fare.time).toBeGreaterThanOrEqual(0);
  expect(fare.data.totalAmount).toBe(
    fare.data.fare + fare.data.barrierFreeFee + fare.data.charge,
  );
  expect(result.data.normal.fare).toBe(fare.data.totalAmount);
  expect(result.data.results).toHaveLength(1);
  expect(result.data.results[0].totalFare).toBe(result.data.normal.fare);
  await expect(page.getByRole("heading", { level: 1 })).toHaveText(
    "分割定期券計算（経路入力検索）",
  );
  await expect(
    page.getByRole("region", { name: "計算モードの違い", exact: true }),
  ).toHaveCount(1);
  await expect(
    page.getByRole("heading", {
      name: `分割前の定期券${({ 1: "１", 3: "３", 6: "６" } as Record<number, string>)[month]}箇月`,
      exact: true,
    }),
  ).toBeVisible();
  await expect(
    page.getByText(`${month}箇月定期券`, { exact: true }),
  ).toHaveCount(0);
  await expect(
    page.getByRole("button", {
      name: `定期券${({ 1: "１", 3: "３", 6: "６" } as Record<number, string>)[month]}箇月を計算`,
      exact: true,
    }),
  ).toBeEnabled();
  await page.reload();
  await lastResult(page, "success_route_split_pass");
  await expect(
    page.getByRole("heading", {
      name: `分割前の定期券${({ 1: "１", 3: "３", 6: "６" } as Record<number, string>)[month]}箇月`,
      exact: true,
    }),
  ).toBeVisible();
  await expect(
    page.getByText(`${month}箇月定期券`, { exact: true }),
  ).toHaveCount(0);
  expect(apiCalls).toEqual([]);
});

test("経路入力検索の券種と期間の切り替えで経路・モードを引き継ぐ", async ({
  page,
}) => {
  const apiCalls = await localCalculationOnly(page);
  const route = "新茂原[外房]茂原";
  await page.goto(
    `/split/route/ticket?${new URLSearchParams({ route, mode: "cheapest" })}`,
  );
  await lastResult(page, "success_route_split_ticket");
  await page.getByRole("button", { name: "定期券", exact: true }).click();
  await expect(page).toHaveURL(/split\/route\/pass\?/);
  await expect(
    page.getByRole("heading", { name: `分割前の定期券６箇月`, exact: true }),
  ).toBeVisible();
  expect(new URL(page.url()).searchParams.get("route")).toBe(route);
  await expect(page.getByRole("radio", { name: /^最安 / })).toBeChecked();
  for (const month of [1, 3]) {
    await page
      .getByRole("button", { name: `${month}箇月`, exact: true })
      .click();
    await expect(
      page.getByRole("heading", {
        name: `分割前の定期券${({ 1: "１", 3: "３", 6: "６" } as Record<number, string>)[month]}箇月`,
        exact: true,
      }),
    ).toBeVisible();
    await expect(
      page.getByText(`${month}箇月定期券`, { exact: true }),
    ).toHaveCount(0);
    expect(new URL(page.url()).searchParams.get("months")).toBe(String(month));
  }
  await page.setViewportSize({ width: 320, height: 844 });
  expect(
    await page.evaluate(
      () => document.documentElement.scrollWidth <= window.innerWidth,
    ),
  ).toBe(true);
  await page.getByRole("button", { name: "乗車券", exact: true }).click();
  await expect(page).toHaveURL(/split\/route\/ticket\?/);
  await expect(
    page.getByRole("heading", { name: "計算結果", exact: true }),
  ).toBeVisible();
  expect(new URL(page.url()).searchParams.get("route")).toBe(route);
  expect(new URL(page.url()).searchParams.get("mode")).toBe("cheapest");
  await page.goBack();
  await expect(
    page.getByRole("heading", { name: `分割前の定期券３箇月`, exact: true }),
  ).toBeVisible();
  expect(apiCalls).toEqual([]);
});

test("経路入力検索の定期券でも新幹線の入力制限を適用する", async ({ page }) => {
  const apiCalls = await localCalculationOnly(page);
  await page.goto(
    `/split/route/pass?${new URLSearchParams({ route: "東京[新幹線]名古屋" })}`,
  );
  await expect(
    page.getByRole("button", { name: "定期券６箇月を計算", exact: true }),
  ).toBeDisabled();
  await expect(page.getByText(/新幹線/).first()).toBeVisible();
  await expect(
    page.getByRole("heading", { name: "計算結果", exact: true }),
  ).toHaveCount(0);
  expect(apiCalls).toEqual([]);
});

test("不正な計算モードは通常モードに戻す", async ({ page }) => {
  const apiCalls = await localCalculationOnly(page);
  await page.goto(
    `/split/route/ticket?${new URLSearchParams({ route: "新茂原[外房]茂原", mode: "unknown" })}`,
  );
  await lastResult(page, "success_route_split_ticket");
  await expect(page.getByRole("radio", { name: /^通常 / })).toBeChecked();
  expect(new URL(page.url()).searchParams.get("mode")).toBeNull();
  expect(apiCalls).toEqual([]);
});

for (const kind of ["ticket", "pass"]) {
  test(`経路入力検索${kind}の分割条件をチェックボックスとクエリで指定する`, async ({
    page,
  }) => {
    const apiCalls = await localCalculationOnly(page);
    // 初期表示の「選択済み：0駅」を準備完了と取り違えないよう、候補取得を遅らせる。
    await page.addInitScript(() => {
      const OriginalWorker = window.Worker;
      window.Worker = class extends OriginalWorker {
        postMessage(message: { type: string }) {
          if (message.type === "getRouteSplitCandidates")
            setTimeout(() => super.postMessage(message), 500);
          else super.postMessage(message);
        }
      };
    });
    const params = new URLSearchParams({
      route: "新茂原[外房]上総一ノ宮",
      mode: "normal",
      maxSplits: "1",
      noSplitStation: "茂原",
      months: "3",
    });
    params.append("noSplitStation", "東京");
    await page.goto(`/split/route/${kind}?${params}`);
    await page.getByText("詳細オプション", { exact: true }).click();
    if (kind === "ticket") {
      await expect(page.locator('label[for="no-split-stations"]')).toHaveCount(
        0,
      );
      await expect(page.locator("fieldset legend")).toHaveText(
        "分割禁止駅を選択",
      );
      const orphanLabels = await page
        .locator("label[for]")
        .evaluateAll((labels) =>
          labels
            .filter(
              (label) =>
                !document.getElementById((label as HTMLLabelElement).htmlFor),
            )
            .map((label) => (label as HTMLLabelElement).htmlFor),
        );
      expect(orphanLabels).toEqual([]);
    }
    await expect(
      page.getByRole("checkbox", { name: "茂原", exact: true }),
    ).toBeChecked();
    await expect
      .poll(async () =>
        (await routeRequests(page))
          .filter((message) => message.type.startsWith("calculateRoute"))
          .map((message) => message.payload?.noSplitStations),
      )
      .toEqual([["茂原"]]);
    await expect(page.getByRole("checkbox")).toHaveCount(2);
    await expect(
      page.getByRole("checkbox", { name: "八積", exact: true }),
    ).not.toBeChecked();
    await expect(page.locator("#max-splits")).toBeVisible();
    await page.setViewportSize({ width: 320, height: 844 });
    expect(
      await page.evaluate(
        () => document.documentElement.scrollWidth <= window.innerWidth,
      ),
    ).toBe(true);
    await page.getByRole("checkbox", { name: "八積", exact: true }).check();
    await expect(
      page.getByRole("checkbox", { name: "八積", exact: true }),
    ).toBeChecked();
    await page
      .getByRole("button", {
        name: kind === "ticket" ? "乗車券を計算" : "定期券３箇月を計算",
        exact: true,
      })
      .click();
    await expect
      .poll(() => new URL(page.url()).searchParams.getAll("noSplitStation"))
      .toEqual(["茂原", "八積"]);
    await expect(page.getByText("計算結果", { exact: true })).toBeVisible();
    const result = await lastResult(page, `success_route_split_${kind}`);
    expect(
      result.data.results.every((plan) => plan.segments.length === 1),
    ).toBe(true);
    await page.reload();
    await page.getByText("詳細オプション", { exact: true }).click();
    await expect(
      page.getByRole("checkbox", { name: "八積", exact: true }),
    ).toBeChecked();
    await page.getByRole("button", { name: "経路を逆転", exact: true }).click();
    await expect(page.getByRole("checkbox")).toHaveCount(2);
    await expect(page.getByRole("checkbox").first()).toHaveAccessibleName(
      "八積",
    );
    expect(new URL(page.url()).searchParams.get("maxSplits")).toBe("1");
    await page.goto(
      `/split/route/${kind}?${new URLSearchParams({ route: "新茂原[外房]茂原", noSplitStation: "八積", maxSplits: "1" })}`,
    );
    await page.getByText("詳細オプション", { exact: true }).click();
    // この表示は候補取得の完了後だけ現れる。初期表示の選択数だけでは待機できない。
    await expect(
      page.getByText("分割できる途中駅はありません。", { exact: true }),
    ).toBeVisible();
    await expect(
      page.getByText("選択済み：0駅", { exact: true }),
    ).toBeVisible();
    await expect(
      page.getByText("経路外になった分割禁止駅を解除しました。", {
        exact: true,
      }),
    ).toHaveCount(0);
    await page
      .getByRole("button", {
        name: kind === "ticket" ? "乗車券を計算" : "定期券６箇月を計算",
        exact: true,
      })
      .click();
    await expect
      .poll(() => new URL(page.url()).searchParams.getAll("noSplitStation"))
      .toEqual([]);
    expect(apiCalls).toEqual([]);
  });
}

test("駅候補の取得失敗時に禁止駅を削除しない", async ({ page }) => {
  await localCalculationOnly(page);
  await page.addInitScript(() => {
    const OriginalWorker = window.Worker;
    window.Worker = class extends OriginalWorker {
      postMessage(message: { type: string; payload: { requestId: number } }) {
        if (message.type === "getRouteSplitCandidates") {
          setTimeout(
            () =>
              this.dispatchEvent(
                new MessageEvent("message", {
                  data: {
                    type: "error",
                    requestId: message.payload.requestId,
                    error: "候補取得テストエラー",
                  },
                }),
              ),
            10,
          );
        } else super.postMessage(message);
      }
    };
  });
  await page.goto(
    `/split/route/ticket?${new URLSearchParams({ route: "新茂原[外房]上総一ノ宮", noSplitStation: "茂原" })}`,
  );
  await page.getByText("詳細オプション", { exact: true }).click();
  await expect(
    page.getByText("駅一覧を取得できませんでした：候補取得テストエラー"),
  ).toBeVisible();
  expect(new URL(page.url()).searchParams.getAll("noSplitStation")).toEqual([
    "茂原",
  ]);
  await expect(page.getByText("選択済み：1駅", { exact: true })).toBeVisible();
  await expect(
    page.getByRole("list", { name: "分割しない駅の一覧" }),
  ).toHaveCount(0);
});

test("最安の新幹線を在来線に置き換え、禁止駅と計算結果に反映する", async ({
  page,
}) => {
  const calls = await localCalculationOnly(page);
  await page.goto(
    `/split/route/ticket?${new URLSearchParams({ route: "三島[新幹線]静岡", mode: "cheapest", maxSplits: "1", noSplitStation: "富士" })}`,
  );
  await page.getByText("詳細オプション", { exact: true }).click();
  await expect(
    page.getByRole("checkbox", { name: "富士", exact: true }),
  ).toBeChecked();
  await expect(
    page.getByRole("checkbox", { name: "（東）新富士", exact: true }),
  ).toHaveCount(0);
  const result = await lastResult(page, "success_route_split_ticket");
  expect(result.data.results.every((plan) => plan.segments.length <= 2)).toBe(
    true,
  );
  expect(new URL(page.url()).searchParams.get("route")).toBe(
    "三島[新幹線]静岡",
  );
  await page.getByRole("radio", { name: /^通常/ }).check();
  await expect(
    page.getByRole("checkbox", { name: "（東）新富士", exact: true }),
  ).toBeVisible();
  await expect(
    page.getByRole("checkbox", { name: "富士", exact: true }),
  ).toHaveCount(0);
  await expect(page.getByText("選択済み：0駅", { exact: true })).toBeVisible();
  await expect(
    page.getByText("経路外になった分割禁止駅を解除しました。", { exact: true }),
  ).toHaveCount(0);
  await page.getByRole("button", { name: "乗車券を計算", exact: true }).click();
  await expect
    .poll(() => new URL(page.url()).searchParams.getAll("noSplitStation"))
    .toEqual([]);
  expect(calls).toEqual([]);
});

test("在来線化で重複した区間を戻し、独立した置き換えを維持する", async ({
  page,
}) => {
  await localCalculationOnly(page);
  await page.goto(
    `/split/route/ticket?${new URLSearchParams({ route: "富士[東海道]三島[新幹線]掛川", mode: "cheapest", maxSplits: "1" })}`,
  );
  await page.getByText("詳細オプション", { exact: true }).click();
  await expect(
    page.getByRole("checkbox", { name: "（東）新富士", exact: true }),
  ).toBeVisible();
  await expect(
    page.getByRole("checkbox", { name: "焼津", exact: true }),
  ).toBeVisible();
});

test("長距離の在来線展開を端末内WASMで全件計算する @performance", async ({
  page,
}) => {
  test.setTimeout(120_000);
  const calls = await localCalculationOnly(page);
  await page.goto(
    `/split/route/ticket?${new URLSearchParams({ route: "熱海[新幹線]小倉", mode: "cheapest" })}`,
  );
  await page.waitForFunction(
    () =>
      (
        window as unknown as { routeTestReplies: { type: string }[] }
      ).routeTestReplies.some(
        (reply) => reply.type === "success_route_split_ticket",
      ),
    undefined,
    { timeout: 100_000 },
  );
  const result = await lastResult(page, "success_route_split_ticket");
  expect(result.data.results.length).toBeGreaterThan(0);
  expect(result.data.replacements).toEqual([
    { from: "熱海", to: "新下関", status: "replaced" },
  ]);
  const elapsed = await page.evaluate(
    () =>
      (
        window as unknown as {
          routeTestReplies: { type: string; result: { time: number } }[];
        }
      ).routeTestReplies.find(
        (reply) => reply.type === "success_route_split_ticket",
      )?.result.time,
  );
  console.log(
    `熱海〜小倉 WASM計算: ${elapsed}ms; ${result.data.results.length} patterns`,
  );
  expect(calls).toEqual([]);
});

for (const [route, via] of [
  ["三島[新幹線]静岡[東海道]東静岡", "三島・新幹線・静岡・東海道"],
]) {
  test(`運賃計算の最安では新幹線単独駅を通過しても新幹線経由を表示する：${route}`, async ({
    page,
  }) => {
    const calls = await localCalculationOnly(page);
    await page.goto(
      `/fare/ticket?${new URLSearchParams({ route, mode: "cheapest" })}`,
    );
    await expect(page.getByText(`経由：${via}`, { exact: true })).toBeVisible();
    expect(calls).toEqual([]);
  });
}

test("追加パターンの件数と再計算", async ({ page }) => {
  await localCalculationOnly(page, {
    "/api/split/auto/ticket": {
      normal: ["新茂原", "茂原"],
      results: [["新茂原", "茂原"]],
    },
  });
  // 表示件数だけを変え、実際のWASM計算には依存しない。
  await page.addInitScript(() => {
    Object.assign(window, { patternCount: 3 });
    window.Worker = class {
      onmessage: ((event: MessageEvent) => void) | null = null;
      constructor() {
        setTimeout(() => {
          this.onmessage?.(
            new MessageEvent("message", {
              data: { type: "environment_supported" },
            }),
          );
          this.onmessage?.(
            new MessageEvent("message", {
              data: { type: "ready", capability: "ticket" },
            }),
          );
        }, 0);
      }
      postMessage(message: { type: string; payload: { requestId: number } }) {
        if (message.type !== "calculate") return;
        const normal = {
          totalAmount: 150,
          segments: [
            {
              start: "新茂原",
              end: "茂原",
              path: ["新茂原", "茂原"],
              via: ["外房"],
              totalEigyoKilo: 29,
              totalAmount: 150,
            },
          ],
        };
        const count = (window as unknown as { patternCount: number })
          .patternCount;
        queueMicrotask(() =>
          this.onmessage?.(
            new MessageEvent("message", {
              data: {
                type: "success_optimal_split_ticket",
                requestId: message.payload.requestId,
                result: {
                  normal,
                  results: Array.from({ length: count }, () =>
                    structuredClone(normal),
                  ),
                },
              },
            }),
          ),
        );
      }
      terminate() {}
    } as unknown as typeof Worker;
  });
  const query = new URLSearchParams({
    from: "新茂原",
    to: "茂原",
    mode: "normal",
    months: "1",
  });
  await page.goto(`/split/auto/ticket?${query}`);
  const calculate = page.getByRole("button", {
    name: "乗車券を計算",
    exact: true,
  });
  for (const count of [3, 1, 0]) {
    if (count !== 3) {
      await page.evaluate(
        (count) => Object.assign(window, { patternCount: count }),
        count,
      );
      await calculate.click();
    }
    const toggle = page.getByRole("button", {
      name: /^他の\d+パターンを表示$/,
    });
    if (count < 2) {
      await expect(toggle).toHaveCount(0);
      if (count === 0)
        await expect(
          page.getByText("有効な分割候補が見つかりませんでした。", {
            exact: true,
          }),
        ).toBeVisible();
      else
        await expect(page.getByText("利用区間", { exact: true })).toHaveCount(
          1,
        );
      continue;
    }
    await expect(toggle).toHaveText(`他の${count - 1}パターンを表示`);
    await expect(toggle).toHaveAttribute("aria-expanded", "false");
    await expect(
      page.getByRole("heading", { name: /^最安分割パターン/ }),
    ).toHaveCount(1);
    const controlledId = await toggle.getAttribute("aria-controls");
    expect(controlledId).toBeTruthy();
    await toggle.click();
    await expect(
      page.getByRole("heading", { name: /^最安分割パターン/ }),
    ).toHaveCount(count);
    for (const width of [1280, 320]) {
      await page.setViewportSize({ width, height: 900 });
      const buttons = page.getByRole("button", {
        name: "他のパターンを閉じる",
        exact: true,
      });
      for (const button of await buttons.all()) {
        const box = await button.boundingBox();
        expect(box).not.toBeNull();
        expect(box!.x).toBeGreaterThanOrEqual(0);
        expect(box!.x + box!.width).toBeLessThanOrEqual(width);
      }
    }
    // 展開したまま次の計算へ進み、初期状態への復帰も検証する。
  }
});

test("複数路線を逆転しても運賃・分割フォームに入力エラーが残らない", async ({
  page,
}) => {
  await blockExternalServices(page);
  // 入力検証だけを確認するため、WASMの取得を保留して自動計算を開始させない。
  await page.route("**/main.wasm", () => {
    /* ページを閉じるまで保留する。 */
  });
  // 秋葉原は逆転前の中央線に含まれず、古い路線を参照する回帰を検出できる。
  for (const path of ["/fare/ticket", "/split/route/ticket"]) {
    const query = new URLSearchParams({
      route: "東京[中央線]御茶ノ水[御茶水支線]秋葉原[東北]上野",
    });
    await page.goto(`${path}?${query}`);
    await expect(
      page.getByRole("button", { name: "経路を逆転", exact: true }),
    ).toBeEnabled();
    await page.getByRole("button", { name: "経路を逆転", exact: true }).click();
    await expect(
      page.getByRole("combobox", { name: "乗車駅", exact: true }),
    ).toHaveValue("上野");
    await expect(page.locator("#station-dest-station-0-input")).toHaveValue(
      "秋葉原",
    );
    await expect(page.locator("form .text-red-500")).toHaveCount(0);
  }
});

test("京橋から選べない路線を欄に表示し、訂正後は後続区間も計算する", async ({
  page,
}) => {
  await localCalculationOnly(page);
  const correctRoute =
    "ＪＲ俊徳道[おおさか東]鴫野[片町線]京橋[環状線　内]大阪[山陽本線]姫路[姫新]美作落合";
  const route = correctRoute.replace("[環状線　内]", "[東海道]");
  await page.goto("/split/route/ticket?" + new URLSearchParams({ route }));
  await expect(
    page.getByText("この路線は選択できません", { exact: true }).first(),
  ).toBeVisible();
  await expect(page.getByRole("combobox").last()).toHaveValue("美作落合");
  expect(await routeRequests(page)).toEqual([]);
  await expect(page.locator(".line-select-single-value").nth(2)).toHaveText(
    "東海道",
  );
  await page.locator(".line-select-control").nth(2).click();
  await expect(
    page.getByRole("option", { name: "東海道", exact: true }),
  ).toHaveCount(0);
  await page.getByRole("option", { name: "環状線　内", exact: true }).click();
  await expect(page.getByRole("combobox").last()).toHaveValue("美作落合");
  await page.getByRole("button", { name: "乗車券を計算", exact: true }).click();
  await lastResult(page, "success_route_split_ticket");
  expect(new URL(page.url()).searchParams.get("route")).toBe(correctRoute);
});

test("分割禁止駅の候補を待つ間に経路を編集すると初回計算を取り消す", async ({
  page,
}) => {
  await localCalculationOnly(page);
  await page.addInitScript(() => {
    const OriginalWorker = window.Worker;
    let count = 0;
    window.Worker = class extends OriginalWorker {
      postMessage(message: { type: string }) {
        if (message.type === "getRouteSplitCandidates") {
          Object.assign(window, {
            candidateRequestCount: ++count,
            releaseRouteCandidates: () => super.postMessage(message),
          });
        } else super.postMessage(message);
      }
    };
  });
  await page.goto(
    "/split/route/ticket?" +
      new URLSearchParams({
        route: "京橋[環状線　内]大阪",
        noSplitStation: "天満",
      }),
  );
  await page.waitForFunction(() => "releaseRouteCandidates" in window);
  await page.locator(".line-select-control").click();
  await page.getByRole("option", { name: "環状線　外", exact: true }).click();
  await page.getByText("詳細オプション", { exact: true }).click();
  // 新しい経路の候補が届いても、編集前の予約を再開しない。
  await page.waitForFunction(
    () =>
      (window as unknown as { candidateRequestCount: number })
        .candidateRequestCount === 2,
  );
  await page.evaluate(() =>
    (
      window as unknown as { releaseRouteCandidates: () => void }
    ).releaseRouteCandidates(),
  );
  await expect(
    page.getByRole("checkbox", { name: "大阪城公園", exact: true }),
  ).toBeVisible();
  expect(
    (await routeRequests(page)).filter((message) =>
      message.type.startsWith("calculateRoute"),
    ),
  ).toEqual([]);
});
