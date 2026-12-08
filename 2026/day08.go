package main

import (
	"flag"
	"fmt"
	"io/ioutil"
	"slices"
	"strconv"
	"strings"
)

var inputFile = flag.String("inputFile", "inputs/day08.input", "Relative file path to use as input.")

func main() {
	flag.Parse()
	bytes, err := ioutil.ReadFile(*inputFile)
	if err != nil {
		return
	}
	contents := string(bytes)
	split := strings.Split(contents, "\n")

	seed := strings.Split(split[0], ": ")[1]
	start, _ := strconv.Atoi(strings.Split(split[1], ": ")[1])
	length, _ := strconv.Atoi(strings.Split(split[2], ": ")[1])
	fmt.Println(process(seed, start, length))

	offset := preprocess(len(seed), start+100000000000000, length)
	ret := []byte(process(seed, offset, length))
	slices.Reverse(ret)
	fmt.Println(string(ret))
}

func process(seed string, start, length int) string {
	password := []byte(seed)
	// Everything is one-indexed.
	for step := 1; len(password) <= start+length; step++ {
		suffix := slices.Clone(password[step-1 : 2*step-1])
		slices.Reverse(suffix)
		password = append(password, suffix...)
	}
	return string(password[start-1 : start+length-1])
}

// preprocessed.
func preprocess(seedLen, start, length int) int {
	size := seedLen
	for step := 1; ; step++ {
		size += step
		if size > start+length {
			// one-indexed position at `size` was populated from step
			// We are looking for the position starting at start and going to start+length
			return step + (size - (start + length)) + 1
		}
	}
}
