package main

import (
	"bufio"
	"container/list"
	"fmt"
	"os"
	"strconv"
	"strings"

	str "github.com/jmccarv/adventofcode/util/strutil"
)

type stone struct {
	val int
	str string
}

func main() {
	line := list.New()

	s := bufio.NewScanner(os.Stdin)
	s.Scan()
	for _, num := range strings.Fields(s.Text()) {
		rock := fromString(num)
		line.PushBack(rock)
	}

	//dump(0, line)
	for range 25 {
		blink(line)
		//dump(i+1, line)
	}
	fmt.Println("Part1", count(line))

	/* nope, not going to work
	for i := range 75 - 25 {
		blink(line)
		fmt.Println(i, count(line))
	}
	fmt.Println("Part2", count(line))
	*/
}

func count(line *list.List) (ret int) {
	for node := line.Front(); node != nil; node = node.Next() {
		ret++
	}
	return
}

func fromString(s string) stone {
	return stone{str.Atoi(s), s}
}

func fromNum(n int) stone {
	return stone{n, strconv.Itoa(n)}
}

func blink(line *list.List) {
	node := line.Front()
	for node != nil {
		next := node.Next()
		s := node.Value.(stone)

		if s.val == 0 {
			node.Value = fromString("1")
		} else if len(s.str)%2 == 0 {
			l := string(s.str[0 : len(s.str)/2])
			r := string(s.str[len(s.str)/2:])
			node.Value = fromNum(str.Atoi(r)) // fromNum to remove any leading zeros
			line.InsertBefore(fromNum(str.Atoi(l)), node)
		} else {
			node.Value = fromNum(s.val * 2024)
		}

		node = next
	}
}

func dump(i int, line *list.List) {
	fmt.Print(i, ":")
	for node := line.Front(); node != nil; node = node.Next() {
		fmt.Printf(" %v", node.Value.(stone))
	}
	fmt.Println()
}
