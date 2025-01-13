package imagemapmaker

import (
	"image"
	"image/color"
	"log"
	"os"
	"strconv"
	"strings"
	"sync"

	"gitlab.univ-nantes.fr/jezequel-l/quadtree/configuration"
)

var BLOCKS = map[int]color.RGBA{
	0: {255, 0, 0, 255},     // Rouge
	1: {0, 255, 0, 255},     // Vert
	2: {0, 0, 255, 255},     // Bleu
	3: {255, 255, 0, 255},   // Jaune
	4: {0, 255, 255, 255},   // Cyan
	5: {255, 0, 255, 255},   // Magenta
	6: {255, 165, 0, 255},   // Orange
	7: {0, 0, 0, 255},       // Noir
	8: {255, 255, 255, 255}, // Blanc
}

func colorDistance(c1, c2 color.RGBA) float64 {
	rgb1 := []float64{float64(c1.R) / 255, float64(c1.G) / 255, float64(c1.B) / 255}
	rgb2 := []float64{float64(c2.R) / 255, float64(c2.G) / 255, float64(c2.B) / 255}
	rm := 0.5 * (rgb1[0] + rgb2[0])
	d := ((2+rm)*(rgb1[0]-rgb2[0])*(rgb1[0]-rgb2[0]) +
		4*(rgb1[1]-rgb2[1])*(rgb1[1]-rgb2[1]) +
		(3-rm)*(rgb1[2]-rgb2[2])*(rgb1[2]-rgb2[2]))
	return d
}

func closestBlock(color color.RGBA) int {
	minDistance := 1e9
	closest := -1
	for block, blockColor := range BLOCKS {
		dist := colorDistance(color, blockColor)
		if dist < minDistance {
			minDistance = dist
			closest = block
		}
	}
	return closest
}

func imageToMap(img image.Image) []string {
	bounds := img.Bounds()
	width, height := bounds.Max.X, bounds.Max.Y

	mapData := make([]string, height)
	var wg sync.WaitGroup
	rowChannel := make(chan struct {
		y   int
		row string
	}, height)

	for y := 0; y < height; y++ {
		wg.Add(1)
		go func(y int) {
			defer wg.Done()
			var row strings.Builder
			for x := 0; x < width; x++ {
				r, g, b, _ := img.At(x, y).RGBA()
				pixelColor := color.RGBA{uint8(r / 256), uint8(g / 256), uint8(b / 256), 255}
				block := closestBlock(pixelColor)
				row.WriteString(strconv.Itoa(block))
			}
			rowChannel <- struct {
				y   int
				row string
			}{y, row.String()}
		}(y)
	}

	go func() {
		wg.Wait()
		close(rowChannel)
	}()

	for result := range rowChannel {
		mapData[result.y] = result.row
	}

	return mapData
}

func saveMap(mapData []string, outputPath string) error {
	file, err := os.Create(outputPath)
	if err != nil {
		return err
	}
	defer file.Close()

	for _, line := range mapData {
		_, err := file.WriteString(line + "\n")
		if err != nil {
			return err
		}
	}
	return nil
}

func Enable() {
	config := &configuration.Global.Extensions.ImageMapMaker
	imagePath := config.MapMakerFile // Chemin de l'image
	outputPath := config.SaveAs      // Chemin de sortie

	// Charger l'image
	file, err := os.Open(imagePath)
	if err != nil {
		log.Fatalf("Erreur lors de l'ouverture de l'image : %v", err)
	}
	defer file.Close()

	img, _, err := image.Decode(file)
	if err != nil {
		log.Fatalf("Erreur lors du décodage de l'image : %v", err)
	}

	// Convertir l'image en carte
	mapData := imageToMap(img)

	// Sauvegarder la carte
	err = saveMap(mapData, outputPath)
	configuration.Global.FloorFile = outputPath
	if err != nil {
		log.Fatalf("Erreur lors de la sauvegarde de la carte : %v", err)
	}

	log.Printf("Carte générée et sauvegardée dans %s", outputPath)
}
