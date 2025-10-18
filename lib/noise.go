package lib

import (
	"errors"
	"math"
)

type simplex struct {
	grad [][]int
	perm []int
}

func NewSimplex() *simplex {
	sm := &simplex{}
	sm.grad = [][]int{{1, 1, 0}, {-1, 1, 0}, {1, -1, 0}, {-1, -1, 0}, {1, 0, 1}, {-1, 0, 1}, {1, 0, -1}, {-1, 0, -1}, {0, 1, 1}, {0, -1, 1}, {0, 1, -1}, {0, -1, -1}}
	sm.perm = []int{151, 160, 137, 91, 90, 15, 131, 13, 201, 95, 96, 53, 194, 233, 7, 225, 140, 36, 103, 30, 69, 142, 8, 99, 37, 240, 21, 10, 23, 190, 6, 148, 247, 120, 234, 75, 0, 26, 197, 62, 94, 252, 219, 203, 117, 35, 11, 32, 57, 177, 33, 88, 237, 149, 56, 87, 174, 20, 125, 136, 171, 168, 68, 175, 74, 165, 71, 134, 139, 48, 27, 166, 77, 146, 158, 231, 83, 111, 229, 122, 60, 211, 133, 230, 220, 105, 92, 41, 55, 46, 245, 40, 244, 102, 143, 54, 65, 25, 63, 161, 1, 216, 80, 73, 209, 76, 132, 187, 208, 89, 18, 169, 200, 196, 135, 130, 116, 188, 159, 86, 164, 100, 109, 198, 173, 186, 3, 64, 52, 217, 226, 250, 124, 123, 5, 202, 38, 147, 118, 126, 255, 82, 85, 212, 207, 206, 59, 227, 47, 16, 58, 17, 182, 189, 28, 42, 223, 183, 170, 213, 119, 248, 152, 2, 44, 154, 163, 70, 221, 153, 101, 155, 167, 43, 172, 9, 129, 22, 39, 253, 19, 98, 108, 110, 79, 113, 224, 232, 178, 185, 112, 104, 218, 246, 97, 228, 251, 34, 242, 193, 238, 210, 144, 12, 191, 179, 162, 241, 81, 51, 145, 235, 249, 14, 239, 107, 49, 192, 214, 31, 181, 199, 106, 157, 184, 84, 204, 176, 115, 121, 50, 45, 127, 4, 150, 254, 138, 236, 205, 93, 222, 114, 67, 29, 24, 72, 243, 141, 128, 195, 78, 66, 215, 61, 156, 180, 151, 160, 137, 91, 90, 15, 131, 13, 201, 95, 96, 53, 194, 233, 7, 225, 140, 36, 103, 30, 69, 142, 8, 99, 37, 240, 21, 10, 23, 190, 6, 148, 247, 120, 234, 75, 0, 26, 197, 62, 94, 252, 219, 203, 117, 35, 11, 32, 57, 177, 33, 88, 237, 149, 56, 87, 174, 20, 125, 136, 171, 168, 68, 175, 74, 165, 71, 134, 139, 48, 27, 166, 77, 146, 158, 231, 83, 111, 229, 122, 60, 211, 133, 230, 220, 105, 92, 41, 55, 46, 245, 40, 244, 102, 143, 54, 65, 25, 63, 161, 1, 216, 80, 73, 209, 76, 132, 187, 208, 89, 18, 169, 200, 196, 135, 130, 116, 188, 159, 86, 164, 100, 109, 198, 173, 186, 3, 64, 52, 217, 226, 250, 124, 123, 5, 202, 38, 147, 118, 126, 255, 82, 85, 212, 207, 206, 59, 227, 47, 16, 58, 17, 182, 189, 28, 42, 223, 183, 170, 213, 119, 248, 152, 2, 44, 154, 163, 70, 221, 153, 101, 155, 167, 43, 172, 9, 129, 22, 39, 253, 19, 98, 108, 110, 79, 113, 224, 232, 178, 185, 112, 104, 218, 246, 97, 228, 251, 34, 242, 193, 238, 210, 144, 12, 191, 179, 162, 241, 81, 51, 145, 235, 249, 14, 239, 107, 49, 192, 214, 31, 181, 199, 106, 157, 184, 84, 204, 176, 115, 121, 50, 45, 127, 4, 150, 254, 138, 236, 205, 93, 222, 114, 67, 29, 24, 72, 243, 141, 128, 195, 78, 66, 215, 61, 156, 180}
	return sm
}

func (sm *simplex) Simplex(dims ...float64) float64 {
	switch len(dims) {
	case 1:
		return sm.Simplex1D(dims[0])
	case 2:
		return sm.Simplex2D(dims[0], dims[1])
	default:
		panic(errors.ErrUnsupported)
	}
}

func (sm *simplex) Fractal(octaves int, freq float64, dims ...float64) float64 {
	switch len(dims) {
	case 1:
		return sm.Fractal1D(octaves, dims[0], freq, 0.5, 2)
	case 2:
		return sm.Fractal2D(octaves, dims[0], dims[1], freq, 0.5, 2)
	default:
		panic(errors.ErrUnsupported)
	}
}

func (sm *simplex) Simplex1D(x float64) float64 {
	i0 := int(math.Floor(x))
	i1 := i0 + 1
	x0 := x - float64(i0)
	x1 := x0 - 1

	t0 := (1 - x0*x0)
	t0 *= t0
	n0 := t0 * t0 * grad1D(sm.hash(i0), x0)

	t1 := (1 - x1*x1)
	t1 *= t1
	n1 := t1 * t1 * grad1D(sm.hash(i1), x1)
	return 0.395 * (n0 + n1)
}

func (sm *simplex) Simplex2D(x, y float64) float64 {
	// Skewing/Unskewing factors for 2D
	const F2 = 0.366025403 // 0.5 * (math.Sqrt(3) - 1)
	const G2 = 0.211324865 // (3 - sqrt(3)) / 6   = F2 / (1 + 2 * K)

	s := (x + y) * F2
	xs, ys := x+s, y+s

	i, j := math.Floor(xs), math.Floor(ys)
	t := (i + j) * G2
	x0, y0 := x-(i-t), y-(j-t)

	var i1, j1 int
	i1, j1 = 0, 1
	if x0 > y0 {
		i1, j1 = 1, 0
	}

	x1, y1 := x0-float64(i1)+G2, y0-float64(j1)+G2
	x2, y2 := x0-1+(2*G2), y0-1+(2*G2)

	// ii, jj := int(i)&255, int(j)&255
	// gi0 := sm.perm[ii+sm.perm[jj]] % 12
	// gi1 := sm.perm[ii+i1+sm.perm[jj+j1]] % 12
	// gi2 := sm.perm[ii+1+sm.perm[jj+1]] % 12

	gi0 := sm.hash(int(i) + sm.hash(int(j)))
	gi1 := sm.hash(int(i) + i1 + sm.hash(int(j)+j1))
	gi2 := sm.hash(int(i) + 1 + sm.hash(int(j)+1))

	var n0, n1, n2 float64
	n0, n1, n2 = 0, 0, 0

	t0 := 0.5 - x0*x0 - y0*y0
	if t0 >= 0 {
		t0 *= t0
		n0 = t0 * t0 * grad2D(gi0, x0, y0) //sm.dot(sm.grad[gi0], x0, y0)
	}

	t1 := 0.5 - x1*x1 - y1*y1
	if t1 >= 0 {
		t1 *= t1
		n1 = t1 * t1 * grad2D(gi1, x1, y1) //sm.dot(sm.grad[gi1], x1, y1)
	}

	t2 := 0.5 - x2*x2 - y2*y2
	if t2 >= 0 {
		t2 *= t2
		n2 = t2 * t2 * grad2D(gi2, x2, y2) //sm.dot(sm.grad[gi2], x2, y2)
	}

	return 45.23065 * (n0 + n1 + n2)
}

func (sm *simplex) Fractal1D(octaves int, x, freq, persistence, lacunarity float64) float64 {
	var sumNoise, sumAmp, amp float64
	amp = 1

	for range octaves {
		sumNoise += (amp * sm.Simplex(x*freq))
		sumAmp += amp

		freq *= lacunarity
		amp *= persistence
	}

	return sumNoise / sumAmp
}

func (sm *simplex) Fractal2D(octaves int, x, y, freq, persistence, lacunarity float64) float64 {
	var sumNoise, sumAmp, amp float64
	amp = 1

	for range octaves {
		sumNoise += (amp * sm.Simplex(x*freq, y*freq))
		sumAmp += amp

		freq *= lacunarity
		amp *= persistence
	}

	return sumNoise / sumAmp
}

func (sm *simplex) hash(i int) int {
	return int(sm.perm[i%256])
}

// func (*simplex) dot(g []int, x, y float64) float64 {
// 	return float64(g[0])*x + float64(g[1])*y
// }

func grad1D(hash int, x float64) float64 {
	h := hash & 0x0F
	g := float64(1 + (h & 7))
	if (h & 8) != 0 {
		g = -g
	}
	return g * x
}

func grad2D(hash int, x, y float64) float64 {
	h := hash & 7
	u, v := y, x
	if h < 4 {
		u, v = x, y
	}
	v *= 2
	if h%2 == 1 {
		u *= -1
	}
	if h%3 == 1 {
		v *= -1
	}
	return u + v
}
