package sourcemod

import (
	"math"

	"github.com/ampersoftware/sptest/pkg/vm"
)

// floatEpsilon is FLT_EPSILON, which the engine's VectorNormalize adds to the
// length so a zero vector normalizes to zero.
const floatEpsilon float32 = 1.192092896e-07

func newVectorNatives(s *server) *vectorNatives {
	return &vectorNatives{s: s}
}

// vectorNatives implements vector.inc with the engine's mathlib formulas, in
// single precision like the engine.
type vectorNatives struct {
	s *server
}

func (n *vectorNatives) bindings() map[string]vm.NativeFunc {
	return map[string]vm.NativeFunc{
		"GetVectorLength":       n.getVectorLength,
		"GetVectorDistance":     n.getVectorDistance,
		"GetVectorDotProduct":   n.getVectorDotProduct,
		"GetVectorCrossProduct": n.getVectorCrossProduct,
		"NormalizeVector":       n.normalizeVector,
		"GetAngleVectors":       n.getAngleVectors,
		"GetVectorAngles":       n.getVectorAngles,
		"GetVectorVectors":      n.getVectorVectors,
	}
}

// vector reads the float[3] argument i.
func (n *vectorNatives) vector(c vm.Call, i int) [3]float32 {
	cells := c.Array(i, 3)
	return [3]float32{vm.CellFloat(cells[0]), vm.CellFloat(cells[1]), vm.CellFloat(cells[2])}
}

// store writes v to the float[3] argument i unless it is NULL_VECTOR.
func (n *vectorNatives) store(c vm.Call, i int, v [3]float32) {
	if c.Plugin().IsNullVector(c.Arg(i)) {
		return
	}
	c.SetArray(i, []int32{vm.Float(v[0]), vm.Float(v[1]), vm.Float(v[2])})
}

func (n *vectorNatives) dot(a, b [3]float32) float32 {
	return a[0]*b[0] + a[1]*b[1] + a[2]*b[2]
}

func (n *vectorNatives) cross(a, b [3]float32) [3]float32 {
	return [3]float32{a[1]*b[2] - a[2]*b[1], a[2]*b[0] - a[0]*b[2], a[0]*b[1] - a[1]*b[0]}
}

func (n *vectorNatives) length(v [3]float32) float32 {
	return float32(math.Sqrt(float64(n.dot(v, v))))
}

// normalize returns v scaled to unit length, the way VectorNormalize does.
func (n *vectorNatives) normalize(v [3]float32) [3]float32 {
	scale := 1 / (n.length(v) + floatEpsilon)
	return [3]float32{v[0] * scale, v[1] * scale, v[2] * scale}
}

// squared reports whether the optional squared argument i is set.
func (n *vectorNatives) squared(c vm.Call, i int) bool {
	return c.Count() >= i && c.Bool(i)
}

// GetVectorLength(const float vec[3], bool squared=false)
func (n *vectorNatives) getVectorLength(c vm.Call) int32 {
	v := n.vector(c, 1)
	if n.squared(c, 2) {
		return vm.Float(n.dot(v, v))
	}
	return vm.Float(n.length(v))
}

// GetVectorDistance(const float vec1[3], const float vec2[3], bool squared=false)
func (n *vectorNatives) getVectorDistance(c vm.Call) int32 {
	a, b := n.vector(c, 1), n.vector(c, 2)
	d := [3]float32{a[0] - b[0], a[1] - b[1], a[2] - b[2]}
	if n.squared(c, 3) {
		return vm.Float(n.dot(d, d))
	}
	return vm.Float(n.length(d))
}

// GetVectorDotProduct(const float vec1[3], const float vec2[3])
func (n *vectorNatives) getVectorDotProduct(c vm.Call) int32 {
	return vm.Float(n.dot(n.vector(c, 1), n.vector(c, 2)))
}

// GetVectorCrossProduct(const float vec1[3], const float vec2[3], float result[3])
func (n *vectorNatives) getVectorCrossProduct(c vm.Call) int32 {
	n.store(c, 3, n.cross(n.vector(c, 1), n.vector(c, 2)))
	return 0
}

// NormalizeVector(const float vec[3], float result[3]) returns the length before normalizing.
func (n *vectorNatives) normalizeVector(c vm.Call) int32 {
	v := n.vector(c, 1)
	n.store(c, 2, n.normalize(v))
	return vm.Float(n.length(v))
}

// sinCos returns the sine and cosine of degrees.
func (n *vectorNatives) sinCos(degrees float32) (float32, float32) {
	sin, cos := math.Sincos(float64(degrees) * math.Pi / 180)
	return float32(sin), float32(cos)
}

// GetAngleVectors(const float angle[3], float fwd[3], float right[3], float up[3])
// computes AngleVectors: any output may be NULL_VECTOR.
func (n *vectorNatives) getAngleVectors(c vm.Call) int32 {
	angle := n.vector(c, 1)
	sp, cp := n.sinCos(angle[0])
	sy, cy := n.sinCos(angle[1])
	sr, cr := n.sinCos(angle[2])
	n.store(c, 2, [3]float32{cp * cy, cp * sy, -sp})
	n.store(c, 3, [3]float32{-sr*sp*cy + cr*sy, -sr*sp*sy - cr*cy, -sr * cp})
	n.store(c, 4, [3]float32{cr*sp*cy + sr*sy, cr*sp*sy - sr*cy, cr * cp})
	return 0
}

// GetVectorAngles(const float vec[3], float angle[3]) computes VectorAngles.
func (n *vectorNatives) getVectorAngles(c vm.Call) int32 {
	v := n.vector(c, 1)
	var pitch, yaw float32
	if v[0] == 0 && v[1] == 0 {
		pitch = 90
		if v[2] > 0 {
			pitch = 270
		}
	} else {
		yaw = float32(math.Atan2(float64(v[1]), float64(v[0])) * 180 / math.Pi)
		if yaw < 0 {
			yaw += 360
		}
		pitch = float32(math.Atan2(float64(-v[2]), math.Hypot(float64(v[0]), float64(v[1]))) * 180 / math.Pi)
		if pitch < 0 {
			pitch += 360
		}
	}
	n.store(c, 2, [3]float32{pitch, yaw, 0})
	return 0
}

// GetVectorVectors(const float vec[3], float right[3], float up[3]) computes VectorVectors.
func (n *vectorNatives) getVectorVectors(c vm.Call) int32 {
	forward := n.vector(c, 1)
	if forward[0] == 0 && forward[1] == 0 {
		n.store(c, 2, [3]float32{0, -1, 0})
		n.store(c, 3, [3]float32{-forward[2], 0, 0})
		return 0
	}
	right := n.normalize(n.cross(forward, [3]float32{0, 0, 1}))
	n.store(c, 2, right)
	n.store(c, 3, n.normalize(n.cross(right, forward)))
	return 0
}
