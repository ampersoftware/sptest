package sourcemod

import (
	"slices"
	"testing"
)

func TestFormatter_FormatsEverySpecifier(t *testing.T) {
	s := loadServer(t, `
public void OnPluginStart()
{
	char buffer[256];
	Format(buffer, sizeof(buffer), "%d|%i|%5d|%-4d|%05d|%u|%b|%x|%X|%c|%.2f|%f|%s|%.3s|%8s|%%|%N|%L",
		-7, 3, 42, 1, -12, -1, 5, 255, 255, 'A', 3.14159, 0.5, "str", "abcdef", "right", 0, 1);
	PrintToServer("%s", buffer);
}
`)
	if _, err := s.ConnectClient("Alice", ClientHuman, 0); err != nil {
		t.Fatal(err)
	}

	if err := s.Start(); err != nil {
		t.Fatal(err)
	}

	want := "-7|3|   42|1   |-0012|4294967295|101|ff|FF|A|3.14|0.500000|str|abc|   right|%|Console|Alice<2><[U:1:100002]><>"
	if got := s.Output(); !slices.Equal(got, []string{want}) {
		t.Errorf("Output() = %q, want %q", got, want)
	}
}

func TestFormatter_TruncatesToTheBuffer(t *testing.T) {
	s := loadServer(t, `
public void OnPluginStart()
{
	char buffer[6];
	int written = Format(buffer, sizeof(buffer), "%s", "engineer");
	PrintToServer("%s %d", buffer, written);
}
`)

	if err := s.Start(); err != nil {
		t.Fatal(err)
	}

	if got, want := s.Output(), []string{"engin 5"}; !slices.Equal(got, want) {
		t.Errorf("Output() = %q, want %q", got, want)
	}
}

func TestFormatter_ParsesNumbersLikeC(t *testing.T) {
	loadServer(t, ``)
	f := newFormatter(nil)

	if got := f.atoi(" -12xyz"); got != -12 {
		t.Errorf("atoi() = %d, want -12", got)
	}
	if got := f.atoi("x"); got != 0 {
		t.Errorf("atoi(x) = %d, want 0", got)
	}
	if got := f.atof("2.5abc"); got != 2.5 {
		t.Errorf("atof() = %v, want 2.5", got)
	}
	if got := f.itoa(-3); got != "-3" {
		t.Errorf("itoa() = %q, want -3", got)
	}
}
