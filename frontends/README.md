# Frontends

Each frontend is an independent npm workspace under this directory. It owns
its HTML entry point, source, TypeScript configuration, Vite configuration,
and package scripts. Shared frontend dependencies can be added as another
workspace later without coupling application builds.

The graph viewer lives in `view-graph`:

```sh
npm run dev:view-graph
npm run build:view-graph
npm run serve:view-graph
```

Run `npm run build` to build every frontend workspace. To add an app, create a
new directory with its own `package.json`, then expose a conveniently named
root script when developers need to run it directly.

The graph viewer's Vite plugin intentionally serves repository files from
`/files`; its repository root is derived from the config location, so the
behavior is independent of the shell's current directory.
