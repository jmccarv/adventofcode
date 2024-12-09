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
	var p1, p2 int
	s := bufio.NewScanner(os.Stdin)
	for s.Scan() {
		lr := strings.Split(s.Text(), ":")
		val := str.Atoi(lr[0])
		if part1(val, lr[1]) {
			p1 += val
			p2 += val
		} else if part2(val, lr[1]) {
			p2 += val
		}
	}
	fmt.Println("Part1", p1)
	fmt.Println("Part2", p2)
}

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

	for i := 0; i < ops; i++ {
		if eval(val, i, nums) == val {
			return true
		}
	}
	return false
}

func p2eval(val int, ops int, nums []int) int {
	ans := nums[0]
	orig := ops
	for n := 1; n < len(nums) && ans <= val; n++ {
		op := ops & 0x03
		ops >>= 2
		switch op {
		case 0:
			ans *= nums[n]
		case 1:
			ans += nums[n]
		case 2:
			ans = str.Atoi(fmt.Sprintf("%d%d", ans, nums[n]))
		case 3:
			fmt.Printf("%d %v %d ops=%b cur=%b\n", val, nums, n, orig, op)
			panic("Invalid operation")
		}
	}
	return ans
}

func p2expr(ops int, nums []int) string {
	opstr := []string{"*", "+", "||", "?"}
	ret := fmt.Sprintf("%d", nums[0])
	for n := 1; n < len(nums); n++ {
		op := ops & 0x03
		ops >>= 2
		ret += fmt.Sprintf(" %s %d", opstr[op], nums[n])
	}
	return ret
}

func part2(val int, numList string) bool {
	var nums []int
	for _, s := range strings.Fields(numList) {
		nums = append(nums, str.Atoi(s))
	}
	ops := m.Pow(4, len(nums)-1)

next:
	for i := 0; i < ops; i++ {
		x := i
		for _ = range len(nums) - 1 {
			if x&0x03 == 3 {
				continue next
			}
			x >>= 2
		}
		if p2eval(val, i, nums) == val {
			//fmt.Println(val, p2expr(i, nums))
			return true
		}
	}
	return false
}
