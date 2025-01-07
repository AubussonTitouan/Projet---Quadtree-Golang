package animation

import (
	"bytes"
	_ "embed"
	"image"
	"log"

	"gitlab.univ-nantes.fr/jezequel-l/quadtree/configuration"

	"github.com/hajimehoshi/ebiten/v2"
)

//go:embed assets/water.png
var waterSpriteSheetBytes []byte

const MaxFrames = 32

type WaterAnimationSettings struct {
	SpriteSheet  *ebiten.Image
	CurrentFrame uint8
}

var WaterAnimation WaterAnimationSettings

func Enable() {

	decoded, _, err := image.Decode(bytes.NewReader(waterSpriteSheetBytes))
	if err != nil {
		log.Fatal(err)
	}
	WaterImage := ebiten.NewImageFromImage(decoded)

	WaterAnimation = WaterAnimationSettings{SpriteSheet: WaterImage, CurrentFrame: 0}
}

func Draw(screen *ebiten.Image) {
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(float64(x*configuration.Global.TileSize), float64(y*configuration.Global.TileSize))
	op.GeoM.Translate(float64(x*configuration.Global.TileSize), float64(y*configuration.Global.TileSize))

	shiftY := configuration.Global.TileSize * f.animationFrameCount
	screen.DrawImage(WaterAnimation.SpriteSheet.SubImage(
		image.Rect(0, shiftY, configuration.Global.TileSize, shiftY+configuration.Global.TileSize),
	).(*ebiten.Image), op)
}
