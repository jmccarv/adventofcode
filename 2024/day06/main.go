package main

import (
	"fmt"
	"os"
	"sync"

	s2d "github.com/jmccarv/adventofcode/util/simple2d"
)

func main() {
	gb := s2d.ReadGameBoard(os.Stdin, '.')
	guard, _ := gb.Find('^')

	fmt.Println("Part 1", part1(gb.Clone(), guard))
	fmt.Println("Part 2", part2(gb, guard))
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

func p2try(g *s2d.GameBoard, guard s2d.GBCell) bool {
	facing := s2d.Direction{s2d.Point{0, -1}}
	visited := map[s2d.Point]map[s2d.Direction]bool{}

	visit := func(loc s2d.Point, facing s2d.Direction) {
		_, ok := visited[loc]
		if !ok {
			visited[loc] = make(map[s2d.Direction]bool)
		}
		visited[loc][facing] = true
		g.SetVal(loc, 'X')
	}

	for {
		visit(guard.Loc, facing)
		next := g.Cell(guard.Loc.Add(facing.Point))
		if !next.Valid() {
			return false
		} else if _, seen := visited[next.Loc][facing]; seen {
			return true
		} else if next.Val == '#' {
			facing = facing.Rotate(90)
		} else {
			guard = next
		}
	}
}

func part2(gb *s2d.GameBoard, start s2d.GBCell) int {
	var p2 int
	var mu sync.Mutex
	var wg sync.WaitGroup

	for _, c := range gb.Flat() {
		if c.Val == '^' || c.Val == '#' {
			continue
		}
		g := gb.Clone()
		g.SetVal(c.Loc, '#')
		wg.Add(1)
		go func() {
			if p2try(g, start) {
				mu.Lock()
				p2++
				mu.Unlock()
			}
			wg.Done()
		}()
	}
	wg.Wait()
	return p2
}
