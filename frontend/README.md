# OwnFrame website

The homepage introduces the native Go framework and embeds the playable public WebAssembly demo beside its source. A separate link opens the demo on its own. It then shows desktop and Android examples, explains the engine, and links historical measurements to their methodology. The Gopher mascot and yellow GitHub star remain part of the design.

## Run locally

Use Node.js 22.13 or newer.

```sh
cd frontend
npm ci --ignore-scripts
npm run build:demo
npm run dev
```

Open the `/ownframe/` address Vite prints. The site supports dark and light themes and remembers your choice. All pages use the same page width. On narrow screens, the header has a collapsible menu and the demo preview appears before expandable source code. The header stays visible while you scroll.

## Edit the site

- `src/Home.jsx` contains the homepage copy, code sample, and demo cards.
- `src/starter.js` loads Hello World from `ownframe-examples/frontend/hello/`, Split with friends from `ownframe-examples/frontend/budget/`, and Builder basics from `ownframe-examples/frontend/builder/`. The start section has an HTML template / Builder toggle. In template mode, its Live demo tab embeds the WASM app, followed by `main.go`, `template.html`, and `style.css` source tabs. Builder mode shows Hello World from `ownframe-examples/frontend/hello-builder/main.go` and Builder basics from `ownframe-examples/frontend/builder-mount/main.go`. Split with friends stays a template.
- `src/Documentation.jsx` renders the example and comparison pages and handles documentation navigation.
- `src/showcase.js` defines the website's Example apps content and media dimensions.
- `src/content.js` groups the example and comparison Markdown documents and resolves their links and images.
- `src/main.jsx` contains the shared header, footer, mobile menu, and route selection.
- `src/Team.jsx` introduces the human maintainer and lists AI tools separately.
- `public/demo/` holds the standalone Launch board WASM demo and its dark and light preview images. The homepage embeds this page at the full width of its demo pane and keeps a separate standalone link.
- `public/demos/hello/`, `public/demos/expense-tracker/`, and `public/demos/builder/` hold the starter WASM demos. `build:demo` rebuilds them from the same files displayed in the tabs.
- `src/style.css` styles the homepage and documentation for desktop and mobile.

The docs section shows About, Examples, and Comparisons. The About page is sourced from `../documentation/why-ownframe.md`. Guides use one page scroll. Scrollbar rails are hidden, while wheel, touch, and keyboard scrolling remain available.

Example and comparison pages come from `../documentation/compare-*.md` and `../readme.md`. The website's Example apps page uses `src/showcase.js`; `../showcase.md` remains a separate repository document and does not set the website media sizes. Relative guide links stay on the site; source links open GitHub. Existing `#docs/<slug>/<heading>` links for examples and comparisons still work.

Keep the engine roles clear in the copy. Blinkless parses HTML, applies CSS, and calculates layout. OwnFrame renders its display list and connects the page to Ebitengine's window and input loop. This is an app UI engine with a supported HTML and CSS subset. It does not run website JavaScript.

## Check and build

```sh
npm test
npm run lint
npm run build
npm run check:site
```

`npm test` checks comparison display and the GitHub star cache. `npm run lint` runs ESLint 10 over the source with the flat config in `eslint.config.js`. `check:site` opens the production build in headless Chrome and checks desktop and mobile layouts, both themes, documentation navigation, and image loading. It requires `google-chrome` on PATH, or `CHROME_PATH` pointing to a Chromium executable. Screenshots go to the repository's ignored `temp/frontend-check/` folder. The check also verifies the mobile menu, expandable source, screenshot framing, links to the standalone demo, and mouse interaction in the embedded demo at desktop and phone widths.

After changing the example sources, rebuild the WASM demos. If the Launch board or Spotify preview changed, refresh its captured images too:

```sh
npm run build:demo
npm run capture:demo
npm run build
npm run check:site
```

`capture:demo` opens the public demo in Chrome, exercises theme switching, task completion, and filtering, and saves both preview images under `public/demo/`. It also captures a still Spotify gallery image under `public/demos/`, so the homepage gallery does not autoplay. It uses the same Chrome prerequisites as `check:site`. Review the captured images before publishing.

The repository's `make lint` runs this same `npm run lint` after the Go linters, so one command covers the Go code and the website. There is no separate make target for the frontend.

`eslint-plugin-react` still declares a peer range that stops at ESLint 9, and its version detection calls an API ESLint 10 removed. The `overrides` entry in `package.json` resolves the peer range to the installed ESLint, and `settings.react.version` in the config skips that detection. Two rules are off on purpose: `react/prop-types`, because the site has no PropTypes layer, and `react-hooks/set-state-in-effect`, because the site does not run the React Compiler and two effects reset state on purpose.

Reverify after any `npm install` or ESLint bump: `npm ls eslint` must resolve to one ESLint 10, `npm run lint` must pass, and no major version may move. The override stays invisible in `package-lock.json` (lockfileVersion 3 records no top-level overrides key), so re-check `package.json` itself. Remove the workaround only when `eslint-plugin-react` declares ESLint 10 support.

`build:demo` builds Launch board, Hello World, Split with friends, Builder basics, Workspace Inspector, UI Builder, Telegram, Spotify Player, and Wispr Flow. Spotify's demo ships as `ownframe.wasm.gz` because it includes bundled audio. The loader uses HTTP gzip decoding when available and `DecompressionStream` otherwise.

`npm run build` generates the site and all nine demos in `frontend/dist/`. `npm run preview` serves that output. Commit changes to the sources and preview images under `frontend/`.

## Publish to GitHub Pages

The [GitHub Pages workflow](../.github/workflows/pages.yml) builds, checks, and deploys the site on pushes to `master`. From the **Actions** tab, run **GitHub Pages** on `master` to redeploy on demand.

For the first deployment, land the workflow and build changes while `master:/docs` still contains the existing demos. Set **Source** to **GitHub Actions** in **Settings → Pages**, run the workflow, and verify the live demos. Remove the tracked payloads from `master` after that check passes.

The default asset base is `/ownframe/`. For a domain hosted at its root, use `npm run build -- --base=/`.

Repository links default to `chinmay-sawant/ownframe`. `VITE_GITHUB_REPOSITORY` overrides that path. The optional GitHub star count uses the stable repository ID, caches successful responses for six hours, and backs off after failures. It retains the previous count when GitHub is unavailable.

Run the examples locally from the repository root with `go run ./frontend`, `go run ./frontend/hello`, `go run ./frontend/budget`, or `go run ./frontend/builder`. Each directory contains the Go source and its HTML and CSS.

## Example sources

The example readmes, starter sources and WebAssembly demos come from the separate [ownframe-examples](https://github.com/chinmay-sawant/ownframe-examples) repository. `scripts/examples-dir.mjs` finds it in this order: `OWNFRAME_EXAMPLES_DIR`, a sibling `../ownframe-examples` checkout, then a shallow clone into `frontend/.examples` at the ref in `examples-ref.txt` (`master` by default; pin a tag or commit there for a reproducible site). `vite.config.js` exposes it as the `@examples` alias, and `build-demo.mjs` builds each demo through a throwaway `go.work` that joins this checkout of the library with the examples, so the site always shows the current library.
