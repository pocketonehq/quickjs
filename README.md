# quickjs

[QuickJS](https://bellard.org/quickjs/) in pure Go, for [PocketOne](https://github.com/pocketonehq/pocketone). No C
compiler is needed to build it.

This is a copy of three packages by the [modernc.org](https://gitlab.com/cznic) authors, who translate the C code to Go.
Only the package paths are changed. [UPSTREAM](UPSTREAM) lists the versions.

| Package here | Copied from |
|---|---|
| `pocketone.dev/quickjs` | [modernc.org/libquickjs](https://gitlab.com/cznic/libquickjs) |
| `pocketone.dev/quickjs/libc` | [modernc.org/libc](https://gitlab.com/cznic/libc) |
| `pocketone.dev/quickjs/internal/memory` | [modernc.org/memory](https://gitlab.com/cznic/memory) |

If you aren't building PocketOne, use the originals.

## Why there is a copy

`modernc.org/libquickjs` and `modernc.org/sqlite` each need an exact version of `modernc.org/libc`, and a Go program can
hold only one version of a package. PocketOne uses both. With its own copy of libc under another name, QuickJS gets the
version it was made for and SQLite keeps the version it was tested with.

When both use the same libc again, PocketOne can go back to `modernc.org/libquickjs` and this repo can be archived.

## Upgrading

1. Change `version` in [copy.go](copy.go) and run `go run copy.go`.
2. Run `go test .` and `go run copy.go -check`.
3. Commit and tag a new version. This module has its own version numbers; UPSTREAM says what is inside.
4. Change the version in PocketOne and run the `ext/jsvm` tests. They cover the code that reads QuickJS's memory
   directly.

Go's vulnerability and update tools don't recognize renamed packages, so watch the three upstream projects for fixes.

Never edit the copied files. `go run copy.go -check` compares every one with upstream, and CI runs it. Report bugs in
the engine to the upstream projects.

## Licenses

QuickJS is MIT ([LICENSE-LIBQUICKJS](LICENSE-LIBQUICKJS)) and the Go translation is BSD ([LICENSE](LICENSE)). libc and
memory carry their own licenses in their folders.
