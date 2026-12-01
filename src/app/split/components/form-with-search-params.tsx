import { readCalculatorQuery } from "@/lib/calculator-query";
import CalculatorHydration from "@/components/calculator-hydration";
import Form from "@/app/split/components/form";
import CalculatorErrorBoundary from "@/components/calculator-error-boundary";
import { useCalculatorLocation } from "@/lib/calculator-location";

export default function FormWithSearchParams({
  pathname,
}: {
  pathname: string;
}) {
  const location = useCalculatorLocation();
  const url = new URL(location ?? pathname, "https://kippu-navi.com");
  if (url.pathname.split("/")[1] !== pathname.split("/")[1]) return null;
  if (!url.pathname.startsWith("/split/auto/")) return null;
  const activePathname = url.pathname;
  const query = readCalculatorQuery(url);
  return (
    <CalculatorErrorBoundary key={location}>
      <CalculatorHydration hydrated={location !== null}>
        <Form
          initialFrom={query.initialFrom}
          initialTo={query.initialTo}
          initialSearchType={query.initialSearchType}
          initialMaxSplits={query.initialMaxSplits}
          initialForbiddenStations={query.initialNoSplitStations}
          isPreview={location === null}
          pathname={activePathname}
        />
      </CalculatorHydration>
    </CalculatorErrorBoundary>
  );
}
