You are given N cards. Each card consists of a suit and a rank. There are four suits, S (Spades), H (Hearts), D (Diamonds) and C (Clubs), and thirteen ranks, ordered (from the lowest to the highest) 2, 3, 4, 5, 6, 7, 8, 9, 10, J (Jack), Q (Queen), K (King) and A (Ace).
1. Easy: Valid Straight (The "Run" Checker)Problem StatementGiven an array of $N$ cards, determine if it is possible to select exactly 5 cards to form a Straight. A straight is a hand where all 5 cards have consecutive ranks, regardless of their suits.Note: For this problem, an Ace (A) can be counted as the highest rank (above K) OR the lowest rank (below 2, acting as a "1").ExamplesInput: cards = ["3H", "4D", "5S", "6C", "7H", "2D"]Output: true (The cards 3, 4, 5, 6, 7 form a straight).Input: cards = ["AH", "2D", "3S", "4C", "5H"]Output: true (Ace acts as 1 to form A-2-3-4-5).Input: cards = ["JH", "QD", "KS", "AC", "3H"]Output: true (10-J-Q-K-A is valid, but we are missing a 10 here, so false if those are the only cards. Wait, let's look at the input: J, Q, K, A, 3. No 10, so output is false).

2. Medium: Poker Hand Evaluator
Problem Statement
You are given an array of exactly 5 cards. Implement a function to classify the hand into one of the following categories, returning the name of the category as a string. The categories are ranked from highest to lowest:

"Flush": All 5 cards have the same suit.

"Three of a Kind": Three cards have the same rank.

"Pair": Two cards have the same rank.

"High Card": None of the above.

(If a hand meets multiple criteria, return the highest-ranked category. For simplicity, ignore Straights and Full Houses for this exercise).

Examples
Input: cards = ["AH", "KH", "3H", "9H", "2H"]

Output: "Flush"

Input: cards = ["10C", "10D", "10S", "2H", "5D"]

Output: "Three of a Kind"

Input: cards = ["JH", "JD", "2S", "QC", "KH"]

Output: "Pair"

3. Hard: The Card Elimination GameProblem StatementYou are playing a game with a row of $N$ cards laid out from left to right. In each turn, you can remove two adjacent cards if and only if they share either the same suit or the same rank.When two cards are removed, the remaining cards slide together to close the gap (becoming adjacent). Return the minimum number of cards that can remain on the board after making any number of optimal moves.ExamplesInput: cards = ["4H", "4D", "QC", "QS"]Output: 0Explanation: Remove "4H" and "4D" (same rank). The board becomes ["QC", "QS"]. Then remove those two (same rank). 0 cards remain.Input: cards = ["2H", "3D", "2D", "3H"]Output: 0Explanation: You can't remove "2H" and "3D" initially. But you can remove the middle two, "3D" and "2D" (same suit). The board collapses to ["2H", "3H"]. Now they share a suit ("H") and can be removed.Key Tip for Solving TheseWhen coding these solutions, the first step is usually parsing and mapping. Change the string representations into numbers so you can sort and compare them easily:Suits: {'S': 0, 'H': 1, 'D': 2, 'C': 3}Ranks: {'2': 2, '3': 3, ..., '10': 10, 'J': 11, 'Q': 12, 'K': 13, 'A': 14}Would you like to see the optimal Python/Java solution for any of these specific problems?