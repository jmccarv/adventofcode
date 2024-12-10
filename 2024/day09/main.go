package main

import (
	"bufio"
	"container/list"
	"fmt"
	"os"

	m "github.com/jmccarv/adventofcode/util/math"
	str "github.com/jmccarv/adventofcode/util/strutil"
)

type blockType int

const (
	freeBlock blockType = iota
	fileBlock
)

type diskElement struct {
	typ  blockType
	id   int
	size int
}

func main() {
	p1Map := list.New()
	p2Map := list.New()

	s := bufio.NewScanner(os.Stdin)
	for s.Scan() {
		id := 0
		for i := 0; i < len(s.Text()); i += 2 {
			p1Map.PushBack(&diskElement{fileBlock, id, str.Atoi(s.Text()[i : i+1])})
			p2Map.PushBack(&diskElement{fileBlock, id, str.Atoi(s.Text()[i : i+1])})
			if i < len(s.Text())-1 {
				p1Map.PushBack(&diskElement{freeBlock, -id, str.Atoi(s.Text()[i+1 : i+2])})
				p2Map.PushBack(&diskElement{freeBlock, -id, str.Atoi(s.Text()[i+1 : i+2])})
			}
			id++
		}
	}

	fmt.Println("Part1", part1(p1Map))
	fmt.Println("Part2", part2(p2Map))
}

func part1(diskMap *list.List) int {
	remainNode := diskMap.Back()
	freeNode := findFreeSpace(diskMap.Front(), 1)
	remain := remainNode.Value.(*diskElement)
	free := freeNode.Value.(*diskElement)
	for remain.size > 0 && free.size > 0 {

		moveAmt := m.Min(remain.size, free.size)
		moved := *remain
		moved.size = moveAmt
		remain.size -= moveAmt
		free.size -= moveAmt
		diskMap.InsertBefore(&moved, freeNode)

		if free.size == 0 {
			e := freeNode.Next()
			diskMap.Remove(freeNode)

			freeNode = findFreeSpace(e, 1)
			if freeNode == nil {
				break
			}
			free = freeNode.Value.(*diskElement)
		}

		if remain.size == 0 {
			diskMap.Remove(remainNode)
			remainNode = findNextRightFile(diskMap.Back())
			if remainNode == nil {
				break
			}
			remain = remainNode.Value.(*diskElement)
		}
	}
	//dispMap(diskMap)

	return checksum(diskMap)
}

func part2(diskMap *list.List) int {
	var fileNodes []*list.Element
	for fileNode := diskMap.Back(); fileNode != nil; fileNode = fileNode.Prev() {
		if fileNode.Value.(*diskElement).typ == fileBlock {
			fileNodes = append(fileNodes, fileNode)
		}
	}

	for _, fileNode := range fileNodes {
		file := fileNode.Value.(*diskElement)

		// Look for available free space before this element
		//fmt.Printf("file: %#v\n", file)
		free := findFreeSpace(diskMap.Front(), file.size)
		if free == nil || m.Abs(free.Value.(*diskElement).id) >= file.id {
			continue
		}

		//fmt.Printf("free: %#v\n", free.Value.(*diskElement))

		movedFile := *file
		free.Value.(*diskElement).size -= file.size
		file.typ = freeBlock
		file.id = -file.id

		diskMap.InsertBefore(&movedFile, free)
		//dispMap(diskMap)
	}
	//dispMap(diskMap)
	return checksum(diskMap)
}

func checksum(diskMap *list.List) int {
	sum := 0
	pos := 0
	for n := diskMap.Front(); n != nil; n = n.Next() {
		de := n.Value.(*diskElement)
		if de.typ == fileBlock {
			for range de.size {
				//fmt.Printf("%d*%d+", pos, de.id)
				sum += pos * de.id
				pos++
			}
		} else {
			pos += de.size
		}
	}
	//fmt.Println()
	return sum
}

func dispMap(diskMap *list.List) {
	for n := diskMap.Front(); n != nil; n = n.Next() {
		de := n.Value.(*diskElement)
		switch de.typ {
		case freeBlock:
			for range de.size {
				fmt.Print(".")
			}
		case fileBlock:
			for range de.size {
				fmt.Print(de.id)
			}
		}
	}
	fmt.Println()
}

func dumpList(diskMap *list.List) {
	for e := diskMap.Front(); e != nil; e = e.Next() {
		de := e.Value.(*diskElement)
		fmt.Printf("%v ", de)
	}
	fmt.Println()
}

func findFreeSpace(from *list.Element, minSpace int) *list.Element {
	for ; from != nil; from = from.Next() {
		de := from.Value.(*diskElement)
		if de.typ == freeBlock && de.size >= minSpace {
			return from
		}
	}
	return nil
}

func findNextRightFile(from *list.Element) *list.Element {
	for ; from != nil; from = from.Prev() {
		de := from.Value.(*diskElement)
		if de.typ == fileBlock && de.size > 0 {
			return from
		}
	}
	return nil
}
