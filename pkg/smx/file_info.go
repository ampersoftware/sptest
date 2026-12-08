package smx

func newFileInfo(address uint32, name string) fileInfo {
	return fileInfo{address: address, name: name}
}

// fileInfo maps a code address to the source file it starts.
type fileInfo struct {
	address uint32
	name    string
}
