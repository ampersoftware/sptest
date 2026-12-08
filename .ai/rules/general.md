---
paths:
  - 'pkg/**'
  - 'cmd/**'
---

# General

## One struct per file, named after it
Put each struct in a file named for it in snake case: `interpreter` in `interpreter.go`, `rangeReader` in
`range_reader.go`. Generated declaration-only files such as `pkg/vm/opcodes.go` are the exception.

## Every struct has a private constructor
Build every struct through an unexported `newX(...)` declared directly above it in the same file. Do not write struct
literals for it anywhere else. A constructor receives every collaborator it needs as a parameter.

## Behaviour lives in methods, not loose helpers
Write private logic as an unexported method on the struct that needs it. Do not add unexported package-level functions
next to a struct. The `newX` constructor is the only one allowed.

## Name variables after their type, never in prose
Name a variable for what it holds: `mu` for a mutex, `ctx`, `tc` for a toolchain, `im` for an image, `<what>Chan` for a
channel. Never name it after an action or a state, as in `running`, `done` or `stopping`.

## Never shadow a variable
Do not redeclare a name an enclosing scope already declares, including `err` in `if err := ...` inside a function that
holds an `err` of its own. Assign to the outer variable with `=`, or give the inner value a name of its own.
`shadow -strict` (golang.org/x/tools/go/analysis/passes/shadow) must report nothing.

## Fail fast on programmer errors
Panic when an invariant a developer controls is broken. Do not turn a coding error into a returned error, a zero value
or a silent no-op. Errors a plugin causes at runtime are script errors: raise them with the package's `fail`/`Throw`
so they surface as a `*RuntimeError`, never as a Go panic escaping `Invoke`.

## Match the reference VM
VM behaviour (memory layout, frames, heap scopes, array layout, native calling convention, error conditions) mirrors
SourcePawn's reference interpreter for the SourceMod version the opcodes were generated from. When behaviour differs
from it, that is a bug unless a comment says why.

## Cover every small, verifiable change with tests
When a change adds or alters behaviour whose outcome a test can check, add or update the tests that prove it in the
same change. Skip it only for a large refactor with many unknowns, and say so when you skip.

## Pair every setter with a getter
When you add a `SetX`, add the matching `X()` that returns the current value, on the interface and the implementation,
and test that it reads back what `SetX` set.
