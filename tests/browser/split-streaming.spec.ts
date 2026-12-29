import { test, expect } from "../support/fixtures";

type Request = { type: string; payload: { requestId: number } };
type Harness = {
  sent: Request[];
  reply: (data: Record<string, unknown>, old?: boolean) => void;
};

for (const mode of ["online", "offline"]) {
  test(`途中追加・開閉維持・途中失敗・再検索: ${mode}`, async ({
    page,
    diagnostics,
  }) => {
    if (mode === "offline")
      diagnostics.expectFailure({
        kind: "requestfailed",
        url: /\/api\/split\/auto\/ticket/,
        reason: "端末内計算への切り替えを検証するためAPIを遮断",
      });
    await page.route("**/api/split/auto/ticket*", (route) =>
      mode === "offline"
        ? route.abort()
        : route.fulfill({
            json: { normal: ["新茂原", "茂原"], results: [["新茂原", "茂原"]] },
          }),
    );
    await page.addInitScript(() => {
      const requests: {
        request: Request;
        worker: { onmessage: ((e: MessageEvent) => void) | null };
      }[] = [];
      const harness: Harness = {
        sent: [],
        reply: (data, old) => {
          const entry = old ? requests[0] : requests.at(-1);
          entry?.worker.onmessage?.(
            new MessageEvent("message", {
              data: { ...data, requestId: entry.request.payload.requestId },
            }),
          );
        },
      };
      Object.assign(window, { streamHarness: harness });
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
        postMessage(request: Request) {
          requests.push({ request, worker: this });
          harness.sent.push(request);
        }
        terminate() {}
      } as unknown as typeof Worker;
    });
    const url = `/split/auto/ticket?${new URLSearchParams({ from: "新茂原", to: "茂原" })}`;
    await page.goto(url);
    await expect
      .poll(() =>
        page.evaluate(
          () =>
            (window as unknown as { streamHarness: Harness }).streamHarness.sent
              .length,
        ),
      )
      .toBeGreaterThan(0);
    const send = async (data: Record<string, unknown>, old = false) =>
      page.evaluate(
        async ({ data, old }) => {
          (window as unknown as { streamHarness: Harness }).streamHarness.reply(
            data,
            old,
          );
          await new Promise<void>((resolve) =>
            requestAnimationFrame(() => resolve()),
          );
        },
        { data, old },
      );
    const normal = {
      totalAmount: 160,
      segments: [
        {
          start: "新茂原",
          end: "茂原",
          path: ["新茂原", "茂原"],
          via: ["外房"],
          totalEigyoKilo: 29,
          result: { Fare: 160 },
        },
      ],
    };
    const plan = (id: number, fare = 150) => ({
      totalAmount: fare,
      segments: [
        {
          start: `候補${id}`,
          end: "茂原",
          path: [`候補${id}`, "茂原"],
          via: ["外房"],
          totalEigyoKilo: 29,
          result: { Fare: fare },
        },
      ],
    });
    await test.step("部分結果の追加と途中失敗", async () => {
      await send({
        type: "partial_result",
        result: { normal, results: [plan(1)] },
      });
      await expect(
        page.getByRole("heading", { name: "計算結果", exact: true }),
      ).toBeVisible();
      await expect(
        page.getByRole("button", { name: "計算中", exact: true }),
      ).toBeDisabled();
      await send({ type: "partial_result", result: { results: [plan(2)] } });
      await page.getByRole("button", { name: "他の1パターンを表示" }).click();
      await send({ type: "partial_result", result: { results: [plan(3)] } });
      await expect(
        page.getByRole("heading", { name: /^最安分割パターン/ }),
      ).toHaveCount(3);
      await expect(
        page.getByRole("button", { name: "他のパターンを閉じる" }).first(),
      ).toHaveAttribute("aria-expanded", "true");
      await send({ type: "error", error: "追加計算に失敗" });
      await expect(page.getByRole("alert")).toHaveText("追加計算に失敗");
      await expect(
        page.getByText("残りの計算に失敗しました。表示済みの結果は一部です"),
      ).toBeVisible();
      await expect(
        page.getByRole("heading", { name: /^最安分割パターン/ }),
      ).toHaveCount(3);
    });
    await test.step("再計算中と完了後に旧リクエストの通知を拒否する", async () => {
      await page.getByRole("button", { name: "再計算", exact: true }).click();
      await expect
        .poll(() =>
          page.evaluate(
            () =>
              (window as unknown as { streamHarness: Harness }).streamHarness
                .sent.length,
          ),
        )
        .toBe(2);
      await send(
        { type: "partial_result", result: { normal, results: [plan(99)] } },
        true,
      );
      await expect(
        page.getByRole("heading", { name: "計算結果", exact: true }),
      ).toHaveCount(0);
      const provisional =
        page.getByText("計算中です。表示中の金額は暫定です。");
      if (mode === "offline") {
        await test.step("値下がりした暫定案で前の案を置き換える", async () => {
          const preview = (id: number, fare: number) =>
            send({
              type: "partial_result",
              result: {
                normal,
                replace: true,
                provisional: true,
                results: [plan(id, fare)],
              },
            });
          await preview(3, 160);
          await expect(provisional).toBeVisible();
          await expect(page.getByText("候補3", { exact: true })).toBeVisible();
          await preview(1, 150);
          await expect(page.getByText("10円安くなりました！")).toBeVisible();
          await expect(page.getByText("候補3", { exact: true })).toHaveCount(0);
        });
      }
      await send({
        type: "partial_result",
        result: {
          normal,
          replace: mode === "offline",
          results: [plan(1), plan(2)],
        },
      });
      for (const stale of [
        { type: "error", error: "旧リクエストのエラー" },
        {
          type:
            mode === "offline"
              ? "success_calculate_optimal_split_ticket"
              : "success",
          result: { streamed: true },
        },
      ]) {
        await send(stale, true);
        await expect(
          page.getByRole("button", { name: "計算中", exact: true }),
        ).toBeDisabled();
        await expect(page.getByText("候補1", { exact: true })).toBeVisible();
        await expect(
          page.getByText("旧リクエストのエラー", { exact: true }),
        ).toHaveCount(0);
        await expect(
          page.getByText("残りの計算に失敗しました。表示済みの結果は一部です"),
        ).toHaveCount(0);
      }
      await send({
        type:
          mode === "offline"
            ? "success_calculate_optimal_split_ticket"
            : "success",
        result: { streamed: true },
      });
      await expect(provisional).toHaveCount(0);
      await expect(
        page.getByRole("button", { name: "乗車券を計算", exact: true }),
      ).toBeEnabled();
      await expect(
        page.getByRole("heading", { name: /^最安分割パターン/ }),
      ).toHaveCount(1);
      await expect(
        page.getByRole("button", { name: "他の1パターンを表示" }),
      ).toHaveAttribute("aria-expanded", "false");
      for (const stale of [
        { type: "error", error: "旧リクエストのエラー" },
        {
          type:
            mode === "offline"
              ? "success_calculate_optimal_split_ticket"
              : "success",
          result: { normal, results: [plan(99)] },
        },
      ]) {
        await send(stale, true);
        await expect(page.getByText("候補99", { exact: true })).toHaveCount(0);
        await expect(page.getByText("候補1", { exact: true })).toBeVisible();
        await expect(
          page.getByText("残りの計算に失敗しました。表示済みの結果は一部です"),
        ).toHaveCount(0);
        await expect(
          page.getByRole("button", { name: "乗車券を計算", exact: true }),
        ).toBeEnabled();
      }
    });
  });
}

test("端末内探索の暫定結果は値下がりで置き換わり、完了後に同額案が揃う", async ({
  page,
  diagnostics,
}) => {
  diagnostics.expectFailure({
    kind: "requestfailed",
    url: /\/api\/split\/auto\/ticket/,
    reason: "端末内計算の暫定表示を検証するためAPIを遮断",
  });
  await page.route("**/api/split/auto/ticket*", (route) => route.abort());
  await page.addInitScript(() => {
    const requests: {
      request: Request;
      worker: { onmessage: ((e: MessageEvent) => void) | null };
    }[] = [];
    const harness: Harness = {
      sent: [],
      reply: (data, old) => {
        const entry = old ? requests[0] : requests.at(-1);
        entry?.worker.onmessage?.(
          new MessageEvent("message", {
            data: { ...data, requestId: entry.request.payload.requestId },
          }),
        );
      },
    };
    Object.assign(window, { streamHarness: harness });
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
      postMessage(request: Request) {
        requests.push({ request, worker: this });
        harness.sent.push(request);
      }
      terminate() {}
    } as unknown as typeof Worker;
  });
  const url = `/split/auto/ticket?${new URLSearchParams({ from: "新茂原", to: "茂原" })}`;
  await page.goto(url);
  const send = async (data: Record<string, unknown>) =>
    page.evaluate(async (payload) => {
      (window as unknown as { streamHarness: Harness }).streamHarness.reply(
        payload,
      );
      await new Promise<void>((resolve) =>
        requestAnimationFrame(() => resolve()),
      );
    }, data);
  const normal = {
    totalAmount: 160,
    segments: [
      {
        start: "新茂原",
        end: "茂原",
        path: ["新茂原", "茂原"],
        via: ["外房"],
        totalEigyoKilo: 29,
        result: { Fare: 160 },
      },
    ],
  };
  const plan = (id: number, fare: number) => ({
    totalAmount: fare,
    segments: [
      {
        start: `候補${id}`,
        end: "茂原",
        path: [`候補${id}`, "茂原"],
        via: ["外房"],
        totalEigyoKilo: 29,
        result: { Fare: fare },
      },
    ],
  });
  await expect
    .poll(() =>
      page.evaluate(
        () =>
          (window as unknown as { streamHarness: Harness }).streamHarness.sent
            .length,
      ),
    )
    .toBeGreaterThan(0);
  await send({
    type: "partial_result",
    result: {
      normal,
      replace: true,
      provisional: true,
      results: [plan(1, 150)],
    },
  });
  await expect(
    page.getByText("計算中です。表示中の金額は暫定です。"),
  ).toBeVisible();
  await expect(page.getByText("候補1", { exact: true })).toBeVisible();
  await send({
    type: "partial_result",
    result: {
      normal,
      replace: true,
      provisional: true,
      results: [plan(2, 140)],
    },
  });
  await expect(page.getByText("候補2", { exact: true })).toBeVisible();
  await expect(page.getByText("候補1", { exact: true })).toHaveCount(0);
  await send({
    type: "partial_result",
    result: { normal, replace: true, results: [plan(2, 140), plan(3, 140)] },
  });
  await send({
    type: "success_calculate_optimal_split_ticket",
    result: { streamed: true },
  });
  await expect(
    page.getByText("計算中です。表示中の金額は暫定です。"),
  ).toHaveCount(0);
  await page.getByRole("button", { name: "他の1パターンを表示" }).click();
  await expect(
    page.getByRole("heading", { name: /^最安分割パターン/ }),
  ).toHaveCount(2);
});

test("池袋〜市来の長距離経路を同じWorkerで2回続けて復元できる", async ({
  page,
}) => {
  const path = ["池袋", "市来"];
  let workers = 0;
  page.on("worker", () => workers++);
  await page.route("**/api/split/auto/ticket*", (route) =>
    route.fulfill({ json: { normal: path, results: [path] } }),
  );

  const submit = page.locator('button[type="submit"]');
  const plans = async () => {
    const more = page.getByRole("button", { name: "他の28パターンを表示" });
    await expect(more).toBeVisible({ timeout: 15000 });
    await expect(submit).toBeEnabled();
    await expect(page.getByRole("alert")).toBeEmpty();
    await more.click();
    const headings = page.getByRole("heading", { name: /^最安分割パターン/ });
    await expect(headings).toHaveCount(29);
    return headings.locator("..").allTextContents();
  };

  await page.goto("/split/auto/ticket?from=池袋&to=市来");
  const first = await plans();
  await submit.click();
  expect(await plans()).toEqual(first);
  expect(workers).toBe(1);
});

test("東京〜大宮の実WASMで、端末単独の確定結果とAPIの分割駅列から復元した9案が一致する", async ({
  page,
  diagnostics,
}) => {
  const stations = [
    "赤羽",
    "東十条",
    "北赤羽",
    "川口",
    "西川口",
    "蕨",
    "浮間舟渡",
    "戸田公園",
    "（北）戸田",
  ];
  const url = "/split/auto/ticket?from=東京&to=大宮";
  let offline = true;
  diagnostics.expectFailure({
    kind: "requestfailed",
    url: /\/api\/split\/auto\/ticket/,
    reason: "実WASMの端末内検索を確認するためAPIを遮断",
  });
  await page.route("**/api/split/auto/ticket*", (route) =>
    offline
      ? route.abort()
      : route.fulfill({
          json: {
            normal: ["東京", "大宮"],
            results: stations.map((station) => ["東京", station, "大宮"]),
          },
        }),
  );
  const plans = async () => {
    await page.goto(url);
    const more = page.getByRole("button", { name: "他の8パターンを表示" });
    await expect(more).toBeVisible({ timeout: 30000 });
    await expect(
      page.getByText("計算中です。表示中の金額は暫定です。"),
    ).toHaveCount(0);
    await expect(page.getByText("10円安くなりました！")).toBeVisible();
    await more.click();
    const headings = page.getByRole("heading", { name: /^最安分割パターン/ });
    await expect(headings).toHaveCount(9);
    return headings.locator("..").allTextContents();
  };
  const local = await plans();
  offline = false;
  expect(await plans()).toEqual(local);
});
