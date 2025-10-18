package utils

import (
	"errors"
	"math"
	"math/rand"

	v "github.com/deeean/go-vector/vector2"
)

func PointAlongLine(start *v.Vector2, end *v.Vector2, prop float64) *v.Vector2 {
	dir := end.Sub(start)
	dir = dir.Normalize()
	mag := end.Sub(start).Magnitude()
	point := start.Add(dir.MulScalar(mag * prop))
	return point
}

func PointAlongCircle(pos *v.Vector2, r float64, angle float64) *v.Vector2 {
	panic(errors.ErrUnsupported)
}

func AngleToVec(angle float64) *v.Vector2 {
	vec := v.New(math.Cos(angle), math.Sin(angle))
	return vec.DivScalar(vec.Magnitude())
}

func MapFromTo(val, a, b, c, d float64) float64 {
	return (val-a)/(b-a)*(d-c) + c
}

func RescaleVec(vec *v.Vector2, magnitude float64) *v.Vector2 {
	return vec.MulScalar(magnitude / vec.Magnitude())
}

func ConstrainVec(vec *v.Vector2, magnitude float64) *v.Vector2 {
	if vec.Magnitude() > magnitude {
		return RescaleVec(vec, magnitude)
	}
	return vec
}

func GetRandom2DVec(x, y float64) *v.Vector2 {
	return v.New(rand.Float64()*x, rand.Float64()*y)
}

func Randf(min, max float64) float64 {
	return MapFromTo(rand.Float64(), 0, 1, min, max)
}
