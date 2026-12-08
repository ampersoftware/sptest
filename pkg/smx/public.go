package smx

import "strings"

func newPublic(name string, address uint32) Public {
	return Public{Name: name, Address: address}
}

// Public is an exported function.
type Public struct {
	// Name is the function's symbol. The compiler also exports non-public
	// functions that are referenced by address, named ".<address>.<name>".
	Name string
	// Address is the byte offset of the function's PROC in the code section.
	Address uint32
}

// FunctionName returns the name the function was declared with, without the
// ".<address>." prefix the compiler gives exported non-public functions.
func (p Public) FunctionName() string {
	if !strings.HasPrefix(p.Name, ".") {
		return p.Name
	}
	return p.Name[strings.LastIndexByte(p.Name, '.')+1:]
}
