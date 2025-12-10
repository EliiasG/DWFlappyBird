package web

import (
	"github.com/eliiasg/deltawing/web"
	"github.com/eliiasg/deltawing/web/app"
	"github.com/eliiasg/dwflappybird/flappybird"
)

func Start() {
	web.InitApp(initGame, updateGame)
}

var last float64
var a app.App

func initGame(app app.App) {
	flappybird.Start(app.Renderer(), app.Keyboard())
	a = app
}

func updateGame() {
	delta := float32(a.Time() - last)
	last = a.Time()
	//fmt.Println(1 / delta)
	flappybird.Update(delta)
}
