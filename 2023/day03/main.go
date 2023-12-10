package main

import (
	"fmt"
	"os"
	"strings"

	s2d "github.com/jmccarv/adventofcode/util/simple2d"
)

func isSym(r rune) bool {
	return strings.IndexRune(`#$%&*+-/=@`, r) > -1
}

type Number struct {
	s2d.Box
	val int
}

func main() {
	var nr Number
	var p1, p2 int
	var nums []Number
	gb := s2d.ReadGameBoard(os.Stdin, '.')

	// Locate numbers first
	for _, cell := range gb.Flat() {
		if cell.Val < '0' || cell.Val > '9' {
			if nr.val > 0 {
				nums = append(nums, nr)
			}
			nr = Number{}
			continue
		}

		if nr.val == 0 {
			nr.TL = cell.Loc
		}
		nr.BR = cell.Loc
		nr.val = nr.val*10 + int(cell.Val-'0')
	}
	if nr.val > 0 {
		nums = append(nums, nr)
	}

	gears := make(map[s2d.GBCell][]int) // We need these for part 2
	for _, nr := range nums {
		p1Num := 0
		for _, cell := range gb.NeighboringCells(nr.Box) {
			if !isSym(cell.Val) {
				continue
			}
			p1Num = nr.val
			if cell.Val == '*' {
				gears[cell] = append(gears[cell], nr.val)
			}
		}
		p1 += p1Num
	}

	for _, g := range gears {
		if len(g) == 2 {
			p2 += g[0] * g[1]
		}
	}

	fmt.Println("Part1", p1)
	fmt.Println("Part2", p2)
}
