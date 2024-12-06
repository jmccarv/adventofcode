package main

import (
	"fmt"
	"os"

	s2d "github.com/jmccarv/adventofcode/util/simple2d"
)

func main() {
	var p1, p2 int
	gb := s2d.ReadGameBoard(os.Stdin, '.')

	for _, cell := range gb.FindAll('X') {
		for _, d := range []s2d.Point{{-1, 0}, {-1, -1}, {0, -1}, {1, -1}, {1, 0}, {1, 1}, {0, 1}, {-1, 1}} {
			if gb.StringAt(cell, d, 4).String() == "XMAS" {
				p1++
			}
		}
	}

	found := make(map[s2d.Point]int)
	for _, cell := range gb.FindAll('M') {
		for _, d := range []s2d.Point{{-1, -1}, {1, -1}, {1, 1}, {-1, 1}} {
			s := gb.StringAt(cell, d, 3)
			if s.String() == "MAS" {
				found[s[1].Loc]++ //s[1] is the 'A' where the words cross
				if found[s[1].Loc] == 2 {
					p2++
				}
			}
		}
	}

	fmt.Println("Part1", p1)
	fmt.Println("Part2", p2)
}
