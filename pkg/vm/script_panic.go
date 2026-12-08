package vm

func newScriptPanic(message string) scriptPanic {
	return scriptPanic{message: message}
}

// scriptPanic carries a script error from where it is raised, possibly deep in
// nested calls or inside a native, up to the Invoke that started execution.
type scriptPanic struct {
	message string
}
