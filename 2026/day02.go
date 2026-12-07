package main

import (
	"flag"
	"fmt"
	"io/ioutil"
	"slices"
	"strings"
)

var inputFile = flag.String("inputFile", "inputs/day02.input", "Relative file path to use as input.")

var mod = map[byte]int{
	'r': 0,
	'o': 1,
	'y': 2,
	'g': 3,
	'b': 4,
	'v': 5,
}

func main() {
	flag.Parse()
	bytes, err := ioutil.ReadFile(*inputFile)
	if err != nil {
		return
	}
	contents := string(bytes)
	split := strings.Split(contents, "\n")

	for _, s := range split[:len(split)-1] {
		fmt.Println(move(s))
		bytes := []byte(s)
		slices.SortFunc(bytes, func(a, b byte) int {
			return (mod[b]+5)%6 - (mod[a]+5)%6
		})
		fmt.Println(move(string(bytes)))
	}
}

func move(s string) int {
	pos := 0
	for _, c := range s {
		next := mod[byte(c)]
		delta := next - pos%6
		if delta <= 0 {
			pos += 6 + delta
		} else {
			pos += delta
		}
	}
	return pos
}
