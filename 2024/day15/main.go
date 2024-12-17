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
	gb2 := p2expand(gb)

	var moves []s2d.Direction
	for s.Scan() {
		for _, r := range s.Text() {
			moves = append(moves, dir[r])
		}
	}

	fmt.Println("Part1", part1(gb, moves))
	fmt.Println("Part2", part2(gb2, moves))
}

func part1(gb *s2d.GameBoard, moves []s2d.Direction) int {
	robot, _ := gb.Find('@')

	for _, m := range moves {
		fe := gb.Cell(robot.Loc.Add(m)) // fe = first empty
		for fe.Valid() && fe.Val == 'O' {
			fe = gb.Cell(fe.Loc.Add(m))
		}
		if fe.Valid() && gb.Contains(fe.Loc) && gb.CellEmpty(fe) {
			for c := fe; !c.Loc.Equals(robot.Loc); c = gb.Cell(c.Loc.Sub(m)) {
				gb.SetVal(c.Loc, gb.Cell(c.Loc.Sub(m)).Val)
			}
			gb.SetVal(robot.Loc, gb.Empty)
			robot = gb.Cell(robot.Loc.Add(m))
		}
	}

	// GPS score = y*100+x
	score := 0
	for _, box := range gb.FindAll('O') {
		score += box.Loc.Y*100 + box.Loc.X
	}

	return score
}

func p2expand(gb *s2d.GameBoard) *s2d.GameBoard {
	// Expand the board
	g := &s2d.GameBoard{Max: gb.Max.Mul(s2d.Point{2, 1}).Add(s2d.Point{1, 0})}
	g.Cells = make([][]s2d.GBCell, gb.Max.Y+1)

	for y := range gb.Max.Y + 1 {
		g.Cells[y] = make([]s2d.GBCell, gb.Max.X*2+2)
		for x := 0; x <= g.Max.X; x += 2 {
			g.Cells[y][x] = s2d.GBCell{Loc: s2d.Point{x, y}}
			g.Cells[y][x+1] = s2d.GBCell{Loc: s2d.Point{x + 1, y}}
			g.Cells[y][x].Val = gb.Cells[y][x/2].Val
			switch g.Cells[y][x].Val {
			case 'O':
				g.Cells[y][x].Val = '['
				g.Cells[y][x+1].Val = ']'
			case '@':
				g.Cells[y][x+1].Val = '.'
			default:
				g.Cells[y][x+1].Val = g.Cells[y][x].Val
			}
		}
	}
	return g
}

var ind = -1

func p2move(gb *s2d.GameBoard, cell s2d.GBCell, seen map[s2d.Point]bool, dir s2d.Direction) (ret bool) {
	ind++
	/*
		printf := func(format string, a ...any) {
			fmt.Printf("[%03d] ", ind)
			fmt.Printf(format, a...)
		}
	*/

	defer func() {
		//printf("return: %v\n", ret)
		ind--
	}()

	if seen[cell.Loc] {
		return true
	}
	seen[cell.Loc] = true

	next := gb.Cell(cell.Loc.Add(dir))
	//printf("p2move(%v %s -> %s  %v)\n", dir, cell.Dump(), next.Dump(), seen)
	if !next.Valid() || next.Val == '#' {
		return false
	}

	if dir.GetX() == 0 {
		var other s2d.GBCell
		switch cell.Val {
		case '[':
			other = gb.Cell(cell.Loc.Add(s2d.Point{1, 0}))
		case ']':
			other = gb.Cell(cell.Loc.Add(s2d.Point{-1, 0}))
		}
		//printf("valid=%v other=%s seen=%v", other.Valid(), other.Dump(), seen[other.Loc])
		if other.Valid() && !seen[other.Loc] && !p2move(gb, other, seen, dir) {
			return false
		}
	}

	if next.Val == '.' || p2move(gb, next, seen, dir) {
		gb.SetVal(next.Loc, cell.Val)
		gb.SetVal(cell.Loc, '.')
		return true
	}

	return false
}

func part2(gb *s2d.GameBoard, moves []s2d.Direction) int {

	robot, _ := gb.Find('@')

	//fmt.Println(gb)
	//fmt.Println(robot.Dump())

	for _, m := range moves {
		g := gb.Clone()
		//fmt.Println("MOVE", i)
		if p2move(g, robot, make(map[s2d.Point]bool), m) {
			gb = g
			robot = gb.Cell(robot.Loc.Add(m))
		}
		//fmt.Println(gb)
	}

	// GPS score = y*100+x
	score := 0
	for _, box := range gb.FindAll('[') {
		score += box.Loc.Y*100 + box.Loc.X
	}
	fmt.Println(gb)

	return score
}
