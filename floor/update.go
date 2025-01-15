package floor

import (
	"fmt"

	"github.com/hajimehoshi/ebiten/v2"
	"gitlab.univ-nantes.fr/jezequel-l/quadtree/configuration"
)

// Update se charge de stocker dans la structure interne (un tableau)
// de f une représentation de la partie visible du terrain à partir
// des coordonnées absolues de la case sur laquelle se situe la
// caméra.
//
// On aurait pu se passer de cette fonction et tout faire dans Draw.
// Mais cela permet de découpler le calcul de l'affichage.
func (f *Floor) Update(camXPos, camYPos int) {

	if configuration.Global.DebugMode {
		if ebiten.IsKeyPressed(ebiten.KeyR) {
			f.Init()
		}
	}

	topLeftX := camXPos - configuration.Global.ScreenCenterTileX
	topLeftY := camYPos - configuration.Global.ScreenCenterTileY
	switch configuration.Global.FloorKind {
	case GridFloor:
		f.updateGridFloor(topLeftX, topLeftY)
	case FromFileFloor:
		f.updateFromFileFloor(topLeftX, topLeftY)
	case QuadTreeFloor:
		f.updateQuadtreeFloor(topLeftX, topLeftY)
	}
}

// le sol est un quadrillage de tuiles d'herbe et de tuiles de désert
func (f *Floor) updateGridFloor(topLeftX, topLeftY int) {
	for y := 0; y < len(f.content); y++ {
		for x := 0; x < len(f.content[y]); x++ {
			absX := topLeftX
			if absX < 0 {
				absX = -absX
			}
			absY := topLeftY
			if absY < 0 {
				absY = -absY
			}
			f.content[y][x] = ((x + absX%2) + (y + absY%2)) % 2
		}
	}
}

func (f *Floor) resetContent() {

	f.content = make([][]int, configuration.Global.NumTileY+f.ext)

	for contentY := range f.content {
		f.content[contentY] = make([]int, configuration.Global.NumTileX+f.ext)
		for contentX := range f.content[contentY] {
			f.content[contentY][contentX] = -1
		}
	}
}

// le sol est récupéré depuis un tableau, qui a été lu dans un fichier
//
// la version actuelle recopie fullContent dans content, ce qui n'est pas
// le comportement attendu dans le rendu du projet
func (f *Floor) updateFromFileFloor(topLeftX, topLeftY int) {

	f.resetContent()

	configuration.Debug = fmt.Sprintf("tLX: %d, tLY: %d", topLeftX, topLeftY)

	relY := 0
	for absY := topLeftY; absY < topLeftY+configuration.Global.NumTileY; absY++ {

		relX := 0
		for absX := topLeftX; absX < topLeftX+configuration.Global.NumTileX; absX++ {

			if absY < 0 || absX < 0 || absY >= len(f.fullContent) || absX >= len(f.fullContent[absY]) {
				f.content[relY][relX] = -1
			} else {
				f.content[relY][relX] = f.fullContent[absY][absX]
			}
			relX++
		}
		relY++
	}
}

// le sol est récupéré depuis un quadtree, qui a été lu dans un fichier
func (f *Floor) updateQuadtreeFloor(topLeftX, topLeftY int) {
	if configuration.NeedZoomRerender {
		f.content = make([][]int, configuration.Global.NumTileY+f.ext)
		for y := 0; y < len(f.content); y++ {
			f.content[y] = make([]int, configuration.Global.NumTileX+f.ext)
		}
	}

	f.quadtreeContent.GetContent(topLeftX, topLeftY, f.content)
}
