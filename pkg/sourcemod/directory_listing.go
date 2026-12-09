package sourcemod

// FileType values.
const (
	fileTypeUnknown   int32 = 0
	fileTypeDirectory int32 = 1
	fileTypeFile      int32 = 2
)

func newDirectoryListing(names []string, types []int32) *directoryListing {
	return &directoryListing{names: names, types: types}
}

// directoryListing is a DirectoryListing handle: the entries of a directory
// when it was opened, "." and ".." first, then by name.
type directoryListing struct {
	names []string
	types []int32
	next  int
}

// entry returns the next entry and its FileType, and false at the end.
func (d *directoryListing) entry() (string, int32, bool) {
	if d.next >= len(d.names) {
		return "", fileTypeUnknown, false
	}
	d.next++
	return d.names[d.next-1], d.types[d.next-1], true
}
