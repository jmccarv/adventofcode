package main

import (
	"fmt"
	"os"

	s2d "github.com/jmccarv/adventofcode/util/simple2d"
	"github.com/yourbasic/graph"
)

type area struct {
	cell      s2d.GBCell
	nrCells   int
	perimeter int
	cost      int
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

	var areas []area
	visited := map[int]bool{}
	p1 := 0
	for _, c := range gb.Flat() {
		id := gb.CellID(c)
		if visited[id] {
			continue
		}

		a := area{cell: c, nrCells: 1, perimeter: calcPerimeter(gb, c)}
		visited[id] = true

		graph.BFS(g, gb.CellID(c), func(v, w int, _ int64) {
			visited[w] = true
			a.nrCells++
			a.perimeter += calcPerimeter(gb, gb.CellWithID(w))
		})

		a.cost = a.nrCells * a.perimeter
		p1 += a.cost

		//fmt.Println(a)
		areas = append(areas, a)
	}
	fmt.Println("Part1", p1)
}

func (a area) String() string {
	return fmt.Sprintf("[%s %3d %3d %d]", string(a.cell.Val), a.nrCells, a.perimeter, a.cost)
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
