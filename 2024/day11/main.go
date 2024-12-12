package main

import (
	"bufio"
	"fmt"
	"strconv"

	//"container/list"

	"os"
	"slices"
	"strings"

	m "github.com/jmccarv/adventofcode/util/math"
	str "github.com/jmccarv/adventofcode/util/strutil"
)

type stoneState struct {
	num    int
	copies int
}

func main() {
	var stones []*stoneState

	s := bufio.NewScanner(os.Stdin)
	s.Scan()
	for _, num := range strings.Fields(s.Text()) {
		stones = append(stones, &stoneState{str.Atoi(num), 1})
	}

	for range 25 {
		stones = blink(stones)
		stones = compact(stones)
	}
	fmt.Println("Part1", count(stones))

	for range 75 - 25 {
		stones = blink(stones)
		stones = compact(stones)
	}
	fmt.Println("Part2", count(stones))
}

func count(stones []*stoneState) int {
	ret := 0
	for _, s := range stones {
		ret += s.copies
	}
	return ret
}

func compact(stones []*stoneState) []*stoneState {
	slices.SortFunc(stones, func(a, b *stoneState) int {
		return m.Cmp(a.num, b.num)
	})

	i := 0
	for j := 1; j < len(stones); j++ {
		if stones[j].num == stones[i].num {
			stones[i].copies += stones[j].copies
		} else {
			i++
			if i != j {
				stones[i] = stones[j]
			}
		}
	}
	//fmt.Printf("compact: %d -> %d\n", len(stones), len(stones[:i+1]))

	return stones[:i+1]
}

func blink(stones []*stoneState) []*stoneState {
	for _, stone := range stones {
		s := strconv.Itoa(stone.num)
		if stone.num == 0 {
			stone.num = 1
		} else if len(s)%2 == 0 {
			stone.num = str.Atoi(s[len(s)/2:])
			stones = append(stones, &stoneState{str.Atoi(s[:len(s)/2]), stone.copies})
		} else {
			stone.num *= 2024
		}
	}
	return stones
}

func dump(stones []*stoneState) {
	for _, stone := range stones {
		fmt.Printf("%v ", *stone)
	}
	fmt.Println()
}
