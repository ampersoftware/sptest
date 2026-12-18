package sourcemod

import (
	"slices"
	"strconv"

	"github.com/ampersoftware/sptest/pkg/vm"
)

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
	plugin       bool // the plugin created it, rather than the game
	hasMin       bool
	minimum      float32
	hasMax       bool
	maximum      float32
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

// SetString changes the value, clamped to the convar's bounds the way
// Source's ConVar does: a number outside them becomes the bound printed
// with "%f".
func (cv *conVar) SetString(value string) {
	if number, clamped := cv.clamp(cv.s.formatter.atof(value)); clamped {
		value = strconv.FormatFloat(float64(number), 'f', 6, 32)
	}
	cv.change(value)
}

// setInt sets an integer value, clamped to the bounds.
func (cv *conVar) setInt(value int32) {
	if number, clamped := cv.clamp(float32(value)); clamped {
		value = int32(number)
	}
	cv.change(strconv.Itoa(int(value)))
}

// setFloat sets a float value, clamped to the bounds and printed with "%f".
func (cv *conVar) setFloat(value float32) {
	value, _ = cv.clamp(value)
	cv.change(strconv.FormatFloat(float64(value), 'f', 6, 32))
}

// clamp returns value within the convar's bounds and whether it moved.
func (cv *conVar) clamp(value float32) (float32, bool) {
	switch {
	case cv.hasMin && value < cv.minimum:
		return cv.minimum, true
	case cv.hasMax && value > cv.maximum:
		return cv.maximum, true
	}
	return value, false
}

// change sets the value and fires the change hooks when it differs.
func (cv *conVar) change(value string) {
	old := cv.value
	cv.value = value
	if old == value {
		return
	}
	for _, hook := range slices.Clone(cv.changeHooks) {
		cv.s.call(hook, cv.handle, old, value)
	}
}
