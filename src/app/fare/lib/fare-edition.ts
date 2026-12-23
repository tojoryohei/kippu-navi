export const CURRENT_FARE_EDITION = "2026";

export const FARE_EDITIONS = [
  {
    id: "2026",
    label: "2026年3月現行版",
    passSupported: true,
  },
  {
    id: "2028",
    label: "2028年3月改定版",
    passSupported: true,
  },
] as const;

export type FareEdition = (typeof FARE_EDITIONS)[number]["id"];

export function parseFareEdition(
  value: string | null | undefined,
): FareEdition {
  if (value === "2028") return "2028";
  return CURRENT_FARE_EDITION;
}

export function fareEditionSupportsPass(edition: FareEdition): boolean {
  return (
    FARE_EDITIONS.find((item) => item.id === edition)?.passSupported ?? true
  );
}
