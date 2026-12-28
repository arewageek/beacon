# Repository layout

Official pages, read 2026-12-28:

- Go, repository layout: https://go.dev/doc/modules/layout
- Go, several modules in one repository: https://go.dev/doc/modules/managing-source
- Go, workspaces: https://go.dev/ref/mod#workspaces
- Turborepo, other languages: https://turborepo.dev/docs/guides/multi-language
- Turborepo, Go: https://turborepo.dev/docs/guides/tools/go
- Nx: https://nx.dev/docs/getting-started/intro

## Decisions

- **No Nx or Turborepo.** Turborepo's usual route needs a `package.json` per project and a
  JavaScript package manager, and its Go support is experimental. Nx is built for JavaScript and
  TypeScript first. Reconsider when several JavaScript packages depend on each other or CI is slow.
- **One folder per project**, each with its own `go.mod` or equivalent.
- **The module path matches the folder** (`github.com/arewageek/beacon/apps/beacon`).
- **The `Dockerfile` stays at the root**, so deploy settings do not change.

## Packages in `apps/beacon`

Imports point one way. Go refuses to build two packages that import each other.

| Package | Imports from this project |
| --- | --- |
| `cmd/api` | `announce`, `middleware`, `utils` |
| `cmd/mcp` | `announce` |
| `internal/announce` | `utils` |
| `internal/middleware` | `utils` |
| `internal/utils` | nothing |

`utils` must not import `announce` or `middleware`.

**Every route that acts for the user is wrapped in `middleware.RequestBearer`.** Without it anyone
who finds the address can post to the chat. The `no token` and `wrong token` tests in
`cmd/api/main_test.go` catch this. `/health` is left open for the host.

## Adding a Go SDK

1. Create `sdks/go` with `go mod init github.com/arewageek/beacon/sdks/go`.
2. Add its commands to the `Makefile`.
3. Release it with tags that carry the folder name, such as `sdks/go/v0.1.0`.
4. It cannot import `apps/beacon/internal`. Describe the HTTP API in a language-neutral file
   (such as OpenAPI) that every SDK follows.
5. To work on two Go modules together, use `go.work`. The Go reference generally advises against
   committing it.

## Not verified

- Nx's plugin registry was not searched for Go plugins.
- The advice about committing `go.work` was read only as a summary of the reference page.
