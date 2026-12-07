package main

import (
	"flag"
	"fmt"
	"io/ioutil"
	"maps"
	"slices"
	"strconv"
	"strings"
)

var inputFile = flag.String("inputFile", "inputs/day06.input", "Relative file path to use as input.")

type NodeList []int

type Coord struct {
	R, C int
}

var match = [3]Coord{
	{47, 30},
	{29, 59},
	{56, 35},
}

var matchExample = [3]Coord{
	{11, 20},
	{10, 22},
	{12, 20},
}

func main() {
	flag.Parse()
	bytes, err := ioutil.ReadFile(*inputFile)
	if err != nil {
		return
	}
	contents := string(bytes)
	split := strings.Split(contents, "\n")

	nodes := make(map[int]NodeList)
	for _, s := range split[:len(split)-1] {
		parts := strings.Split(s, "-")
		id, _ := strconv.Atoi(parts[0])
		for _, v := range strings.Split(parts[1], ",") {
			neigh, _ := strconv.Atoi(v)
			nodes[id] = append(nodes[id], neigh)
			nodes[neigh] = append(nodes[neigh], id)
		}
	}

	backup := maps.Clone(nodes)

	// Progressively remove edge nodes (connectivity < 4), until only one node remains (destructive)
	for len(nodes) > 1 {
		next := make(map[int]NodeList)
		var removed NodeList
		for n, neighs := range nodes {
			if len(neighs) == 4 {
				next[n] = neighs
			} else {
				removed = append(removed, n)
			}
		}
		slices.Sort(removed)
		for n, neighs := range next {
			var keep NodeList
			for _, neigh := range neighs {
				if _, found := slices.BinarySearch(removed, neigh); !found {
					keep = append(keep, neigh)
				}
			}
			next[n] = keep
		}
		nodes = next
	}

	var origin int
	coords := make(map[int]Coord)
	for n := range nodes {
		origin = n
		coords[n] = Coord{0, 0}
		fmt.Println(n)
	}

	// Restore nodes.
	nodes = backup

	// Arbitrarily pick coordinate system by one neighbour.
	unitVec := nodes[origin][0]
	coords[unitVec] = Coord{1, 0}
	// Then find the other axes and unit vectors.
	var chosen bool
	for i := 1; i < 4; i++ {
		other := nodes[origin][i]
		if len(commonNeigh(nodes, unitVec, other)) == 2 {
			// 90 degrees. (arbitrary, this sets up the handedness)
			if !chosen {
				coords[other] = Coord{0, 1}
				chosen = true
			} else {
				// 270 degrees.
				coords[other] = Coord{0, -1}
			}
		} else {
			// 180 degrees.
			coords[other] = Coord{-1, 0}
		}
	}

	// Progressively grow outwards; if you have two neighbours with coordinates, yours is now defined.
	// And if you have three neighbours with coordinates, that automatically assigns the fourth, ensuring
	// we can always keep growing the crystal outwards.
	// Schematic: with 1,3,4 populated, 2 and 6 can be (2 neighbour rule), and then so can 7 (3 neighbours).
	// 1 2
	// 3 4 7
	// 5 6
	for len(coords) != len(nodes) {
		next := maps.Clone(coords)
		for k, neighs := range nodes {
			loc, found := coords[k]
			var placed, unknown NodeList
			for _, neigh := range neighs {
				if _, found := coords[neigh]; found {
					placed = append(placed, neigh)
				} else {
					unknown = append(unknown, neigh)
				}
			}
			if found && len(placed) == 3 && len(unknown) == 1 {
				// Fill the remaining coordinate of the neighbour.
				candidates := [4]*Coord{
					&Coord{loc.R + 1, loc.C},
					&Coord{loc.R - 1, loc.C},
					&Coord{loc.R, loc.C + 1},
					&Coord{loc.R, loc.C - 1},
				}
				for i, c := range candidates {
					found := []Coord{coords[placed[0]], coords[placed[1]], coords[placed[2]]}
					if slices.Contains(found, *c) {
						candidates[i] = nil
					}
				}
				for _, c := range candidates {
					if c != nil {
						next[unknown[0]] = *c
					}
				}
			} else if !found && len(placed) == 2 {
				// We're an unplaced corner.
				a, b := placed[0], placed[1]
				ret := commonNeigh(nodes, a, b)
				x, y := coords[a], coords[b]
				candidates := [2]Coord{{x.R, y.C}, {y.R, x.C}}
				var kitty Coord
				if ret[0] == k {
					kitty = coords[ret[1]]
				} else {
					kitty = coords[ret[0]]
				}
				if candidates[0] == kitty {
					next[k] = candidates[1]
				} else {
					next[k] = candidates[0]
				}
			}
		}
		coords = next
	}

	// Then try every orientation, transpose one known good coordinate, then check if the other two match.
transLoop:
	for _, transform := range [][2]Coord{
		{{1, 0}, {0, 1}},  // default coordinates.
		{{-1, 0}, {0, 1}}, // one axis flipped
		{{1, 0}, {0, -1}},
		{{-1, 0}, {0, -1}}, // both axes flipped
		{{0, 1}, {1, 0}},   // axes reversed
		{{0, -1}, {1, 0}},  // one axis flipped and reversed
		{{0, 1}, {-1, 0}},
		{{0, -1}, {-1, 0}}, // both axes flipped and reversed
	} {
		var translate Coord
		m := match
		if len(coords) == 9 {
			m = matchExample
		}
		translate = m[0].Sub(coords[1].Transform(transform[0], transform[1], Coord{}))
		for i := 1; i <= 3; i++ {
			if coords[i].Transform(transform[0], transform[1], translate) != m[i-1] {
				continue transLoop
			}
		}

		var found Coord
		if len(coords) == 9 {
			found = coords[7]
		} else {
			found = coords[2026]
		}
		final := found.Transform(transform[0], transform[1], translate)
		fmt.Printf("%d,%d\n", final.R, final.C)
	}
}

func (c Coord) Transform(multiplyR, multiplyC, translate Coord) Coord {
	return Coord{
		multiplyR.R*c.R + multiplyC.R*c.C + translate.R,
		multiplyR.C*c.R + multiplyC.C*c.C + translate.C,
	}
}

func (c Coord) Sub(a Coord) Coord {
	return Coord{c.R - a.R, c.C - a.C}
}

func commonNeigh(nodes map[int]NodeList, a, b int) []int {
	var ret []int
	for _, n := range nodes[a] {
		if slices.Contains(nodes[b], n) {
			ret = append(ret, n)
		}
	}
	return ret
}
