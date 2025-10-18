package lib

import (
	"dvidbruhm/go-canvas/utils"
	"math"

	v "github.com/deeean/go-vector/vector2"
	"github.com/tdewolff/canvas"
)

type Flowfield struct {
	resolution float64
	rows       int
	cols       int
	field      [][]float64
	fieldtype  FieldType
}

func NewFlowfield(sk *Sketch, resolution float64, fieldtype FieldType) *Flowfield {
	rows := int(math.Floor(sk.Height/resolution)) + 1
	cols := int(math.Floor(sk.Width/resolution)) + 1
	field := make([][]float64, rows)
	for i := range field {
		field[i] = make([]float64, cols)
	}
	return &Flowfield{resolution, rows, cols, field, fieldtype}
}

func (ff *Flowfield) Draw(sk *Sketch, ctx *canvas.Context) {
	// clr := utils.Gray(120)
	ctx.Push()
	ctx.SetStrokeWidth(ff.resolution / 3)
	ctx.SetStrokeCapper(canvas.RoundCap)
	edge := int(ff.cols / 8)

	for i := edge; i < ff.cols-edge; i++ {
		for j := edge; j < ff.rows-edge; j++ {
			pos := v.New(float64(i), float64(j)).MulScalar(ff.resolution) //.Sub(v.New(1, 1))
			value, vec := ff.GetValueAtPixel(pos)
			value = utils.MapFromTo(value, -1, 1, 255, 0)
			pos2 := pos.Add(vec.MulScalar(ff.resolution / 3))

			ctx.SetStrokeColor(canvas.RGBA(uint8(value), uint8(value), uint8(value), 0.2))
			ctx.MoveTo(pos.X, pos.Y)
			ctx.LineTo(pos2.X, pos2.Y)
			ctx.Stroke()
		}
	}
	ctx.Pop()
}

func (ff *Flowfield) GetValueAtPixel(pos *v.Vector2) (float64, *v.Vector2) {
	return ff.fieldtype.GetValueAtPixel(pos)
}
