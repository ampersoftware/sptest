---
paths:
  - 'pkg/*/**'
---

# Packages

## Interfaces in contracts.go, unexported implementations
Declare a package's public interfaces, func types and constants in `contracts.go`. Implement each interface with an
unexported struct. Do not export the struct. Exported structs are reserved for plain values and error types
(`smx.Public`, `vm.RuntimeError`, `toolchain.CompileError`).

## contracts.go holds only exported declarations
Every interface, func type and constant in `contracts.go` is exported. An unexported constant belongs in the file of
the struct that uses it.

## contracts.go declares in a fixed order
Order the declarations in `contracts.go` as: constants first, then named types (`type FuncID int32`), then func types
(`type NativeFunc func(...)`), then interfaces last. The package doc comment sits on `contracts.go`.

## Exported constructors live in helpers.go
Put exported entry points (`vm.Load`, `smx.Parse`, `toolchain.Fetch`) in `helpers.go`. They build the unexported
implementation with its defaults and return the interface. Small exported conversion functions (`vm.Float`) also live
there.

## Sentinel errors in errors.go
Declare a package's `Err...` sentinels in `errors.go`. Wrap them with context using `fmt.Errorf("%w: ...")` so callers
can match them with `errors.Is`.

## Accessors hand out copies
An accessor returns `slices.Clone` of a slice the receiver owns, or a freshly built map. The only exception is a hot
path where the VM itself reads the value (`Image.Code`), which is documented as shared.
