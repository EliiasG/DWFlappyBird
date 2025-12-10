package functions

import (
	_ "embed"

	"github.com/eliiasg/deltawing/graphics/render"
)

//go:embed scalerot.glsl
var scaleRotationSource string

var ScaleRotation *render.Function

func init() {
	ScaleRotation = render.NewFunction(scaleRotationSource, "ScaleRot",
		render.Type(render.ShaderFloat, 1), // scale
		render.Type(render.ShaderFloat, 1), // rotation
		render.Type(render.ShaderFloat, 2), // inPos
		render.Type(render.ShaderFloat, 2), // outPos
		render.Type(render.ShaderFloat, 2), // xAx
		render.Type(render.ShaderFloat, 2), // yAx
	)
}
