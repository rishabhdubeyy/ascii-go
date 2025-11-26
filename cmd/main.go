package main

import (
	"fmt"
	"image"
	//"image/jpeg"
	_ "image/jpeg"
	"os"
)

func main () {
	file, err := os.Open("cmd/peter.jpg")

	if err != nil {
		fmt.Println("Error while getting image: ", err)
	}

	defer file.Close()

	img, format, err := image.Decode(file)

	if err != nil {
		fmt.Println("Error while decoding image: ", err)
	}



	targetWidth := 77
	targetHeight := 38

	origWidth := img.Bounds().Dx()
	origHeight := img.Bounds().Dy()

	scaleX := float64(origWidth) / float64(targetWidth)
	scaleY := (float64(origHeight) / float64(targetHeight)) * 0.5

	ascii := "@%#*+=-:. "

	//target := image.NewRGBA64(img.Bounds())

	i := 0

	for i<origHeight {
		j := 0
		line := make([]byte, 0, targetWidth)

		for j<origWidth {
			r, g, b, _ := img.At(j, i).RGBA()
			weightAverage := (float64(r)*0.3) + (float64(g)*0.59) + (float64(b)*0.11)
			//target.Set(j, i, color.NRGBA64{R: uint16(weightAverage), G: uint16(weightAverage), B: uint16(weightAverage)})
			index:= int(weightAverage * float64(len(ascii)-1)/65535.0)
			line = append(line, ascii[index])
			j+=int(scaleX)
		}
		i+= int(scaleY)
		fmt.Println(string(line))
	}

	//res, err := os.Create("result.jpeg")

	if err != nil {
		fmt.Println("error while creating target image: ", err)
	}

	//if err := jpeg.Encode(res, target, &jpeg.Options{Quality: 100}); err != nil {
	//	fmt.Println("Error while encoding result img: ", err)
	//}

	fmt.Printf("Image format: %s, Dimension: %dx %dy\n", format, img.Bounds().Dx(), img.Bounds().Dy())
}
