package sourcemod

import "github.com/ampersoftware/sptest/pkg/vm"

func newConVar(s *server, name, value, description string, flags int32) *conVar {
	return &conVar{s: s, name: name, value: value, defaultValue: value, description: description, flags: flags}
}

// conVar is a console variable.
type conVar struct {
	s            *server
	name         string
	value        string
	defaultValue string
	description  string
	flags        int32
	handle       int32
	changeHooks  []vm.FuncID
}

func (cv *conVar) Name() string { return cv.name }

func (cv *conVar) String() string { return cv.value }

// Int parses the value like atoi.
func (cv *conVar) Int() int { return int(cv.s.formatter.atoi(cv.value)) }

// Float parses the value like atof.
func (cv *conVar) Float() float32 { return cv.s.formatter.atof(cv.value) }

func (cv *conVar) Bool() bool { return cv.Int() != 0 }

func (cv *conVar) Default() string { return cv.defaultValue }

// SetString changes the value and fires the change hooks when it differs.
func (cv *conVar) SetString(value string) {
	old := cv.value
	cv.value = value
	if old == value {
		return
	}
	for _, hook := range cv.changeHooks {
		cv.s.call(hook, cv.handle, old, value)
	}
}
