# sptest for VS Code

Run [sptest](https://github.com/ampersoftware/sptest)'s SourcePawn tests from VS Code's Test Explorer. sptest compiles a
SourceMod plugin with the real SourcePawn compiler and runs its tests on a fake server, so no game server is needed.

- Every `public void Test_...()` in a `*_test.sp` file shows up in the Test Explorer and gets a run button in the
  gutter, including tests in edits you have not saved yet.
- Failures point at the failing line, with the SourcePawn call stack.
- Compiler errors and warnings go to the Problems panel.
- **Run with Coverage** marks the lines of your plugin the tests ran and missed.

## Requirements

The extension runs the `sptest` command line, so it needs to be installed. Install it with Go:

```shell
go install github.com/ampersoftware/sptest/cmd/sptest@latest
```

You can also download a binary from the [releases](https://github.com/ampersoftware/sptest/releases) and either put it
on your `PATH` or point `sptest.path` at it. The first run downloads the SourceMod compiler and includes and caches
them, so it needs network access.

## Settings

| Setting          | Default                     | What it does                                                          |
| ---------------- | --------------------------- | --------------------------------------------------------------------- |
| `sptest.path`    | `sptest`                    | The `sptest` binary: a name to look up on `PATH` or an absolute path. |
| `sptest.args`    | `[]`                        | Extra arguments for `sptest test`, such as `["--sm", "1.12"]`.        |
| `sptest.exclude` | `**/{node_modules,.git}/**` | Files to leave out when looking for test files.                       |

Settings that belong to the project itself, such as the SourceMod version, third-party includes or the game root, are
better kept in `sptest.json` next to your tests, where the command line and CI read them too.

## Editor support for `#include <sptest>`

A SourcePawn language extension needs `sptest.inc` on its include path to resolve `#include <sptest>`. Run
**sptest: Write sptest.inc for Editor Support** from the Command Palette to write it, and the fakes for extension
natives, into a directory such as `scripting/include`.

## Developing

The extension lives in `editors/vscode` of the sptest repository:

```shell
npm ci
npm test               # unit tests
npm run test:integration   # runs the extension in VS Code against a sample workspace (needs sptest on PATH)
npm run lint
npm run format:check
npm run package        # builds sptest-<version>.vsix
```

Open `editors/vscode` in VS Code and press F5 to start a window with the extension loaded.
