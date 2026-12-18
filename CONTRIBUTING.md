# Contributing to sptest

Thanks for helping out. Bug reports, fixes, newly modelled natives and documentation improvements are all welcome.

## Reporting a bug

Open an issue with the smallest plugin and test file that reproduce it, the command you ran, and what you expected to
happen. If a native isn't modelled, name it: sptest leaves unmodelled natives unbound on purpose, so the error message
already says which one is missing.

## Setting up

You need Go (the version in [`go.mod`](go.mod)). Nothing else: the first test run downloads SourceMod's compiler and
includes into your user cache directory (`SPTEST_CACHE` overrides where).

```shell
git clone https://github.com/ampersoftware/sptest.git
cd sptest
go test ./...
```

## Checks

Every pull request runs these on Linux, Windows and macOS. Run them before you push:

```shell
go build ./...
go test ./...
go vet ./...
gofmt -l -s cmd internal pkg                                                          # must print nothing
go run golang.org/x/tools/go/analysis/passes/shadow/cmd/shadow@latest -strict ./...   # must print nothing
```

Changes to the VS Code extension in [`editors/vscode`](editors/vscode) run its own checks; see its
[README](editors/vscode/README.md#developing).

## Conventions

The codebase keeps a consistent shape. A pull request is much easier to review when it follows it:

- Interfaces live in `contracts.go`, implementations are unexported, and exported constructors live in `helpers.go`.
- One struct per file, named after it in snake case, built only through an unexported `newX` declared just above it.
- No unexported package-level helper functions: put the logic in a method on the struct that needs it.
- Never shadow a variable.
- Every code file has a `_test.go`. Test names read `Test<Type>_<SentenceDescribingBehaviour>`, and each package has one
  shared test helper in `<pkg>_test.go`.
- The VM follows SourcePawn 1.12's reference interpreter. When behaviour is in question, match
  [`alliedmodders/sourcepawn`](https://github.com/alliedmodders/sourcepawn) rather than inventing it.
- A native the fake server can't model faithfully stays unbound. Don't add one that returns a made-up answer.
- `pkg/vm/opcodes.go` is generated from SourcePawn's `smx-v1-opcodes.h`. Regenerate it instead of editing it.

## Pull requests

- Keep each pull request to one change, and add tests for it.
- Write the title as a plain sentence describing the change, such as "Model the SDKTools sound natives in the fake
  server". Titles become the release notes and the [changelog](CHANGELOG.md) as they are.
- Changes that users won't notice (CI, refactors, internal tests) can carry the `skip-changelog` label to stay out of
  the release notes.

## Releasing

Maintainers publish a release from GitHub's Releases page, with a new `MAJOR.MINOR.PATCH` tag and generated release
notes. Publishing runs the tests, then [GoReleaser](https://goreleaser.com) ([`.goreleaser.yaml`](.goreleaser.yaml))
builds `sptest` for Linux, Windows and macOS (amd64 and arm64) and attaches the archives and `checksums.txt` to the
release, and its notes are added to [`CHANGELOG.md`](CHANGELOG.md). To try the build locally, run
`goreleaser release --snapshot --clean`.

The VS Code extension is released on its own. Bump `version` in `editors/vscode/package.json`, add the release to
`editors/vscode/CHANGELOG.md`, and push a `vscode-v` tag for that version, such as `vscode-v0.2.0`.
[`publish-vscode.yml`](.github/workflows/publish-vscode.yml) then runs the extension's checks, publishes it to the
Visual Studio Marketplace and Open VSX (with the `VSCE_PAT` and `OVSX_PAT` secrets), and creates a GitHub release
with the `.vsix` that is not marked as the latest release.
