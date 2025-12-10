package desktop

import (
	"github.com/eliiasg/deltawing/desktop"
	"github.com/eliiasg/dwflappybird/flappybird"
)

const updateTime = 1.0 / 60.0

func Start() {
	prgm := desktop.NewProgram(1280, 720, "FlappyWing")
	flappybird.Start(prgm.Renderer(), prgm.Window().Keyboard())
	lastUpdate := prgm.Time()
	for !prgm.Window().ShouldClose() {
		for lastUpdate+updateTime > prgm.Time() {
		}
		delta := float32(prgm.Time() - lastUpdate)
		lastUpdate = prgm.Time()
		flappybird.Update(delta)
		prgm.Window().UpdateView()
	}
	prgm.Terminate()
}
