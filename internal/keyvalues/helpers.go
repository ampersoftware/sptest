package keyvalues

import "os"

// Parse parses KeyValues text and returns a nameless section holding its
// top-level nodes.
func Parse(text string) (*Node, error) {
	return newParser(text).parse()
}

// ParseFile parses the KeyValues file at path like Parse.
func ParseFile(path string) (*Node, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return Parse(string(data))
}
