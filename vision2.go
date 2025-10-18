package main

import (
	"dvidbruhm/go-canvas/lib"
	"dvidbruhm/go-canvas/utils"
	"image/color"
	"math"
	"math/rand/v2"
	"slices"

	"github.com/deeean/go-vector/vector2"
	"github.com/tdewolff/canvas"
)

type Vision2 struct {
	ff       *lib.Flowfield
	ff2      *lib.Flowfield
	n_points int
	parts    []*lib.Particle
}

func (vis *Vision2) Setup(sk *lib.Sketch) {
	sk.Width = 1000
	sk.Height = 1300
	sk.Iters = 1
	sk.BackgroundColor = canvas.RGB(35, 35, 51)
	sk.ClearBetweenFrames = false
	sk.SaveFormat = "png"
	vis.n_points = 200
}

func Col(a float64) color.RGBA {
	//return canvas.RGBA(0, 0, 0, min(1, a*4))
	return canvas.RGBA(200, 192, 147, a)
}

func (vis *Vision2) DrawHeart(sk *lib.Sketch, ctx *canvas.Context, xsize float64, ysize float64, xoff float64, yoff float64, angle float64, color color.Color, stroke float64, noiseLevel float64, seed float64, fill bool) []*vector2.Vector2 {
	noise := lib.NewSimplex()

	points := []*vector2.Vector2{}
	for i := range vis.n_points {
		t := float64(i) / float64(vis.n_points)
		t = utils.MapFromTo(t, 0, 1, 0, 2*math.Pi)
		n := noise.Simplex(t, seed) * noiseLevel
		if slices.Contains([]int{0, 1, vis.n_points - 1}, i) {
			n = 0
		}
		x := math.Pow(math.Sin(t), 3) + n
		y := 13*math.Cos(t) - 5*math.Cos(2*t) - 2*math.Cos(3*t) - math.Cos(4*t) + n
		points = append(points, &vector2.Vector2{X: x*100*xsize + (sk.Width * 0.75) + xoff, Y: y*10*ysize + (sk.Height / 3) + yoff})
	}

	ctx.SetStrokeWidth(stroke)
	ctx.SetStrokeColor(color)
	ctx.SetStrokeCapper(canvas.ButtCap)
	ctx.Push()
	ctx.RotateAbout(angle, sk.Width*0.75, sk.Height/3)
	for i := 1; i < len(points); i++ {
		p1, p2 := points[i-1], points[i]
		ctx.MoveTo(p1.X, p1.Y)
		ctx.LineTo(p2.X, p2.Y)
	}
	if fill {

		ctx.FillStroke()
	} else {
		ctx.Stroke()
	}
	ctx.Pop()

	return points
}

func (vis *Vision2) Update(sk *lib.Sketch) {
}

func (vis *Vision2) Draw(sk *lib.Sketch, ctx *canvas.Context) {
	for i := range 4 {
		for j := range 5 {
			xs := float64(i)*267 + 100
			ys := float64(j)*267 + 116
			Cross(ctx, xs, ys)
			if rand.Float64() < 0.5 && i < 3 && j < 4 {
				ctx.SetStrokeWidth(1)
				ctx.SetStrokeColor(Col(rand.Float64()))
				ctx.SetFillColor(color.Transparent)
				ctx.DrawPath(xs, ys, canvas.Rectangle(267, 267))
			}
		}
	}

	ctx.SetStrokeWidth(0)
	ctx.SetFillColor(Col(0.8))
	ctx.DrawPath(800, 1080, canvas.Circle(40))
	ctx.SetFillColor(sk.BackgroundColor)
	ctx.DrawPath(790, 1088, canvas.Circle(40))

	//ctx.Translate(300, 0)
	ctx.ResetStyle()
	ctx.SetStrokeWidth(1)
	ctx.SetFillColor(color.Transparent)
	n_ell := 20
	for i := range n_ell {
		a := float64(i+1) / float64(n_ell)
		ctx.SetStrokeColor(Col(0.5 * a))
		ctx.DrawPath(sk.Width*0.75+5+a*40, 190+a*30, canvas.Ellipse(a*150, a*50))
	}
	n_hearts := 10
	points := []*vector2.Vector2{}
	ctx.SetStrokeColor(color.Transparent)
	for i := range n_hearts {
		a := float64(i+1) / float64(n_hearts)
		a2 := (float64(i+1) / float64(n_hearts)) + 2
		sa2 := utils.MapFromTo(a2, 0, 1, 0.2, 0.6)
		points = vis.DrawHeart(sk, ctx, sa2, sa2, 0, 0, 0, Col(a*0.5), 3*a, 0.04, a, false)
	}
	ctx.ResetStyle()

	noiseff := lib.NewNoiseFF(rand.Float64()*100, 0.001, 1, 16)
	cliffordff := lib.NewCliffordFF(0.005, sk.Width, sk.Height)
	vis.ff = lib.NewFlowfield(sk, 20, noiseff)
	vis.ff2 = lib.NewFlowfield(sk, 20, cliffordff)

	for _, point := range points {
		vis.parts = append(
			vis.parts,
			lib.NewParticle(*point, *vector2.New(0, 0), 8, 4, Col(0.2)).
				SetFriction(0.90).
				SetTrailLen(sk.Iters))
	}

	n_steps := 50
	origine := vector2.Vector2{X: sk.Width * 0.75, Y: sk.Height / 3}
	for _, part := range vis.parts {
		for i := range n_steps {
			last_pos := part.Pos.Copy()
			a := (float64(i) + 1) / float64(n_steps)
			// ctx.SetStrokeColor(canvas.RGBA(200, 192, 147, a))
			f := part.Pos.Sub(&origine).Normalize()

			_, vec := vis.ff.GetValueAtPixel(&part.Pos)
			//_, vec2 := vis.ff2.GetValueAtPixel(&part.Pos)
			vec2 := &vector2.Vector2{X: -2, Y: 2}
			part.AddForce(f.Add(vec.Normalize().MulScalar(0.6)).MulScalar(1).Add(vec2))
			part.Update(sk)
			// part.Draw(sk, ctx)
			ctx.ResetStyle()
			ctx.SetStrokeWidth(0.3)
			ctx.SetFillColor(Col(a))
			ctx.SetStrokeColor(Col(a * 0.5))
			if i == int(float64(n_steps)*0.25) {
				ctx.SetStrokeColor(Col(1))
				ctx.SetStrokeWidth(2)
			}
			if i == int(float64(n_steps)*0.5) {
				ctx.SetStrokeColor(Col(0.75))
				ctx.SetStrokeWidth(1.5)
			}
			if i == int(float64(n_steps)*0.75) {
				ctx.SetStrokeColor(Col(0.75))
				ctx.SetStrokeWidth(1)
			}
			if i == n_steps-1 {
				ctx.SetStrokeColor(Col(0.25))
				ctx.SetStrokeWidth(0.5)
			}
			// ctx.DrawPath(part.Pos.X, part.Pos.Y, canvas.Circle(1))
			ctx.MoveTo(last_pos.X, last_pos.Y)
			ctx.LineTo(part.Pos.X, part.Pos.Y)
			ctx.Stroke()
		}
	}

	n_steps = 120
	f := vector2.Vector2{X: -1, Y: 1}
	// dest := vector2.Vector2{X: sk.Width - 200, Y: sk.Height - 150}
	// ctx.DrawPath(dest.X, dest.Y, canvas.Circle(5))

	dests := []vector2.Vector2{}
	for i := range len(vis.parts) {
		d := *utils.GetRandom2DVec(200, 300).Add(vector2.New(0, sk.Height-300))
		if vis.parts[i].Pos.Y > sk.Height/2 {
			d = *utils.GetRandom2DVec(500, 300).Add(vector2.New(400, sk.Height-300))
		}
		dests = append(dests, d)
		// ctx.DrawPath(d.X, d.Y, canvas.StarPolygon(8, 3, 1, true))
	}

	stars := []*vector2.Vector2{}

	for j, part := range vis.parts {
		for range n_steps {
			// if j%4 != 0 {
			// 	continue
			// }

			last_pos := part.Pos.Copy()

			if vector2.Distance(last_pos, &dests[j]) < 100 || part.Pos.X <= 50 || part.Pos.Y >= sk.Height-50 {
				ctx.ResetStyle()
				continue
			}

			// diff := vector2.Vector2{X: float64}
			diff := *dests[j].Sub(&part.Pos).Normalize().MulScalar(10)
			f = *f.Add(&diff)
			part.SetMaxSpeed(rand.Float64() * 20)
			part.AddForce(f.Normalize())
			part.Update(sk)

			ctx.ResetStyle()
			ctx.SetStrokeWidth(0)
			ctx.SetStrokeColor(Col(0.25))
			size := 0.4
			alpha := 0.25
			if rand.Float64() < 1000/((sk.Height-part.Pos.Y)*(sk.Height-part.Pos.Y)) {
				size = rand.Float64() * 3.5
				alpha = rand.Float64()/2 + 0.5
				if size > 2 {
					stars = append(stars, part.Pos.Copy())
				}
			}
			ctx.SetFillColor(Col(alpha))
			ctx.DrawPath(part.Pos.X, part.Pos.Y, canvas.Circle(size))
			// ctx.MoveTo(last_pos.X, last_pos.Y)
			// ctx.LineTo(part.Pos.X, part.Pos.Y)
			// ctx.Stroke()
		}
	}
	n_stars := 7
	sel_stars := []*vector2.Vector2{}
	for len(sel_stars) < n_stars {
		val := stars[rand.IntN(len(stars))]
		// if val.Y > sk.Height*0.75 {
		// 	if rand.Float64()*2 > 1/(sk.Height-val.Y) {
		// 		continue
		// 	}
		// }
		if slices.Contains(sel_stars, val) == false {
			sel_stars = append(sel_stars, val)
		}
	}

	for i := range len(sel_stars) {
		for j := i; j < len(sel_stars); j++ {
			if rand.Float64() > 0.25 {
				ctx.SetStrokeWidth(1)
				ctx.SetStrokeColor(Col(0.25))
				ctx.MoveTo(sel_stars[i].X, sel_stars[i].Y)
				ctx.LineTo(sel_stars[j].X, sel_stars[j].Y)
			}
		}
	}
	ctx.Stroke()

	// for _, part := range vis.parts {
	// 	ctx.SetStrokeColor(color.Transparent)
	// 	ctx.SetFillColor(canvas.RGBA(200, 192, 147, rand.Float64()))
	// 	ctx.DrawPath(part.Pos.X, part.Pos.Y, canvas.Circle(rand.Float64()*3))
	// }

	ctx.SetStrokeColor(color.Transparent)
	ctx.SetFillColor(sk.BackgroundColor) //canvas.RGBA(35, 35, 51, 0.9))
	// for i := range n_hearts {
	// 	a := float64(i+1) / float64(n_hearts)
	// 	a2 := (float64(i+1) / float64(n_hearts)) + 2
	// 	sa2 := utils.MapFromTo(a2, 0, 1, 0.2, 0.6)
	// 	points = vis.DrawHeart(sk, ctx, sa2, sa2, 0, 0, 0, canvas.RGBA(200, 192, 147, a*0.5), 3*a, 0.04, a, true)
	// 	println(a, sa2)
	// }
	vis.DrawHeart(sk, ctx, 1.4, 1.4, 0, 0, 0, Col(1*0.5), 3*1, 0.04, 1, true)
	ctx.ResetStyle()

	// vis.ff.Draw(sk, ctx)
	for i := range n_hearts {
		a := float64(i+1) / float64(n_hearts)
		sa := utils.MapFromTo(a, 0, 1, 0.2, 0.6)
		vis.DrawHeart(sk, ctx, sa, sa, 0, 0, 0, Col(a*0.5), 3*a, 0.1, a, false)
	}
	for i := range n_hearts {
		a := float64(i+1) / float64(n_hearts)
		a2 := (float64(i+1) / float64(n_hearts)) + 1
		sa2 := utils.MapFromTo(a2, 0, 1, 0.2, 0.6)
		vis.DrawHeart(sk, ctx, sa2, sa2, 0, 0, 0, Col(a*0.5), 3*a, 0.07, a, false)
	}
	for i := range n_hearts {
		a := float64(i+1) / float64(n_hearts)
		a2 := (float64(i+1) / float64(n_hearts)) + 2
		sa2 := utils.MapFromTo(a2, 0, 1, 0.2, 0.6)
		points = vis.DrawHeart(sk, ctx, sa2, sa2, 0, 0, 0, Col(a*0.5), 3*a, 0.04, a, false)
	}

	// ctx.SetFillColor(color.Transparent)
	// ctx.DrawPath(sk.Width-400, sk.Height-300, canvas.Rectangle(400, 300))

	// for i := range 1 { //len(vis.parts) {
	// 	pos := vis.parts[i].Pos
	// 	// ctx.DrawPath(pos.X, pos.Y, canvas.Line(1000, 1000))
	// 	ctx.DrawPath(pos.X, pos.Y, GetPolyline(pos, vector2.Vector2{X: 1000, Y: 1000}, 10))

	// }

}

func GetPolyline(start vector2.Vector2, end vector2.Vector2, n_points int) *canvas.Path {
	poly := canvas.Polyline{}
	for i := range n_points {
		frac := float64(i) / float64(n_points-1)
		p := start.MulScalar(1 - frac).Add(end.MulScalar(frac))
		println(p.X, p.Y)
		poly.Add(p.X, p.Y)
	}
	return poly.ToPath()
}

func Cross(ctx *canvas.Context, x float64, y float64) {
	ctx.SetStrokeWidth(2.5)
	ctx.SetStrokeColor(Col(0.75))
	ctx.MoveTo(x-5, y)
	ctx.LineTo(x+5, y)
	ctx.MoveTo(x, y-5)
	ctx.LineTo(x, y+5)
	ctx.Stroke()
}
