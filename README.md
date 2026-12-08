# sptest

Test SourceMod plugins without a game server.

sptest compiles your plugin with the real SourcePawn compiler, runs the bytecode in a SourcePawn VM written in pure Go,
and lets your tests replace natives with fakes and inspect what the plugin did.

```go
p, err := vm.LoadFile("plugin.smx", map[string]vm.NativeFunc{
	"PrintToServer": func(c vm.Call) int32 {
		fmt.Println(c.String(1))
		return 0
	},
})
if err != nil {
	log.Fatal(err)
}
if _, err = p.InvokeName("OnPluginStart"); err != nil {
	log.Fatal(err) // a *vm.RuntimeError with the SourcePawn call stack
}
```

## Packages

- `pkg/toolchain` downloads spcomp and SourceMod's include files for a SourceMod version and compiles plugins. Only the
  compiler and includes are fetched; nothing from SourceMod is vendored.
- `pkg/smx` parses compiled `.smx` plugins.
- `pkg/vm` runs them. Natives other than the float operators are not built in: calling an unbound native fails with
  its name, so you only fake what your tests actually reach.

## Status

The VM runs SourceMod 1.12 plugins: control flow, arrays of any dimension, strings, floats, enum structs,
methodmaps, callbacks into the plugin from natives, and script errors with file and line. A fake SourceMod
(entities, clients, timers, events, convars) and a test API on top of it are next.
