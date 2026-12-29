## commands

- `pnpm dev`: run the app with HMR. the page also opens in a browser at the printed address, with working bindings.
- `pnpm check`: lint, format check, typecheck, and tests, for Go and TypeScript.
- `pnpm test:e2e`: build, then drive the real app on a scratch volume. run after changes to upgrades, pulls, packages, optimizations, bindings, or the renderer.
- `pnpm generate`: write `src/renderer/client/mygo.ts` from the services bound in `main.go`. run after changing an exported method or type.
- `go tool mygo-automation`: evaluate, click, and take screenshots in the app that `pnpm dev` runs.
- `pnpm build`: typecheck, then build a signed `dist/darwin-arm64/eggy.app`.
- `pnpm dlx shadcn-svelte@latest add <component>`: vendor shadcn-svelte components into `src/renderer/primitives/ui` (directory is excluded from lint and format).

## boundaries

- treat `refs/` as read-only reference material; do not edit or import from that directory.
- remove obsolete paths directly. do not add backward-compatibility layers, fallbacks, migrations, or mention the removal in docs unless requested.
- keep public pull requests, commits, generated files, and documentation free of private names, internal context, customer-derived data, and ai attribution.

## ui

- apply tight grids. follow `ui guideline` file in paper, but prioritize spacing and font size below.
- spacing and padding: 2/4/6/8/10/12/14/16/20/24/32; font size: 11/13/14/15px.
- vertical scroll containers: `my-2` to clear rounded corners. reduce padding to preserve edge spacing.
- custom scroll containers: attach `verticalScrollbar` and pad the right by `pr-scrollbar`. `Page` and `Section` handle both.
- use shadcn-svelte first. write custom markup and styles only when no component fits.
- override primitive styles via `class` only on explicit request.
