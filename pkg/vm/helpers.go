package vm

import (
	"fmt"
	"math"

	"github.com/ampersoftware/sptest/pkg/smx"
)

// Load creates a plugin instance from a parsed image. natives binds native
// names to implementations on top of the built-in float natives; any other
// native fails when the plugin calls it.
func Load(image smx.Image, natives map[string]NativeFunc) (Plugin, error) {
	dataSize := int64(len(image.Data()))
	size := max(int64(image.MemorySize()), dataSize)
	size = (size + cellBytes - 1) &^ (cellBytes - 1)
	size = max(size, dataSize+minHeapBytes)
	if size > math.MaxInt32 {
		return nil, fmt.Errorf("%w: %d bytes", ErrMemoryTooLarge, size)
	}

	mem := newMemory(image.Data(), int32(size), image.HasFeature(smx.FeatureHeapScopes), image.HasFeature(smx.FeatureDirectArrays))
	in := newInterpreter(image, mem, defaultMaxLoopIterations)
	for name, fn := range newCoreNatives().bindings() {
		in.bind(name, fn)
	}
	for name, fn := range natives {
		in.bind(name, fn)
	}
	return newPlugin(image, mem, in), nil
}

// LoadFile parses the .smx file at path and loads it like Load.
func LoadFile(path string, natives map[string]NativeFunc) (Plugin, error) {
	image, err := smx.ParseFile(path)
	if err != nil {
		return nil, err
	}
	return Load(image, natives)
}

// NewCoverage returns an empty coverage of image's code, for Plugin.SetCoverage.
func NewCoverage(image smx.Image) Coverage {
	return newCoverage(image)
}

// Float returns the cell holding f, for passing or returning floats.
func Float(f float32) int32 { return int32(math.Float32bits(f)) }

// CellFloat returns the float a cell holds.
func CellFloat(c int32) float32 { return math.Float32frombits(uint32(c)) }

// Bool returns the cell holding b.
func Bool(b bool) int32 {
	if b {
		return 1
	}
	return 0
}
