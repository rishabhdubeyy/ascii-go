package main

import (
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	_ "image/jpeg"
	"os"
)

func main () {
	file, err := os.Open("peter.jpg")

	if err != nil {
		fmt.Println("Error while getting image: ", err)
	}

	defer file.Close()

	img, format, err := image.Decode(file)

	if err != nil {
		fmt.Println("Error while decoding image: ", err)
	}

	target := image.NewRGBA64(img.Bounds())

	i := 0

	for i<img.Bounds().Max.Y {
		j := 0

		for j<img.Bounds().Max.X {
			r, g, b, a := img.At(j, i).RGBA()
			weightAverage := (float64(r)*0.3) + (float64(g)*0.59) + (float64(b)*0.11)
			target.Set(j, i, color.NRGBA64{R: uint16(weightAverage), G: uint16(weightAverage), B: uint16(weightAverage), A: uint16(a)})
			j++
		}
		i++
	}

	res, err := os.Create("result.jpeg")

	if err != nil {
		fmt.Println("error while creating target image: ", err)
	}

	if err := jpeg.Encode(res, target, &jpeg.Options{Quality: 100}); err != nil {
		fmt.Println("Error while encoding result img: ", err)
	}

	fmt.Printf("Image format: %s, Dimension: %dx %dy\n", format, img.Bounds().Dx(), img.Bounds().Dy())
}
