import { readCalculatorQuery } from "@/lib/calculator-query";
import CalculatorHydration from "@/components/calculator-hydration";
import Form from "@/app/fare/components/form";
import CalculatorErrorBoundary from "@/components/calculator-error-boundary";
import { useCalculatorLocation } from "@/lib/calculator-location";

export default function FormWithSearchParams({
  pathname,
}: {
  pathname: string;
}) {
  const location = useCalculatorLocation();
  const url = new URL(location ?? pathname, "https://kippu-navi.com");
  const isRouteSplit = pathname.startsWith("/split/route/");
  if (
    isRouteSplit
      ? !["/split/route/ticket", "/split/route/pass"].includes(url.pathname)
      : !url.pathname.startsWith("/fare/")
  )
    return null;
  if (url.pathname.split("/")[1] !== pathname.split("/")[1]) return null;
  const activePathname = url.pathname;
  const query = readCalculatorQuery(url);
  return (
    <CalculatorErrorBoundary key={location}>
      <CalculatorHydration hydrated={location !== null}>
        <Form
          {...query}
          isPreview={location === null}
          pathname={activePathname}
        />
      </CalculatorHydration>
    </CalculatorErrorBoundary>
  );
}
