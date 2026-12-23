import { test, expect } from "../support/fixtures";
import { readCalculatorQuery } from "../../src/lib/calculator-query";
import {
  parseRoute,
  stringifyRoute,
} from "../../src/app/fare/lib/route-parser";
import stations from "../../src/app/fare/data/stations.json" with { type: "json" };
import lines from "../../src/app/fare/data/lines.json" with { type: "json" };

test("7画面で対象のURLオプションだけを復元する", () => {
  for (const [page, route, type, mode, pricing, single, limit] of [
    ["fare/ticket", true, "ticket", "cheapest", true, true, 0],
    ["fare/pass", true, "pass3", "cheapest", false, false, 0],
    ["split/route/ticket", true, "ticket", "cheapest", true, false, 10],
    ["split/route/pass", true, "pass3", "cheapest", false, false, 10],
    ["split/auto/ticket", false, "ticket", "normal", false, false, 10],
    ["split/auto/pass", false, "pass3", "normal", false, false, 10],
    ["split/auto/ic-pass", false, "pass3", "normal", false, false, 1],
  ] as const) {
    const url = new URL(
      "https://example.org/" +
        page +
        "?from=A&to=B&route=C&mode=cheapest&months=3&month=1&passengerType=child&discountId=disability&departureSingleStation=true&arrivalSingleStation=true&maxSplits=10&noSplitStation=X&noSplitStation=&noSplitStation=X",
    );
    expect(readCalculatorQuery(url)).toEqual({
      initialFrom: "A",
      initialTo: "B",
      initialRoute: route ? "C" : undefined,
      initialSearchType: type,
      initialCalculationMode: mode,
      initialPassengerType: pricing ? "child" : "adult",
      initialDiscountId: pricing ? "disability" : "none",
      initialDepartureSingleStation: single,
      initialArrivalSingleStation: single,
      initialFareEdition: "2026",
      initialMaxSplits: limit,
      initialNoSplitStations: limit ? ["X"] : [],
    });
  }
});

test("単一値は先頭を採用し、不明な任意設定は既定値を使う", () => {
  const read = (query: string, page = "split/route/ticket") =>
    readCalculatorQuery(new URL("https://example.org/" + page + "?" + query));
  for (const limit of ["", "-1", "11", "1.2", "01"])
    expect(read("maxSplits=" + limit + "&maxSplits=3").initialMaxSplits).toBe(
      0,
    );
  expect(read("maxSplits=1&maxSplits=2").initialMaxSplits).toBe(1);
  expect(read("months=&month=1", "fare/pass").initialSearchType).toBe("pass6");
  expect(
    read(
      "departureSingleStation=false&arrivalSingleStation=true",
      "fare/ticket",
    ),
  ).toMatchObject({
    initialDepartureSingleStation: false,
    initialArrivalSingleStation: true,
  });
  expect(read("fareEdition=2028", "fare/ticket").initialFareEdition).toBe(
    "2028",
  );
  expect(read("fareEdition=2028", "fare/pass").initialFareEdition).toBe("2028");
  expect(read("fareEdition=2028").initialFareEdition).toBe("2026");
});

test("経路の括弧と区間数を検証し、未選択・未知の路線を復元する", () => {
  for (const route of ["東京[東海道", "東京]品川", "東京[[東海道]]品川"])
    expect(parseRoute(route, stations, lines)?.error).toContain("区間");
  for (const count of [3000, 3001]) {
    const parsed = parseRoute("A" + "[L]B".repeat(count), [], []);
    if (count === 3000) expect(parsed?.segments.length).toBe(count);
    else expect(parsed?.error).toContain("3000");
  }
  for (const route of ["東京[]品川", "東京[未知]品川"]) {
    const parsed = parseRoute(route, stations, lines)!;
    expect(stringifyRoute(parsed.startStation, parsed.segments)).toBe(route);
  }
});

test("不正な経路は項目を示して計算を止め、未知の発着駅も訂正できる", async ({
  page,
}) => {
  for (const [route, error] of [
    ["京橋[片町線]京橋", "路線の前後で同じ駅は選択できません"],
    ["大阪[阪和]東京", "選択された路線にこの駅は存在しません"],
    ["京橋[片町線]未知の駅", "該当する駅が存在しません"],
    ["京橋[片町線", "第1区間の路線名の括弧が閉じていません。"],
  ]) {
    await page.goto(
      "/fare/ticket?" +
        new URLSearchParams({ route, from: "東京", to: "品川" }),
    );
    await expect(page.getByText(error, { exact: true })).toBeVisible();
    await expect(
      page.getByRole("button", { name: "運賃計算をする" }),
    ).toBeDisabled();
    if (route === "大阪[阪和]東京") {
      await page.locator(".line-select-control").click();
      await page.getByRole("option", { name: "東海道", exact: true }).click();
      await expect(page.getByRole("combobox").last()).toHaveValue("東京");
      await expect(page.getByText(error, { exact: true })).toHaveCount(0);
      await expect(
        page.getByRole("button", { name: "運賃計算をする" }),
      ).toBeEnabled();
    }
  }
  await page.goto("/fare/ticket?from=未知の乗車駅&to=未知の降車駅");
  await expect(page.getByRole("combobox").first()).toHaveValue("未知の乗車駅");
  await expect(page.getByRole("combobox").last()).toHaveValue("未知の降車駅");
  await expect(
    page.getByText("該当する駅が存在しません", { exact: true }),
  ).toHaveCount(2);
});
