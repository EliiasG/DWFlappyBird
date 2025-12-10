package game

import (
	"math"
	"math/rand"
)

const (
	GameHeight     = 20.
	Acceleration   = 100.
	FlapSpeed      = 42.5
	Drag           = .9
	VelocityScale  = .75
	Speed          = 7.5
	GroundHeight   = 2.
	BirdWidth      = 1.2
	BirdHeight     = .5
	PipeSpacing    = 5.
	MinPipeDelay   = 1.5
	MaxPipeDelay   = 2.5
	PipeWidth      = 3.
	PipeHoleHeight = 6.
	PipeMax        = (GameHeight - GroundHeight) - PipeSpacing
	BirdStart      = (GameHeight - GroundHeight) / 2
)

type GameState uint32

const (
	Starting GameState = iota
	Running
	GameOver
)

type Bird struct {
	X, Y, Velocity float32
}

func (b *Bird) BelowGround() bool {
	return b.Y+BirdHeight/2 > GameHeight-GroundHeight
}

type Pipe struct {
	X, Y float32
}

type Game struct {
	State       GameState
	Score       uint32
	Best        uint32
	Pipes       [128]Pipe
	NextPipeIdx int
	Bird        Bird
	Distance    float32
	Time        float64
	PipeDelay   float32
	WasTouching bool
}

func MakeGame() *Game {
	g := &Game{
		Pipes: [128]Pipe{},
		Bird:  Bird{GameHeight / 4, BirdStart, 0},
	}
	g.resetPipes()
	return g
}

func (g *Game) resetPipes() {
	for i := range g.Pipes {
		g.Pipes[i] = Pipe{-5, 0}
	}
}

func (g *Game) Update(deltatime float32) {
	g.Time += float64(deltatime)
	if g.State != GameOver {
		g.Distance += Speed * deltatime
		g.Distance = float32(math.Mod(float64(g.Distance), 2))
	}
	// distance
	if g.State == Running {
		g.updateRunning(deltatime)
	} else if g.State == Starting {
		g.updateStarting(deltatime)
	} else {
		g.updateBird(deltatime)
	}
}

func (g *Game) updateStarting(deltatime float32) {
	g.Bird.Y = BirdStart + float32(math.Sin(g.Time*math.Pi))
}

func (g *Game) updateBird(deltatime float32) {
	if g.Bird.BelowGround() {
		return
	}
	g.Bird.Velocity += deltatime * Acceleration
	g.Bird.Velocity *= float32(math.Pow(1-Drag, float64(deltatime)))
	g.Bird.Y += g.Bird.Velocity * deltatime * VelocityScale
	if g.Bird.Y < 0 && g.Bird.Velocity < 0 {
		g.Bird.Velocity = 0
	}
}

func (g *Game) updateRunning(deltatime float32) {
	g.updateBird(deltatime)
	// pipes
	g.PipeDelay -= deltatime
	if g.PipeDelay < 0 {
		g.Pipes[g.NextPipeIdx] = Pipe{50, PipeSpacing + rand.Float32()*(PipeMax-PipeSpacing)}
		g.NextPipeIdx++
		g.NextPipeIdx %= len(g.Pipes)
		g.PipeDelay = MinPipeDelay + rand.Float32()*(MaxPipeDelay-MinPipeDelay)
	}
	for i := range g.Pipes {
		g.Pipes[i].X -= Speed * deltatime
	}
	// ground and ceiling collision
	if g.Bird.BelowGround() || g.Bird.Y < 0 {
		g.State = GameOver
	}
	// pipe collision
	anyTouch := false
	for _, pipe := range g.Pipes {
		//check if bird touches pipe horizontally
		hor := g.Bird.X+BirdWidth > pipe.X && g.Bird.X-BirdWidth < pipe.X+PipeWidth
		if !hor {
			continue
		}
		anyTouch = true
		// check is bird is in pipe hole
		vert := g.Bird.Y-BirdHeight/2 > pipe.Y-PipeHoleHeight/2 && g.Bird.Y+BirdHeight/2 < pipe.Y+PipeHoleHeight/2
		if !vert {
			g.State = GameOver
			g.Bird.Velocity = -FlapSpeed / 2
		} else if !g.WasTouching {
			g.Score++
			if g.Score > g.Best {
				g.Best = g.Score
			}
			g.WasTouching = true
		}
	}
	if !anyTouch {
		g.WasTouching = false
	}
}

func (g *Game) KeyPressed() {
	if g.State == GameOver && g.Bird.BelowGround() {
		g.State = Starting
		g.Bird.Y = BirdStart
		g.Bird.Velocity = 0.0
		g.resetPipes()
		g.Score = 0
	} else if g.State == Starting {
		g.State = Running
		g.PipeDelay = MinPipeDelay
	}
	if g.State == Running {
		g.Bird.Velocity = -FlapSpeed
	}
}
