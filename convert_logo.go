package main

import (
	"image/jpeg"
	"image/png"
	"os"
)

func main() {
	input, err := os.Open("logo.png")
	if err != nil {
		panic(err)
	}
	image, err := jpeg.Decode(input)
	if closeErr := input.Close(); closeErr != nil {
		panic(closeErr)
	}
	if err != nil {
		panic(err)
	}

	output, err := os.Create("logo.png.tmp")
	if err != nil {
		panic(err)
	}
	if err := png.Encode(output, image); err != nil {
		output.Close()
		panic(err)
	}
	if err := output.Close(); err != nil {
		panic(err)
	}
	if err := os.Rename("logo.png.tmp", "logo.png"); err != nil {
		panic(err)
	}
}
