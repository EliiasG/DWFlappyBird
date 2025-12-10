package render

// This renderer is not very optimized, but that does not really matter for a simple flappy bird game
// ... And the code is terrible

import (
	"bytes"
	_ "embed"
	"fmt"
	"math"

	"github.com/eliiasg/deltaui"
	"github.com/eliiasg/deltawing/graphics/render"
	"github.com/eliiasg/deltawing/graphics/text"
	"github.com/eliiasg/deltawing/graphics/vecsprite"
	"github.com/eliiasg/deltawing/util/buffers"
	"github.com/eliiasg/dwflappybird/flappybird/game"
	"github.com/eliiasg/dwflappybird/flappybird/render/functions"
	"github.com/eliiasg/trifont"
)

type SpriteOperation struct {
	render.Operation
	ScaleChannel render.Channel
	LayerChannel render.Channel
}

type FlappySpriteBuffer struct {
	render.SpriteBuffer
	Bird, Pipe, Ground uint32
}

type FlappyTextRenderer struct {
	*text.TextRenderer
	ScaleChannel render.Channel
}

type GameRenderer struct {
	Renderer render.Renderer
	Game     *game.Game
	Canvas   *deltaui.Canvas
	Data     render.DataBuffer
	Text     *FlappyTextRenderer
	Target   render.RenderTarget
}

//go:embed Assets/Export/Bird.tris
var binBird []byte

//go:embed Assets/Export/Pipe.tris
var binPipe []byte

//go:embed Assets/Export/Ground.tris
var binGround []byte

//go:embed Assets/font.trif
var binFont []byte

func MakeGameRenderer(renderer render.Renderer, game *game.Game) *GameRenderer {
	dat := renderer.MakeDataBuffer(false)
	dat.SetLayout(render.Input(render.InputFloat, 2), render.Input(render.InputFloat, 1))
	return &GameRenderer{
		Renderer: renderer,
		Game:     game,
		Canvas:   deltaui.NewCanvas(renderer, deltaui.NewSpriteManager(renderer), 1, 20),
		Data:     dat,
		Text:     makeTextRenderer(renderer),
		Target:   renderer.MakeRenderTarget(1, 1, true),
	}
}

func makeSpriteBuffer(renderer render.Renderer) *FlappySpriteBuffer {
	// sprites
	bird, err := vecsprite.FromBytes(bytes.NewReader(binBird))
	if err != nil {
		panic(err)
	}
	pipe, err := vecsprite.FromBytes(bytes.NewReader(binPipe))
	if err != nil {
		panic(err)
	}
	ground, err := vecsprite.FromBytes(bytes.NewReader(binGround))
	if err != nil {
		panic(err)
	}

	// spritebuffer
	builder := renderer.MakeSpriteBufferBuilder()
	birdIdx := builder.AddSprite(bird)
	pipeIdx := builder.AddSprite(pipe)
	groundIdx := builder.AddSprite(ground)

	return &FlappySpriteBuffer{builder.MakeBuffer(true), birdIdx, pipeIdx, groundIdx}
}

func makeProcedure(renderer render.Renderer) (render.Procedure, [4]render.Channel) {
	// procedure
	builder := renderer.MakeProcedureBuilder()
	inPositionChannel := builder.AddAttributeChannel(render.Type(render.ShaderFloat, 2))
	outPositionChannel := builder.AddIntermediateChannel(render.Type(render.ShaderFloat, 2), "")
	rotationChannel := builder.AddAttributeChannel(render.Type(render.ShaderFloat, 1))
	scaleChannel := builder.AddOperationChannel(render.Type(render.ShaderFloat, 1))
	layerChannel := builder.AddOperationChannel(render.Type(render.ShaderUnsignedInt, 1))

	xAx := builder.AddIntermediateChannel(render.Type(render.ShaderFloat, 2), "")
	yAx := builder.AddIntermediateChannel(render.Type(render.ShaderFloat, 2), "")

	if err := builder.CallFunction(functions.ScaleRotation, scaleChannel, rotationChannel, inPositionChannel, outPositionChannel, xAx, yAx); err != nil {
		panic(err)
	}

	if err := builder.SetXAxisChannel(xAx); err != nil {
		panic(err)
	}
	if err := builder.SetYAxisChannel(yAx); err != nil {
		panic(err)
	}
	if err := builder.SetPositionChannel(outPositionChannel); err != nil {
		panic(err)
	}
	if err := builder.SetLayerChannel(layerChannel); err != nil {
		panic(err)
	}
	proc, err := builder.Finish()
	if err != nil {
		panic(err)
	}
	return proc, [4]render.Channel{inPositionChannel, rotationChannel, scaleChannel, layerChannel}
}

func makeSpriteOperation(renderer render.Renderer, data render.DataBuffer) *SpriteOperation {
	proc, channels := makeProcedure(renderer)
	// operation
	op := renderer.MakeOperation(proc)
	op.SetInstanceAttribute(channels[0], data, 0, 0)
	op.SetInstanceAttribute(channels[1], data, 0, 1)
	return &SpriteOperation{
		op,
		channels[2],
		channels[3],
	}
}

func makeTextRenderer(renderer render.Renderer) *FlappyTextRenderer {
	proc, channels := makeProcedure(renderer)

	font, err := trifont.FromBinary(bytes.NewReader(binFont))
	if err != nil {
		panic(err)
	}
	glyphs, err := text.LoadFont(font, "", renderer)
	if err != nil {
		panic(err)
	}
	// textrenderer
	rend := &FlappyTextRenderer{
		TextRenderer: &text.TextRenderer{
			Operation:       renderer.MakeOperation(proc),
			PositionChannel: channels[0],
			GlyphBuffer:     glyphs,
			DefaultGlyph:    '?',
			LineSpacing:     1.5,
			SpaceSpacing:    .2,
		},
		ScaleChannel: channels[2],
	}
	rend.Operation.SetChannelValue(channels[3], uint32(100))
	rend.Init(renderer)
	return rend
}

func addInstance(buffer *[]uint32, x, y, rot float32) {
	buffers.AddTo(buffer, x)
	buffers.AddTo(buffer, y)
	buffers.AddTo(buffer, rot)
}

func (g *GameRenderer) Render() {
	prim := g.Renderer.PrimaryRenderTarget()
	tar := g.Target
	if tar.Width() != prim.Width() || tar.Height() != prim.Height() {
		tar.Resize(prim.Width(), prim.Height())
	}
	tar.Clear(77, 155, 230)
	scale := float32(prim.Height()) / game.GameHeight
	op := g.Operation
	op.SetChannelValue(op.ScaleChannel, scale)
	g.drawBird()
	g.drawPipes()
	g.drawGround()
	g.drawText(scale)
	g.Target.BlitTo(g.Renderer.PrimaryRenderTarget(), 0, 0)
}

func (g *GameRenderer) drawBird() {
	// set values
	op := g.Operation
	op.SetChannelValue(op.LayerChannel, uint32(1))
	op.SetSprite(g.SpriteBuffer.SpriteBuffer, g.SpriteBuffer.Bird)
	op.SetAmount(1)
	// draw bird
	buf := make([]uint32, 0, 1)
	bird := &g.Game.Bird
	rot := float32(-.25)
	if bird.Velocity > 0 {
		rot = float32(math.Min(float64(bird.Velocity*bird.Velocity/800), 1.82)) - .25
	}
	if g.Game.State == game.Starting {
		rot = 0
	}
	addInstance(&buf, bird.X, bird.Y, rot)
	g.Data.SetData32(buf)
	op.DrawTo(g.Target)
}

func (g *GameRenderer) drawPipes() {
	// set values
	op := g.Operation
	op.SetChannelValue(op.LayerChannel, uint32(0))
	op.SetSprite(g.SpriteBuffer.SpriteBuffer, g.SpriteBuffer.Pipe)
	op.SetAmount(uint32(len(g.Game.Pipes)))
	// draw pipes
	buf := make([]uint32, 0, len(g.Game.Pipes))
	for _, pipe := range g.Game.Pipes {
		addInstance(&buf, pipe.X, pipe.Y, 0)
	}
	g.Data.SetData32(buf)
	op.DrawTo(g.Target)
}

func (g *GameRenderer) drawGround() {
	// set values
	op := g.Operation
	op.SetChannelValue(op.LayerChannel, uint32(2))
	op.SetSprite(g.SpriteBuffer.SpriteBuffer, g.SpriteBuffer.Ground)
	amt := uint32((float32(g.Target.Width())/float32(g.Target.Height()))*game.GameHeight/2 + 3)
	op.SetAmount(amt)
	// draw ground
	buf := make([]uint32, 0, 1)
	for i := uint32(0); i < amt; i++ {
		addInstance(&buf, (float32(i*2) + 1 - g.Game.Distance), (game.GameHeight - game.GroundHeight), 0)
	}
	g.Data.SetData32(buf)
	op.DrawTo(g.Target)
}

func (g *GameRenderer) drawText(scale float32) {
	// message
	messages := []string{"Press space to begin"}
	yPos := float32(1.5)
	if g.Game.State == game.Running {
		yPos = 0
		messages[0] = fmt.Sprint(g.Game.Score)
	} else if g.Game.State == game.GameOver {
		yPos = 1
		messages[0] = fmt.Sprintf("Score: %v", g.Game.Score)
		messages = append(messages, fmt.Sprintf("\nBest: %v", g.Game.Best))
		if g.Game.Bird.BelowGround() {
			messages = append(messages, "\n\nPress space to retry")
		}
	}
	// rendering
	txt := g.Text
	txt.Clear()
	g.Text.Operation.SetChannelValue(g.Text.ScaleChannel, scale*3)
	width := float32(g.Target.Width()) / scale
	for _, message := range messages {
		textWidth := txt.StringWidth(message)
		txt.AddText(width/6-textWidth/2, yPos, message)
	}
	txt.UpdateText()
	txt.DrawTo(g.Target)
}
