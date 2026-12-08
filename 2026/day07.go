package main

import (
	"flag"
	"fmt"
	"io/ioutil"
	"strconv"
	"strings"
)

var inputFile = flag.String("inputFile", "inputs/day07.input", "Relative file path to use as input.")

type Coord struct {
	X, Y int
}

type Rule struct {
	Loc     *Coord
	Resolve func()
	Deps    []string
}

func average(a, b Coord) Coord {
	c := add(a, b)
	return Coord{c.X / 2, c.Y / 2}
}

func add(a, b Coord) Coord {
	return Coord{a.X + b.X, a.Y + b.Y}
}

func negate(a Coord) Coord {
	return Coord{-a.X, -a.Y}
}

type Indeterminate []*Rule

func (i Indeterminate) Loc() *Coord {
	for _, v := range i {
		if v.Loc != nil {
			return v.Loc
		}
	}
	return nil
}

func main() {
	flag.Parse()
	bytes, err := ioutil.ReadFile(*inputFile)
	if err != nil {
		return
	}
	contents := string(bytes)
	split := strings.Split(contents, "\n")

	items := make(map[string]Indeterminate)
	for _, s := range split[:len(split)-1] {
		parts := strings.Split(s, " ")
		var item Rule
		name := parts[0]
		switch parts[2] {
		case "at":
			c := strings.Split(parts[3], ",")
			x, _ := strconv.Atoi(c[0])
			y, _ := strconv.Atoi(c[1])
			item.Loc = &Coord{x, y}
		case "between":
			a := parts[3]
			b := parts[5]

			item.Resolve = func() {
				loc := average(*items[item.Deps[0]].Loc(), *items[item.Deps[1]].Loc())
				item.Loc = &loc
			}
			item.Deps = []string{a, b}

			var left Rule
			left.Resolve = func() {
				delta := add(*items[left.Deps[0]].Loc(), negate(*items[left.Deps[1]].Loc()))
				loc := add(negate(delta), *items[left.Deps[0]].Loc())
				left.Loc = &loc
			}
			left.Deps = []string{name, b}
			items[a] = append(items[a], &left)

			var right Rule
			right.Resolve = func() {
				delta := add(*items[right.Deps[0]].Loc(), negate(*items[right.Deps[1]].Loc()))
				loc := add(negate(delta), *items[right.Deps[0]].Loc())
				right.Loc = &loc
			}
			right.Deps = []string{name, a}
			items[b] = append(items[b], &right)
		default:
			target := parts[4]
			c := strings.Split(parts[2], ",")
			x, _ := strconv.Atoi(c[0])
			y, _ := strconv.Atoi(c[1])
			oper := Coord{x, y}
			item.Resolve = func() {
				loc := add(*items[item.Deps[0]].Loc(), oper)
				item.Loc = &loc
			}
			item.Deps = []string{target}

			var inverse Rule
			inverse.Resolve = func() {
				loc := add(*items[inverse.Deps[0]].Loc(), negate(oper))
				inverse.Loc = &loc
			}
			inverse.Deps = []string{name}
			items[target] = append(items[target], &inverse)
		}
		items[name] = append(items[name], &item)
	}
	resolve(items)
	fmt.Printf("%d,%d\n", items["SHOVEL"].Loc().X, items["SHOVEL"].Loc().Y)
	// Crashes; back resolving doesn't work (probably N variables N equations elimination of vars bs)
	// fmt.Printf("%d,%d\n", items["X"].Loc().X, items["X"].Loc().Y)
}

func resolve(items map[string]Indeterminate) {
	for {
		var changed bool
		for name, v := range items {
			if v.Loc() != nil {
				continue
			}
		itemLoop:
			for _, u := range v {
				for _, dep := range u.Deps {
					if d, found := items[dep]; !found || d.Loc() == nil {
						continue itemLoop
					}
				}
				if u.Resolve == nil {
					fmt.Printf("%s has no resolve but we were asked to look it up\n", name)
					continue
				}
				changed = true
				u.Resolve()
			}
		}
		if !changed {
			break
		}
	}
}
