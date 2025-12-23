package game

import (
	"math/rand"
	"time"
)

type Bot struct {
	Game  *Game
	Depth int
}

func NewBot(g *Game) *Bot {
	return &Bot{Game: g, Depth: 5} // Depth 5 is reasonable for JS/Go response time
}

// GetMove returns the best column to play
func (b *Bot) GetMove() int {
	// Simulate "thinking" time slightly to feel natural
	time.Sleep(500 * time.Millisecond)

	// Create a copy of board for simulation to avoid race conditions with live game (though we should be safe in goroutine)
	// Actually, Go arrays are value types, so passing them copies them.
	// But Game.Board is a field. We should copy it.
	cop := b.Game.Board

	bestCol, _ := minimax(&cop, b.Depth, -999999, 999999, true)
	return bestCol
}

// minimax returns (bestColumn, score)
// maximizingPlayer is always Bot (Player2) in this context
func minimax(board *[Rows][Cols]int, depth int, alpha, beta int, maximizingPlayer bool) (int, int) {
	// Base cases: Terminal state or depth 0
	winner := checkWinner(board)
	if winner == Player2 { // Bot won
		return -1, 100000 + depth // Prefer faster wins
	}
	if winner == Player1 { // Opponent won
		return -1, -100000 - depth // Prefer slower losses
	}
	if isFull(board) {
		return -1, 0
	}
	if depth == 0 {
		return -1, evaluateBoard(board)
	}

	validMoves := getValidMoves(board)
	// Order moves: Center first helps pruning
	// We can sort validMoves by proximity to center
	// For now simple.

	if maximizingPlayer {
		maxEval := -999999
		bestCol := -1
		// If no moves? Should be caught by isFull
		if len(validMoves) == 0 {
			return -1, 0
		}

		bestCol = validMoves[rand.Intn(len(validMoves))] // fallback random

		for _, col := range validMoves {
			// Make move
			r := getNextRow(board, col)
			board[r][col] = Player2

			_, eval := minimax(board, depth-1, alpha, beta, false)

			// Undo move
			board[r][col] = Empty

			if eval > maxEval {
				maxEval = eval
				bestCol = col
			}
			alpha = max(alpha, eval)
			if beta <= alpha {
				break
			}
		}
		return bestCol, maxEval
	} else {
		minEval := 999999
		bestCol := -1
		if len(validMoves) == 0 {
			return -1, 0
		}

		bestCol = validMoves[rand.Intn(len(validMoves))]

		for _, col := range validMoves {
			// Make move (Opponent)
			r := getNextRow(board, col)
			board[r][col] = Player1

			_, eval := minimax(board, depth-1, alpha, beta, true)

			// Undo move
			board[r][col] = Empty

			if eval < minEval {
				minEval = eval
				bestCol = col
			}
			beta = min(beta, eval)
			if beta <= alpha {
				break
			}
		}
		return bestCol, minEval
	}
}

func evaluateBoard(board *[Rows][Cols]int) int {
	score := 0

	// Center column preference (Priority 3)
	centerCol := Cols / 2
	centerCount := 0
	for r := 0; r < Rows; r++ {
		if board[r][centerCol] == Player2 {
			centerCount++
		}
	}
	score += centerCount * 3

	// Horizontal
	for r := 0; r < Rows; r++ {
		for c := 0; c < Cols-3; c++ {
			score += evaluateWindow(board[r][c], board[r][c+1], board[r][c+2], board[r][c+3])
		}
	}

	// Vertical
	for c := 0; c < Cols; c++ {
		for r := 0; r < Rows-3; r++ {
			score += evaluateWindow(board[r][c], board[r+1][c], board[r+2][c], board[r+3][c])
		}
	}

	// Diagonal /
	for r := 0; r < Rows-3; r++ {
		for c := 0; c < Cols-3; c++ {
			score += evaluateWindow(board[r][c], board[r+1][c+1], board[r+2][c+2], board[r+3][c+3])
		}
	}

	// Diagonal \
	for r := 0; r < Rows-3; r++ {
		for c := 0; c < Cols-3; c++ {
			score += evaluateWindow(board[r+3][c], board[r+2][c+1], board[r+1][c+2], board[r][c+3])
		}
	}

	return score
}

func evaluateWindow(p1, p2, p3, p4 int) int {
	score := 0
	botPiece := Player2
	oppPiece := Player1

	countBot := 0
	countOpp := 0
	countEmpty := 0

	pieces := []int{p1, p2, p3, p4}
	for _, p := range pieces {
		if p == botPiece {
			countBot++
		}
		if p == oppPiece {
			countOpp++
		}
		if p == Empty {
			countEmpty++
		}
	}

	// 4 in a row handled by terminal check, but good to have here for depth 0
	if countBot == 4 {
		score += 100
	}
	if countBot == 3 && countEmpty == 1 {
		score += 5
	}
	if countBot == 2 && countEmpty == 2 {
		score += 2
	}

	if countOpp == 3 && countEmpty == 1 {
		score -= 4
	} // Block opponent (Priority 2)

	return score
}

func getValidMoves(board *[Rows][Cols]int) []int {
	moves := []int{}
	// Order: Center out for better pruning
	// 3, 2, 4, 1, 5, 0, 6
	order := []int{3, 2, 4, 1, 5, 0, 6}
	for _, c := range order {
		if board[0][c] == Empty {
			moves = append(moves, c)
		}
	}
	return moves
}

func checkWinner(board *[Rows][Cols]int) int {
	// Re-implement check win for independent board state
	// Horizontal
	for r := 0; r < Rows; r++ {
		for c := 0; c < Cols-3; c++ {
			if board[r][c] != Empty && board[r][c] == board[r][c+1] && board[r][c] == board[r][c+2] && board[r][c] == board[r][c+3] {
				return board[r][c]
			}
		}
	}
	// Vertical
	for c := 0; c < Cols; c++ {
		for r := 0; r < Rows-3; r++ {
			if board[r][c] != Empty && board[r][c] == board[r+1][c] && board[r][c] == board[r+2][c] && board[r][c] == board[r+3][c] {
				return board[r][c]
			}
		}
	}
	// Diagonal /
	for r := 0; r < Rows-3; r++ {
		for c := 0; c < Cols-3; c++ {
			if board[r][c] != Empty && board[r][c] == board[r+1][c+1] && board[r][c] == board[r+2][c+2] && board[r][c] == board[r+3][c+3] {
				return board[r][c]
			}
		}
	}
	// Diagonal \
	for r := 3; r < Rows; r++ {
		for c := 0; c < Cols-3; c++ {
			if board[r][c] != Empty && board[r][c] == board[r-1][c+1] && board[r][c] == board[r-2][c+2] && board[r][c] == board[r-3][c+3] {
				return board[r][c]
			}
		}
	}
	return 0
}

func isFull(board *[Rows][Cols]int) bool {
	for c := 0; c < Cols; c++ {
		if board[0][c] == Empty {
			return false
		}
	}
	return true
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func getNextRow(board *[Rows][Cols]int, col int) int {
	for r := Rows - 1; r >= 0; r-- {
		if board[r][col] == Empty {
			return r
		}
	}
	return -1
}
