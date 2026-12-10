package main

import (
	"flag"
	"fmt"
	"io/ioutil"
	"strings"
)

var inputFile = flag.String("inputFile", "inputs/day10.input", "Relative file path to use as input.")

type Coord struct {
	R, C int
}

type Board map[Coord]rune

func (b Board) Evaluate() int {
	// Flood fill starting from each robot until you get to a shelter
	var starts []Coord
	for k, v := range b {
		if v == '@' {
			starts = append(starts, k)
		}
	}

	var sum int
outer:
	for _, start := range starts {
		seen := map[Coord]int{
			start: 0,
		}
		worklist := []Coord{start}
		for len(worklist) > 0 {
			loc := worklist[0]
			worklist = worklist[1:]
			dist := seen[loc]
			for _, neigh := range [4]Coord{
				{loc.R + 1, loc.C},
				{loc.R - 1, loc.C},
				{loc.R, loc.C + 1},
				{loc.R, loc.C - 1},
			} {
				if b[neigh] == '#' {
					continue
				}
				if b[neigh] == 'S' {
					sum += dist + 1
					continue outer
				}
				if prev, found := seen[neigh]; !found || prev > dist+1 {
					seen[neigh] = dist + 1
					worklist = append(worklist, neigh)
				}
			}
		}
	}
	return sum
}

func main() {
	flag.Parse()
	bytes, err := ioutil.ReadFile(*inputFile)
	if err != nil {
		return
	}
	contents := string(bytes)
	split := strings.Split(contents, "\n")

	board := make(Board)
	var boards []Board

	var r int
	for _, s := range split[:len(split)] {
		if s == "" {
			boards = append(boards, board)
			board = make(Board)
			r = 0
			continue
		}
		for c, v := range s {
			board[Coord{r, c}] = v
		}
		r++
	}

	product := uint64(1)
	for _, board := range boards {
		moves := board.Evaluate()
		product *= uint64(moves)
	}

	fmt.Println(product)
}
