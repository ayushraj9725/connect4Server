package game

import (
	"errors"
)

const (
	Rows = 6
	Cols = 7
	Empty = 0
	Player1 = 1
	Player2 = 2
)

type Game struct {
	ID        string
	Board     [Rows][Cols]int
	Player1   *Client
	Player2   *Client // Can be nil if waiting or playing vs bot (though bot usually handled differently)
	Turn      int // Player1 or Player2
	Status    string // "playing", "finished"
	Winner    int // 0, 1, 2
    IsBotGame bool
}

func NewGame(id string, p1 *Client, p2 *Client, isBot bool) *Game {
	return &Game{
		ID:        id,
		Player1:   p1,
		Player2:   p2,
		Turn:      Player1,
		Status:    "playing",
        IsBotGame: isBot,
	}
}

func (g *Game) MakeMove(playerID int, col int) (int, int, error) {
	if g.Status != "playing" {
		return -1, -1, errors.New("game is not active")
	}
	if playerID != g.Turn {
		return -1, -1, errors.New("not your turn")
	}
	if col < 0 || col >= Cols {
		return -1, -1, errors.New("invalid column")
	}

	// Find the first empty row in the column
	row := -1
	for r := Rows - 1; r >= 0; r-- {
		if g.Board[r][col] == Empty {
			row = r
			break
		}
	}

	if row == -1 {
		return -1, -1, errors.New("column is full")
	}

	g.Board[row][col] = playerID

	// Check win
	if g.CheckWin(row, col, playerID) {
		g.Status = "finished"
		g.Winner = playerID
	} else if g.IsFull() {
		g.Status = "finished"
		g.Winner = 0 // Draw
	} else {
		// Switch turn
		if g.Turn == Player1 {
			g.Turn = Player2
		} else {
			g.Turn = Player1
		}
	}

	return row, col, nil
}

func (g *Game) CheckWin(row, col, player int) bool {
	// Directions: Horizontal, Vertical, Diagonal /, Diagonal \
	directions := [][2]int{{0, 1}, {1, 0}, {1, 1}, {1, -1}}

	for _, d := range directions {
		count := 1 // Count the current piece
		
		// Check forward
		for i := 1; i < 4; i++ {
			r, c := row + d[0]*i, col + d[1]*i
			if r < 0 || r >= Rows || c < 0 || c >= Cols || g.Board[r][c] != player {
				break
			}
			count++
		}

		// Check backward
		for i := 1; i < 4; i++ {
			r, c := row - d[0]*i, col - d[1]*i
			if r < 0 || r >= Rows || c < 0 || c >= Cols || g.Board[r][c] != player {
				break
			}
			count++
		}

		if count >= 4 {
			return true
		}
	}
	return false
}

func (g *Game) IsFull() bool {
	for c := 0; c < Cols; c++ {
		if g.Board[0][c] == Empty {
			return false
		}
	}
	return true
}
