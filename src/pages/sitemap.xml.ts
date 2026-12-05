import type { APIRoute } from "astro";
import { articles } from "@/data/articles";
import { catalogLines, lineHref } from "@/lib/data-catalog";

export const GET: APIRoute = ({ site }) => {
  const paths = [
    "/",
    "/fare/ticket",
    "/fare/pass",
    "/split/auto/ticket",
    "/split/auto/pass",
    "/split/auto/ic-pass",
    "/split/route/ticket",
    "/split/route/pass",
    "/logic",
    "/guide",
    "/changelog",
    "/about",
    "/privacy",
    "/contact",
    "/developers/api",
    "/articles",
    ...articles.map(({ slug }) => `/articles/${slug}`),
    "/data",
    "/data/lines",
    ...catalogLines.map(lineHref),
    "/data/fares",
    "/data/guide",
  ];
  const urls = paths.map(
    (path) =>
      `<url><loc>${new URL(path, site).href.replaceAll("&", "&amp;")}</loc></url>`,
  );
  return new Response(
    `<?xml version="1.0" encoding="UTF-8"?>\n<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">\n${urls.join("\n")}\n</urlset>`,
    { headers: { "Content-Type": "application/xml; charset=utf-8" } },
  );
};
