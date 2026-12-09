package vm

import (
	"cmp"
	"slices"

	"github.com/ampersoftware/sptest/pkg/smx"
)

func newCoverage(image smx.Image) *coverage {
	return &coverage{image: image, counts: make([]uint64, len(image.Code()))}
}

// coverage counts how often each instruction of an image ran.
type coverage struct {
	image  smx.Image
	counts []uint64 // by code cell; only the cells that start an instruction count up
}

func (c *coverage) Image() smx.Image { return c.image }

func (c *coverage) Count(address uint32) uint64 {
	index := address / cellBytes
	if address%cellBytes != 0 || int(index) >= len(c.counts) {
		return 0
	}
	return c.counts[index]
}

func (c *coverage) Lines() []LineCoverage {
	type key struct {
		file string
		line int
	}
	counts := map[key]uint64{}
	for _, r := range c.image.Lines() {
		lineKey := key{r.File, r.Line}
		count := counts[lineKey]
		for address := r.Start; address < r.End; address += cellBytes {
			count = max(count, c.Count(address))
		}
		counts[lineKey] = count
	}

	lines := make([]LineCoverage, 0, len(counts))
	for lineKey, count := range counts {
		lines = append(lines, newLineCoverage(lineKey.file, lineKey.line, count))
	}
	slices.SortFunc(lines, func(a, b LineCoverage) int {
		return cmp.Or(cmp.Compare(a.File, b.File), cmp.Compare(a.Line, b.Line))
	})
	return lines
}
