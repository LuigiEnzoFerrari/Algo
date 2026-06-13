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
	fmt.Fscanln(reader, &n)

	for i := 0; i < n; i++ {
		var s string
		fmt.Fscanln(reader, &s)
		length := len(s)
		if length > 10 {
			fmt.Fprintf(writer, "%c%d%c\n", s[0], length-2, s[length-1])
		} else {
			fmt.Fprintln(writer, s)
		}
	}
}