import { parseFareEdition } from "@/app/fare/lib/fare-edition";
import { normalizeTicketPricing } from "@/app/fare/lib/ticket-pricing";
import type { SearchType, CalculationMode } from "@/app/types";

export function readCalculatorQuery(url: URL) {
  const p = url.searchParams;
  const page = url.pathname;
  const auto = page.startsWith("/split/auto/");
  const split = page.startsWith("/split/");
  const ticket = page.endsWith("/ticket");
  const months = p.get("months") ?? p.get("month");
  const searchType: SearchType = ticket
    ? "ticket"
    : months === "1"
      ? "pass1"
      : months === "3"
        ? "pass3"
        : "pass6";
  const mode = auto ? null : p.get("mode");
  const calculationMode: CalculationMode =
    mode === "cheapest" || mode === "uncorrect" ? mode : "normal";
  const pricing = normalizeTicketPricing(
    ticket && !auto ? p.get("passengerType") : null,
    ticket && !auto ? p.get("discountId") : null,
  );
  const limit = p.get("maxSplits") ?? "";
  return {
    initialFrom: p.get("from") || undefined,
    initialTo: p.get("to") || undefined,
    initialRoute: auto ? undefined : p.get("route") || undefined,
    initialSearchType: searchType,
    initialCalculationMode: calculationMode,
    initialPassengerType: pricing.passengerType,
    initialDiscountId: pricing.discountId,
    initialDepartureSingleStation:
      page === "/fare/ticket" && p.get("departureSingleStation") === "true",
    initialArrivalSingleStation:
      page === "/fare/ticket" && p.get("arrivalSingleStation") === "true",
    initialFareEdition:
      page === "/fare/ticket" || page === "/fare/pass"
        ? parseFareEdition(p.get("fareEdition"))
        : parseFareEdition(null),
    initialMaxSplits: page.endsWith("/ic-pass")
      ? 1
      : split && /^(?:[0-9]|10)$/.test(limit)
        ? Number(limit)
        : 0,
    initialNoSplitStations: split
      ? [...new Set(p.getAll("noSplitStation").filter(Boolean))]
      : [],
  };
}
