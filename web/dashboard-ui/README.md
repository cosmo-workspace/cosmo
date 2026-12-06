# cosmo-dashboard UI

The web UI of the dashboard of COSMO, built with React, MUI and Vite. It calls the API of the dashboard server
([Connect](https://connectrpc.com/), defined in [`proto/`](../../proto)). The dashboard image serves the built UI.
See the [development guide](../../docs/development/README.md) for the whole project.

## Source

| Path | Contents |
|---|---|
| `src/views/` | The pages and the components (atoms, organisms, templates, pages) |
| `src/services/` | The clients of the API |
| `src/components/` | Shared providers and components |
| `src/proto/gen/` | The API code generated from `proto/` (`make proto-generate` in the root). Do not edit it. |
| `src/__tests__/` | The tests |

## Commands

Run them in this directory.

```sh
bun install --frozen-lockfile    # install the dependencies
bun run start                    # the dev server on http://localhost:3000
bun run test --run               # the tests (Vitest); `bun run test` watches the files
bun run build                    # type check and build into dist/
```

Bun installs the packages, and `bun run` runs the scripts and the tools with Bun (`bunfig.toml`), so Node.js is not
needed. Use `bun run test`, not `bun test`, which is the test runner of Bun.

The dev server sends the API requests (`/dashboard.v1alpha1`) to a dashboard server on `http://localhost:8443`,
e.g. one started by `make run-dashboard COOKIE_DOMAIN=<domain>` in the root, or by `make run-local` in
[`hack/local-run-test`](../../hack/local-run-test/README.md).

The tests replace the API with mocks, so they need no server. Many of them compare with snapshots in
`__snapshots__/`; `make clear-snapshots-ui` in the root removes them to write them again.
