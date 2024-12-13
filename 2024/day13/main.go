package main

import (
	"bufio"
	"fmt"

	"os"
	"strings"

	s2d "github.com/jmccarv/adventofcode/util/simple2d"
	str "github.com/jmccarv/adventofcode/util/strutil"
)

func main() {
	var p1 int
	s := bufio.NewScanner(os.Stdin)
	for s.Scan() {
		a := parse(s.Text())
		s.Scan()
		b := parse(s.Text())
		s.Scan()
		prize := parse(s.Text())
		s.Scan()

		p1 += part1(a, b, prize)
		//p2 += part1(a, b, prize.Add(s2d.Point{10000000000000, 10000000000000}))
	}
	fmt.Println("Part1", p1)
	//fmt.Println("Part2", p2)
}

func parse(text string) s2d.Point {
	vals := strings.Split(strings.Split(text, ":")[1], ",")
	return s2d.Point{str.Atoi(vals[0][3:]), str.Atoi(vals[1][3:])}
}

func part1(a, b, prize s2d.Point) int {
	//var moves [2]int  // [0]==a [1]==b
	var limits [2]int

	limits[0] = findLimit(a, prize)
	limits[1] = findLimit(b, prize)

	// reachable?
	l := a.Scale(limits[0]).Add(b.Scale(limits[1]))
	if l.X < prize.X || l.Y < prize.Y {
		return 0
	}

	for i := limits[1]; i >= 0; i-- {
		remain := prize.Sub(b.Scale(i))
		if remain.X < a.X || remain.Y < a.Y {
			continue
		}
		m := remain.Mod(a)
		if m.X == 0 && m.Y == 0 {
			aCount := remain.Div(a)
			if aCount.X == aCount.Y && aCount.X <= limits[0] {
				fmt.Println(a, b, prize, aCount.X, i)
				return aCount.X*3 + i
			}
		}
	}

	return 0
}

func past(p1, p2 s2d.Point) bool {
	return p1.X > p2.X || p1.Y > p2.Y
}

func findLimit(button, prize s2d.Point) int {
	i := 101
	for ; i >= 0 && past(button.Scale(i), prize); i-- {
	}
	return i
}
