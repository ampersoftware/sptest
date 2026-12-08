package vm

import "math"

func newCoreNatives() *coreNatives {
	return &coreNatives{}
}

// coreNatives implements the natives of float.inc. They are part of the
// language (the compiler emits them for float operators), so every plugin gets
// them without the host binding anything.
type coreNatives struct{}

// bindings returns every core native by name.
func (n *coreNatives) bindings() map[string]NativeFunc {
	return map[string]NativeFunc{
		"float":          n.float,
		"FloatAdd":       n.add,
		"FloatSub":       n.sub,
		"FloatMul":       n.mul,
		"FloatDiv":       n.div,
		"FloatMod":       n.mod,
		"__FLOAT_ADD__":  n.add,
		"__FLOAT_SUB__":  n.sub,
		"__FLOAT_MUL__":  n.mul,
		"__FLOAT_DIV__":  n.div,
		"__FLOAT_MOD__":  n.mod,
		"__FLOAT_GT__":   n.greater,
		"__FLOAT_GE__":   n.greaterOrEqual,
		"__FLOAT_LT__":   n.less,
		"__FLOAT_LE__":   n.lessOrEqual,
		"__FLOAT_EQ__":   n.equal,
		"__FLOAT_NE__":   n.notEqual,
		"__FLOAT_NOT__":  n.not,
		"FloatCompare":   n.compare,
		"FloatFraction":  n.fraction,
		"FloatAbs":       n.abs,
		"RoundToZero":    n.roundToZero,
		"RoundToCeil":    n.roundToCeil,
		"RoundToFloor":   n.roundToFloor,
		"RoundToNearest": n.roundToNearest,
		"SquareRoot":     n.unary(math.Sqrt),
		"Exponential":    n.unary(math.Exp),
		"Sine":           n.unary(math.Sin),
		"Cosine":         n.unary(math.Cos),
		"Tangent":        n.unary(math.Tan),
		"ArcTangent":     n.unary(math.Atan),
		"ArcCosine":      n.unary(math.Acos),
		"ArcSine":        n.unary(math.Asin),
		"Pow":            n.pow,
		"Logarithm":      n.logarithm,
		"ArcTangent2":    n.arcTangent2,
	}
}

func (n *coreNatives) float(c Call) int32 { return Float(float32(c.Arg(1))) }

func (n *coreNatives) add(c Call) int32 { return Float(c.Float(1) + c.Float(2)) }

func (n *coreNatives) sub(c Call) int32 { return Float(c.Float(1) - c.Float(2)) }

func (n *coreNatives) mul(c Call) int32 { return Float(c.Float(1) * c.Float(2)) }

func (n *coreNatives) div(c Call) int32 { return Float(c.Float(1) / c.Float(2)) }

func (n *coreNatives) mod(c Call) int32 {
	return Float(float32(math.Mod(float64(c.Float(1)), float64(c.Float(2)))))
}

func (n *coreNatives) greater(c Call) int32 { return Bool(c.Float(1) > c.Float(2)) }

func (n *coreNatives) greaterOrEqual(c Call) int32 { return Bool(c.Float(1) >= c.Float(2)) }

func (n *coreNatives) less(c Call) int32 { return Bool(c.Float(1) < c.Float(2)) }

func (n *coreNatives) lessOrEqual(c Call) int32 { return Bool(c.Float(1) <= c.Float(2)) }

func (n *coreNatives) equal(c Call) int32 { return Bool(c.Float(1) == c.Float(2)) }

func (n *coreNatives) notEqual(c Call) int32 {
	a, b := c.Float(1), c.Float(2)
	if a != a || b != b {
		return 0 // NaN compares false either way, matching the VM
	}
	return Bool(a != b)
}

func (n *coreNatives) not(c Call) int32 {
	value := c.Float(1)
	return Bool(value != value || value == 0)
}

func (n *coreNatives) compare(c Call) int32 {
	a, b := c.Float(1), c.Float(2)
	switch {
	case a > b:
		return 1
	case a < b:
		return -1
	}
	return 0
}

func (n *coreNatives) fraction(c Call) int32 {
	value := float64(c.Float(1))
	return Float(float32(value - math.Floor(value)))
}

func (n *coreNatives) abs(c Call) int32 { return c.Arg(1) & 0x7fffffff }

func (n *coreNatives) roundToZero(c Call) int32 { return int32(math.Trunc(float64(c.Float(1)))) }

func (n *coreNatives) roundToCeil(c Call) int32 { return int32(math.Ceil(float64(c.Float(1)))) }

func (n *coreNatives) roundToFloor(c Call) int32 { return int32(math.Floor(float64(c.Float(1)))) }

// roundToNearest rounds halves to even, like the lrintf the reference VM uses.
func (n *coreNatives) roundToNearest(c Call) int32 {
	return int32(math.RoundToEven(float64(c.Float(1))))
}

func (n *coreNatives) unary(fn func(float64) float64) NativeFunc {
	return func(c Call) int32 { return Float(float32(fn(float64(c.Float(1))))) }
}

func (n *coreNatives) pow(c Call) int32 {
	return Float(float32(math.Pow(float64(c.Float(1)), float64(c.Float(2)))))
}

func (n *coreNatives) logarithm(c Call) int32 {
	value, base := float64(c.Float(1)), float64(c.Float(2))
	return Float(float32(math.Log(value) / math.Log(base)))
}

func (n *coreNatives) arcTangent2(c Call) int32 {
	return Float(float32(math.Atan2(float64(c.Float(1)), float64(c.Float(2)))))
}
