package main

import (
	"fmt"
	"os"

	s2d "github.com/jmccarv/adventofcode/util/simple2d"
	"github.com/yourbasic/graph"
)

type area struct {
	val       rune
	id        int
	perimeter int
	cost      int
	bounds    s2d.Box
	sides     int
	p2price   int
	cells     map[s2d.GBCell]bool
}

var around = []s2d.Direction{s2d.NewDirection(-1, 0), s2d.NewDirection(0, -1), s2d.NewDirection(1, 0), s2d.NewDirection(0, 1)}

func main() {
	gb := s2d.ReadGameBoard(os.Stdin, '.')
	g := graph.New(len(gb.Flat()) + 1)

	for _, c := range gb.Flat() {
		for _, dir := range around {
			if n := gb.Cell(c.Loc.Add(dir)); n.Val == c.Val {
				g.Add(gb.CellID(c), gb.CellID(n))
			}
		}
	}

	var areas []*area
	visited := map[int]bool{}
	p1 := 0
	for _, c := range gb.Flat() {
		id := gb.CellID(c)
		if visited[id] {
			continue
		}

		a := &area{
			id:        id,
			val:       c.Val,
			perimeter: calcPerimeter(gb, c),
			bounds:    s2d.Box{TL: c.Loc, BR: c.Loc},
			cells:     map[s2d.GBCell]bool{c: true},
		}

		visited[id] = true

		graph.BFS(g, gb.CellID(c), func(v, w int, _ int64) {
			visited[w] = true
			c := gb.CellWithID(w)
			a.cells[c] = true
			a.perimeter += calcPerimeter(gb, c)
			a.bounds.TL = a.bounds.TL.Min(c.Loc)
			a.bounds.BR = a.bounds.BR.Max(c.Loc)
		})

		a.cost = len(a.cells) * a.perimeter
		p1 += a.cost

		//fmt.Println(a)
		areas = append(areas, a)
	}
	fmt.Println("Part1", p1)

	for _, a := range areas {
		//fmt.Println(">>", a)
		if len(a.cells) < 3 {
			a.sides = 4
			a.p2price = 4 * len(a.cells)
			//fmt.Println(a)
			continue
		}

		for y := a.bounds.TL.Y; y <= a.bounds.BR.Y; y++ {
			up, down := s2d.Point{0, -1}, s2d.Point{0, 1}
			last := map[s2d.Point]bool{}
			var prev rune
			for x := a.bounds.TL.X; x <= a.bounds.BR.X; x++ {
				c := gb.Cell(s2d.Point{x, y})
				if c.Val == a.val && !a.cells[c] {
					continue
				}

				//fmt.Printf("  %s %s  prev=%s\n", string(a.val), c.Dump(), string(prev))
				if c.Val == a.val {
					if prev != a.val {
						last = map[s2d.Point]bool{}
					}

					uc := gb.Cell(c.Loc.Add(up))
					dc := gb.Cell(c.Loc.Add(down))

					//fmt.Printf("    uc=%s last[up]=%v  dc=%s last[down]=%v\n", uc.Dump(), last[up], dc.Dump(), last[down])
					if uc.Val == a.val {
						last[up] = false
					} else if !last[up] {
						//fmt.Println("      sides[up]++")
						a.sides++
						last[up] = true
					}

					if dc.Val == a.val {
						last[down] = false
					} else if !last[down] {
						//fmt.Println("      sides[down]++")
						a.sides++
						last[down] = true
					}
				}
				prev = c.Val
			}
		}
		//fmt.Println()

		for x := a.bounds.TL.X; x <= a.bounds.BR.X; x++ {
			left, right := s2d.Point{-1, 0}, s2d.Point{1, 0}
			last := map[s2d.Point]bool{}
			var prev rune
			for y := a.bounds.TL.Y; y <= a.bounds.BR.Y; y++ {
				c := gb.Cell(s2d.Point{x, y})
				if c.Val == a.val && !a.cells[c] {
					continue
				}

				//fmt.Printf("  %s %s  prev=%s\n", string(a.val), c.Dump(), string(prev))
				if c.Val == a.val {
					if prev != a.val {
						last = map[s2d.Point]bool{}
					}

					lc := gb.Cell(c.Loc.Add(left))
					rc := gb.Cell(c.Loc.Add(right))

					//fmt.Printf("    uc=%s last[left]=%v  dc=%s last[right]=%v\n", lc.Dump(), last[left], rc.Dump(), last[right])
					if lc.Val == a.val {
						last[left] = false
					} else if !last[left] {
						//fmt.Println("      sides[left]++")
						a.sides++
						last[left] = true
					}

					if rc.Val == a.val {
						last[right] = false
					} else if !last[right] {
						//fmt.Println("      sides[right]++")
						a.sides++
						last[right] = true
					}
				}
				prev = c.Val
			}
		}
		a.p2price = a.sides * len(a.cells)
		//fmt.Println(a)
	}

	p2 := 0
	for _, a := range areas {
		p2 += a.p2price
	}
	fmt.Println("Part2", p2)
}

func (a area) String() string {
	return fmt.Sprintf("[%v:%v] %3d %s cells=%d perimeter=%d cost=%d sides=%d price=%d]", a.bounds.TL, a.bounds.BR, a.id, string(a.val), len(a.cells), a.perimeter, a.cost, a.sides, a.p2price)
}

func calcPerimeter(gb *s2d.GameBoard, c s2d.GBCell) int {
	p := 0
	for _, d := range around {
		n := gb.Cell(c.Loc.Add(d))
		if n.Val != c.Val {
			p++
		}
	}
	return p
}
