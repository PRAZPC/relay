# Relay documentation

Astro generates static HTML at the project path `/relay/`. TypeScript joins Markdown guides, typed command examples, source links and search data at build time. Shiki highlights code, Lucide provides inline icons and Inter is self-hosted. Small page-specific modules render SVG and HTML diagrams. Only the playground loads the Go WebAssembly runtime.

## Local development

Use a Git checkout, Node 24 LTS or newer, npm and a complete Go 1.22+ installation. Work from this directory. On Windows the scripts also support the auto-selected Go 1.22.0 toolchain without misc/wasm by fetching its pinned, checksum-checked loader from the official Go repository.

~~~bash
npm ci
npm run dev
~~~

Open [the local site](http://127.0.0.1:4321/relay/). Use the printed port if 4321 is taken. Restart dev after editing Markdown, Go or generator scripts. No running database is required. Stop dev before previewing on the same port.

~~~bash
npm run build
npm run preview -- --host 127.0.0.1 --port 4321
~~~

Serve the contents of dist as the root of the Pages artifact. Paths already contain the base prefix. Do not add a second relay directory. A file URL cannot load the search index or WASM.

## Authoring

Add a block in the relevant `src/guides/*.md` file. Each file starts with a category. Every block starts with an @ metadata line, a one-line description and Markdown. Paths omit the base and trailing slash. An optional fourth field selects a public JS module. A fifth changes the category for subsequent blocks. Use none as the module if changing category without a lab.

~~~text
@ concepts/example | Example title | internal/engine/engine.go
A short plain-text description.
## First step
Use absolute links starting with /relay/ and ending with a slash.
~~~

Use fenced blocks with bash, go, yaml, json, http, typescript, python, dockerfile, relay or frame. Only trusted repository HTML belongs in these files. The layout generates headings, navigation, canonical URLs and source/edit links. To add a guide file also add it to the pages list in `src/render.ts`.

### Command maintenance

1. Verify the actual engine, collection and server dispatch paths. Add a typed row in `src/commands.ts`. Separate setup commands with semicolons. Store the final display reply, including nulls in arrays. Use followUps for a second request in the same session.
2. Check read classification, queueability, role gates, key routing, source file and TTL behavior. Add definitions to the argument glossary in `src/render.ts`. For a new dispatch mechanism update `scripts/validate.mjs`.
3. Add a native test or role fixture. Extend the playground only for browser-safe commands. Server-only examples require native instructions. Never put secrets in samples.
4. Rebuild. The same metadata populates the explorer, detail routes, sitemap and static search. Search loads `search.json` on first use. Ranking and keyboard handling live in `public/ui.js`.

### Diagrams and engine

`public/trace.js` resolves stages against Go declarations generated from the checkout. Update function names when Go code moves. `public/wire.js`, `aof.js`, `memory.js`, `vector.js` and `gateway.js` own the other diagrams. Pair controls with text or tables and escape user-entered content. Keep calculations in `public/math.js`.

`npm run generate` builds `wasm/main_js.go` with a compiler overlay for the two accessors in `wasm/*.txt`. They expose a snapshot and call Relay's transaction and request handlers without modifying native files. The sandbox uses an empty memory-only engine and a logical 1 MiB cap. Generated JSON, binaries, build folders and browser screenshots are ignored.

## Verification

~~~bash
npm run docs:validate
npm run native
~~~

Validation runs generation, production build, link and inventory checks, TypeScript, Biome and Node tests including the compiled Go playground. Individual checks are `npm run check`, `npm run lint`, `npm run links` and `npm test`. Build first to supply generated files. Source links are verified against local paths and declaration lines. GitHub edit links resolve publicly only after the website files reach the branch.

The native harness builds in a unique OS temporary directory and uses a loopback port. It checks standalone examples, CLI behavior, Go snippets, expiration, restart and compaction. For topology tests also run `go test -count=1 ./internal/server ./internal/engine` from the repository root. Keep default user data out of fixtures.

With the preview running at 4321, use another terminal for browser checks. The harness uses installed Chrome on Windows when available. Otherwise install Chromium first.

~~~bash
npx playwright install chromium
npm run browser
~~~

Review `screens/` for layout and theme regressions. If navigation fails, check the base path and trailing slashes. For stale WASM rebuild with a matching Go loader. If a Go cache is read-only, set GOCACHE to an absolute writable directory. A 64-bit Windows race build requires a 64-bit cgo compiler.

## GitHub Pages

The [documentation workflow](../.github/workflows/documentation.yml) checks pull requests, main/master pushes and manual runs. Ordinary runs have read-only repository permissions and never deploy. After approval, merge the site and workflow to the default branch. Select GitHub Actions as the Pages source in repository settings. Review environment protection for github-pages. Manually run Documentation on the default branch with publish enabled. Only the deployment job receives Pages and OIDC write permissions.

The expected URL is [prazpc.github.io/relay](https://prazpc.github.io/relay/). After publishing, verify a direct nested command URL, search, 404 and the playground. For a different project path update Astro configuration, generated links, public scripts, Markdown, tests, robots and sitemap together.
