package main

import (
	"dvidbruhm/go-canvas/lib"
	"flag"
	"fmt"
	"log"
	"strings"

	"github.com/tdewolff/canvas"
)

func main() {

	visionName := flag.String("vision", "vision1", "Vision to run.")
	flag.Parse()

	var currentVis lib.Vision
	fmt.Println(*visionName)
	switch strings.ToLower(*visionName) {
	case "vision1":
		currentVis = &Vision1{}
	case "vision2":
		currentVis = &Vision2{}
	default:
		log.Fatal()
	}

	canvas.DefaultColorSpace = canvas.SRGBColorSpace{}
	sketch := lib.NewSketch(currentVis, *visionName)
	sketch.CurrentVis.Setup(sketch)
	sketch.Name = *visionName

	sketch.Canvas = canvas.New(sketch.Width, sketch.Height) //*0.26458333)
	sketch.Ctx = canvas.NewContext(sketch.Canvas)

	sketch.Run()
	sketch.Save()

}
