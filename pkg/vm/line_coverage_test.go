package vm

import "testing"

func TestLineCoverage_IsCoveredOnceItRan(t *testing.T) {
	if newLineCoverage("plugin.sp", 3, 0).Covered() {
		t.Errorf("a line that never ran is covered")
	}
	if line := newLineCoverage("plugin.sp", 3, 2); !line.Covered() || line.File != "plugin.sp" || line.Line != 3 || line.Count != 2 {
		t.Errorf("newLineCoverage() = %+v, want plugin.sp:3 covered twice", line)
	}
}
