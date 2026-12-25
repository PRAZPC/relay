import { index } from "../render";
export const GET = () =>
  new Response(
    '<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">' +
      index
        .map(
          (i) => "<url><loc>https://prazpc.github.io" + i.path + "</loc></url>",
        )
        .join("") +
      "</urlset>",
  );
