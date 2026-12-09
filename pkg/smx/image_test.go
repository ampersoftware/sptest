package smx

import (
	"slices"
	"testing"
)

func TestImage_LookupLineFindsTheLineAndFileStartingAtOrBeforeAnAddress(t *testing.T) {
	im := newImage()
	im.files = []fileInfo{newFileInfo(0, "a.sp"), newFileInfo(100, "b.inc")}
	im.lines = []lineInfo{newLineInfo(8, 0), newLineInfo(40, 9), newLineInfo(120, 2)}

	cases := []struct {
		address uint32
		file    string
		line    int
		ok      bool
	}{
		{4, "", 0, false},
		{8, "a.sp", 1, true},
		{60, "a.sp", 10, true},
		{130, "b.inc", 3, true},
	}
	for _, c := range cases {
		file, line, ok := im.LookupLine(c.address)
		if file != c.file || line != c.line || ok != c.ok {
			t.Errorf("LookupLine(%d) = %q, %d, %t; want %q, %d, %t", c.address, file, line, ok, c.file, c.line, c.ok)
		}
	}
}

func TestImage_LinesEndEachRangeWhereTheNextAddressStarts(t *testing.T) {
	im := newImage()
	im.code = make([]int32, 50)
	im.files = []fileInfo{newFileInfo(0, "a.sp"), newFileInfo(100, "b.inc")}
	im.lines = []lineInfo{newLineInfo(8, 0), newLineInfo(40, 9), newLineInfo(40, 10), newLineInfo(120, 2)}

	got := im.Lines()

	want := []LineRange{
		newLineRange("a.sp", 1, 8, 40),
		newLineRange("a.sp", 10, 40, 120),
		newLineRange("a.sp", 11, 40, 120),
		newLineRange("b.inc", 3, 120, 200),
	}
	if !slices.Equal(got, want) {
		t.Errorf("Lines() = %+v, want %+v", got, want)
	}
}

func TestImage_AccessorsReturnCopiesOfTheTables(t *testing.T) {
	im := newImage()
	im.publics = []Public{newPublic("F", 0)}
	im.natives = []string{"N"}
	im.pubvars = []Pubvar{newPubvar("V", 0)}

	im.Publics()[0].Name = "changed"
	im.Natives()[0] = "changed"
	im.Pubvars()[0].Name = "changed"

	if im.publics[0].Name != "F" || im.natives[0] != "N" || im.pubvars[0].Name != "V" {
		t.Errorf("an accessor exposed the image's own slice")
	}
}

func TestImage_HasFeatureChecksEveryRequestedFlag(t *testing.T) {
	im := newImage()
	im.features = FeatureHeapScopes | FeatureDirectArrays

	if !im.HasFeature(FeatureHeapScopes) || im.HasFeature(FeatureNullFunctions) || im.HasFeature(FeatureHeapScopes|FeatureNullFunctions) {
		t.Errorf("HasFeature gave the wrong answer for features %#x", im.features)
	}
}
