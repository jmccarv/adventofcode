package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	var p1 int

	// [page] is a map of other pages that it must be printed before
	before := map[int]map[int]bool{}
	// [page] is a map of other pages that it must be printed after
	after := map[int]map[int]bool{}
	var invalid [][]int

	s := bufio.NewScanner(os.Stdin)
	for s.Scan() {
		line := s.Text()
		if line == "" {
			break
		}
		nums := strings.Split(line, "|")

		k := atoi(nums[0])
		v := atoi(nums[1])
		if _, ok := before[k]; !ok {
			before[k] = make(map[int]bool)
		}
		before[k][v] = true

		if _, ok := after[v]; !ok {
			after[v] = make(map[int]bool)
		}
		after[v][k] = true
	}

	for s.Scan() {
		var nums []int
		for _, num := range strings.Split(s.Text(), ",") {
			nums = append(nums, atoi(num))
		}
		if check_order(before, nums) {
			p1 += nums[len(nums)/2]
		} else {
			invalid = append(invalid, nums)
		}
	}
	fmt.Println("Part1", p1)
	fmt.Println("Part2", part2(after, invalid))
}

func part2(after map[int]map[int]bool, pageList [][]int) int {
	var p2 int

	for _, pages := range pageList {
		again := true
		printed := map[int]bool{}
		var order []int

		have := map[int]bool{}
		for _, p := range pages {
			have[p] = true
		}

		okToPrint := func(p int) bool {
			for ap := range after[p] {
				if have[ap] && !printed[ap] {
					return false
				}
			}
			return true
		}

		for again {
			again = false

			for _, p := range pages {
				if okToPrint(p) {
					printed[p] = true
					order = append(order, p)
					pages = removePage(pages, p)
					again = true
					break
				}
			}
		}

		if len(pages) == 0 {
			p2 += order[len(order)/2]
		}
	}
	return p2
}

func removePage(pages []int, page int) []int {
	ret := make([]int, 0, len(pages)-1)
	for _, p := range pages {
		if p != page {
			ret = append(ret, p)
		}
	}
	return ret
}

func check_order(before map[int]map[int]bool, pages []int) bool {
	seen := map[int]bool{}

	for _, p := range pages {
		if o, ok := before[p]; ok {
			// verify none of the numbers in o are ones we've already seen
			for s := range seen {
				if o[s] {
					return false
				}
			}
		}
		seen[p] = true
	}
	return true
}

func atoi(s string) int {
	n, err := strconv.Atoi(s)
	if err != nil {
		panic(err)
	}
	return n
}
