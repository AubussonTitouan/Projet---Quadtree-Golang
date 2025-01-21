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

// Il sufit de clonner ce fichier et de l'adapter au
//format et il peux être réutiliser pour d'autre animations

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
	decoded, _, err := image.Decode(bytes.NewReader(waterSpriteSheetBytes)) //utilisation de la nouvelle eau
	if err != nil {
		log.Fatal(err)
	}
	WaterImage := ebiten.NewImageFromImage(decoded)

	WaterAnimation = WaterAnimationSettings{SpriteSheet: WaterImage, CurrentFrame: 0}
}

func Draw(x, y int) *ebiten.Image { //permet de redraw l'eau avec la nouvelle animation
	frameY := (WaterAnimation.CurrentFrame / (Duration / (MaxFrames - 1))) * configuration.Global.TileSize

	subImage := WaterAnimation.SpriteSheet.SubImage(image.Rect(0, frameY, configuration.Global.TileSize, frameY+configuration.Global.TileSize)).(*ebiten.Image)
	return subImage
}

func IncrementFrame(deltaTime int64) { // passage à l'animation suivante en fonction du temps réel
	WaterAnimation.CurrentFrame = (WaterAnimation.CurrentFrame + int(deltaTime)) % Duration
}
