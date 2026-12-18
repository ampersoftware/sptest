# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## What this is

sptest: a framework for testing SourceMod plugins without a game server. It compiles a plugin with the real SourcePawn
compiler, runs the bytecode in a SourcePawn VM written in pure Go on a fake SourceMod server, and runs tests written in
SourcePawn (`Test_` functions using `sptest.inc`) or Go. Module `github.com/ampersoftware/sptest`, no cgo.

## Commands

```shell
go build ./...
go test ./...                                         # all tests (first run downloads the SourceMod 1.12 toolchain)
go test ./pkg/vm/ -run '^TestInterpreter_<Behaviour>$'
gofmt -l -s cmd internal pkg                          # must print nothing; fix with gofmt -w -s cmd internal pkg
go vet ./...
go run golang.org/x/tools/go/analysis/passes/shadow/cmd/shadow@latest -strict ./...   # must print nothing
go run ./cmd/sptest test path/to/plugin_test.sp     # run SourcePawn tests
go run ./cmd/sptest fetch 1.12                        # fetch the toolchain into the cache
```

The VS Code extension in `editors/vscode` (TypeScript, run from that directory):

```shell
npm ci
npm test                    # unit tests of the modules that do not need VS Code
npm run test:integration    # builds sptest, starts VS Code on test-integration/fixture and runs suite.ts
npm run lint && npm run format:check
npm run package             # sptest-<version>.vsix
```

Tests that compile plugins need the toolchain: it is cached under the user cache directory (`SPTEST_CACHE` overrides
it), so only the first run needs network access.

## Architecture

- `internal/toolchain` — fetches spcomp and SourceMod's `scripting/include` for a SourceMod branch from the build server
  (`sm.alliedmods.net/smdrop`) and runs the compiler. Windows packages are zips read with HTTP range requests so only
  the compiler and includes are downloaded (the full package trips antivirus on its extension DLLs); Linux packages are
  streamed tarballs. Nothing from SourceMod is vendored into this repo.
- `pkg/smx` — parses `.smx` files (format v1, code versions 9–14) into an `Image`: code cells, data, publics,
  pubvars, natives and debug line info.
- `pkg/vm` — the interpreter. `memory` is the plugin address space (data, heap growing up, stack growing down),
  `interpreter` runs bytecode and dispatches natives, `plugin` is the host-facing `Plugin` (Invoke, Bind, memory
  access), `call` is what a native receives, `coreNatives` implements `float.inc`, `coverage` counts the instructions that ran
  (shared by every plugin loaded from one image) and maps them to source lines through `smx.Image.Lines`. Script errors travel as a
  `scriptPanic` and surface from `Invoke` as a `*RuntimeError` with the SourcePawn call stack.

- `internal/keyvalues` � Valve KeyValues parser (gamedata, configs).
- `pkg/sourcemod` � the fake server. `server` holds the game state (entities, clients, convars, timers, events,
  commands, handles, the fake address space, detours and the log of recorded calls) and drives the plugin through its
  forwards; each `*_natives` struct binds one area of natives to it. `game` is the game the server runs as
  (`WithGame`, TF2 by default): engine version, gamedata blocks, tick rate and which game extension's natives
  (`tf2_natives`, `cstrike_natives`) are bound. Natives whose effect lives outside the server
  (SDKCall, ClientCommand, TF2 extension natives) `record` a rendered call that `Calls()` returns. Natives it does not
  model stay unbound on purpose, so plugins fail naming them rather than getting invented answers.
- `pkg/sptest` � compiles test files with `include/sptest.inc` (embedded) on the include path, reads `sptest.json`,
  and runs each `Test_` function on a fresh server (`suite`, which also adds up coverage of the plugin's own files); `test_natives` implements `sptest.inc`. `Load` and
  `Plugin` are the Go test API.
- `editors/vscode` — the VS Code extension. It runs `sptest test --json` (one process per test file) and reads the
  events `internal/cli/commands/test_event.go` documents; `src/events.ts` mirrors them, so change both together. Its
  `go.mod` keeps it out of the Go module, and the project rules below are for the Go code: the extension follows its
  oxlint and oxfmt config. `discovery.ts`, `events.ts`, `command.ts` and `collector.ts` must not import `vscode`, so
  `npm test` can run them under plain Node.
- `internal/console`, `internal/cli` � the CLI, after nodex-agent's console package: cobra + fang commands built with
  `console.NewCommand(name, handler)`, Laravel-style `Components` for output, one `NewXCommand()` per file in
  `internal/cli/commands`, `cmd/sptest/main.go` only calls `cli.NewApplication(Version)`.

The VM follows SourcePawn 1.12's reference interpreter (`alliedmodders/sourcepawn`, `vm/interpreter.cpp`,
`vm/plugin-context.cpp`): frame layout, heap scopes, trackers, array generation and native calling convention must
match it. `pkg/vm/opcodes.go` is generated from that version's `include/smx/smx-v1-opcodes.h`; regenerate it rather
than editing it when moving to a new SourceMod version.

## Project rules (must read)

`.ai/rules/index.md` maps path globs to rule files. Before editing any file, read every rule whose glob matches it.
Highlights that are easy to violate:

- Interfaces in `contracts.go`, unexported implementations, exported constructors in `helpers.go`.
- One struct per file, snake-cased after it; each built only through an unexported `newX` declared just above it.
- No unexported package-level helper functions — put logic in methods on the struct that needs it.
- Never shadow a variable.
- Tests: every code file has a `_test.go`; names are `Test<Type>_<SentenceDescribingBehaviour>`; each package has one
  shared test helper in `<pkg>_test.go` and no others.
