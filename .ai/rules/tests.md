---
paths:
  - 'pkg/**/*_test.go'
---

# Tests

## Every source file has a test file
Give each `foo.go` that contains code a matching `foo_test.go`. Files that only declare things are exempt:
`contracts.go`, `errors.go` and generated files such as `opcodes.go`.

## Test names describe behaviour
Name tests `Test<Type>_<SentenceDescribingTheBehaviour>`, for example
`TestInterpreter_ReportsOutOfBoundsAccessWithTheCallStack`. Exported functions use their own name as the type
(`TestFetch_...`).

## One shared helper per package
Each package declares a single helper in `<pkg>_test.go` (`loadPlugin` in `pkg/vm`, `compilePlugin` in `pkg/smx`,
`dropServer` in `pkg/toolchain`). Tests call it first. Do not add other helper functions to test files.

## Inline logic in tests
Write a small piece of logic, such as a match predicate, a recorder native or an expected value, inline where it is
used, even if that repeats it across a few tests.

## Test VM behaviour with real compiled plugins
Test interpreter behaviour by compiling a small SourcePawn source with the real compiler (through the package helper)
and running it. Put the source inline in the test as a raw string, and declare the natives it needs in that source.
Hand-built bytecode is only for cases the compiler cannot produce.

## Use the standard library
Use `testing` and the standard library only: `t.Errorf`/`t.Fatalf` with `got, want` in the message, `errors.Is`/`As`
for errors, `httptest` for HTTP. No assertion libraries.
