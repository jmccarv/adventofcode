package simple2d

import (
	"bufio"
	"fmt"
	"io"
	"slices"
)

type GBCell struct {
	Loc Point
	Val rune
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

// game boards are expected to be square
type GameBoard struct {
	Max   Point
	Empty rune
	Cells [][]GBCell
}

func ReadGameBoard(r io.Reader, empty rune) *GameBoard {
	gb := GameBoard{Empty: empty}
	s := bufio.NewScanner(r)
	y, x := 0, 0
	for s.Scan() {
		x = 0
		var cells []GBCell
		for _, r := range s.Text() {
			cells = append(cells, GBCell{Loc: Point{x, y}, Val: r})
			x++
		}
		gb.Cells = append(gb.Cells, cells)
		y++
	}
	gb.Max = Point{x - 1, y - 1}
	return &gb
}

func (gb *GameBoard) Rows() int {
	return gb.Max.Y + 1
}

func (gb *GameBoard) Cols() int {
	return gb.Max.X + 1
}

func (gb *GameBoard) Bounds() Box {
	return Box{TL: Point{0, 0}, BR: gb.Max}
}

func (gb *GameBoard) String() string {
	ret := fmt.Sprintf("Rows: %d Cols: %d Max: %+v Empty '%v'\n", gb.Rows(), gb.Cols(), gb.Max, gb.Empty)
	for _, r := range gb.Cells {
		if ret != "" {
			ret += "\n"
		}
		for _, c := range r {
			ret += c.String()
		}
	}
	return ret
}

func (gb *GameBoard) Dump() string {
	ret := fmt.Sprintf("Rows: %d Cols: %d Max: %+v Empty '%v'\n", gb.Rows(), gb.Cols(), gb.Max, gb.Empty)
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
