package lib

import (
	"dvidbruhm/go-canvas/utils"
	"image/color"

	v "github.com/deeean/go-vector/vector2"
	"github.com/tdewolff/canvas"
)

type Particle struct {
	Pos      v.Vector2
	Vel      v.Vector2
	maxSpeed float64
	size     float64
	color    color.Color
	wrap     bool
	acc      v.Vector2
	friction float64
	trail    []v.Vector2
	trailLen int
	active   bool
}

func NewParticle(pos, vel v.Vector2, maxSpeed, size float64, color color.Color) *Particle {
	return &Particle{pos, vel, maxSpeed, size, color, true, *v.New(0, 0), 0, []v.Vector2{}, 0, true}
}

func (p *Particle) Update(sk *Sketch) {
	if !p.active {
		return
	}
	p.addTrail()
	// fmt.Println(p.Vel, p.acc)

	p.Vel = *p.Vel.Add(&p.acc)
	// fmt.Println(p.Vel, p.acc)

	if p.Vel.Magnitude() > p.maxSpeed {
		p.Vel = *p.Vel.Normalize().MulScalar(p.maxSpeed)
	}
	// fmt.Println(p.Vel, p.acc)

	p.Pos = *p.Pos.Add(&p.Vel)
	p.acc = *p.acc.MulScalar(p.friction)

	if p.wrap {
		if !p.inbounds(sk) {
			// p.resetPos(sk)
			p.active = false
		}
	}
}

func (p *Particle) Draw(sk *Sketch, ctx *canvas.Context) {
	ctx.SetStrokeWidth(p.size)
	ctx.SetStrokeColor(p.color)
	ctx.SetStrokeCapper(canvas.ButtCap)

	// ctx.SetStrokeJoiner(canvas.BevelJoin)
	for i := 1; i < len(p.trail); i++ {
		// sw := p.size * (float64(i) / float64(len(p.trail)))
		// ctx.SetStrokeWidth(sw)
		p1, p2 := p.trail[i-1], p.trail[i]
		ctx.MoveTo(p1.X, p1.Y)
		ctx.LineTo(p2.X, p2.Y)
		ctx.Stroke()
	}
}

func (p *Particle) AddForce(force *v.Vector2) {
	p.acc = *p.acc.Add(force)
}

func (p *Particle) SetFriction(friction float64) *Particle {
	p.friction = friction
	return p
}

func (p *Particle) SetMaxSpeed(maxSpeed float64) *Particle {
	p.maxSpeed = maxSpeed
	return p
}

func (p *Particle) SetSize(size float64) *Particle {
	p.size = size
	return p
}

func (p *Particle) SetColor(color color.Color) *Particle {
	p.color = color
	return p
}

func (p *Particle) SetTrailLen(trailLen int) *Particle {
	p.trailLen = trailLen
	return p
}

func (p *Particle) addTrail() {
	if p.trailLen < 2 {
		return
	}

	p.trail = append(p.trail, p.Pos)
	if len(p.trail) > p.trailLen {
		p.trail = p.trail[1:]
	}
}

func (p *Particle) inbounds(sk *Sketch) bool {
	if 0 < p.Pos.X && p.Pos.X < sk.Width &&
		0 < p.Pos.Y && p.Pos.Y < sk.Height {
		return true
	}
	return false
}

func (p *Particle) resetPos(sk *Sketch) {
	p.Pos = *utils.GetRandom2DVec(sk.Width, sk.Height)
	p.Vel = *v.New(0, 0)
	p.acc = *v.New(0, 0)
	p.trail = []v.Vector2{}
}
