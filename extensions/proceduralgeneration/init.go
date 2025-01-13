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
	config := &configuration.Global.Extensions.ProceduralGeneration
	if config.Seed == 0 {

		config.Seed = rand.Int63()
	}

	configuration.MaxTile.X, configuration.MaxTile.Y = config.Size, config.Size
}

func GenerateMap(offsetX, offsetY int) [][]int {
	config := &configuration.Global.Extensions.ProceduralGeneration

	// Initialisation du générateur Perlin
	alpha := 2.8
	beta := 2.3
	width := config.Size
	height := config.Size
	scale := 35.0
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
			case normalized < 0.47:
				terrain[y][x] = Water // Eau
			case normalized < 0.53:
				terrain[y][x] = Sand // Sable
			default:
				terrain[y][x] = Grass // Bois (arbres)
			}
		}
	}

	return terrain
}
