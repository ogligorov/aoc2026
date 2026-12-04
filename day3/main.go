package main

import (
	"fmt"
	"os"
	"strings"
)

/**
#...#
.....
.....
.....
#...#


in order to find the squares we want
i,j coordinates?

and then for each star check only on the right and underneath

if there is something with same i (and new j2)?
   if  there is something with same j1 (different i2)
        if there is something with the j2 i2

i1,j1       i1,j2

i2, j1      i2, j2


So few issues, how do we make this shit searchable
two maps, row_map, col_map where we put these elements
for each element search only on right?


and we will have something like

map of maps for quick access


Solution:
1. iterate through the map, if # add it to the map
2. Iterate through the map, here for example we will have

mp[0] = [0, 4, 5 6], iterate through them only on right, so for j we start from j+1 and check if mp[0][j+1] and mp[


row[0] = [0, 2, 4]
row[1] = []
row[2] = [0, 2, 4]
row[3] = []
row[4] = [0, 2, 4]

col[0] = [0, 2, 4]
col[1] = []
col[2] = [0, 2, 4]
col[3] = []
col[4] = [0, 2, 4]

#.#.#
.....
#.#.#
.....
#.#.#

rows map[int, set]
cols map[int, set]

for el in rows:
    we check if there is entry in cols[el, ] -> we check if there is el in rows[colEl] -> we check if there is el in cols[rowsColEl]

gore levo -> dole levo,
dole levo -> dole desno

list of x indicies as [i,j]
for el in row[i]:
    find pos and go right:
        we have newEl, if col[j] has sameEl then we are good

for el in row[i]


row[0] = [0, 4]
row[1] = []
row[2] = [2, 6]
row[3] = []
row[4] = [0, 4]
row[5] = []
row[6] = [2, 6]


col[0] = [0, 4]
col[1] = []
col[2] = [2, 6]
col[3] = []
col[4] = [0, 4]
col[5] = []
col[6] = [2, 6]

#...#..
.......
..#...#
.......
#...#..
.......
..#...#
*/

// func old_sol(data string) {
// 	row_map := make(map[int]map[int]interface{})
// 	col_map := make(map[int]map[int]interface{})

// 	for row, rowValue := range strings.Split(string(data), "\n") {
// 		for col, el := range strings.Split(rowValue, "") {
// 			if el == "#" {
// 				row_map[row][col] = struct{}{}
// 				col_map[col][row] = struct{}{}
// 			}
// 		}
// 	}

// 	for row := range row_map {
// 		for upper_left := range row_map[row] {
// 			columns, ok := col_map[upper_left]
// 			if !ok {
// 				continue
// 			}

// 			_, ok = columns[row]
// 			if !ok {
// 				continue
// 			}

// 			// till now we have verified that up_left exists, down left exists, now we want down right and top right

// 			for col := range columns {
// 				possible_right_down := row_map[col]
// 			}

// 		}
// 	}
// }

type Point struct {
	row int
	col int
}

func solution(data string) int {
	result := 0
	mp := make(map[Point]bool)

	N := len(strings.Split(string(data), "\n"))

	for row, rowValue := range strings.Split(string(data), "\n") {
		for col, el := range strings.Split(rowValue, "") {
			if el == "#" {
				mp[Point{row, col}] = true
			}
		}
	}

	for top_left := range mp {
		for i := top_left.row + 1; i < N; i++ {
			// find bottom left
			_, contains := mp[Point{i, top_left.col}]
			if !contains {
				continue
			}
			diff := i - top_left.row

			// we have the length now check bottom right
			_, contains = mp[Point{top_left.row, top_left.col + diff}]
			if !contains {
				continue
			}

			// and check top right
			_, contains = mp[Point{i, top_left.col + diff}]
			if !contains {
				continue
			}

			result++

		}
	}
	return result
}

/**
#..#..#
.......
.......
#..#..#
.......
.......
#..#..#



0,0     0,3     0,6
3,0     3,3     3,6
6,0     6,3     6,6
*/

/**
..#....
....#..
.#....#
...#...
#....#.
..#....
....#..

0,2     1,4
2,1     3,3


0,2     2,6
4,0     6,4


1,4     2,6
3,3     4,5

*/

/*
.#...
....#
.....
#....
...#.

0,1     1,4
3,0     4,3

*/

func part2(data string) int {
	result := 0
	mp := make(map[Point]bool)

	N := len(strings.Split(string(data), "\n"))

	for row, rowValue := range strings.Split(string(data), "\n") {
		for col, el := range strings.Split(rowValue, "") {
			if el == "#" {
				mp[Point{row, col}] = true
			}
		}
	}
	for top_left := range mp {
		for i := top_left.row + 1; i < N; i++ {
			for j := 0; j <= top_left.col; j++ {
				_, contains := mp[Point{i, j}]
				if !contains {
					continue
				}

				diff_row := i - top_left.row
				diff_col := j - top_left.col

				// C
				_, contains = mp[Point{top_left.row - diff_row, top_left.col + diff_col}]
				if !contains {
					continue
				}

				// D
				_, contains = mp[Point{i - diff_row, j + diff_col}]
				if !contains {
					continue
				}
				result++
			}
		}
	}

	// search left
	return result
}

func main() {
	data, err := os.ReadFile("day3/input.txt")
	if err != nil {
		panic(err)
	}

	fmt.Println(part2(string(data)))
}
