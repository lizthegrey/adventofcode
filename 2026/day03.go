package main

import (
	"flag"
	"fmt"
	"io/ioutil"
	"strings"
)

var inputFile = flag.String("inputFile", "inputs/day03.input", "Relative file path to use as input.")

type Coord struct {
	R, C int
}

func main() {
	flag.Parse()
	bytes, err := ioutil.ReadFile(*inputFile)
	if err != nil {
		return
	}
	contents := string(bytes)
	split := strings.Split(contents, "\n")

	trees := make(map[Coord]bool)
	rDim := len(split) - 1
	cDim := len(split[0])
	for r, s := range split[:len(split)-1] {
		for c, v := range s {
			if v == '#' {
				trees[Coord{r, c}] = true
			}
		}
	}

	var squares, squaresRot int
	for size := 1; size <= min(cDim, rDim); size++ {
		for r := 0; r+size < rDim; r++ {
			for c := 0; c+size < cDim; c++ {
				for rot := 0; rot < size; rot++ {
					if trees[Coord{r, c + rot}] && trees[Coord{r + size - rot, c}] && trees[Coord{r + rot, c + size}] && trees[Coord{r + size, c + size - rot}] {
						if rot == 0 {
							squares++
						}
						squaresRot++
					}
				}
			}
		}
	}
	fmt.Println(squares)
	fmt.Println(squaresRot)
}
