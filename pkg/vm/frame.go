package vm

func newFrame(function int32) frame {
	return frame{function: function, instruction: function}
}

// frame tracks one active plugin function for error stack traces.
type frame struct {
	function    int32 // code address of the function's PROC
	instruction int32 // code address of the instruction being executed
}
