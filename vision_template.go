package main

import (
	"dvidbruhm/go-canvas/lib"

	"github.com/tdewolff/canvas"
)

type Vision0 struct {
}

func (vis *Vision0) Setup(sk *lib.Sketch) {
	sk.Width = 1000
	sk.Height = 1000
	sk.Iters = 1
	sk.BackgroundColor = canvas.RGB(35, 35, 51)
	sk.ClearBetweenFrames = false
	sk.SaveFormat = "svg"
}

func (vis *Vision0) Update(sk *lib.Sketch) {
}

func (vis *Vision0) Draw(sk *lib.Sketch, ctx *canvas.Context) {

}
