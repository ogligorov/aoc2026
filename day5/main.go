package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

func executeCommand(commandWithbrackets string, value int) int {
	command := commandWithbrackets[1 : len(commandWithbrackets)-1]
	if newVal, err := strconv.Atoi(command); err == nil {
		return value*10 + newVal
	} else if command[0] == '*' {
		if rest, err := strconv.Atoi(command[1:]); err == nil {
			return rest * value
		}
	} else if command[0] == '/' {
		if rest, err := strconv.Atoi(command[1:]); err == nil {
			return value / rest
		}
	} else if strings.Contains(command, "->") {
		parts := strings.Split(command, "->")
		lhs := parts[0]
		rhs := parts[1]

		s := strings.ReplaceAll(strconv.Itoa(value), lhs, rhs)
		newVal, err := strconv.Atoi(s)
		if err != nil {
			panic(err)
		}

		return newVal
	} else if command == "oct" {
		n, err := strconv.Atoi(strconv.FormatInt(int64(value), 8))
		if err != nil {
			panic(err)
		}
		return n
	} else if command == "bksp" {
		return value / 10
	}
	return 0
}

// so we start from 0 and we look for all possible combinations?
// that is dfs but it is a lot of combinations

// so if value is 0, it should look only for [numbers]

// but we can just fucking dfs it and greedy search?

func dfs(value int, turn int, commands []string, possibleNumbers map[int]struct{}) {
	if turn > 3 {
		return
	}

	for _, command := range commands {
		newValue := executeCommand(command, value)
		fmt.Println(value, command, newValue)
		possibleNumbers[newValue] = struct{}{}
		dfs(newValue, turn+1, commands, possibleNumbers)
	}
}

func dfs2(value int, commands []string, possibleNumbers map[int]struct{}) {
	if value > 9999 {
		return
	}

	for _, command := range commands {
		newValue := executeCommand(command, value)
		if newValue > 9999 {
			newValue = value
		}

		fmt.Println(value, command, newValue)
		if _, ok := possibleNumbers[newValue]; ok == true {
			continue
		}
		possibleNumbers[newValue] = struct{}{}
		dfs2(newValue, commands, possibleNumbers)
	}
}

func solvePartOne(commands []string) int {
	value := 0
	possibleNumbers := make(map[int]struct{})
	possibleNumbers[0] = struct{}{}

	dfs(value, 1, commands, possibleNumbers)
	fmt.Println(possibleNumbers)

	sum := 0
	for val := range possibleNumbers {
		sum += val
	}

	return sum
}

func solvePartTwo(commands []string) int {
	value := 0
	possibleNumbers := make(map[int]struct{})
	possibleNumbers[0] = struct{}{}

	dfs2(value, commands, possibleNumbers)
	fmt.Println(possibleNumbers)

	sum := 0
	for val := range possibleNumbers {
		sum += val
	}

	return sum
}

func main() {
	input, err := os.ReadFile("day5/input.txt")
	if err != nil {
		panic(err)
	}

	commands := strings.Fields(string(input))
	resOne := solvePartTwo(commands)

	fmt.Println(resOne)
}
