package simple2d

import (
	"bufio"
	"fmt"
	"io"
	"slices"
	"strings"
)

type GBCell struct {
	Loc Point
	Val rune
}

type GBString []GBCell

func (s GBString) String() string {
	var ret strings.Builder
	for _, cell := range s {
		ret.WriteRune(cell.Val)
	}
	return ret.String()
}

func (c GBCell) String() string {
	return string(c.Val)
}

func (c GBCell) Dump() string {
	return fmt.Sprintf("[%d,%d %s]", c.Loc.X, c.Loc.Y, string(c.Val))
}

func (c GBCell) Equals(d GBCell) bool {
	return c.Loc.Equals(d.Loc) && c.Val == d.Val
}

func (c GBCell) Valid() bool {
	return c.Val != 0
}

// game boards are expected to be rectangular
type GameBoard struct {
	Max   Point
	Empty rune
	Cells [][]GBCell
}

func ReadGameBoard(r io.Reader, empty rune) *GameBoard {
	var lines []string
	s := bufio.NewScanner(r)
	for s.Scan() {
		lines = append(lines, s.Text())
	}
	return GameBoardFromLines(lines, empty)
}

func GameBoardFromLines(lines []string, empty rune) *GameBoard {
	gb := GameBoard{Empty: empty}
	y, x := 0, 0
	for _, l := range lines {
		x = 0
		var cells []GBCell
		for _, r := range l {
			cells = append(cells, GBCell{Loc: Point{x, y}, Val: r})
			x++
		}
		gb.Cells = append(gb.Cells, cells)
		y++
	}
	gb.Max = Point{x - 1, y - 1}
	return &gb
}

func (gb *GameBoard) Clone() *GameBoard {
	g := GameBoard{Max: gb.Max, Empty: gb.Empty}
	g.Cells = make([][]GBCell, len(gb.Cells))
	for y := range gb.Cells {
		g.Cells[y] = make([]GBCell, len(gb.Cells[y]))
		for x := range gb.Cells[y] {
			g.Cells[y][x] = gb.Cells[y][x]
		}
	}
	return &g
}

func (gb *GameBoard) Rows() int {
	return gb.Max.Y + 1
}

func (gb *GameBoard) Cols() int {
	return gb.Max.X + 1
}

// Cell ID starts at 1 for x=-0,y=0
func (gb *GameBoard) CellID(c GBCell) int {
	return (c.Loc.Y)*gb.Cols() + c.Loc.X + 1
}

func (gb *GameBoard) CellWithID(id int) GBCell {
	if id < 1 {
		return GBCell{}
	}
	id--
	return gb.Cell(Point{id % gb.Cols(), id / gb.Cols()})
}

func (gb *GameBoard) Contains(p Point) bool {
	return gb.Bounds().Contains(p)
}

func (gb *GameBoard) Cell(at Point) GBCell {
	if !gb.Contains(at) {
		return GBCell{}
	}
	return gb.Cells[at.Y][at.X]
}

func (gb *GameBoard) SetVal(at Point, to rune) GBCell {
	if !gb.Contains(at) {
		return GBCell{}
	}
	c := gb.Cells[at.Y][at.X]
	gb.Cells[at.Y][at.X].Val = to
	return c
}

func (gb *GameBoard) CellEmpty(c GBCell) bool {
	return c.Val == gb.Empty
}

func (gb *GameBoard) PopulatedCells() []GBCell {
	var ret []GBCell
	for _, c := range gb.Flat() {
		if !gb.CellEmpty(c) {
			ret = append(ret, c)
		}
	}
	return ret
}

func (gb *GameBoard) Bounds() Box {
	return Box{TL: Point{0, 0}, BR: gb.Max}
}

func (gb *GameBoard) String() string {
	ret := fmt.Sprintf("Rows: %d Cols: %d Max: %+v Empty '%c'\n", gb.Rows(), gb.Cols(), gb.Max, gb.Empty)

	ret += " "
	for i := range gb.Max.X + 1 {
		ret += fmt.Sprintf("%d", i%10)
	}
	for i, r := range gb.Cells {
		if ret != "" {
			ret += fmt.Sprintf("\n%d", i%10)
		}
		for _, c := range r {
			ret += c.String()
		}
	}
	return ret
}

// Return a string from the game board up to a maximum length
// Starts at cell and moves in direction
// Stops at the first empty or out of bounds cell
func (gb *GameBoard) StringAt(cell GBCell, direction Point, maxLen int) GBString {
	var s GBString
	for cell.Val != 0 && !gb.CellEmpty(cell) && maxLen > 0 {
		s = append(s, cell)
		cell = gb.Cell(cell.Loc.Add(direction))
		maxLen--
	}
	return s
}

func (gb *GameBoard) Dump() string {
	ret := fmt.Sprintf("Rows: %d Cols: %d Max: %+v Empty '%c'\n", gb.Rows(), gb.Cols(), gb.Max, gb.Empty)
	for _, r := range gb.Cells {
		if ret != "" {
			ret += "\n"
		}
		for _, c := range r {
			ret += c.Dump()
		}
	}
	return ret
}

func (gb *GameBoard) Mirror() *GameBoard {
	for i, _ := range gb.Cells {
		slices.Reverse(gb.Cells[i])
		for j, _ := range gb.Cells[i] {
			gb.Cells[i][j].Loc.X = len(gb.Cells[i]) - gb.Cells[i][j].Loc.X - 1
		}
	}
	return gb
}

func (gb *GameBoard) Slice(from Box) *GameBoard {
	from.TL = from.TL.Max(Point{0, 0})
	from.BR = from.BR.Min(gb.Max)
	max := from.BR.Sub(from.TL)
	n := GameBoard{
		Max:   max,
		Empty: gb.Empty,
	}
	for y := 0; y < n.Rows(); y++ {
		n.Cells = append(n.Cells, gb.Cells[from.TL.Y+y][from.TL.X:from.TL.X+n.Cols()])
	}

	return &n
}

func (gb *GameBoard) NeighborSlice(of Bounder) *GameBoard {
	b := of.Bounds()
	return gb.Slice(Box{
		TL: b.TL.Sub(Point{1, 1}),
		BR: b.BR.Add(Point{1, 1}),
	})
}

func (gb *GameBoard) NeighboringCells(of Bounder) []GBCell {
	b := of.Bounds()
	var ret []GBCell
	for _, cell := range gb.NeighborSlice(b).Flat() {
		if !b.Contains(cell.Loc) {
			ret = append(ret, cell)
		}
	}
	return ret
}

func (gb *GameBoard) Flat() []GBCell {
	var ret []GBCell
	for _, r := range gb.Cells {
		ret = append(ret, r...)
	}
	return ret
}

func (gb *GameBoard) Find(val rune) (GBCell, bool) {
	for _, cell := range gb.Flat() {
		if cell.Val == val {
			return cell, true
		}
	}
	return GBCell{}, false
}

func (gb *GameBoard) MustFind(val rune) GBCell {
	for _, cell := range gb.Flat() {
		if cell.Val == val {
			return cell
		}
	}
	panic("Didn't find cell " + string(val))
}

func (gb *GameBoard) FindAll(val rune) []GBCell {
	var ret []GBCell
	for _, cell := range gb.Flat() {
		if cell.Val == val {
			ret = append(ret, cell)
		}
	}
	return ret
}
