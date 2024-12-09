package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"sync"

	m "github.com/jmccarv/adventofcode/util/math"
	str "github.com/jmccarv/adventofcode/util/strutil"
)

// Using bitfields to represent all possible permutations of operations
// Part one uses one bit per operation  (multply or add)
// Part two uses two bits per operation (multiply, add, concatenate)

func main() {
	var p1, p2 int
	s := bufio.NewScanner(os.Stdin)
	var mu sync.Mutex
	var wg sync.WaitGroup
	for s.Scan() {
		wg.Add(1)
		go func(text string) {
			lr := strings.Split(text, ":")
			val := str.Atoi(lr[0])
			var nums []int
			for _, s := range strings.Fields(lr[1]) {
				nums = append(nums, str.Atoi(s))
			}
			if part1(val, nums) {
				mu.Lock()
				p1 += val
				p2 += val
				mu.Unlock()
			} else if part2(val, nums) {
				mu.Lock()
				p2 += val
				mu.Unlock()
			}
			wg.Done()
		}(s.Text())
	}
	wg.Wait()
	fmt.Println("Part1", p1)
	fmt.Println("Part2", p2)
}

func part1(val int, nums []int) bool {
	// two possible operations (add and multiply)
	// We'll use one bit to encode which operation we want to perform.
	// Number of bits needed for all possible permutations is 2^n where n
	// is the number of operations to perform.
	ops := m.Pow(2, len(nums)-1)

	for i := 0; i < ops; i++ {
		if eval(1, val, i, nums) == val {
			return true
		}
	}
	return false
}

func eval(bits, val int, ops int, nums []int) int {
	ans := nums[0]
	orig := ops
	mask := 0x01
	if bits == 2 {
		mask = 0x03
	}
	for n := 1; n < len(nums) && ans <= val; n++ {
		op := ops & mask
		ops >>= bits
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

func part2(val int, nums []int) bool {
	// Part two has three possible operations: add, multiply, concatenate
	// We now need two bits to encode which operation to perform. That means
	// the number of bits needed for all possible permutations is 4^n
	// 4, not 3,  because two bits can encode 4 values.
	ops := m.Pow(4, len(nums)-1)

next:
	for i := 0; i < ops; i++ {
		x := i
		// Throw out any invalid operations.
		// In our case, where both bits are set for any operation
		for _ = range len(nums) - 1 {
			if x&0x03 == 3 {
				continue next
			}
			x >>= 2
		}
		if eval(2, val, i, nums) == val {
			//fmt.Println(val, p2expr(i, nums))
			return true
		}
	}
	return false
}
