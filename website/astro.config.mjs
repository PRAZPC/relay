import { defineConfig } from "astro/config";
export default defineConfig({
  site: "https://prazpc.github.io",
  base: "/relay",
  trailingSlash: "always",
  devToolbar: { enabled: false },
});
