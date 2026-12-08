package smx

import (
	"encoding/binary"
	stderrors "errors"
	"slices"
	"strings"
	"testing"
)

func TestParser_ReadsACompiledPlugin(t *testing.T) {
	file := compilePlugin(t, `
native void Record(int value);
public int g_Exported = 3;
int Helper(int x) { return x + 1; }
public void OnPluginStart() {
	Record(Helper(1));
}`)

	im, err := newParser(file).parse()

	if err != nil {
		t.Fatal(err)
	}
	if im.codeVersion < codeVersionFeatureMask || !im.HasFeature(FeatureHeapScopes) || len(im.code) == 0 || len(im.data) == 0 {
		t.Errorf("codeVersion=%d features=%#x code=%d data=%d", im.codeVersion, im.features, len(im.code), len(im.data))
	}
	if im.memorySize < uint32(len(im.data)) {
		t.Errorf("memorySize = %d, smaller than the %d bytes of data", im.memorySize, len(im.data))
	}
	if !slices.ContainsFunc(im.publics, func(p Public) bool { return p.Name == "OnPluginStart" }) {
		t.Errorf("publics = %v, want OnPluginStart", im.publics)
	}
	if !slices.Contains(im.natives, "Record") {
		t.Errorf("natives = %v, want Record", im.natives)
	}
	if !slices.ContainsFunc(im.pubvars, func(v Pubvar) bool { return v.Name == "g_Exported" }) {
		t.Errorf("pubvars = %v, want g_Exported", im.pubvars)
	}
	if len(im.lines) == 0 {
		t.Errorf("no debug line info read")
	}
}

func TestParser_ReadsTheSourceFileNamesForTheLineTable(t *testing.T) {
	file := compilePlugin(t, `
public void OnPluginStart()
{
	int x = 1;
	x++;
}`)

	im, err := newParser(file).parse()
	if err != nil {
		t.Fatal(err)
	}

	index := slices.IndexFunc(im.publics, func(p Public) bool { return p.Name == "OnPluginStart" })
	if index < 0 {
		t.Fatalf("publics = %v, want OnPluginStart", im.publics)
	}
	name, _, found := im.LookupLine(im.publics[index].Address + 8)
	if !found || !strings.HasSuffix(name, "plugin.sp") {
		t.Errorf("LookupLine() file = %q, %t; want plugin.sp", name, found)
	}
}

func TestParser_RejectsAFileWithoutTheMagic(t *testing.T) {
	file := make([]byte, headerSize)

	if _, err := newParser(file).parse(); !stderrors.Is(err, ErrBadMagic) {
		t.Errorf("err = %v, want ErrBadMagic", err)
	}
}

func TestParser_RejectsAnUnknownFileVersion(t *testing.T) {
	file := make([]byte, headerSize)
	binary.LittleEndian.PutUint32(file, fileMagic)
	binary.LittleEndian.PutUint16(file[4:], 0x0200)

	if _, err := newParser(file).parse(); !stderrors.Is(err, ErrUnsupported) {
		t.Errorf("err = %v, want ErrUnsupported", err)
	}
}

func TestParser_RejectsATruncatedFile(t *testing.T) {
	file := compilePlugin(t, `public void F() {}`)

	if _, err := newParser(file[:len(file)/2]).parse(); !stderrors.Is(err, ErrMalformed) {
		t.Errorf("err = %v, want ErrMalformed", err)
	}
}

func TestParser_RejectsAFileTooSmallForAHeader(t *testing.T) {
	if _, err := newParser([]byte{1, 2, 3}).parse(); !stderrors.Is(err, ErrMalformed) {
		t.Errorf("err = %v, want ErrMalformed", err)
	}
}

func TestParser_CstringReadsUpToTheTerminator(t *testing.T) {
	p := newParser(nil)

	if s, err := p.cstring([]byte("ab\x00cd\x00"), 3); err != nil || s != "cd" {
		t.Errorf("cstring = %q, %v; want cd", s, err)
	}
	if _, err := p.cstring([]byte("abc"), 0); err == nil {
		t.Errorf("cstring accepted an unterminated string")
	}
	if _, err := p.cstring([]byte("a\x00"), 9); err == nil {
		t.Errorf("cstring accepted an out-of-bounds offset")
	}
}
