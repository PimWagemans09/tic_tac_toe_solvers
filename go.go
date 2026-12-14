// disclaimer: I am not experienced at all with Go, this is the first time I am writing Go code.

package main

import (
	"fmt"
	"time"
)

const (
	boardSize  = 9
	timesToRun = 1000
)

const (
	none Symbol = iota
	cross
	circle
)

type Symbol uint8

type Choice struct {
	score int8
	move  uint8
}

func flipSymbol(symbol Symbol) Symbol {
	if symbol == cross {
		return circle
	}
	return cross
}

func getWinner(board *[boardSize]Symbol) Symbol {
	for i := 0; i < 3; i++ {
		i3 := i * 3
		if board[i3] == board[i3+1] &&
			board[i3] == board[i3+2] &&
			board[i3] != none {
			return board[i3]
		}
		if board[i] == board[i+3] &&
			board[i] == board[i+6] &&
			board[i] != none {
			return board[i]
		}
	}

	if board[0] == board[4] &&
		board[0] == board[8] &&
		board[0] != none {
		return board[0]
	}
	if board[2] == board[4] &&
		board[2] == board[6] &&
		board[2] != none {
		return board[2]
	}

	return none
}

func calcScore(board *[boardSize]Symbol, playingAs Symbol, depth uint8) int8 {
	winner := getWinner(board)
	if winner == none {
		return 0
	}
	if winner == playingAs {
		return int8(10) - int8(depth)
	}
	return int8(depth) - int8(10)
}

func minimax(board *[boardSize]Symbol, currentPlayer, playingAs Symbol, depth uint8, choice *Choice) int8 {
	if getWinner(board) != none {
		return calcScore(board, playingAs, depth)
	}

	usingMax := currentPlayer == playingAs
	result := int8(127)
	if usingMax {
		result = int8(-128)
	}

	draw := true

	for i := 0; i < boardSize; i++ {
		if board[i] == none {
			draw = false
			board[i] = currentPlayer
			score := minimax(board, flipSymbol(currentPlayer), playingAs, depth+1, nil)
			board[i] = none

			if usingMax {
				if score > result {
					result = score
					if depth == 0 && choice != nil {
						choice.score = score
						choice.move = uint8(i)
					}
				}
			} else if score < result {
				result = score
			}
		}
	}

	if draw {
		return 0
	}
	return result
}

func findBestMove(board *[boardSize]Symbol, currentPlayer, playingAs Symbol) uint8 {
	choice := Choice{score: -128, move: 255}
	minimax(board, currentPlayer, playingAs, 0, &choice)
	return choice.move
}

func main() {
	var board [boardSize]Symbol
	board[0] = circle

	currentPlayer := cross
	playingAs := cross
	move := uint8(255)

	start := time.Now()
	for i := 0; i < timesToRun; i++ {
		move = findBestMove(&board, currentPlayer, playingAs)
		//fmt.Printf("Best move for %v is %d\n", currentPlayer, move)
	}
	elapsed := time.Since(start)

	fmt.Printf("minimax took %fs (%d searches) %fs per search on average.\n",
		elapsed.Seconds(), timesToRun, elapsed.Seconds()/timesToRun)

	_ = move
}
