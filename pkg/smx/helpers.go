package smx

import "os"

// Parse decodes an .smx file.
func Parse(file []byte) (Image, error) {
	im, err := newParser(file).parse()
	if err != nil {
		return nil, err
	}
	return im, nil
}

// ParseFile reads and decodes the .smx file at path.
func ParseFile(path string) (Image, error) {
	file, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return Parse(file)
}
