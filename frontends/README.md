# Frontends

Each frontend is an independent npm workspace under this directory. It owns
its HTML entry point, source, tooling configuration, and package scripts.
Shared frontend dependencies can be added as another workspace later without
coupling application builds.

The learner-facing application lives in `learn`. It is the default frontend:

```sh
npm run dev
npm run build:learn
npm run serve:learn
```

It talks to `aris-study serve`; the Vite development server proxies backend
routes to `http://127.0.0.1:8080` by default. Set `ARIS_STUDY_API` when the
backend is elsewhere. The Go server can also serve `frontends/learn` directly,
so no frontend build is required for a local end-to-end run.

Run `go run ./cmd/aris.study dev-serve --debug-ui --auth-config /secure/path/auth.json`
from the repository root to start Vite and the backend together. Vite
hot-reloads frontend edits, while the
supervisor recompiles and restarts the backend after Go source, module-file, or
course graph JSON changes. Normal `serve` flags are accepted by `dev-serve` and
forwarded; a custom `--courses` directory is watched as well. The graph viewer
runs at `http://127.0.0.1:5174`, and course pages link into the selected graph
with an explicit link back to the same learner course. `serve --debug-ui`
provides the same graph-viewer integration without running the learner Vite
server.

Learner-facing content and tutor messages are rendered as sanitized Markdown
with KaTeX math. Inline equations use `$...$`, display equations use `$$...$$`
on separate lines, and code uses normal inline or fenced Markdown syntax. The
Go server exposes the required installed packages through constrained
`/vendor/<package>/` routes; Vite proxies those routes during development and
preview.

The graph viewer lives in `view-graph`:

```sh
npm run dev:view-graph
npm run build:view-graph
npm run serve:view-graph
```

Its toolbar search indexes every nested field on nodes and edges. Results show
a surrounding text fragment; choosing one selects, centers, and opens that
entity just like clicking it in the graph.

Run `npm run build` to build every frontend workspace. To add an app, create a
new directory with its own `package.json`, then expose a conveniently named
root script when developers need to run it directly.

The graph viewer's Vite plugin intentionally serves repository files from
`/files`; its repository root is derived from the config location, so the
behavior is independent of the shell's current directory.
