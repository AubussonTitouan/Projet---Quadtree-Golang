package game

import "gitlab.univ-nantes.fr/jezequel-l/quadtree/configuration"

// Init initialise les données d'un jeu. Il faut bien
// faire attention à l'ordre des initialisation car elles
// pourraient dépendre les unes des autres.
func (g *Game) Init() {
	configuration.InitialNumTileX = configuration.Global.NumTileX
	configuration.InitialNumTileY = configuration.Global.NumTileY
	g.floor.Init()
	//g.character.Init(g.floor.GetWidth(), g.floor.GetHeight())
	g.character.Init(configuration.Global.NumTileX, configuration.Global.NumTileY)
	g.camera.Init(g.character.X, g.character.Y)
}
