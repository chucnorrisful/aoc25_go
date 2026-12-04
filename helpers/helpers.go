package helpers

import (
	"fmt"
	"image"
	"image/png"
	"io"
	"log"
	"os"
	"strings"
)

const Results = false
const Verbose = true

func ReadFileAsLines(day, ver int) []string {
	f, err := os.OpenFile(fmt.Sprintf("26/inputs_26/%v_%v.txt", day, ver), os.O_RDONLY, os.ModePerm)
	if err != nil {
		panic(err)
	}
	con, err := io.ReadAll(f)
	if err != nil {
		panic(err)
	}

	return strings.Split(string(con), "\r\n")
}

type Level int

const (
	D Level = iota
	R
)

func P(l Level, vals ...any) {
	if !Results {
		return
	}
	if Verbose && l == D {
		fmt.Println("DEBUG:", fmt.Sprint(vals...))
	} else if l == R {
		fmt.Println("RESULT:", fmt.Sprint(vals...))
	}
}

func WriteToImg(im *image.RGBA) {
	f, err := os.Create("img.jpg")
	if err != nil {
		panic(err)
	}
	defer f.Close()
	if err = png.Encode(f, im); err != nil {
		log.Printf("failed to encode: %v", err)
	}
}
