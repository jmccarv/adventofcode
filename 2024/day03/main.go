package main

import (
	"bufio"
	"fmt"
	"os"
	"regexp"
	"strconv"
)

func main() {
	var p1, p2 int
	enabled := true
	re := regexp.MustCompile(`(?:(mul)\((\d{1,3}),(\d{1,3})\))|(?:(do(?:n't)?)\(\))`)

	s := bufio.NewScanner(os.Stdin)
	for s.Scan() {
		line := s.Text()
		for _, exp := range re.FindAllStringSubmatch(line, -1) {
			if exp[1] == "mul" {
				x, _ := strconv.Atoi(exp[2])
				y, _ := strconv.Atoi(exp[3])
				p1 += x * y
				if enabled {
					p2 += x * y
				}
			} else {
				switch exp[4] {
				case "do":
					enabled = true
				case "don't":
					enabled = false
				}
			}
		}
	}
	fmt.Println("Part1", p1)
	fmt.Println("Part2", p2)
}
