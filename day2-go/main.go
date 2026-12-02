package main

import (
	"fmt"
	"os"
	"slices"
	"strings"
)

func calculateDistance(mp map[rune]int, starting rune, values string) int {
	result := 0
	for _, el := range values {
		diff := mp[el] - mp[starting]
		val := 0
		if diff > 0 {
			val = diff
		} else {
			val = 6 + diff
		}
		fmt.Printf("from %s to %s, diff %d\n", string(starting), string(el), val)
		result = result + val
		starting = el
	}
	return result
}

func getDifference(start, end int) int {
	diff := end - start
	val := 0
	if diff > 0 {
		val = diff
	} else {
		val = 6 + diff
	}

	return val
}

func calculateDistance2(starting string, values string) int {
	mp := map[string]int{
		"r": 0,
		"o": 1,
		"y": 2,
		"g": 3,
		"b": 4,
		"v": 5,
	}
	// rybryb arrange to rrbbyy

	// we need a heuristic function to somehow sort
	// perhaps by difference between starting and value
	// we sort the ones with biggest heuristic, then the ones with smallest since we always start from r?

	// vrvbvg -> rvvvbg

	newValues := strings.Split(values, "")
	slices.SortFunc(newValues, func(a, b string) int {

		diffA := getDifference(mp[starting], mp[a])
		fmt.Printf("Diff A: Comparing %s with %s with diff %d\n", starting, a, diffA)
		diffB := getDifference(mp[starting], mp[b])
		fmt.Printf("Diff B: Comparing %s with %s with diff %d\n", starting, b, diffB)

		return diffB - diffA
	})

	fmt.Println(newValues)

	result := 0
	for _, el := range newValues {
		diff := getDifference(mp[starting], mp[el])
		result = result + diff
		starting = el
	}

	return result
}

func main() {
	// mp := map[rune]int{
	// 	'r': 0,
	// 	'o': 1,
	// 	'y': 2,
	// 	'g': 3,
	// 	'b': 4,
	// 	'v': 5,
	// }

	data, err := os.ReadFile("day2-go/input.txt")
	if err != nil {
		panic(err)
	}

	values := string(data)
	// starting := 'r'

	result := calculateDistance2("r", values)
	// result := calculateDistance(mp, starting, values)
	fmt.Println(result)

	// rr,oo,yy = 6
	// diff = second - first
	// if diff > 0 => diff
	// if diff <= 0 => 6 + diff (or = 5, vg = 4)
	// 3 -5 = -2, 6-2 = 4
}
