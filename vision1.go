package main

import (
	"dvidbruhm/go-canvas/lib"
	"dvidbruhm/go-canvas/utils"
	"math/rand/v2"

	"github.com/deeean/go-vector/vector2"
	"github.com/tdewolff/canvas"
)

type Vision1 struct {
	ff       *lib.Flowfield
	parts    []*lib.Particle
	nb_parts int
}

func (vis *Vision1) Setup(sk *lib.Sketch) {
	sk.Width = 1000
	sk.Height = 1000
	sk.Iters = 100
	sk.BackgroundColor = canvas.RGB(30, 30, 46)
	sk.ClearBetweenFrames = false
	sk.SaveFormat = "png"

	vis.nb_parts = 1000
	// noiseff := lib.NewNoiseFF(rand.Float64()*100, 0.002, 1, 16)
	cliffordff := lib.NewCliffordFF(0.005, sk.Width, sk.Height)
	vis.ff = lib.NewFlowfield(sk, 20, cliffordff)

	for range vis.nb_parts {
		point := utils.PointAlongLine(vector2.New(200, 200), vector2.New(800, 800), rand.Float64())

		vis.parts = append(
			vis.parts,
			lib.NewParticle(*point, *vector2.New(0, 0), 8, 1, canvas.RGBA(200, 192, 147, 0.2)).
				SetFriction(0.90).
				SetTrailLen(sk.Iters))

		point = utils.PointAlongLine(vector2.New(800, 200), vector2.New(200, 800), rand.Float64())

		vis.parts = append(
			vis.parts,
			lib.NewParticle(*point, *vector2.New(0, 0), 8, 1, canvas.RGBA(200, 192, 147, 0.2)).
				SetFriction(0.90).
				SetTrailLen(sk.Iters))
	}
}

func (vis *Vision1) Update(sk *lib.Sketch) {
	for _, p := range vis.parts {
		_, vec := vis.ff.GetValueAtPixel(&p.Pos)
		p.AddForce(vec.MulScalar(1))
		p.Update(sk)
	}
}

func (vis *Vision1) Draw(sk *lib.Sketch, ctx *canvas.Context) {
	if sk.Frame == 1 {
		vis.ff.Draw(sk, ctx)
	}

	if sk.Frame == sk.Iters {
		for _, p := range vis.parts {
			p.Draw(sk, ctx)
		}
	}
}
