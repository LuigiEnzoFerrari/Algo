package main

import (
	"fmt"
	"strconv"
)

func isStraight(cards []string) bool {
	dp := make([]int, 14)

	for _, card := range cards {
		rank := card[:len(card)-1]
		switch rank {
		case "J":
			dp[10]++
		case "Q":
			dp[11]++
		case "K":
			dp[12]++
		case "A":
			dp[13]++
			dp[0]++
		default:
			num, _ := strconv.Atoi(rank)
			dp[num-1]++
		}
	}

	sequence := 0
	for i := 0; i <= 13; i++ {
		if dp[i] <= 0 {
			sequence = 0
		} else {
			sequence++
		}
		if sequence >= 5 {
			return true
		}
	}
	return false
}

func main() {
	fmt.Println(isStraight([]string{"3H", "4D", "5S", "6C", "7H", "2D"}))
	fmt.Println(isStraight([]string{"AH", "2D", "3S", "4C", "5H"}))
	fmt.Println(isStraight([]string{"10H", "JS", "QD", "KC", "AS"}))
	fmt.Println(isStraight([]string{"JH", "QD", "KS", "AC", "3H"}))
}
