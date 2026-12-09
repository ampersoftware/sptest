package sourcemod

import "os"

// Seek origins.
const (
	seekSet int32 = 0
	seekCur int32 = 1
	seekEnd int32 = 2
)

func newGameFile(path string, readable, writable, appending bool) *gameFile {
	return &gameFile{path: path, readable: readable, writable: writable, appending: appending}
}

// gameFile is a File handle. It keeps the file's contents and writes them
// back to disk on every write, so no operating system file stays open when
// a test ends without the plugin closing its handles.
type gameFile struct {
	path      string
	data      []byte
	position  int
	eof       bool // a read ran past the end, as feof reports
	readable  bool
	writable  bool
	appending bool // writes always go to the end
}

// read returns up to n bytes from the position and moves past them,
// flagging the end of the file when fewer were there.
func (f *gameFile) read(n int) []byte {
	if !f.readable {
		return nil
	}
	end := min(f.position+n, len(f.data))
	if end-f.position < n {
		f.eof = true
	}
	chunk := f.data[min(f.position, end):end]
	f.position = max(f.position, end)
	return chunk
}

// readLine reads a line the way fgets does: up to limit-1 bytes, stopping
// after a newline, which it keeps. It reports false when nothing was left.
func (f *gameFile) readLine(limit int) (string, bool) {
	if !f.readable || limit <= 1 {
		return "", false
	}
	var line []byte
	for len(line) < limit-1 {
		if f.position >= len(f.data) {
			f.eof = true
			break
		}
		b := f.data[f.position]
		f.position++
		line = append(line, b)
		if b == '\n' {
			break
		}
	}
	return string(line), len(line) > 0
}

// write writes data at the position (at the end when appending) and saves
// the file. It reports whether the file is open for writing and was saved.
func (f *gameFile) write(data []byte) bool {
	if !f.writable {
		return false
	}
	if f.appending {
		f.position = len(f.data)
	}
	if f.position > len(f.data) {
		f.data = append(f.data, make([]byte, f.position-len(f.data))...)
	}
	end := f.position + len(data)
	if end > len(f.data) {
		f.data = append(f.data, make([]byte, end-len(f.data))...)
	}
	copy(f.data[f.position:], data)
	f.position = end
	return os.WriteFile(f.path, f.data, 0o644) == nil
}

// seek moves the position the way fseek does, clearing the end-of-file flag.
func (f *gameFile) seek(offset int, whence int32) bool {
	base := 0
	switch whence {
	case seekSet:
	case seekCur:
		base = f.position
	case seekEnd:
		base = len(f.data)
	default:
		return false
	}
	if base+offset < 0 {
		return false
	}
	f.position, f.eof = base+offset, false
	return true
}
