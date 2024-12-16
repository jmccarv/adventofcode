package main

import (
	"bufio"
	"fmt"
	"os"

	s2d "github.com/jmccarv/adventofcode/util/simple2d"
)

var dir = map[rune]s2d.Direction{
	'<': s2d.NewDirection(-1, 0),
	'^': s2d.NewDirection(0, -1),
	'>': s2d.NewDirection(1, 0),
	'v': s2d.NewDirection(0, 1),
}

func main() {
	s := bufio.NewScanner(os.Stdin)
	var boardLines []string
	for s.Scan() {
		if s.Text() == "" {
			break
		}
		boardLines = append(boardLines, s.Text())
	}
	gb := s2d.GameBoardFromLines(boardLines, '.')

	var moves []s2d.Direction
	for s.Scan() {
		for _, r := range s.Text() {
			moves = append(moves, dir[r])
		}
	}

	fmt.Println("Part1", part1(gb, moves))
}

func part1(gb *s2d.GameBoard, moves []s2d.Direction) int {
	robot, _ := gb.Find('@')

	for _, m := range moves {
		//fmt.Println(m)
		fe := gb.Cell(robot.Loc.Add(m)) // fe = first empty
		//fmt.Println(fe.Dump())
		//for fe.Valid() && !gb.CellEmpty(fe) {
		for fe.Valid() && fe.Val == 'O' {
			fe = gb.Cell(fe.Loc.Add(m))
		}
		//fmt.Println(fe.Dump())
		if fe.Valid() && gb.Contains(fe.Loc) && gb.CellEmpty(fe) {
			for c := fe; !c.Loc.Equals(robot.Loc); c = gb.Cell(c.Loc.Sub(m)) {
				gb.SetVal(c.Loc, gb.Cell(c.Loc.Sub(m)).Val)
			}
			gb.SetVal(robot.Loc, gb.Empty)
			robot = gb.Cell(robot.Loc.Add(m))
		}
		/*
			fmt.Println(gb)
			fmt.Println()
		*/
	}

	// GPS score = y*100+x
	score := 0
	for _, box := range gb.FindAll('O') {
		score += box.Loc.Y*100 + box.Loc.X
	}

	return score
}
