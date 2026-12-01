import { test, expect } from "../support/fixtures";
import { readCalculatorQuery } from "../../src/lib/calculator-query";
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
});
