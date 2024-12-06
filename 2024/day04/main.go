package main

import (
	"fmt"
	"os"

	s2d "github.com/jmccarv/adventofcode/util/simple2d"
)

func main() {
	gb := s2d.ReadGameBoard(os.Stdin, '.')
	directions := []s2d.Point{{-1, 0}, {-1, -1}, {0, -1}, {1, -1}, {1, 0}, {1, 1}, {0, 1}, {-1, 1}}
	p1 := 0

	for _, cell := range gb.FindAll('X') {
		for _, d := range directions {
			if gb.StringAt(cell, d, 4) == "XMAS" {
				p1++
			}
		}
	}

	fmt.Println("Part1", p1)
}
