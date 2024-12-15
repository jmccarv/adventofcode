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
	var p1, p2 int
	s := bufio.NewScanner(os.Stdin)
	for s.Scan() {
		a := parse(s.Text())
		s.Scan()
		b := parse(s.Text())
		s.Scan()
		prize := parse(s.Text())
		s.Scan()

		//fmt.Println(a, b, prize)
		p1 += find(a, b, prize)
		p2 += find(a, b, prize.Add(s2d.Point{10000000000000, 10000000000000}))
	}
	fmt.Println("Part1", p1)
	fmt.Println("Part2", p2)
}

func parse(text string) s2d.Point {
	vals := strings.Split(strings.Split(text, ":")[1], ",")
	return s2d.Point{str.Atoi(vals[0][3:]), str.Atoi(vals[1][3:])}
}

func find(a, b, prize s2d.Point) int {
	/* solve the equations:
	 * A(a.X) + B(b.X) = prize.X
	 * A(a.Y) + B(b.Y) = prize.Y
	 *
	 * We'll use the elimination method; subtract these two equations
	 * to elimate the B terms
	 * b.Y*(A(a.X) + B(b.X)) = b.Y * prize.X
	 * b.X*(A(a.Y) + B(b.Y)) = b.X * prize.Y
	 *
	 * b.Y*A(a.X) + b.Y*(B(b.X)) = b.Y*prize.X
	 * b.X*A(a.Y) + B.X*(B(b.Y)) = b.X*prize.Y
	 *
	 * and get this equation:
	 * (b.Y*A(a.X))-(b.X*A(a.Y)) = b.Y*prize.X - b.X*prize.Y
	 * equals
	 * A(b.Y*a.X)-A(b.X*a.Y) = b.Y*prize.X - b.X*prize.Y
	 *
	 * so to get A:
	 * A(b.Y*a.X-b.X*a.Y) = b.Y*prize.X - b.X*prize.Y
	 * A = (b.Y*prize.X - b.X*prize.Y) / (b.Y*a.X - b.X*a.Y)
	 *
	 * Then to get B, we solve one of the two initial equations,
	 * we'll choose the prize.x equation:
	 *
	 * B(b.X) = prize.X - A(a.X)
	 * B = (prize.X - A(a.X)) / b.X
	 */

	A := b.Y*prize.X - b.X*prize.Y
	if A%(b.Y*a.X-b.X*a.Y) != 0 {
		return 0
	}
	A /= b.Y*a.X - b.X*a.Y

	B := prize.X - A*a.X
	if B%b.X != 0 {
		return 0
	}
	B /= b.X

	//fmt.Println("A", A, "B", B)
	return B + A*3
}

func past(p1, p2 s2d.Point) bool {
	return p1.X > p2.X || p1.Y > p2.Y
}
