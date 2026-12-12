package main

import (
	"flag"
	"fmt"
	"io/ioutil"
	"strconv"
	"strings"
)

var inputFile = flag.String("inputFile", "inputs/day11.input", "Relative file path to use as input.")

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
}
