package main

import (
	"bufio"
	"fmt"
	"os"

	s2d "github.com/jmccarv/adventofcode/util/simple2d"
)

type robot struct {
	pos s2d.Point
	vel s2d.Point
}

type game struct {
	area   s2d.Box
	robots []*robot
}

func main() {
	// for example input
	//g := game{area: s2d.Box{s2d.Point{0, 0}, s2d.Point{10, 6}}}

	// for real input:
	g := game{area: s2d.Box{s2d.Point{0, 0}, s2d.Point{100, 102}}}
	g2 := g

	s := bufio.NewScanner(os.Stdin)
	for s.Scan() {
		r := robot{}
		_, _ = fmt.Sscanf(s.Text(), "p=%d,%d v=%d,%d", &r.pos.X, &r.pos.Y, &r.vel.X, &r.vel.Y)
		g.robots = append(g.robots, &r)

		q := r
		g2.robots = append(g2.robots, &q)
	}

	g.sim(100)
	fmt.Println()
	fmt.Println("Part1", g.calc())
	fmt.Println("Part2", part2(g2))
}

func part2(g game) int {
	// Check for vertical symmetry

	mid := g.area.BR.X / 2
	for i := range 100000 {
		err := 0
		g.sim(1)
		rmap := g.robotMap()
		for _, r := range g.robots {
			if r.pos.X == mid {
				continue
			}
			if _, ok := rmap[r.pos.Mirror(s2d.Point{mid, r.pos.Y})]; !ok {
				err++
			}
		}
		//fmt.Println(err)
		if err < 300 {
			fmt.Print("err ", err, " steps ")
			g.dump(i + 1)
			return i + 1
		}
	}
	return 0
}

func (g game) robotMap() map[s2d.Point]int {
	rmap := map[s2d.Point]int{}
	for _, r := range g.robots {
		rmap[r.pos]++
	}
	return rmap
}

func (g game) calc() int {
	half := g.area.BR.Scale(-2)
	quads := []s2d.Box{
		s2d.BoxFromPoints(g.area.TL, half.Sub(s2d.Point{1, 1})),
		s2d.BoxFromPoints(s2d.Point{half.X + 1, half.Y - 1}, s2d.Point{g.area.BR.X, 0}),
		s2d.BoxFromPoints(s2d.Point{half.X + 1, g.area.BR.Y}, s2d.Point{g.area.BR.X, half.Y + 1}),
		s2d.BoxFromPoints(s2d.Point{0, half.Y + 1}, s2d.Point{half.X - 1, g.area.BR.Y}),
	}

	rmap := g.robotMap()
	ret := 1
	for _, q := range quads {
		nr := 0
		for y := q.TL.Y; y <= q.BR.Y; y++ {
			for x := q.TL.X; x <= q.BR.X; x++ {
				if n := rmap[s2d.Point{x, y}]; n > 0 {
					nr += n
				}
			}
		}
		ret *= nr
	}
	return ret
}

func (g game) sim(steps int) {
	for _, r := range g.robots {
		r.pos = g.mod(r.pos.Add(r.vel.Scale(steps)))
	}
}

func (g game) mod(p s2d.Point) s2d.Point {
	if p.X < 0 {
		x := -p.X
		p.X = g.area.BR.X - ((x - 1) % (g.area.BR.X + 1))
	} else {
		p.X %= g.area.BR.X + 1
	}

	if p.Y < 0 {
		y := -p.Y
		p.Y = g.area.BR.Y - ((y - 1) % (g.area.BR.Y + 1))
	} else {
		p.Y %= g.area.BR.Y + 1
	}

	return p
}

func (g game) dump(step int) {
	rmap := g.robotMap()

	fmt.Println(step, ":")
	for y := 0; y <= g.area.BR.Y; y++ {
		//ignorey := y == g.area.BR.Y/2
		for x := 0; x <= g.area.BR.X; x++ {
			/*
				if ignorey || x == g.area.BR.X/2 {
					fmt.Print(" ")
					continue
				}
			*/
			if c := rmap[s2d.Point{x, y}]; c > 0 {
				fmt.Print(c)
			} else {
				fmt.Print(".")
			}
		}
		fmt.Println()
	}
}
