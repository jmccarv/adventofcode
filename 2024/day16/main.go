package main

import (
	"fmt"
	"os"

	s2d "github.com/jmccarv/adventofcode/util/simple2d"
	"github.com/yourbasic/graph"
)

var directions = [4]s2d.Direction{
	s2d.NewDirection(1, 0),
	s2d.NewDirection(0, -1),
	s2d.NewDirection(0, 1),
	s2d.NewDirection(-1, 0),
}

var didx = map[s2d.Direction]int{
	s2d.NewDirection(1, 0):  0,
	s2d.NewDirection(0, -1): 1,
	s2d.NewDirection(0, 1):  2,
	s2d.NewDirection(-1, 0): 3,
}

func nodeID(gb *s2d.GameBoard, cell s2d.GBCell, dir s2d.Direction) int {
	return gb.CellID(cell)*4 + didx[dir]
}

func cellForNode(gb *s2d.GameBoard, nodeID int) s2d.GBCell {
	return gb.CellWithID(nodeID / 4)
}

func main() {
	gb := s2d.ReadGameBoard(os.Stdin, '.')

	//var nodeID int
	// four nodes per cell, gb.CellID() * 4 + didx
	// where didx is an index into directions

	var nodes []s2d.GBCell
	nodeMap := map[s2d.GBCell]bool{}

	for _, c := range gb.Flat() {
		if c.Val == '#' {
			continue
		}

		lr := []s2d.Direction{s2d.NewDirection(-1, 0), s2d.NewDirection(1, 0)}
		for _, ud := range []s2d.Direction{s2d.NewDirection(0, -1), s2d.NewDirection(0, 1)} {
			if gb.Cell(c.Loc.Add(ud)).Val != '.' {
				continue
			}

			if gb.Cell(c.Loc.Add(lr[0])).Val == '.' || gb.Cell(c.Loc.Add(lr[1])).Val == '.' {
				nodes = append(nodes, c)
				nodeMap[c] = true
				break
			}
		}
	}
	fmt.Println(gb)

	order := gb.Rows() * gb.Cols() * 4
	g := graph.New(order)
	look := func(from s2d.GBCell, dir s2d.Direction) {
		for c := gb.Cell(from.Loc.Add(dir)); c.Val != '#'; c = gb.Cell(c.Loc.Add(dir)) {
			if nodeMap[c] {
				dist := c.Loc.Sub(from.Loc)
				d := int64(dist.X)
				if d == 0 {
					d = int64(dist.Y)
				}
				g.AddBothCost(nodeID(gb, from, dir), nodeID(gb, c, dir.Rotate(180)), d)
				return
			}
		}
	}
	for _, c := range nodes {
		g.AddBothCost(nodeID(gb, c, s2d.NewDirection(1, 0)), nodeID(gb, c, s2d.NewDirection(-1, 0)), 0)
		g.AddBothCost(nodeID(gb, c, s2d.NewDirection(0, 1)), nodeID(gb, c, s2d.NewDirection(0, -1)), 0)

		g.AddBothCost(nodeID(gb, c, s2d.NewDirection(1, 0)), nodeID(gb, c, s2d.NewDirection(0, 1)), 1000)
		g.AddBothCost(nodeID(gb, c, s2d.NewDirection(1, 0)), nodeID(gb, c, s2d.NewDirection(0, -1)), 1000)
		g.AddBothCost(nodeID(gb, c, s2d.NewDirection(-1, 0)), nodeID(gb, c, s2d.NewDirection(0, 1)), 1000)
		g.AddBothCost(nodeID(gb, c, s2d.NewDirection(-1, 0)), nodeID(gb, c, s2d.NewDirection(0, -1)), 1000)

		look(c, s2d.NewDirection(1, 0))
		look(c, s2d.NewDirection(0, 1))
	}

	start := gb.CellID(gb.MustFind('S')) * 4
	exit := gb.CellID(gb.MustFind('E')) * 4

	fmt.Println(gb)
	for r := range 4 {
		path, dist := graph.ShortestPath(g, start, exit+r)
		fmt.Println(len(path), dist)
		/*
			for _, nid := range path {
				fmt.Printf("%s %d -> ", cellForNode(gb, nid).Dump(), nid%4)
			}
			fmt.Println()
		*/
	}

	/*
		fmt.Println(graph.ShortestPath(g, start, exit))
		fmt.Println(graph.ShortestPath(g, start, exit+1))
		fmt.Println(graph.ShortestPath(g, start, exit+2))
		fmt.Println(graph.ShortestPath(g, start, exit+3))
	*/

	//fmt.Println(start, exit)
}
