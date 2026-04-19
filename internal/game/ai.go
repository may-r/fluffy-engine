package game

import "math"

// AIPlayer usa minimax con poda alfa-beta para elegir el mejor movimiento.
type AIPlayer struct {
	Piece    Cell
	Opponent Cell
}

func NewAIPlayer(piece Cell) *AIPlayer {
	opp := PlayerX
	if piece == PlayerX {
		opp = PlayerO
	}
	return &AIPlayer{Piece: piece, Opponent: opp}
}

func (ai *AIPlayer) BestMove(b Board) Move {
	bestScore := math.MinInt32
	var best Move
	for _, m := range b.AvailableMoves() {
		b[m.Row][m.Col] = ai.Piece
		score := ai.minimax(b, 0, false, math.MinInt32, math.MaxInt32)
		b[m.Row][m.Col] = Empty
		if score > bestScore {
			bestScore = score
			best = m
		}
	}
	return best
}

func (ai *AIPlayer) minimax(b Board, depth int, isMax bool, alpha, beta int) int {
	winner := b.Winner()
	if winner == ai.Piece {
		return 10 - depth
	}
	if winner == ai.Opponent {
		return depth - 10
	}
	if b.IsFull() {
		return 0
	}

	if isMax {
		best := math.MinInt32
		for _, m := range b.AvailableMoves() {
			b[m.Row][m.Col] = ai.Piece
			val := ai.minimax(b, depth+1, false, alpha, beta)
			b[m.Row][m.Col] = Empty
			if val > best {
				best = val
			}
			if best > alpha {
				alpha = best
			}
			if beta <= alpha {
				break
			}
		}
		return best
	}

	best := math.MaxInt32
	for _, m := range b.AvailableMoves() {
		b[m.Row][m.Col] = ai.Opponent
		val := ai.minimax(b, depth+1, true, alpha, beta)
		b[m.Row][m.Col] = Empty
		if val < best {
			best = val
		}
		if best < beta {
			beta = best
		}
		if beta <= alpha {
			break
		}
	}
	return best
}
