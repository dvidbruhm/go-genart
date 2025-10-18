package lib

import (
	"dvidbruhm/go-canvas/utils"
	"math"

	v "github.com/deeean/go-vector/vector2"
)

type FieldType interface {
	GetValueAtPixel(pos *v.Vector2) (float64, *v.Vector2)
}

// Noise field
type NoiseFF struct {
	noise  *simplex
	seed   float64
	octave int
	freq   float64
	scale  float64
}

func NewNoiseFF(seed, scale, freq float64, octave int) *NoiseFF {
	noise := NewSimplex()
	return &NoiseFF{noise, seed, octave, freq, scale}
}

func (nff *NoiseFF) GetValueAtPixel(pos *v.Vector2) (float64, *v.Vector2) {
	value := nff.noise.Fractal(nff.octave, nff.freq, nff.scale*pos.X+nff.seed, nff.scale*pos.Y+nff.seed)
	angle := utils.MapFromTo(value, 0, 1, 0, 2*math.Pi)
	return value, utils.AngleToVec(angle)
}

// Clifford field
type CliffordFF struct {
	scale  float64
	width  float64
	height float64
	a      float64
	b      float64
	c      float64
	d      float64
}

func NewCliffordFF(scale, width, height float64) *CliffordFF {
	a := utils.Randf(-2, 2)
	b := utils.Randf(-2, 2)
	c := utils.Randf(-2, 2)
	d := utils.Randf(-2, 2)
	return &CliffordFF{scale, width, height, a, b, c, d}
}

func (cff *CliffordFF) GetValueAtPixel(pos *v.Vector2) (float64, *v.Vector2) {
	x := (pos.X - cff.width/2) * cff.scale
	y := (pos.Y - cff.height/2) * cff.scale
	x1 := math.Sin(cff.a*y) + cff.c*math.Cos(cff.a*x)
	y1 := math.Sin(cff.b*x) + cff.d*math.Cos(cff.b*y)
	angle := math.Atan2(y1-y, x1-x)
	return angle, utils.AngleToVec(angle)
}
