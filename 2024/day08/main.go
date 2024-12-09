package main

import (
	"fmt"
	"os"

	s2d "github.com/jmccarv/adventofcode/util/simple2d"
)

func main() {
	antennas := make(map[rune][]s2d.GBCell)
	nodeCells := make(map[s2d.GBCell]bool)
	gb := s2d.ReadGameBoard(os.Stdin, '.')

	for _, c := range gb.PopulatedCells() {
		antennas[c.Val] = append(antennas[c.Val], c)
	}

	for _, c := range antennas {
		for i := 1; i < len(c); i++ {
			for j := 0; j < i; j++ {
				a := c[i]
				b := c[j]
				dist := a.Loc.Sub(b.Loc)
				if node := gb.Cell(a.Loc.Add(dist)); node.Valid() {
					//fmt.Printf("%s <-> %s = %v %v %v\n", a.Dump(), b.Dump(), dist, a.Loc.Add(dist), b.Loc.Sub(dist))
					nodeCells[node] = true
				}
				if node := gb.Cell(b.Loc.Sub(dist)); node.Valid() {
					//fmt.Printf("%s <-> %s = %v %v %v\n", a.Dump(), b.Dump(), dist, a.Loc.Add(dist), b.Loc.Sub(dist))
					nodeCells[node] = true
				}
			}
		}
	}
	/*
		for c := range nodeCells {
			fmt.Println(c.Dump())
		}
	*/
	fmt.Println("Part1", len(nodeCells))
}
