package main

import (
	"bufio"
	"fmt"
	"os"
	"slices"
)

func call(friends []int, n int) int {
	slices.SortFunc(friends, func(a, b int) int {
		return a - b
	})
	mid := n / 2
	val := friends[mid]

	friendsLeft, friendsRight := 0, 0

	for i := 0; i <= mid; i++ {
		if friends[i] != val {
			friendsLeft++
		}
		if friends[n-1-i] != val {
			friendsRight++
		}
	}
	return max(friendsLeft, friendsRight)
}

func solve(reader *bufio.Reader, writer *bufio.Writer) {
	var n int
	fmt.Fscan(reader, &n)

	friends := make([]int, n)
	for i := 0; i < n; i++ {
		fmt.Fscan(reader, &friends[i])
	}

	result := call(friends, n)
	fmt.Fprintln(writer, result)
}

func main() {

	reader := bufio.NewReader(os.Stdin)
	writer := bufio.NewWriter(os.Stdout)
	defer writer.Flush()

	var t int
	fmt.Fscan(reader, &t)

	for i := 0; i < t; i++ {
		solve(reader, writer)
	}
}
