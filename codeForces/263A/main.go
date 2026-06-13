package main

import (
	"bufio"
	"fmt"
	"os"
)

func find(maxtrix [5][5]int) (int, int) {
	for i := range maxtrix {
		for j := range maxtrix[i] {
			if maxtrix[i][j] == 1 {
				return i, j
			}
		}
	}
	return 0, 0
}

func abs(a int) int {
	if a < 0 {
		return -a
	}
	return a
}

func main() {
	
	reader := bufio.NewReader(os.Stdin)
	writer := bufio.NewWriter(os.Stdout)
	defer writer.Flush()

	var example [5][5]int

	for i := 0; i < 5; i++ {
		for j := 0; j < 5; j++ {
			fmt.Fscan(reader, &example[i][j])
		}
	}
	i, j := find(example)

	disX := abs(j - 2)
	disY := abs(i - 2)
	fmt.Fprintln(writer, disX + disY)

}