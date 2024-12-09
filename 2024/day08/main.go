package main

import (
	"fmt"
	"os"

	s2d "github.com/jmccarv/adventofcode/util/simple2d"
)

func main() {
	antennas := make(map[rune][]s2d.GBCell)
	gb := s2d.ReadGameBoard(os.Stdin, '.')

	for _, c := range gb.PopulatedCells() {
		antennas[c.Val] = append(antennas[c.Val], c)
	}

	fmt.Println("Part1", part1(gb, antennas))
	fmt.Println("Part2", part2(gb, antennas))
}

func part1(gb *s2d.GameBoard, antennas map[rune][]s2d.GBCell) int {
	nodes := make(map[s2d.GBCell]bool)
	for _, c := range antennas {
		for i := 1; i < len(c); i++ {
			for j := 0; j < i; j++ {
				a := c[i]
				b := c[j]
				dist := a.Loc.Sub(b.Loc)
				if node := gb.Cell(a.Loc.Add(dist)); node.Valid() {
					nodes[node] = true
				}
				if node := gb.Cell(b.Loc.Sub(dist)); node.Valid() {
					nodes[node] = true
				}
			}
		}
	}
	return len(nodes)
}

func part2(gb *s2d.GameBoard, antennas map[rune][]s2d.GBCell) int {
	nodes := make(map[s2d.GBCell]bool)
	for _, c := range antennas {
		for i := 1; i < len(c); i++ {
			for j := 0; j < i; j++ {
				a := c[i]
				b := c[j]
				nodes[a] = true
				nodes[b] = true
				dist := a.Loc.Sub(b.Loc)
				for a.Valid() {
					nodes[a] = true
					a = gb.Cell(a.Loc.Add(dist))
				}

				for b.Valid() {
					nodes[b] = true
					b = gb.Cell(b.Loc.Sub(dist))
				}
			}
		}
	}
	return len(nodes)
}
