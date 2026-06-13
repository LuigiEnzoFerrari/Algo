package main

import (
	"bufio"
	"fmt"
	"os"
)


func main() {
	reader := bufio.NewReader(os.Stdin)
	writer := bufio.NewWriter(os.Stdout)

	defer writer.Flush()

	var n int

	fmt.Fscan(reader, &n)

	for lines := 0; lines < n; lines++ {
		nums := make([]int, 7)
		max, index := -68, 0
		for i := 1; i <= 7; i++ {
			fmt.Fscan(reader, &nums[i - 1])
			if nums[i - 1] > max {
				max = nums[i - 1]
				index = i - 1
			}
		}

		sum := 0
		for i := 0; i < 7; i++ {
			if i != index {
				sum -= nums[i]
			} else {
				sum += nums[i]
			}
		}
		fmt.Fprintln(writer, sum)
	}
}
