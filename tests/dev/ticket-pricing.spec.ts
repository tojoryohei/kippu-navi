import { test, expect } from "../support/fixtures";
import { blockExternalServices } from "../support/browser-helpers";

test.use({ trace: "on" });

test.beforeEach(async ({ page }) => {
  await blockExternalServices(page);
});

test("小児と割引の選択・無効化・URL復元を実WASMで確認する", async ({
  page,
}) => {
  await page.goto(
    `/fare/ticket?${new URLSearchParams({ route: "東京[東海道]品川", mode: "normal" })}`,
  );
  await expect(
    page.getByRole("radio", { name: "小児", exact: true }),
  ).toBeHidden();
  await page.getByText("詳細オプション", { exact: true }).click();
  const result = page.getByRole("heading", { name: "計算結果", exact: true });
  await expect(result).toBeVisible();
  const amount = page.getByText(/^¥[\d,]+$/, { exact: true });
  // 東京→品川（東海道在来線）6.8km。fare/east.goの7〜10km=210円、
  // fare/east_test.goの幹線10kmケースと同じ運賃帯。新幹線の特定運賃170円とは別。
  await expect(amount).toHaveText("¥210");
  await page.getByLabel("割引", { exact: true }).press("Enter");
  await page.getByRole("option", { name: "学割", exact: true }).click();
  await expect(result).toHaveCount(0);
  await page.getByRole("radio", { name: "小児", exact: true }).click();
  await expect(page.getByLabel("割引", { exact: true })).toHaveValue(
    "割引なし",
  );
  await page.getByLabel("割引", { exact: true }).press("Enter");
  await expect(
    page.getByRole("option", { name: "学割", exact: true }),
  ).toHaveAttribute("aria-disabled", "true");
  await page.getByLabel("割引", { exact: true }).press("Escape");
  await page
    .getByRole("button", { name: "運賃計算をする", exact: true })
    .click();
  await expect(result).toBeVisible();
  await expect(amount).toHaveText("¥100");
  await page.getByLabel("割引", { exact: true }).press("Enter");
  await page.getByRole("option", { name: "東優4割", exact: true }).click();
  await expect(result).toHaveCount(0);
  await page
    .getByRole("button", { name: "運賃計算をする", exact: true })
    .click();
  await expect(result).toBeVisible();
  await expect(amount).toHaveText("¥60");
  await expect(page.getByText("[東優4割53]", { exact: true })).toBeVisible();
  const url = new URL(page.url());
  expect(url.searchParams.get("passengerType")).toBe("child");
  expect(url.searchParams.get("discountId")).toBe("east40");
  await page.reload();
  await expect(
    page.getByRole("radio", { name: "小児", exact: true }),
  ).toBeHidden();
  await page.getByText("詳細オプション", { exact: true }).click();
  await expect(
    page.getByRole("radio", { name: "小児", exact: true }),
  ).toBeChecked();
  await expect(page.getByLabel("割引", { exact: true })).toHaveValue("東優4割");
  await expect(result).toBeVisible();
  await expect(amount).toHaveText("¥60");
  await expect(page.getByText("[東優4割53]", { exact: true })).toBeVisible();
});

test("不適用の学割は通常運賃、駅間分割・定期券には選択欄を出さない", async ({
  page,
}) => {
  await page.goto(
    `/fare/ticket?${new URLSearchParams({ route: "東京[東海道]品川", discountId: "student" })}`,
  );
  await expect(
    page.getByRole("radio", { name: "小児", exact: true }),
  ).toBeHidden();
  await page.getByText("詳細オプション", { exact: true }).click();
  await expect(
    page.getByRole("heading", { name: "計算結果", exact: true }),
  ).toBeVisible();
  const amount = page.getByText(/^¥[\d,]+$/, { exact: true });
  await expect(amount).toBeVisible();
  await expect(page.getByText("[学割]", { exact: true })).toHaveCount(0);
  const normal = await amount.textContent();
  await page.getByLabel("割引", { exact: true }).press("Enter");
  await page.getByRole("option", { name: "割引なし", exact: true }).click();
  await page
    .getByRole("button", { name: "運賃計算をする", exact: true })
    .click();
  await expect(
    page.getByRole("heading", { name: "計算結果", exact: true }),
  ).toBeVisible();
  await expect(amount).toHaveText(normal!);
  for (const path of [
    "/split/route/pass",
    "/fare/pass",
    "/split/auto/ticket",
  ]) {
    await page.goto(`${path}?passengerType=child&discountId=east40`);
    await expect(page.getByLabel("割引", { exact: true })).toHaveCount(0);
  }
});

test("URLの未知値・小児不可割引は既定値へ正規化する", async ({ page }) => {
  await page.goto("/fare/ticket?passengerType=unknown&discountId=unknown");
  await expect(
    page.getByRole("radio", { name: "小児", exact: true }),
  ).toBeHidden();
  await page.getByText("詳細オプション", { exact: true }).click();
  await expect(
    page.getByRole("radio", { name: "大人", exact: true }),
  ).toBeChecked();
  await expect(page.getByLabel("割引", { exact: true })).toHaveValue(
    "割引なし",
  );
  await page.goto("/fare/ticket?passengerType=child&discountId=student");
  await expect(
    page.getByRole("radio", { name: "小児", exact: true }),
  ).toBeHidden();
  await page.getByText("詳細オプション", { exact: true }).click();
  await expect(
    page.getByRole("radio", { name: "小児", exact: true }),
  ).toBeChecked();
  await expect(page.getByLabel("割引", { exact: true })).toHaveValue(
    "割引なし",
  );
});

test("名古屋から新大阪の新幹線は通常モードで海優を適用する", async ({
  page,
}) => {
  await page.goto(
    `/fare/ticket?${new URLSearchParams({ route: "名古屋[新幹線]新大阪", mode: "normal", discountId: "central20" })}`,
  );
  await expect(
    page.getByRole("heading", { name: "計算結果", exact: true }),
  ).toBeVisible();
  await expect(page.getByText("[海優2割76]", { exact: true })).toBeVisible();
  const amount = page.getByText(/^¥[\d,]+$/, { exact: true });
  const discounted = Number(
    (await amount.textContent())!.replace(/[^\d]/g, ""),
  );
  await page.getByText("詳細オプション", { exact: true }).click();
  await page.getByLabel("割引", { exact: true }).press("Enter");
  await page.getByRole("option", { name: "割引なし", exact: true }).click();
  await page
    .getByRole("button", { name: "運賃計算をする", exact: true })
    .click();
  await expect(
    page.getByRole("heading", { name: "計算結果", exact: true }),
  ).toBeVisible();
  const adult = Number((await amount.textContent())!.replace(/[^\d]/g, ""));
  expect(discounted).toBe(Math.floor((adult * 80) / 1000) * 10);
});

test("最安で100キロを超える学割乗車券を採用し、金額と距離表を更新する", async ({
  page,
}) => {
  await page.goto(
    `/fare/ticket?${new URLSearchParams({ route: "新横浜[新幹線]熱海[東海道]沼津", mode: "normal", discountId: "student" })}`,
  );
  const amount = page.getByText(/^¥[\d,]+$/, { exact: true });
  await expect(amount).toHaveText("¥1,690");
  await expect(page.getByText("[学割]", { exact: true })).toHaveCount(0);
  await page.getByRole("radio", { name: /^最安 / }).check();
  await page
    .getByRole("button", { name: "運賃計算をする", exact: true })
    .click();
  await expect(amount).toHaveText("¥1,580");
  await expect(page.getByText("[学割]", { exact: true })).toBeVisible();
  await expect(page.getByText("片浜", { exact: true })).toBeVisible();
  const input = page.getByRole("table", {
    name: "入力経路の営業キロ・換算キロ（km）",
  });
  const corrected = page.getByRole("table", {
    name: "計算結果の営業キロ・換算キロ（km）",
  });
  await expect(
    input
      .getByRole("row")
      .filter({ hasText: "営業キロ" })
      .getByRole("cell")
      .last(),
  ).toHaveText("97.4");
  await expect(
    corrected
      .getByRole("row")
      .filter({ hasText: "営業キロ" })
      .getByRole("cell")
      .last(),
  ).toHaveText("101.5");
});

test("単駅指定は発着別に計算・URL復元でき、解除時にパラメータを削除する", async ({
  page,
}) => {
  await page.goto(
    `/fare/ticket?${new URLSearchParams({ route: "東京[新幹線]名古屋", departureSingleStation: "true", arrivalSingleStation: "true" })}`,
  );
  const result = page.getByRole("heading", { name: "計算結果", exact: true });
  await expect(result).toBeVisible();
  await page.getByText("詳細オプション", { exact: true }).click();
  const departure = page.getByRole("checkbox", {
    name: "乗車駅単駅指定",
    exact: true,
  });
  const arrival = page.getByRole("checkbox", {
    name: "降車駅単駅指定",
    exact: true,
  });
  await expect(departure).toBeChecked();
  await expect(arrival).toBeChecked();
  await departure.uncheck();
  await expect(result).toHaveCount(0);
  expect(new URL(page.url()).searchParams.has("departureSingleStation")).toBe(
    false,
  );
  expect(new URL(page.url()).searchParams.get("arrivalSingleStation")).toBe(
    "true",
  );
  await page
    .getByRole("button", { name: "運賃計算をする", exact: true })
    .click();
  await expect(result).toBeVisible();
  await expect(page.getByText("東京都区内", { exact: true })).toBeVisible();
  await expect(page.getByText("名古屋市内", { exact: true })).toHaveCount(0);
  await page.reload();
  await expect(result).toBeVisible();
  await page.getByText("詳細オプション", { exact: true }).click();
  await expect(departure).not.toBeChecked();
  await expect(arrival).toBeChecked();
  await arrival.uncheck();
  expect(new URL(page.url()).searchParams.has("arrivalSingleStation")).toBe(
    false,
  );
  await page
    .getByRole("button", { name: "運賃計算をする", exact: true })
    .click();
  await expect(result).toBeVisible();
  await expect(page.getByText("名古屋市内", { exact: true })).toBeVisible();
  const restoredUrl = page.url();
  await page.goto(
    `${restoredUrl}&departureSingleStation=true&arrivalSingleStation=true`,
  );
  await expect(result).toBeVisible();
  await page.goBack();
  await expect(result).toBeVisible();
  await page.getByText("詳細オプション", { exact: true }).click();
  await expect(departure).not.toBeChecked();
  await expect(arrival).not.toBeChecked();
  for (const path of ["/fare/pass", "/split/route/ticket"]) {
    await page.goto(
      `${path}?departureSingleStation=true&arrivalSingleStation=true`,
    );
    await expect(departure).toHaveCount(0);
    await expect(arrival).toHaveCount(0);
  }
});

test("経路分割の小児・割引をWASMへ渡し、変更時に結果を消してURLから復元する", async ({
  page,
}) => {
  await page.goto(
    `/split/route/ticket?${new URLSearchParams({ route: "東京[東海道]品川", mode: "normal" })}`,
  );
  const result = page.getByRole("heading", { name: "計算結果", exact: true });
  await expect(result).toBeVisible();
  const before = page.locator("section").filter({
    has: page.getByRole("heading", { name: "分割前の乗車券", exact: true }),
  });
  const best = page.locator("section").filter({
    has: page.getByRole("heading", { name: "最安分割運賃", exact: true }),
  });
  await expect(before.getByText("¥210", { exact: true })).toBeVisible();
  await expect(page.getByText("[東優4割53]", { exact: true })).toHaveCount(0);
  await page.getByText("詳細オプション", { exact: true }).click();
  await page.getByRole("radio", { name: "小児", exact: true }).check();
  await expect(result).toHaveCount(0);
  await page.getByLabel("割引", { exact: true }).press("Enter");
  await expect(
    page.getByRole("option", { name: "学割", exact: true }),
  ).toHaveAttribute("aria-disabled", "true");
  await page.getByRole("option", { name: "東優4割", exact: true }).click();
  await page.getByRole("button", { name: "乗車券を計算", exact: true }).click();
  await expect(result).toBeVisible();
  await expect(before.getByText("¥60", { exact: true })).toBeVisible();
  await expect(best.getByText("¥60", { exact: true })).toBeVisible();
  await expect(before.getByText("[東優4割53]", { exact: true })).toBeVisible();
  await expect(page.getByText("[東優4割53]", { exact: true })).toHaveCount(2);
  expect(new URL(page.url()).searchParams.get("passengerType")).toBe("child");
  expect(new URL(page.url()).searchParams.get("discountId")).toBe("east40");
  await page.reload();
  await expect(result).toBeVisible();
  await page.getByText("詳細オプション", { exact: true }).click();
  await expect(
    page.getByRole("radio", { name: "小児", exact: true }),
  ).toBeChecked();
  await expect(page.getByLabel("割引", { exact: true })).toHaveValue("東優4割");
  await expect(before.getByText("¥60", { exact: true })).toBeVisible();
  await expect(best.getByText("¥60", { exact: true })).toBeVisible();
});

for (const [path, buttonLabel] of [
  ["/fare/ticket", "運賃計算をする"],
  ["/split/route/ticket", "乗車券を計算"],
]) {
  test(`身障と会社線の組み合わせを選択順にかかわらず計算前に拒否する ${path}`, async ({
    page,
  }) => {
    await page.addInitScript(() => {
      Worker.prototype.postMessage = new Proxy(Worker.prototype.postMessage, {
        apply(target, worker, args) {
          if (
            ["calculateRouteTicket", "calculateRouteSplitTicket"].includes(
              args[0]?.type,
            )
          )
            performance.mark("ticket-request");
          return Reflect.apply(target, worker, args);
        },
      });
    });
    const requestCount = () =>
      page.evaluate(
        () => performance.getEntriesByName("ticket-request").length,
      );
    const params = new URLSearchParams({
      route: "姫川[大糸線]糸魚川[トキめき]上越妙高",
      discountId: "disability",
    });
    await page.goto(`${path}?${params}`);
    const error = page.getByText(
      "会社線を含む経路の身体障害者割引には対応していません。",
    );
    const submit = page.getByRole("button", { name: buttonLabel, exact: true });
    const select = async (label: string, name: string) => {
      await page.getByLabel(label, { exact: true }).last().press("Enter");
      await page.getByRole("option", { name, exact: true }).click();
    };
    await expect(error).toBeVisible();
    await expect(submit).toBeDisabled();
    await page.getByText("詳細オプション", { exact: true }).click();
    await select("割引", "割引なし");
    await expect(error).toHaveCount(0);
    await expect(submit).toBeEnabled();
    await select("割引", "身障（単独）");
    await expect(error).toBeVisible();
    await expect(submit).toBeDisabled();

    // 同じ発着駅のまま、JRと会社線を切り替える。
    await select("経由路線", "北陸新幹線");
    await expect(error).toHaveCount(0);
    await expect(submit).toBeEnabled();
    await select("経由路線", "トキめき");
    await expect(error).toBeVisible();
    await expect(submit).toBeDisabled();
    expect(await requestCount()).toBe(0);

    await select("経由路線", "北陸新幹線");
    await submit.click();
    await expect(
      page.getByRole("heading", { name: "計算結果", exact: true }),
    ).toBeVisible();
    expect(await requestCount()).toBe(1);
  });
}

test("青い森鉄道の学割は適用先に応じた券面表示になる", async ({ page }) => {
  for (const [route, label] of [
    ["目時[青い森鉄道]青森", "[社学割]"],
    ["目時[青い森鉄道]青森[奥羽]秋田", "[鉄社学割]"],
  ]) {
    await page.goto(
      `/fare/ticket?${new URLSearchParams({ route, mode: "normal", discountId: "student" })}`,
    );
    await expect(page.getByText(label, { exact: true })).toBeVisible();
  }
});

test("小倉で折り返し博多で地下鉄に乗り継ぐ経路の運賃を表示する", async ({
  page,
}) => {
  const params = new URLSearchParams({
    route: "南小倉[日豊]小倉[新幹線]博多[地下鉄空港]姪浜[筑肥線]下山門",
    mode: "normal",
  });
  await page.goto(`/fare/ticket?${params}`);
  await expect(page.getByText("¥1,690", { exact: true })).toBeVisible();
  await page.goto(`/split/route/ticket?${params}`);
  await expect(page.getByText("最安分割運賃", { exact: true })).toBeVisible();
  const before = page.locator("section").filter({
    has: page.getByRole("heading", { name: "分割前の乗車券", exact: true }),
  });
  await expect(before.getByText("¥1,690", { exact: true })).toBeVisible();
});

test("しなの鉄道と北しなの線を通算した運賃を表示する", async ({ page }) => {
  const params = new URLSearchParams({
    route: "小諸[しなの鉄道]篠ノ井[長野支線]長野[北しなの]豊野",
    mode: "normal",
  });
  await page.goto(`/fare/ticket?${params}`);
  await expect(page.getByText("¥1,410", { exact: true })).toBeVisible();
});

test("北千住〜綾瀬の単独指定はエラー、千代田線からの綾瀬発着は運賃を表示する", async ({
  page,
}) => {
  const openRoute = (route: string) =>
    page.goto(`/fare/ticket?${new URLSearchParams({ route, mode: "normal" })}`);
  await openRoute("北千住[常磐線]綾瀬");
  await expect(page.getByText(/再考：要求区間誤り/)).toBeVisible();
  const metro = "西日暮里[メトロ千代]北千住[常磐線]綾瀬";
  await openRoute(metro);
  await expect(page.getByText("¥210", { exact: true })).toBeVisible();
  await openRoute("田端[京浜東北線]" + metro);
  await expect(page.getByText("¥340", { exact: true })).toBeVisible();
  await expect(page.getByText(/西日暮里・千代田線/)).toBeVisible();
});

test("綾瀬から北千住への迂回は補正禁止のときだけ経路どおりの運賃を表示する", async ({
  page,
}) => {
  const route =
    "綾瀬[常磐線]新松戸[武蔵野]西船橋[総武]東京[東北]日暮里[常磐線]北千住";
  const params = new URLSearchParams({ route });
  await page.goto(`/fare/ticket?${params}`);
  await expect(page.getByText(/再考：要求区間誤り/)).toBeVisible();
  params.set("mode", "cheapest");
  await page.goto(`/fare/ticket?${params}`);
  await expect(page.getByText(/再考：要求区間誤り/)).toBeVisible();
  params.set("mode", "uncorrect");
  await page.goto(`/fare/ticket?${params}`);
  await expect(page.getByText("¥1,040", { exact: true })).toBeVisible();
});

test("最安の高崎→東京→大月で上越新幹線の経由と有効日数を保つ", async ({
  page,
}) => {
  const query = new URLSearchParams({
    route: "高崎[上越新幹線]東京[中央線]大月",
    mode: "cheapest",
    discountId: "disability",
  });
  await page.goto(`/fare/ticket?${query}`);
  await expect(page.getByText("¥1,590", { exact: true })).toBeVisible();
  await expect(
    page.getByText("経由：高崎・新幹線・東京・中央東", { exact: true }),
  ).toBeVisible();
  await expect(page.getByText("2 日間有効", { exact: true })).toBeVisible();
});
