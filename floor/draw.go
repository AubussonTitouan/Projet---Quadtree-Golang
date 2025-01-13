package floor

import (
	"image"
	"time"

	"gitlab.univ-nantes.fr/jezequel-l/quadtree/assets"
	"gitlab.univ-nantes.fr/jezequel-l/quadtree/configuration"
	"gitlab.univ-nantes.fr/jezequel-l/quadtree/extensions/animation"

	"github.com/hajimehoshi/ebiten/v2"
)

var lastDraw time.Time = time.Now()
var deltaTime int64 = 1000 / 60

// Draw affiche dans une image (en général, celle qui représente l'écran),
// la partie du sol qui est visible (qui doit avoir été calculée avec Get avant).
func (f Floor) Draw(screen *ebiten.Image) {

	deltaTime = time.Since(lastDraw).Milliseconds()
	lastDraw = time.Now()

	for y := range f.content {
		for x := range f.content[y] {
			if f.content[y][x] != -1 {
				if f.content[y][x] == 4 && configuration.Global.Extensions.Animation.Enabled {
					animation.Draw(screen, x, y)
				} else {
					op := &ebiten.DrawImageOptions{}
					op.GeoM.Translate(float64(x*configuration.Global.TileSize), float64(y*configuration.Global.TileSize))

					shiftX := f.content[y][x] * configuration.Global.TileSize

					screen.DrawImage(assets.FloorImage.SubImage(
						image.Rect(shiftX, 0, shiftX+configuration.Global.TileSize, configuration.Global.TileSize),
					).(*ebiten.Image), op)
				}
			}

		}
	}
	animation.IncrementFrame(deltaTime)

}
