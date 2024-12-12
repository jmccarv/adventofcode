package main

import (
	"fmt"
	"os"

	s2d "github.com/jmccarv/adventofcode/util/simple2d"
	"github.com/yourbasic/graph"
)

func main() {
	var p1, p2 int
	gb := s2d.ReadGameBoard(os.Stdin, '.')
	g := graph.New(len(gb.Flat()) + 1)

	around := []s2d.Direction{s2d.NewDirection(-1, 0), s2d.NewDirection(0, -1), s2d.NewDirection(1, 0), s2d.NewDirection(0, 1)}
	for _, c := range gb.Flat() {
		for _, dir := range around {
			if n := gb.Cell(c.Loc.Add(dir)); n.Val == c.Val+1 {
				g.Add(gb.CellID(c), gb.CellID(n))
			}
		}
	}

	for _, c := range gb.FindAll('0') {
		score := 0
		graph.BFS(g, gb.CellID(c), func(v, w int, _ int64) {
			to := gb.CellWithID(w)
			if to.Val == '9' {
				score++
			}
		})
		p1 += score
		p2 += part2(gb, c, g)
	}
	fmt.Println("Part1", p1)
	fmt.Println("Part2", p2)
}

func part2(gb *s2d.GameBoard, start s2d.GBCell, g *graph.Mutable) int {
	ret := 0
	var visit func(gb *s2d.GameBoard, start s2d.GBCell, g *graph.Mutable)

	visit = func(gb *s2d.GameBoard, start s2d.GBCell, g *graph.Mutable) {
		g.Visit(gb.CellID(start), func(n int, _ int64) bool {
			c := gb.CellWithID(n)
			if c.Val == '9' {
				ret++
			}
			visit(gb, c, g)
			return false
		})
	}

	visit(gb, start, g)
	return ret
}
