import { createElement } from "react";
import { renderToStaticMarkup } from "react-dom/server";
import { RiExternalLinkLine } from "react-icons/ri";

export function GET() {
  const svg = renderToStaticMarkup(
    createElement(RiExternalLinkLine, { size: 24 }),
  );
  return new Response(svg, {
    headers: { "Content-Type": "image/svg+xml" },
  });
}
