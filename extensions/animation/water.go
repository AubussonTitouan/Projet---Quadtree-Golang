package animation

import (
	"bytes"
	_ "embed"
	"image"
	_ "image/png"
	"log"

	"gitlab.univ-nantes.fr/jezequel-l/quadtree/configuration"

	"github.com/hajimehoshi/ebiten/v2"
)

//go:embed assets/water.png
var waterSpriteSheetBytes []byte

const MaxFrames = 32
const Duration = 2000

type WaterAnimationSettings struct {
	SpriteSheet  *ebiten.Image
	CurrentFrame int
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

func Draw(screen *ebiten.Image, x, y int) {
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(float64(x*configuration.Global.TileSize), float64(y*configuration.Global.TileSize))

	frameY := (WaterAnimation.CurrentFrame / (Duration / (MaxFrames - 1))) * configuration.Global.TileSize

	subImage := WaterAnimation.SpriteSheet.SubImage(image.Rect(0, frameY, configuration.Global.TileSize, frameY+configuration.Global.TileSize)).(*ebiten.Image)
	screen.DrawImage(subImage, op)
}

func IncrementFrame(deltaTime int64) {
	WaterAnimation.CurrentFrame = (WaterAnimation.CurrentFrame + int(deltaTime)) % Duration
}
