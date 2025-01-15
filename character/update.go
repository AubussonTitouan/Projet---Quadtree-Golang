package character

import (
	"gitlab.univ-nantes.fr/jezequel-l/quadtree/configuration"

	"github.com/hajimehoshi/ebiten/v2"
)

// Update met à jour la position du personnage, son orientation
// et son étape d'animation (si nécessaire) à chaque pas
// de temps, c'est-à-dire tous les 1/60 secondes.
func (c *Character) Update(blocking [4]bool) {

	movingBy := 1

	if !c.moving {
		if ebiten.IsKeyPressed(ebiten.KeyRight) {
			c.Orientation = OrientedRight
			if !blocking[1] {
				c.xInc = movingBy
				c.moving = true
			}
		} else if ebiten.IsKeyPressed(ebiten.KeyLeft) {
			c.Orientation = OrientedLeft
			if !blocking[3] {
				c.xInc = -movingBy
				c.moving = true
			}
		} else if ebiten.IsKeyPressed(ebiten.KeyUp) {
			c.Orientation = OrientedUp
			if !blocking[0] {
				c.yInc = -movingBy
				c.moving = true
			}
		} else if ebiten.IsKeyPressed(ebiten.KeyDown) {
			c.Orientation = OrientedDown
			if !blocking[2] {
				c.yInc = movingBy
				c.moving = true
			}
		}
	} else {
		c.animationFrameCount++
		if c.animationFrameCount >= configuration.Global.NumFramePerCharacterAnimImage {
			c.animationFrameCount = 0
			shiftStep := configuration.Global.TileSize / configuration.Global.NumCharacterAnimImages
			c.Shift += shiftStep
			c.animationStep = -c.animationStep
			if c.Shift > configuration.Global.TileSize-shiftStep {
				c.Shift = 0
				c.moving = false
				c.X = (c.X + c.xInc) % configuration.MaxTile.X
				c.Y = (c.Y + c.yInc) % configuration.MaxTile.Y
				c.xInc = 0
				c.yInc = 0
			}
		}
	}

}
