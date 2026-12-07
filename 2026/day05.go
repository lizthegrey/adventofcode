package main

import (
	"flag"
	"fmt"
	"io/ioutil"
	"log"
	"strconv"
	"strings"
)

var inputFile = flag.String("inputFile", "inputs/day05.input", "Relative file path to use as input.")

type Op func(int64) int64

func main() {
	flag.Parse()
	bytes, err := ioutil.ReadFile(*inputFile)
	if err != nil {
		return
	}
	contents := string(bytes)
	split := strings.Split(contents, "\n")

	var ops []Op
	for _, chars := range strings.Split(split[0], " ") {
		if chars[0] != '[' || chars[len(chars)-1] != ']' {
			log.Fatalf("Invalid op: %s", chars)
		}
		op := chars[1 : len(chars)-1]
		var f Op
		switch {
		case op == "oct":
			f = func(i int64) int64 {
				ret, _ := strconv.ParseInt(strconv.FormatInt(i, 8), 10, 0)
				return ret
			}
		case op == "bksp":
			f = func(i int64) int64 {
				return i / 10
			}
		case len(op) == 1:
			digit := int64(op[0] - '0')
			f = func(i int64) int64 {
				return i*10 + digit
			}
		case op[0] == '/':
			digit := int64(op[1] - '0')
			f = func(i int64) int64 {
				return i / digit
			}
		case op[0] == '*':
			digit := int64(op[1] - '0')
			f = func(i int64) int64 {
				return i * digit
			}
		case op[1] == '-' && op[2] == '>':
			a := string([]byte{op[0]})
			b := string([]byte{op[3]})
			f = func(i int64) int64 {
				ret, _ := strconv.ParseInt(strings.ReplaceAll(strconv.FormatInt(i, 10), a, b), 10, 0)
				return ret
			}
		default:
			log.Fatalf("Invalid op: %s", chars)
		}
		ops = append(ops, f)
	}

	seen := make(map[int64]int)
	seen[0] = 0
	for {
		next := make(map[int64]int)
		for i, steps := range seen {
			next[i] = steps
			for _, op := range ops {
				val := op(i)
				if val > 9999 {
					continue
				}
				if _, ok := seen[val]; !ok {
					next[val] = steps + 1
				}
			}
		}
		if len(seen) == len(next) {
			break
		}
		seen = next
	}
	var sumA, sumB int64
	for v, steps := range seen {
		if steps <= 3 {
			sumA += v
		}
		sumB += v
	}
	fmt.Println(sumA)
	fmt.Println(sumB)
}
