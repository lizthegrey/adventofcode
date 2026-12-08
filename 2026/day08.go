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
	// Hangs / OOMs
	fmt.Println(process(seed, start+100000000000000, length))
}

func process(seed string, start, length int) string {
	password := []byte(seed)
	for step := 1; len(password) <= start+length; step++ {
		suffix := slices.Clone(password[step-1 : 2*step-1])
		slices.Reverse(suffix)
		password = append(password, suffix...)
	}
	return string(password[start-1 : start+length-1])
}
