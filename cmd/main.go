package main

import (
	"flag"
	"log"

	"github.com/hajimehoshi/ebiten/v2"

	"gitlab.univ-nantes.fr/jezequel-l/quadtree/configuration"
	"gitlab.univ-nantes.fr/jezequel-l/quadtree/extensions/animation"
	"gitlab.univ-nantes.fr/jezequel-l/quadtree/extensions/imagemapmaker"
	"gitlab.univ-nantes.fr/jezequel-l/quadtree/extensions/proceduralgeneration"
	"gitlab.univ-nantes.fr/jezequel-l/quadtree/game"

	"gitlab.univ-nantes.fr/jezequel-l/quadtree/assets"
)

// fonction qui permet de charger les extentions si elles sont activées
func initExtensions() {
	exts := configuration.Global.Extensions

	if exts.ImageMapMaker.Enabled {
		imagemapmaker.Enable()
	}

	if exts.ProceduralGeneration.Enabled {
		proceduralgeneration.Enable()
	}

	if exts.Animation.Enabled {
		animation.Enable()
	}
}

// Fonction lanceant le jeu  dans la quel on à rajouter les extensions
func main() {

	var configFileName string
	flag.StringVar(&configFileName, "config", "config.json", "select configuration file")

	flag.Parse()

	configuration.Load(configFileName)

	assets.Load()
	initExtensions()

	g := &game.Game{}
	g.Init()

	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)

	ebiten.SetWindowTitle("Quadtree")

	if err := ebiten.RunGame(g); err != nil {
		log.Fatal(err)
	}

}
