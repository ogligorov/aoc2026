package main

import (
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
)

type kv struct {
	Key   int
	Value int
}

func main() {
	data, err := os.ReadFile("day1/input.txt")
	if err != nil {
		panic(err)
	}

	mp := make(map[int]int)

	for _, numberString := range strings.Split(string(data), "\n") {
		number, err := strconv.Atoi(numberString)
		if err != nil {
			panic(err)
		}

		mp[number]++
	}

	var ss []kv
	for k, v := range mp {
		ss = append(ss, kv{k, v})
	}

	sort.Slice(ss, func(i, j int) bool {
		return ss[i].Value < ss[j].Value
	})

	res := 1

	for i := range 3 {
		res = res * ss[i].Key
	}

	fmt.Println(res)
}
