package sourcemod

func newPluginIterator() *pluginIterator {
	return &pluginIterator{position: -1}
}

// pluginIterator walks the loaded plugins, which on the fake server is the
// one plugin it runs. position is -1 before the first Next.
type pluginIterator struct {
	position int
}

// next moves to the next plugin and reports whether there is one.
func (it *pluginIterator) next() bool {
	if it.position < 1 {
		it.position++
	}
	return it.position == 0
}

// more reports whether the deprecated ReadPlugin has a plugin left to return.
func (it *pluginIterator) more() bool {
	return it.position < 0
}
