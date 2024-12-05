package main

import (
	"bufio"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
)

func main() {
	s := bufio.NewScanner(os.Stdin)
	var p1, p2 int

	for s.Scan() {
		var line []int
		for _, val := range strings.Split(s.Text(), " ") {
			n, _ := strconv.Atoi(val)
			line = append(line, n)
		}
		p1 += check_report(line)
		p2 += part2(line)
	}
	fmt.Printf("part1: %d\n", p1)
	fmt.Printf("part2: %d\n", p2)
}

func check_report(report []int) int {
	var dir int

	for i := 1; i < len(report); i++ {
		delta := report[i] - report[i-1]
		if delta == 0 || abs(delta) > 3 {
			return 0
		}

		d := sign(delta)
		if dir == 0 {
			dir = d
		} else if d != dir {
			return 0
		}
	}
	return 1
}

func part2(report []int) int {
	res := check_report(report)
	for i := 0; i < len(report) && res == 0; i++ {
		var check []int

		if i == 0 {
			check = report[i+1:]
		} else if i == len(report)-1 {
			check = report[:i]
		} else {
			check = slices.Clone(report[:i])
			check = append(check, report[i+1:]...)
		}
		res = check_report(check)
	}
	return res
}

func sign(a int) int {
	if a < 0 {
		return -1
	}
	return 1
}

func abs(a int) int {
	return a * sign(a)
}
