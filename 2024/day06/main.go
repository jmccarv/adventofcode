package main

import (
	"fmt"
	"os"

	s2d "github.com/jmccarv/adventofcode/util/simple2d"
)

func main() {
	gb := s2d.ReadGameBoard(os.Stdin, '.')
	guard, _ := gb.Find('^')

	fmt.Println("Part 1", part1(gb, guard))
}

func part1(gb *s2d.GameBoard, guard s2d.GBCell) int {
	facing := s2d.Direction{s2d.Point{0, -1}}
	for {
		gb.SetVal(guard.Loc, 'X')
		next := gb.Cell(guard.Loc.Add(facing.Point))
		if !next.Valid() {
			break
		} else if next.Val == '#' {
			facing = facing.Rotate(90)
		} else {
			guard = next
		}
	}
	return len(gb.FindAll('X'))
}
