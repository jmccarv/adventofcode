package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	m "github.com/jmccarv/adventofcode/util/math"
	str "github.com/jmccarv/adventofcode/util/strutil"
)

func main() {
	//ops := []string{"*", "+"}
	var p1 int
	s := bufio.NewScanner(os.Stdin)
	for s.Scan() {
		lr := strings.Split(s.Text(), ":")
		val := str.Atoi(lr[0])
		if part1(val, lr[1]) {
			p1 += val
		}
		/*
			if part2(val, lr[1]) {
				p2 += val
			}
		*/
	}
	fmt.Println("Part1", p1)
}

// too low
// 6194825861978
// 6231007345478 - correct

func eval(val int, ops int, nums []int) int {
	ans := nums[0]
	for n := 1; n < len(nums) && ans <= val; n++ {
		op := ops & 1
		ops >>= 1
		switch op {
		case 0:
			ans *= nums[n]
		case 1:
			ans += nums[n]
		}
	}
	return ans
}

func part1(val int, numList string) bool {
	var nums []int
	for _, s := range strings.Fields(numList) {
		nums = append(nums, str.Atoi(s))
	}
	ops := m.Pow(2, len(nums)-1)
	fmt.Println(val, nums, len(nums)-1, ops)

	for i := 0; i < ops; i++ {
		if eval(val, i, nums) == val {
			return true
		}
	}
	return false
}

/*
func part2(val int, numList string) bool {
	return false
}
*/
