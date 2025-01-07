package floor

import (
	"log"
	"math/rand"

	"github.com/aquilax/go-perlin"
	"gitlab.univ-nantes.fr/jezequel-l/quadtree/configuration"
	"gitlab.univ-nantes.fr/jezequel-l/quadtree/quadtree"
)

const (
	Grass = 0 // Herbe
	Sand  = 1 // Sable
	Rock  = 2 // Roche
	Wood  = 3 // Bois (arbre)
	Water = 4 // Eau
)

// Init initialise les structures de données internes de f.
func (f *Floor) Init() {
	f.content = make([][]int, configuration.Global.NumTileY)
	for y := 0; y < len(f.content); y++ {
		f.content[y] = make([]int, configuration.Global.NumTileX)
	}

	switch configuration.Global.FloorKind {
	case FromFileFloor:
		f.fullContent = readFloorFromFile(configuration.Global.FloorFile)
	case QuadTreeFloor:
		f.quadtreeContent = quadtree.MakeFromArray(readFloorFromFile(configuration.Global.FloorFile))
	}
}

func logFloorFileFatal(errorMsg, fileName string, height int) {
	log.Fatal(errorMsg, "(Reading floor file ", fileName, " on line ", height+1, ")")
}

// lecture du contenu d'un fichier représentant un terrain
// pour le stocker dans un tableau
func readFloorFromFile(fileName string) (floorContent [][]int) {
	configuration.MaxTile.X = 300
	configuration.MaxTile.Y = 300
	return generateMap()
	/*
		file, err := os.Open(fileName)

		if err != nil {
			log.Fatal(err)
		}

		defer file.Close()

		scanner := bufio.NewScanner(file)
		width := 0
		height := 0

		floorContent = make([][]int, 0)

		for scanner.Scan() {
			line := scanner.Text()
			lineLength := len(line)

			if width != lineLength {
				if width == 0 {
					width = lineLength // Set the width to the first line length
				} else {
					logFloorFileFatal(fmt.Sprintf("Expected a length of %d", width), fileName, height)
				}
			}

			floorContent = append(floorContent, make([]int, width)) // Append a width sized slice to floorContent

			for i := 0; i < lineLength; i++ {
				floorTile64, err := strconv.ParseInt(string(line[i]), 16, 16)
				floorTile := int(floorTile64)

				if err != nil {
					logFloorFileFatal("Failed to Parse floor tile to int", fileName, height)
				}
				// fmt.Println(floorTile, " --> ", floorContent)
				floorContent[height][i] = floorTile
			}
			height++
		}

		configuration.MaxTile = configuration.MaxNumberTile{X: width, Y: height}
		//fmt.Println(floorContent)
		return floorContent
	*/
}

// Génère une carte procédurale en 2D
func generateMap() [][]int {
	// Initialisation du générateur Perlin
	alpha := 2.55
	beta := 1.95
	width := 300
	height := 300
	scale := 15.0
	var n int32 = 3
	perlin := perlin.NewPerlin(alpha, beta, n, rand.Int63())

	// Créer une slice 2D pour la carte
	terrain := make([][]int, height)
	for i := range terrain {
		terrain[i] = make([]int, width)
	}

	// Remplir la carte avec des valeurs de bruit
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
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
