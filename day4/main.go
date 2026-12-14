package main

import (
	"fmt"
	"os"
	"strings"
)

/**
rgbrgbrgbr
?rv
o??v???y
??bg?v??
??b?????
???

rgbrgbrgbr -> len=10
for each el, check on what positions we can see it? r=[0,3,6,9], g=[1,4,7], b=[2,5,8]


?rv -> len=3, r=[1], v=[2], ?=[0]

o??v???y => len=8, o=[0], v=[3] y=[7] ?=[1,2,4,5,6] -> solution here is something like "ovyvo"

??bg?v?? => len=8, ?=[0,1,4,6,7] b=[2], g[=3], v=[5]

??b????? => len=8, ?=[0,1,3,4,5,6,7] b=[2]
??? => len=3, ?=[0,1,2]

it should be some search?

where we start from first el and then try to make a graph?


r->g, g->b, b->r and then we count the number of elements in the graph that form a loop?

what about ?rv -> ? is anything
? -> r, r->v so we create all combinations and see that v->r->v is the least elements

o??v???y
o -> all, all -> all, all ->v, v -> all, all->all, all->all, all -> y

and we will see that there is a variant ovyvo solves this thing, so we dont evne care for loops but we care for elements that take part in the solution

check for <=1 element different, return 1
*/

func countInLine(line string) int {
	for k := 1; k < len(line); k++ {
		// fmt.Println(k)
		found := true
		for p := 0; p < k; p++ {
			elToCheck := line[p]
			for i := p + k; i < len(line); i += k {
				// if it is ? then it needs to take the val of the first seen element
				if elToCheck == '?' && line[i] != '?' {
					elToCheck = line[i]
				}
				if elToCheck != '?' && line[i] != '?' && elToCheck != line[i] {
					found = false
					break
				}
			}
		}
		if found == true {
			return k
		}
	}

	return len(line)
}

func findBarcodes(lines []string) int {
	// instruction of len K
	// barcode on pos i, we check if it is the same to i mod k and so on
	// 0, 2K, 4K, ... are same
	result := 0
	for _, line := range lines {
		lineCount := countInLine(line)
		fmt.Printf("Line: %s with count %d\n", line, lineCount)
		result += lineCount
	}
	return result
}

func findBarcodesPart2(line string) int {
	return countInLine(line)
}

func main() {
	data, err := os.ReadFile("day4/input.txt")

	if err != nil {
		panic(err)
	}

	lines := strings.Split(string(data), "\n")
	// result := findBarcodes(lines)
	result2 := findBarcodesPart2(strings.Join(lines, ""))
	// fmt.Println(result)
	fmt.Println(result2)
}
