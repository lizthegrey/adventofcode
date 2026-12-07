package main

import (
	"flag"
	"fmt"
	"io/ioutil"
	"strings"
)

var inputFile = flag.String("inputFile", "inputs/day04.input", "Relative file path to use as input.")

func main() {
	flag.Parse()
	bytes, err := ioutil.ReadFile(*inputFile)
	if err != nil {
		return
	}
	contents := string(bytes)
	split := strings.Split(contents, "\n")

	sum := 0
	var concat strings.Builder
	for _, s := range split[:len(split)-1] {
		sum += compute(s)
		concat.WriteString(s)
	}
	fmt.Println(sum)
	fmt.Println(compute(concat.String()))
}

func compute(s string) int {
	count := 1
	for count < len(s) {
		valid := true
		order := make([]rune, count)
		for i, c := range s {
			pos := i % count
			if c == '?' {
				continue
			}
			if order[pos] == 0 {
				order[pos] = c
			}
			if order[pos] != c {
				valid = false
				break
			}
		}
		if valid {
			break
		}
		count++
	}
	return count
}
