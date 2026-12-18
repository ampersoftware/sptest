package sourcemod

func newCommandIterator(names []string) *commandIterator {
	return &commandIterator{names: names, position: -1}
}

// commandIterator walks a snapshot of command or convar names (lower-cased,
// as the server keys them), for FindFirstConCommand, GetCommandIterator and
// CommandIterator. The position starts before the first name.
type commandIterator struct {
	names    []string
	position int
}

// next moves to the next name and returns it, or false past the last one.
func (i *commandIterator) next() (string, bool) {
	if i.position+1 >= len(i.names) {
		i.position = len(i.names)
		return "", false
	}
	i.position++
	return i.names[i.position], true
}

// current returns the name the iterator is on, or false before the first
// name or past the last.
func (i *commandIterator) current() (string, bool) {
	if i.position < 0 || i.position >= len(i.names) {
		return "", false
	}
	return i.names[i.position], true
}
