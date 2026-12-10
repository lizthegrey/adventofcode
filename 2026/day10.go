package main

import (
	"flag"
	"fmt"
	"io/ioutil"
	"strings"
)

var inputFile = flag.String("inputFile", "inputs/day10.input", "Relative file path to use as input.")
var debug = flag.Bool("debug", false, "Whether to print debug output along the way.")

type Coord struct {
	R, C int8
}

type Board map[Coord]rune

func (b Board) EvaluateA() int {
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

type Position [12]Coord

func (b Board) Score(p Position) bool {
	var empty Coord
	for _, pos := range p {
		if pos == empty {
			continue
		}
		if b[pos] != 'S' {
			return false
		}
	}
	return true
}

func (b Board) EvaluateB() int {
	// Constraint: any accepted move must not repeat a position we have seen before at lower cost.
	// This implicitly means that if no robot moves, it will not qualify.
	var starts Position
	var found int
	for k, v := range b {
		if v == '@' {
			starts[found] = k
			found++
		}
	}

	seen := map[Position]bool{
		starts: true,
	}
	type item struct {
		pos Position
		d   int16
	}
	worklist := []item{{starts, 0}}
	for len(worklist) > 0 {
		pos := worklist[0].pos
		dist := worklist[0].d
		worklist = worklist[1:]
		for _, offset := range [4]Coord{
			{1, 0},
			{-1, 0},
			{0, 1},
			{0, -1},
		} {
			var next Position
			for i, loc := range pos {
				var empty Coord
				if loc == empty {
					continue
				}
				neigh := Coord{loc.R + offset.R, loc.C + offset.C}
				if b[neigh] == '#' {
					next[i] = loc
				} else {
					next[i] = neigh
				}
			}
			if b.Score(next) {
				return int(dist + 1)
			}
			if !seen[next] {
				seen[next] = true
				worklist = append(worklist, item{next, dist + 1})
			}
		}
	}
	return -1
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
			board[Coord{int8(r), int8(c)}] = v
		}
		r++
	}

	product := uint64(1)
	for _, board := range boards {
		moves := board.EvaluateA()
		product *= uint64(moves)
	}
	fmt.Println(product)

	product = uint64(1)
	for i, board := range boards {
		if *debug {
			fmt.Printf("Solving %d\n", i)
		}
		moves := board.EvaluateB()
		if *debug {
			fmt.Printf("Got result %d\n", moves)
		}
		product *= uint64(moves)
	}
	fmt.Println(product)
}
