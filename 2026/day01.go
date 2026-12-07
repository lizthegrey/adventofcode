package main

import (
	"flag"
	"fmt"
	"io/ioutil"
	"strconv"
	"strings"
)

var inputFile = flag.String("inputFile", "inputs/day01.input", "Relative file path to use as input.")

func main() {
	flag.Parse()
	bytes, err := ioutil.ReadFile(*inputFile)
	if err != nil {
		return
	}
	contents := string(bytes)
	split := strings.Split(contents, "\n")

	counts := make(map[int]int)
	for _, s := range split[:len(split)-1] {
		i, _ := strconv.Atoi(s)
		counts[i]++
	}

	var topK, topV [3]int
	for k, v := range counts {
		if v > topV[2] {
			topK[2], topV[2] = k, v
			if v > topV[1] {
				topK[2], topV[2] = topK[1], topV[1]
				topK[1], topV[1] = k, v
				if v > topV[0] {
					topK[1], topV[1] = topK[0], topV[0]
					topK[0], topV[0] = k, v
				}
			}
		}
	}

	a := topK[0] * topK[1] * topK[2]
	fmt.Println(a)

	var found int
	b := 1
	for i := 1; found < 3; i++ {
		for k, v := range counts {
			if v == i {
				found++
				b *= k
			}
		}
	}
	fmt.Println(b)
}
