package main

import (
	"flag"
	"fmt"
	"io/ioutil"
	"slices"
	"strings"
)

var inputFile = flag.String("inputFile", "inputs/day09.input", "Relative file path to use as input.")
var debug = flag.Bool("debug", false, "Whether to print debug output along the way.")

type Coord struct {
	R, C int
}

var costs = map[rune]int{
	'|': 2,
	'-': 3,
	'F': 5,
	'7': 7,
	'L': 11,
	'J': 13,
}

func main() {
	flag.Parse()
	bytes, err := ioutil.ReadFile(*inputFile)
	if err != nil {
		return
	}
	contents := string(bytes)
	split := strings.Split(contents, "\n")

	board := make(map[Coord]rune)
	maxR := len(split) - 1
	maxC := len(split[1])
	for r, s := range split[:len(split)-1] {
		for c, v := range s {
			board[Coord{r, c}] = v
		}
	}

	for {
		var changed bool
		for k, v := range board {
			if v != '.' {
				continue
			}

			var obstructed, connected [4]bool
			up := board[Coord{k.R - 1, k.C}]
			down := board[Coord{k.R + 1, k.C}]
			left := board[Coord{k.R, k.C - 1}]
			right := board[Coord{k.R, k.C + 1}]

			obstructed[0] = slices.Contains([]rune{0, '#', 'L', 'J', '-'}, up)
			connected[0] = slices.Contains([]rune{'|', 'F', '7'}, up)

			obstructed[1] = slices.Contains([]rune{0, '#', 'F', '7', '-'}, down)
			connected[1] = slices.Contains([]rune{'|', 'L', 'J'}, down)

			obstructed[2] = slices.Contains([]rune{0, '#', '7', 'J', '|'}, left)
			connected[2] = slices.Contains([]rune{'-', 'F', 'L'}, left)

			obstructed[3] = slices.Contains([]rune{0, '#', 'L', 'F', '|'}, right)
			connected[3] = slices.Contains([]rune{'-', 'J', '7'}, right)

			if (connected[0] && connected[1]) || (obstructed[2] && obstructed[3]) {
				board[k] = '|'
			} else if (connected[2] && connected[3]) || (obstructed[0] && obstructed[1]) {
				board[k] = '-'
			} else if (connected[1] && connected[3]) || (obstructed[0] && obstructed[2]) {
				board[k] = 'F'
			} else if (connected[0] && connected[3]) || (obstructed[1] && obstructed[2]) {
				board[k] = 'L'
			} else if (connected[1] && connected[2]) || (obstructed[0] && obstructed[3]) {
				board[k] = '7'
			} else if (connected[0] && connected[2]) || (obstructed[1] && obstructed[3]) {
				board[k] = 'J'
			} else {
				continue
			}
			changed = true
		}
		if !changed {
			break
		}
	}

	var cost int
	for k, v := range board {
		cost += (1 + 1000*k.C + k.R) * costs[v]
	}
	fmt.Println(cost)
	if *debug {
		prettyPrint(board, maxR, maxC)
	}
}

func prettyPrint(board map[Coord]rune, maxR, maxC int) {
	for r := 0; r < maxR; r++ {
		fmt.Println()
		for c := 0; c < maxC; c++ {
			fmt.Printf("%c", board[Coord{r, c}])
		}
	}
	fmt.Println()
}
