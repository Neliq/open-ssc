# Todo — Wails 3 + Next.js + shadcn/ui

A small desktop todo app:

- **Backend:** Go 1.27 + Wails v3.1 (`todoservice.go`). Todos are kept in memory
  and saved as JSON to `$XDG_CONFIG_HOME/wails-todo/todos.json`
  (`~/.config/...` on Linux, the platform equivalent elsewhere).
- **Frontend:** Next.js 16 (App Router, static export) + Tailwind 4 + shadcn/ui
  (`frontend/`). The Go methods are called through bindings that Wails generates
  into `frontend/bindings/`.

## Requirements

- Go 1.27+
- `wails3` CLI: `go install github.com/wailsapp/wails/v3/cmd/wails3@latest`
- [bun](https://bun.sh) (the Taskfile defaults to it; override with `PACKAGE_MANAGER=npm`)
- Linux: GTK4 + WebKitGTK 6 (`wails3 doctor` checks this)

## Commands

```bash
wails3 dev      # hot reload: Next dev server + Go rebuild on change
wails3 build    # production binary in bin/todo
go test .       # backend tests
```

## How it fits together

- `next.config.ts` sets `output: "export"` and `distDir: "dist"`, so `next build`
  writes plain HTML/JS/CSS into `frontend/dist`, which `main.go` embeds.
- Bindings are generated as JavaScript with JSDoc types (not `-ts`), because
  Turbopack does not resolve the `.js` import specifiers that the TS bindings use.
  `allowJs` in `tsconfig.json` still gives full typing. Import them as
  `@bindings/todo`.
- `src/app/page.tsx` loads the app with `next/dynamic` and `ssr: false`, so the
  Wails runtime is never imported during the static prerender.
- In `wails3 dev` the page is served from `wails://localhost:<port>`. Next's dev
  client then opens its hot-reload socket as `wss://`, which the plain-HTTP dev
  server can't answer, and the page stays blank. A dev-only script in
  `src/app/layout.tsx` rewrites that socket to `ws://`.
