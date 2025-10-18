package lib

import (
	"dvidbruhm/go-canvas/utils"
	"fmt"
	"image/color"
	"os"
	"path/filepath"

	"github.com/tdewolff/canvas"
	"github.com/tdewolff/canvas/renderers"
)

type Vision interface {
	Setup(sk *Sketch)
	Update(sk *Sketch)
	Draw(sk *Sketch, ctx *canvas.Context)
}

type Sketch struct {
	CurrentVis         Vision
	Name               string
	Iters              int
	Frame              int
	Width              float64
	Height             float64
	SaveAnim           bool
	Ctx                *canvas.Context
	Canvas             *canvas.Canvas
	OutputPath         string
	BackgroundColor    color.Color
	ClearBetweenFrames bool
	SaveFormat         string
}

func NewSketch(currentVis Vision, name string) *Sketch {
	sk := &Sketch{}
	sk.Width = 500
	sk.Height = 500
	sk.Iters = 0
	sk.CurrentVis = currentVis
	sk.Frame = 0
	sk.SaveAnim = false
	sk.OutputPath = "output"
	sk.BackgroundColor = color.Black
	sk.ClearBetweenFrames = false
	sk.SaveFormat = "svg"
	return sk
}

func (sk *Sketch) Run() {
	sk.ClearBackground()

	if sk.Iters <= 1 {
		sk.Iters = 1
	}

	for range sk.Iters {
		if sk.ClearBetweenFrames {
			sk.ClearBackground()
		}

		sk.Frame++
		sk.CurrentVis.Update(sk)
		sk.CurrentVis.Draw(sk, sk.Ctx)

		// TODO: SAVE ANIM
		// Probably keep an array of images and generate a gif at the end?
		if sk.SaveAnim {
			fmt.Println("Saving animation not implemented yet.")
		}
	}
}

func (sk *Sketch) Save() {
	os.MkdirAll(filepath.Join(sk.OutputPath, sk.Name), os.ModePerm)
	p := filepath.Join(sk.OutputPath, sk.Name, utils.UniquePath(sk.Name)+"."+sk.SaveFormat)
	if err := renderers.Write(p, sk.Canvas); err != nil {
		panic(err)
	}
	if err := renderers.Write(filepath.Join(sk.OutputPath, "current."+sk.SaveFormat), sk.Canvas); err != nil {
		panic(err)
	}
}

func (sk *Sketch) ClearBackground() {
	// Draw background
	sk.Ctx.Push()
	sk.Ctx.SetFillColor(sk.BackgroundColor)
	sk.Ctx.MoveTo(0, 0)
	sk.Ctx.LineTo(sk.Width, 0)
	sk.Ctx.LineTo(sk.Width, sk.Height)
	sk.Ctx.LineTo(0, sk.Height)
	sk.Ctx.Close()
	sk.Ctx.Fill()
	sk.Ctx.Pop()
}
