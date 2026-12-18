<p align="center">
  <img src="art/sptest_logo.png" alt="sptest" width="500">
</p>

<p align="center">
  <strong>Test SourceMod plugins without a game server.</strong>
</p>

<p align="center">
  <a href="https://github.com/ampersoftware/sptest/actions/workflows/run-tests.yml"><img src="https://github.com/ampersoftware/sptest/actions/workflows/run-tests.yml/badge.svg" alt="Tests"></a>
  <a href="https://github.com/ampersoftware/sptest/releases/latest"><img src="https://img.shields.io/github/v/release/ampersoftware/sptest" alt="Latest release"></a>
  <a href="https://pkg.go.dev/github.com/ampersoftware/sptest"><img src="https://pkg.go.dev/badge/github.com/ampersoftware/sptest.svg" alt="Go Reference"></a>
  <img src="https://img.shields.io/github/go-mod/go-version/ampersoftware/sptest" alt="Go version">
  <img src="https://img.shields.io/badge/SourceMod-1.12-orange" alt="SourceMod 1.12">
</p>

<p align="center">
  <a href="#installing">Installing</a> ·
  <a href="#changelog">Changelog</a> ·
  <a href="#contributing">Contributing</a>
</p>

---

> [!WARNING]
> sptest is in beta. Its behaviour and APIs may change between releases, and the fake server does not yet model
> everything a real SourceMod server does. Do not rely on it in production.

## Installing

```shell
go install github.com/ampersoftware/sptest/cmd/sptest@latest
```

Or download a prebuilt binary for Linux, Windows or macOS from the
[latest release](https://github.com/ampersoftware/sptest/releases/latest).

The SourcePawn compiler and SourceMod's includes are downloaded on first use and cached under your user cache
directory (`SPTEST_CACHE` overrides where). Fetch them ahead of time, for example in CI, with:

```shell
sptest fetch 1.12
```

### GitHub Actions

To run a repository's SourcePawn tests on every push and pull request, call sptest's reusable workflow:

```yaml
name: Tests

on:
  pull_request:
  push:
    branches: [ main ]

jobs:
  tests:
    uses: ampersoftware/sptest/.github/workflows/sptest.yml@main
    with:
      paths: tests/...
```

It installs sptest, caches the SourceMod toolchain and runs `sptest test`. Every input is optional:

| Input               | Default         | Description                                                                         |
|---------------------|-----------------|-------------------------------------------------------------------------------------|
| `paths`             | `...`           | Test files, directories, globs or `dir/...` to run, separated by spaces.            |
| `working-directory` | `.`             | Directory to run sptest in.                                                         |
| `version`           | `latest`        | sptest version to install: a tag, branch or commit.                                 |
| `sourcemod`         |                 | SourceMod version to compile with. Empty uses `sptest.json`, else 1.12.             |
| `includes`          |                 | URLs of third-party `.inc` files to download onto the include path, one per line.   |
| `game-root`         |                 | Directory standing in for `addons/sourcemod` (`gamedata/`, `configs/`).             |
| `filter`            |                 | Only run tests whose name contains this text.                                       |
| `coverage`          | `false`         | Show coverage and upload it as an LCOV artifact named `sptest-coverage`.            |
| `runs-on`           | `ubuntu-latest` | Runner to use. `windows-latest` works too; SourceMod 1.12 has no macOS build.       |
| `go-version`        | `stable`        | Go version used to install sptest.                                                  |
| `submodules`        | `false`         | Check out submodules too: `true`, `false` or `recursive`.                           |

## Changelog

Each release's changes are listed on the [releases page](https://github.com/ampersoftware/sptest/releases) and
collected in [`CHANGELOG.md`](CHANGELOG.md). sptest follows [Semantic Versioning](https://semver.org); until 1.0, a
minor release may change the API.

## Contributing

Issues and pull requests are welcome. [`CONTRIBUTING.md`](CONTRIBUTING.md) covers setting up, the checks every pull
request must pass and the conventions the code follows. In short:

```shell
go build ./...
go test ./...        # the first run downloads the SourceMod 1.12 toolchain
go vet ./...
gofmt -l -s .        # must print nothing
```

## Acknowledgements

sptest is not affiliated with AlliedModders. SourceMod and SourcePawn are the work of
[AlliedModders](https://www.sourcemod.net/), and the VM follows their
[reference interpreter](https://github.com/alliedmodders/sourcepawn).
