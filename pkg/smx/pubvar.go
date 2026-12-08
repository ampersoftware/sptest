package smx

func newPubvar(name string, address uint32) Pubvar {
	return Pubvar{Name: name, Address: address}
}

// Pubvar is an exported global variable.
type Pubvar struct {
	Name string
	// Address is the byte offset of the variable in the data section.
	Address uint32
}
