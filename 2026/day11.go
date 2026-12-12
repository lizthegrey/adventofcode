package main

import (
	"flag"
	"fmt"
	"io/ioutil"
	"slices"
	"strconv"
	"strings"
)

var inputFile = flag.String("inputFile", "inputs/day11.input", "Relative file path to use as input.")
var debug = flag.Bool("debug", false, "Whether to print debug output along the way.")

func main() {
	flag.Parse()
	bytes, err := ioutil.ReadFile(*inputFile)
	if err != nil {
		return
	}
	contents := string(bytes)
	split := strings.Split(contents, "\n")

	x := int64(2026)
loop:
	for _, s := range split[:len(split)-1] {
		parts := strings.Split(s, " ")
		if len(parts) == 9 {
			operand, _ := strconv.ParseInt(parts[8], 10, 64)
			switch parts[7][0] {
			case '<':
				if x >= operand {
					continue loop
				}
			case '>':
				if x <= operand {
					continue loop
				}
			default:
				panic("undefined operator")
			}
		}

		switch parts[3][0] {
		case '+':
			operand, _ := strconv.ParseInt(parts[4], 10, 64)
			x = x + operand
		case '-':
			operand, _ := strconv.ParseInt(parts[2], 10, 64)
			x = operand - x
		default:
			panic("undefined operator")
		}
	}
	fmt.Println(x)

	reversed := slices.Clone(split[:len(split)-1])
	slices.Reverse(reversed)
	candidates := map[int64]bool{2026: true}
	for _, s := range reversed {
		next := make(map[int64]bool, len(candidates))
		for c := range candidates {
			parts := strings.Split(s, " ")
			// Undo the operation first.
			r := c
			switch parts[3][0] {
			case '+':
				operand, _ := strconv.ParseInt(parts[4], 10, 64)
				r -= operand
			case '-':
				operand, _ := strconv.ParseInt(parts[2], 10, 64)
				// Conveniently, this operation is self-reversing.
				r = operand - r
			default:
				panic("undefined operator")
			}

			// Then find out if it could have been satisfied.
			// The result of this is we propagate forward r and/or c.
			if len(parts) == 9 {
				operand, _ := strconv.ParseInt(parts[8], 10, 64)
				switch parts[7][0] {
				case '<':
					if r < operand {
						next[r] = true
					}
					if c >= operand {
						next[c] = true
					}
				case '>':
					if r > operand {
						next[r] = true
					}
					if c <= operand {
						next[c] = true
					}
				default:
					panic("undefined operator")
				}
			} else {
				next[r] = true
			}
		}
		candidates = next
	}
	if *debug {
		fmt.Println(candidates)
	}
	fmt.Println(len(candidates))
}
