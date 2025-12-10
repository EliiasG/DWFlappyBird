package flappybird

import (
	"github.com/eliiasg/deltawing/graphics/render"
	"github.com/eliiasg/deltawing/input"
	g "github.com/eliiasg/dwflappybird/flappybird/game"
	r "github.com/eliiasg/dwflappybird/flappybird/render"
)

var renderer render.Renderer
var game *g.Game
var rend *r.GameRenderer

func Start(renderer render.Renderer, keyboard input.Keyboard) {
	game = g.MakeGame()
	rend = r.MakeGameRenderer(renderer, game)
	keyboard.SetKeyPressedHandler(KeyPressed)
}

func Update(deltatime float32) {
	game.Update(deltatime)
	rend.Render()
}

func KeyPressed(key input.Key) {
	if key == input.KeySpace {
		game.KeyPressed()
	}
}
