package floor

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strconv"

	"gitlab.univ-nantes.fr/jezequel-l/quadtree/configuration"
	"gitlab.univ-nantes.fr/jezequel-l/quadtree/extensions/proceduralgeneration"
	"gitlab.univ-nantes.fr/jezequel-l/quadtree/quadtree"
)

// Init initialise les structures de données internes de f.
func (f *Floor) Init() {
	f.ext = 0

	if configuration.Global.Extensions.SmoothCamera.Enabled {
		f.ext = 2
	}

	f.content = make([][]int, configuration.Global.NumTileY+f.ext)
	for y := 0; y < len(f.content); y++ {
		f.content[y] = make([]int, configuration.Global.NumTileX+f.ext)
	}

	var fullContent [][]int

	if configuration.Global.Extensions.ProceduralGeneration.Enabled {
		fullContent = proceduralgeneration.GenerateMap(0, 0)
	} else {
		fullContent = readFloorFromFile(configuration.Global.FloorFile)
	}

	switch configuration.Global.FloorKind {
	case FromFileFloor:
		f.fullContent = fullContent
	case QuadTreeFloor:
		f.quadtreeContent = quadtree.MakeFromArray(fullContent)
	}
}

func logFloorFileFatal(errorMsg, fileName string, height int) {
	log.Fatal(errorMsg, "(Reading floor file ", fileName, " on line ", height+1, ")")
}

// lecture du contenu d'un fichier représentant un terrain
// pour le stocker dans un tableau
func readFloorFromFile(fileName string) (floorContent [][]int) {
	/*configuration.MaxTile.X = 300
	configuration.MaxTile.Y = 300
	return generateMap()
	*/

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
			if width == 0 { // Génère une carte procédurale en 2D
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
			// fmt.Println(floorTile, " --> ",MaxNumberTile floorContent)
			floorContent[height][i] = floorTile
		}
		height++
	}

	configuration.MaxTile = configuration.MaxNumberTile{X: width, Y: height}
	//fmt.Println(floorContent)
	return floorContent
}
