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
	Offset  *Coord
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
				loc := add(*items[item.Deps[0]].Loc(), *item.Offset)
				item.Loc = &loc
			}
			item.Offset = &oper
			item.Deps = []string{target}

			var inverse Rule
			inverse.Resolve = func() {
				loc := add(*items[inverse.Deps[0]].Loc(), *inverse.Offset)
				inverse.Loc = &loc
			}
			neg := negate(oper)
			inverse.Offset = &neg
			inverse.Deps = []string{name}
			items[target] = append(items[target], &inverse)
		}
		items[name] = append(items[name], &item)
	}

	for {
		changed := normalise(items)
		if !changed {
			break
		}
	}
	resolve(items)
	var missing int
	for _, v := range items {
		if v.Loc() == nil {
			missing++
		}
	}
	fmt.Printf("Missing %d of %d\n", missing, len(items))
	fmt.Printf("%d,%d\n", items["SHOVEL"].Loc().X, items["SHOVEL"].Loc().Y)
	fmt.Printf("%d,%d\n", items["X"].Loc().X, items["X"].Loc().Y)
}

func normalise(items map[string]Indeterminate) bool {
	aliases := make(map[[2]string][]string)
	type key struct {
		target string
		offset Coord
	}
	alias2 := make(map[key][]string)
	for name, v := range items {
		for _, r := range v {
			switch len(r.Deps) {
			case 1:
				target := r.Deps[0]
				alias2[key{name, *r.Offset}] = append(alias2[key{name, *r.Offset}], target)
			case 2:
				a, b := r.Deps[0], r.Deps[1]
				aliases[[2]string{a, b}] = append(aliases[[2]string{a, b}], name)
				aliases[[2]string{b, a}] = append(aliases[[2]string{b, a}], name)
				aliases[[2]string{a, name}] = append(aliases[[2]string{a, name}], b)
				aliases[[2]string{name, a}] = append(aliases[[2]string{name, a}], b)
				aliases[[2]string{b, name}] = append(aliases[[2]string{b, name}], a)
				aliases[[2]string{name, b}] = append(aliases[[2]string{name, b}], a)
			}
		}
	}

	substitutions := make(map[string]string)
	for _, v := range aliases {
		if len(v) == 1 {
			continue
		}
		target := v[0]
		for _, alias := range v[1:] {
			if alias != target {
				substitutions[alias] = target
			}
		}
	}
	for _, v := range alias2 {
		if len(v) == 1 {
			continue
		}
		target := v[0]
		for _, alias := range v[1:] {
			if alias != target {
				substitutions[alias] = target
			}
		}
	}

	for alias, target := range substitutions {
		fmt.Printf("substituting %s to %s\n", alias, target)
		items[target] = append(items[target], items[alias]...)
		delete(items, alias)
		for _, v := range items {
			for _, r := range v {
				for i, dep := range r.Deps {
					if dep == alias {
						r.Deps[i] = target
					}
				}
			}
		}
	}
	return len(substitutions) > 0
}

func resolve(items map[string]Indeterminate) {
	for {
		var changed bool
		for _, v := range items {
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
				changed = true
				u.Resolve()
			}
		}
		if !changed {
			break
		}
	}
}
