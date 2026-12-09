package vm

import (
	"strings"
	"testing"
)

func TestCoverage_CountsHowOftenEachLineRanAcrossInvokes(t *testing.T) {
	p := loadPlugin(t, `public int Classify(int value)
{
	int total;
	if (value > 10)
	{
		return 2;
	}
	// count up to value
	for (int i = 0; i < value; i++)
	{
		total++;
	}
	return total;
}`, nil)
	c := NewCoverage(p.Image())
	p.SetCoverage(c)

	for range 2 {
		if _, err := p.InvokeName("Classify", 3); err != nil {
			t.Fatal(err)
		}
	}

	counts := map[int]uint64{}
	for _, line := range c.Lines() {
		if strings.HasSuffix(line.File, "plugin.sp") { // core.inc compiles code in too
			counts[line.Line] = line.Count
		}
	}
	for line, want := range map[int]uint64{4: 2, 6: 0, 11: 6, 13: 2} {
		if got, ok := counts[line]; !ok || got != want {
			t.Errorf("line %d ran %d times (has code: %t), want %d", line, got, ok, want)
		}
	}
	if _, ok := counts[8]; ok {
		t.Errorf("line 8 (a comment) is in Lines()")
	}
}

func TestCoverage_AddsUpPluginsLoadedFromTheSameImage(t *testing.T) {
	p := loadPlugin(t, `public void F() {}`, nil)
	second, err := Load(p.Image(), nil)
	if err != nil {
		t.Fatal(err)
	}
	c := NewCoverage(p.Image())
	p.SetCoverage(c)
	second.SetCoverage(c)

	if _, err = p.InvokeName("F"); err != nil {
		t.Fatal(err)
	}
	if _, err = second.InvokeName("F"); err != nil {
		t.Fatal(err)
	}

	fn, _ := p.Public("F")
	address := p.Image().Publics()[fn>>1].Address
	if got := c.Count(address + cellBytes); got != 2 {
		t.Errorf("Count(first instruction of F) = %d, want 2", got)
	}
}

func TestCoverage_CountIsZeroForAddressesOutsideTheCode(t *testing.T) {
	p := loadPlugin(t, `public void F() {}`, nil)
	c := NewCoverage(p.Image())

	if c.Count(2) != 0 || c.Count(1<<30) != 0 {
		t.Errorf("Count() of an unaligned or out-of-range address is not 0")
	}
	if c.Image() != p.Image() {
		t.Errorf("Image() is not the image the coverage was made for")
	}
}
