package smx

import (
	"bytes"
	"compress/zlib"
	"encoding/binary"
	"fmt"
	"io"
	"sort"
)

const (
	fileMagic = 0x53504646

	compressionNone = 0
	compressionGz   = 1

	codeVersionMinimum     = 9
	codeVersionFeatureMask = 13
	codeVersionCurrent     = 14

	headerSize        = 24
	sectionHeaderSize = 12
	codeHeaderSize    = 16
	dataHeaderSize    = 12
)

func newParser(file []byte) *parser {
	return &parser{file: file, sections: map[string][]byte{}}
}

// parser decodes one .smx file into an image.
type parser struct {
	file     []byte
	sections map[string][]byte
	names    []byte
}

func (p *parser) parse() (*image, error) {
	if err := p.decompress(); err != nil {
		return nil, err
	}
	if err := p.readSections(); err != nil {
		return nil, err
	}
	names, ok := p.sections[".names"]
	if !ok {
		return nil, fmt.Errorf("%w: missing .names section", ErrMalformed)
	}
	p.names = names

	im := newImage()
	if err := p.readCode(im); err != nil {
		return nil, err
	}
	if err := p.readData(im); err != nil {
		return nil, err
	}
	if err := p.readPublics(im); err != nil {
		return nil, err
	}
	if err := p.readPubvars(im); err != nil {
		return nil, err
	}
	if err := p.readNatives(im); err != nil {
		return nil, err
	}
	p.readDebugInfo(im)
	return im, nil
}

// decompress validates the file header and inflates the compressed region,
// replacing p.file with the full uncompressed image.
func (p *parser) decompress() error {
	if len(p.file) < headerSize {
		return fmt.Errorf("%w: file is %d bytes", ErrMalformed, len(p.file))
	}
	le := binary.LittleEndian
	if le.Uint32(p.file) != fileMagic {
		return ErrBadMagic
	}
	switch version := le.Uint16(p.file[4:]); version {
	case 0x0101, 0x0102, 0x0107:
	default:
		return fmt.Errorf("%w: file version %#x", ErrUnsupported, version)
	}
	diskSize := le.Uint32(p.file[7:])
	imageSize := le.Uint32(p.file[11:])
	dataOffset := le.Uint32(p.file[20:])

	switch compression := p.file[6]; compression {
	case compressionNone:
		return nil
	case compressionGz:
		if diskSize > uint32(len(p.file)) || dataOffset > diskSize || dataOffset < headerSize || imageSize < dataOffset {
			return fmt.Errorf("%w: bad compressed region", ErrMalformed)
		}
		zr, err := zlib.NewReader(bytes.NewReader(p.file[dataOffset:diskSize]))
		if err != nil {
			return fmt.Errorf("%w: %w", ErrMalformed, err)
		}
		inflated := make([]byte, imageSize)
		copy(inflated, p.file[:dataOffset])
		if _, err = io.ReadFull(zr, inflated[dataOffset:]); err != nil {
			return fmt.Errorf("%w: decompress: %w", ErrMalformed, err)
		}
		p.file = inflated
		return nil
	default:
		return fmt.Errorf("%w: compression %d", ErrUnsupported, compression)
	}
}

func (p *parser) readSections() error {
	le := binary.LittleEndian
	count := int(p.file[15])
	stringTable := int(le.Uint32(p.file[16:]))
	if stringTable >= len(p.file) || headerSize+count*sectionHeaderSize > len(p.file) {
		return fmt.Errorf("%w: bad section table", ErrMalformed)
	}
	for i := range count {
		header := p.file[headerSize+i*sectionHeaderSize:]
		nameOffset, offset, size := le.Uint32(header), le.Uint32(header[4:]), le.Uint32(header[8:])
		name, err := p.cstring(p.file, stringTable+int(nameOffset))
		if err != nil {
			return fmt.Errorf("%w: section name: %w", ErrMalformed, err)
		}
		if uint64(offset)+uint64(size) > uint64(len(p.file)) {
			return fmt.Errorf("%w: section %s out of bounds", ErrMalformed, name)
		}
		p.sections[name] = p.file[offset : offset+size]
	}
	return nil
}

func (p *parser) readCode(im *image) error {
	section, ok := p.sections[".code"]
	if !ok {
		return fmt.Errorf("%w: missing .code section", ErrMalformed)
	}
	if len(section) < codeHeaderSize {
		return fmt.Errorf("%w: bad .code header", ErrMalformed)
	}
	le := binary.LittleEndian
	codeSize := le.Uint32(section)
	cellSize := section[4]
	im.codeVersion = section[5]
	flags := le.Uint16(section[6:])
	codeOffset := le.Uint32(section[12:])
	if im.codeVersion >= codeVersionFeatureMask && len(section) >= codeHeaderSize+4 {
		im.features = le.Uint32(section[16:])
	}

	switch {
	case im.codeVersion < codeVersionMinimum:
		return fmt.Errorf("%w: code version %d is too old", ErrUnsupported, im.codeVersion)
	case im.codeVersion > codeVersionCurrent:
		return fmt.Errorf("%w: code version %d is too new", ErrUnsupported, im.codeVersion)
	case cellSize != 4:
		return fmt.Errorf("%w: cell size %d", ErrUnsupported, cellSize)
	case flags&^1 != 0:
		return fmt.Errorf("%w: code flags %#x", ErrUnsupported, flags)
	case im.features&^(FeatureDirectArrays|FeatureHeapScopes|FeatureNullFunctions) != 0:
		return fmt.Errorf("%w: code features %#x", ErrUnsupported, im.features)
	case uint64(codeOffset)+uint64(codeSize) > uint64(len(section)) || codeSize%4 != 0:
		return fmt.Errorf("%w: bad code blob", ErrMalformed)
	}

	blob := section[codeOffset : codeOffset+codeSize]
	im.code = make([]int32, codeSize/4)
	for i := range im.code {
		im.code[i] = int32(le.Uint32(blob[i*4:]))
	}
	return nil
}

func (p *parser) readData(im *image) error {
	section, ok := p.sections[".data"]
	if !ok {
		return fmt.Errorf("%w: missing .data section", ErrMalformed)
	}
	if len(section) < dataHeaderSize {
		return fmt.Errorf("%w: bad .data header", ErrMalformed)
	}
	le := binary.LittleEndian
	dataSize, memorySize, dataOffset := le.Uint32(section), le.Uint32(section[4:]), le.Uint32(section[8:])
	if uint64(dataOffset)+uint64(dataSize) > uint64(len(section)) {
		return fmt.Errorf("%w: bad data blob", ErrMalformed)
	}
	im.data = bytes.Clone(section[dataOffset : dataOffset+dataSize])
	im.memorySize = memorySize
	return nil
}

func (p *parser) readPublics(im *image) error {
	section := p.sections[".publics"]
	le := binary.LittleEndian
	for i := 0; i+8 <= len(section); i += 8 {
		name, err := p.cstring(p.names, int(le.Uint32(section[i+4:])))
		if err != nil {
			return fmt.Errorf("%w: public name: %w", ErrMalformed, err)
		}
		im.publics = append(im.publics, newPublic(name, le.Uint32(section[i:])))
	}
	return nil
}

func (p *parser) readPubvars(im *image) error {
	section := p.sections[".pubvars"]
	le := binary.LittleEndian
	for i := 0; i+8 <= len(section); i += 8 {
		name, err := p.cstring(p.names, int(le.Uint32(section[i+4:])))
		if err != nil {
			return fmt.Errorf("%w: pubvar name: %w", ErrMalformed, err)
		}
		im.pubvars = append(im.pubvars, newPubvar(name, le.Uint32(section[i:])))
	}
	return nil
}

func (p *parser) readNatives(im *image) error {
	section := p.sections[".natives"]
	le := binary.LittleEndian
	for i := 0; i+4 <= len(section); i += 4 {
		name, err := p.cstring(p.names, int(le.Uint32(section[i:])))
		if err != nil {
			return fmt.Errorf("%w: native name: %w", ErrMalformed, err)
		}
		im.natives = append(im.natives, name)
	}
	return nil
}

// readDebugInfo reads the line and file tables. Debug info only feeds error
// messages, so entries that do not decode are skipped rather than failing the
// whole plugin.
func (p *parser) readDebugInfo(im *image) {
	le := binary.LittleEndian
	debugStrings, ok := p.sections[".dbg.strings"]
	if !ok {
		debugStrings = p.names // spcomp 1.10+ keeps debug names in .names
	}
	files := p.sections[".dbg.files"]
	for i := 0; i+8 <= len(files); i += 8 {
		name, err := p.cstring(debugStrings, int(le.Uint32(files[i+4:])))
		if err != nil {
			continue
		}
		im.files = append(im.files, newFileInfo(le.Uint32(files[i:]), name))
	}
	lines := p.sections[".dbg.lines"]
	for i := 0; i+8 <= len(lines); i += 8 {
		im.lines = append(im.lines, newLineInfo(le.Uint32(lines[i:]), le.Uint32(lines[i+4:])))
	}
	sort.SliceStable(im.files, func(i, j int) bool { return im.files[i].address < im.files[j].address })
	sort.SliceStable(im.lines, func(i, j int) bool { return im.lines[i].address < im.lines[j].address })
}

func (p *parser) cstring(b []byte, offset int) (string, error) {
	if offset < 0 || offset >= len(b) {
		return "", fmt.Errorf("string offset %d out of bounds", offset)
	}
	end := bytes.IndexByte(b[offset:], 0)
	if end < 0 {
		return "", fmt.Errorf("unterminated string at %d", offset)
	}
	return string(b[offset : offset+end]), nil
}
