package proceduralgeneration

import (
	"math/rand"

	"github.com/aquilax/go-perlin"
	"gitlab.univ-nantes.fr/jezequel-l/quadtree/configuration"
)

const (
	Grass = 0 // Herbe
	Sand  = 1 // Sable
	Rock  = 2 // Roche
	Wood  = 3 // Bois
	Water = 4 // Eau
)

func Enable() {
	config := configuration.Global.Extensions.ProceduralGeneration

	if config.Seed == 0 {
		config.Seed = rand.Int63()
	}

	configuration.MaxTile.X, configuration.MaxTile.Y = config.Size, config.Size
}

func GenerateMap(offsetX, offsetY int) [][]int {
	config := configuration.Global.Extensions.ProceduralGeneration

	// Initialisation du générateur Perlin
	alpha := 2.55
	beta := 1.95
	width := config.Size
	height := config.Size
	scale := 15.0
	var n int32 = 3
	perlin := perlin.NewPerlin(alpha, beta, n, config.Seed)

	// Créer une slice 2D pour la carte
	terrain := make([][]int, height)
	for i := range terrain {
		terrain[i] = make([]int, width)
	}

	// Remplir la carte avec des valeurs de bruit
	for y := offsetY; y < height+offsetY; y++ {
		for x := offsetX; x < width+offsetX; x++ {
			xf := float64(x) / scale
			yf := float64(y) / scale

			// Générer une valeur de bruit entre -1 et 1
			noiseValue := perlin.Noise2D(xf, yf)

			// Normaliser la valeur de bruit dans la plage [0, 1]
			normalized := (noiseValue + 1.0) / 2.0

			// Déterminer le type de bloc en fonction de la valeur normalisée
			switch {
			case normalized < 0.50:
				terrain[y][x] = Water // Eau
			case normalized < 0.6:
				terrain[y][x] = Sand // Sable
			case normalized < 0.75:
				terrain[y][x] = Grass // Herbe
			case normalized < 0.90:
				terrain[y][x] = Rock // Roche
			default:
				terrain[y][x] = Wood // Bois (arbres)
			}
		}
	}

	return terrain
}
