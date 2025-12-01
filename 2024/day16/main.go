package main

import (
	"fmt"
	"os"
	"slices"

	"github.com/dominikbraun/graph"
	s2d "github.com/jmccarv/adventofcode/util/simple2d"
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

var dsym = []string{">", "^", "v", "<"}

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
	//fmt.Println(gb)

	g := graph.New(graph.IntHash, graph.Weighted())

	for _, c := range nodes {
		for n := range 4 {
			g.AddVertex(gb.CellID(c)*4 + n)
		}
	}

	look := func(from s2d.GBCell, dir s2d.Direction) {
		for c := gb.Cell(from.Loc.Add(dir)); c.Val != '#'; c = gb.Cell(c.Loc.Add(dir)) {
			if nodeMap[c] {
				dist := c.Loc.Sub(from.Loc)
				d := dist.X
				if d == 0 {
					d = dist.Y
				}
				g.AddEdge(nodeID(gb, from, dir), nodeID(gb, c, dir.Rotate(180)), graph.EdgeWeight(d))
				return
			}
		}
	}
	for _, c := range nodes {
		g.AddEdge(nodeID(gb, c, s2d.NewDirection(1, 0)), nodeID(gb, c, s2d.NewDirection(-1, 0)), graph.EdgeWeight(0))
		g.AddEdge(nodeID(gb, c, s2d.NewDirection(0, 1)), nodeID(gb, c, s2d.NewDirection(0, -1)), graph.EdgeWeight(0))

		g.AddEdge(nodeID(gb, c, s2d.NewDirection(1, 0)), nodeID(gb, c, s2d.NewDirection(0, 1)), graph.EdgeWeight(1000))
		g.AddEdge(nodeID(gb, c, s2d.NewDirection(1, 0)), nodeID(gb, c, s2d.NewDirection(0, -1)), graph.EdgeWeight(1000))
		g.AddEdge(nodeID(gb, c, s2d.NewDirection(-1, 0)), nodeID(gb, c, s2d.NewDirection(0, 1)), graph.EdgeWeight(1000))
		g.AddEdge(nodeID(gb, c, s2d.NewDirection(-1, 0)), nodeID(gb, c, s2d.NewDirection(0, -1)), graph.EdgeWeight(1000))

		look(c, s2d.NewDirection(1, 0))
		look(c, s2d.NewDirection(0, 1))
	}

	start := gb.CellID(gb.MustFind('S')) * 4
	exit := gb.CellID(gb.MustFind('E')) * 4

	path, err := graph.ShortestPath(g, start, exit+3)
	if err != nil {
		panic(err)
	}

	dist := pathDistance(g, path)
	for r := range 3 {
		path, err := graph.ShortestPath(g, start, exit+r)
		if err != nil {
			panic(err)
		}
		dist = min(dist, pathDistance(g, path))
	}

	fmt.Println("Part 1", dist)
	fmt.Println("Part 2", part2(gb, g, dist, start, exit))
}

func pathDistance(g graph.Graph[int, int], path []int) int {
	dist := 0
	for i := 1; i < len(path); i++ {
		e, _ := g.Edge(path[i-1], path[i])
		dist += e.Properties.Weight
	}
	return dist
}

type pathNode struct {
	id   int
	cost int
}

func part2(gb *s2d.GameBoard, g graph.Graph[int, int], targetCost int, start, exit int) int {
	cells := map[int]bool{}

	gmap, err := g.AdjacencyMap()
	if err != nil {
		panic(err)
	}

	visited := map[pathNode]bool{}

	//var dfs func(node, cost int, path []int, visited map[int]bool)
	//dfs = func(node, cost int, path []int, visited map[int]bool) {

	var dfs func(node, cost int, path []int)
	dfs = func(node, cost int, path []int) {
		//fmt.Println("node", node, "cost", cost, visited)

		if visited[pathNode{node, cost}] {
			return
		}
		visited[pathNode{node, cost}] = true
		path = append(path, node)

		if cost == targetCost && node/4 == exit/4 {
			// found a path, mark cells
			for _, nid := range path {
				c := cellForNode(gb, nid)
				fmt.Printf("%d,%d,%s ", c.Loc.X, c.Loc.Y, dsym[nid%4])
				cells[gb.CellID(c)] = true
			}
			fmt.Println()
			return
		}
		if cost >= targetCost || node/4 == exit/4 {
			// this path won't do it
			return
		}

		// check neighbors
		for n, e := range gmap[node] {
			//dfs(n, cost+e.Properties.Weight, slices.Clone(path), maps.Clone(visited))
			dfs(n, cost+e.Properties.Weight, slices.Clone(path))
		}
	}

	//dfs(start, 0, []int{}, make(map[int]bool))
	dfs(start, 0, []int{})

	return len(cells)
}
