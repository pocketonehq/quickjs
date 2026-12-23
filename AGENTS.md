# quickjs

A renamed copy of `modernc.org/libquickjs`, `modernc.org/libc` and `modernc.org/memory`. Read [README.md](README.md) first.

- Never edit a copied file. Ours are `copy.go`, `quickjs_test.go`, `go.mod`, `go.sum`, `README.md`, `AGENTS.md`,
  `CLAUDE.md` and `.github/`; everything else is written by `go run copy.go`.
- `go run copy.go -check` must pass on every commit.
- Don't search or read the `ccgo_*.go` files whole: they are 5 to 7 MB each.
- No cgo.
