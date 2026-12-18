package commands

func newEventFileCoverage(path string, lines map[int]uint64) eventFileCoverage {
	return eventFileCoverage{Path: path, Lines: lines}
}

// eventFileCoverage is the coverage of one plugin file: how many times each
// of its lines with code ran, by line number.
type eventFileCoverage struct {
	Path  string         `json:"path"` // absolute
	Lines map[int]uint64 `json:"lines"`
}
