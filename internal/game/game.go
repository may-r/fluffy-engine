package game

import "fmt"

type Cell int

const (
	Empty Cell = iota
	PlayerX
	PlayerO
)

func (c Cell) String() string {
	switch c {
	case PlayerX:
		return "X"
	case PlayerO:
		return "O"
	default:
		return "."
	}
}

type Board [3][3]Cell

func (b *Board) Print() {
	fmt.Println("  0 1 2")
	for i, row := range b {
		fmt.Printf("%d %s %s %s\n", i, row[0], row[1], row[2])
	}
}

func (b *Board) Set(row, col int, c Cell) bool {
	if row < 0 || row > 2 || col < 0 || col > 2 {
		return false
	}
	if b[row][col] != Empty {
		return false
	}
	b[row][col] = c
	return true
}

func (b *Board) Winner() Cell {
	lines := [][3][2]int{
		{{0, 0}, {0, 1}, {0, 2}},
		{{1, 0}, {1, 1}, {1, 2}},
		{{2, 0}, {2, 1}, {2, 2}},
		{{0, 0}, {1, 0}, {2, 0}},
		{{0, 1}, {1, 1}, {2, 1}},
		{{0, 2}, {1, 2}, {2, 2}},
		{{0, 0}, {1, 1}, {2, 2}},
		{{0, 2}, {1, 1}, {2, 0}},
	}
	for _, line := range lines {
		a, b2, c := b[line[0][0]][line[0][1]], b[line[1][0]][line[1][1]], b[line[2][0]][line[2][1]]
		if a != Empty && a == b2 && b2 == c {
			return a
		}
	}
	return Empty
}

func (b *Board) IsFull() bool {
	for _, row := range b {
		for _, cell := range row {
			if cell == Empty {
				return false
			}
		}
	}
	return true
}

func (b *Board) IsOver() bool {
	return b.Winner() != Empty || b.IsFull()
}

type Move struct{ Row, Col int }

func (b *Board) AvailableMoves() []Move {
	var moves []Move
	for r := 0; r < 3; r++ {
		for c := 0; c < 3; c++ {
			if b[r][c] == Empty {
				moves = append(moves, Move{r, c})
			}
		}
	}
	return moves
}
