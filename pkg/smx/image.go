package smx

import (
	"slices"
	"sort"
)

func newImage() *image {
	return &image{}
}

// image is a parsed plugin.
type image struct {
	codeVersion uint8
	features    uint32
	code        []int32
	data        []byte
	memorySize  uint32
	publics     []Public
	pubvars     []Pubvar
	natives     []string
	lines       []lineInfo // sorted by address
	files       []fileInfo // sorted by address
}

func (im *image) CodeVersion() uint8 { return im.codeVersion }

func (im *image) Features() uint32 { return im.features }

func (im *image) HasFeature(feature uint32) bool { return im.features&feature == feature }

func (im *image) Code() []int32 { return im.code }

func (im *image) Data() []byte { return im.data }

func (im *image) MemorySize() uint32 { return im.memorySize }

func (im *image) Publics() []Public { return slices.Clone(im.publics) }

func (im *image) Pubvars() []Pubvar { return slices.Clone(im.pubvars) }

func (im *image) Natives() []string { return slices.Clone(im.natives) }

func (im *image) LookupLine(address uint32) (string, int, bool) {
	lineIndex := sort.Search(len(im.lines), func(i int) bool { return im.lines[i].address > address }) - 1
	if lineIndex < 0 {
		return "", 0, false
	}
	file := ""
	fileIndex := sort.Search(len(im.files), func(i int) bool { return im.files[i].address > address }) - 1
	if fileIndex >= 0 {
		file = im.files[fileIndex].name
	}
	return file, int(im.lines[lineIndex].line) + 1, true
}
