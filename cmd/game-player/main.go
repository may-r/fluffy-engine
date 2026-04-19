package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/user/fluffy-engine/internal/game"
)

func main() {
	fmt.Println("=== Tres en Raya con IA ===")
	fmt.Println("Eres X. La IA es O.")
	fmt.Println("Introduce movimientos como: fila columna (ej: 0 2)")
	fmt.Println()

	var board game.Board
	ai := game.NewAIPlayer(game.PlayerO)
	scanner := bufio.NewScanner(os.Stdin)

	for {
		board.Print()
		fmt.Println()

		if board.IsOver() {
			break
		}

		// Turno del jugador humano
		var row, col int
		for {
			fmt.Print("Tu movimiento (fila col): ")
			if !scanner.Scan() {
				return
			}
			line := strings.TrimSpace(scanner.Text())
			if _, err := fmt.Sscanf(line, "%d %d", &row, &col); err != nil {
				fmt.Println("Formato invalido. Usa: fila columna (0-2)")
				continue
			}
			if board.Set(row, col, game.PlayerX) {
				break
			}
			fmt.Println("Casilla ocupada o fuera de rango. Intenta de nuevo.")
		}

		if board.IsOver() {
			board.Print()
			break
		}

		// Turno de la IA
		fmt.Println("La IA esta pensando...")
		move := ai.BestMove(board)
		board.Set(move.Row, move.Col, game.PlayerO)
		fmt.Printf("IA juega en %d %d\n\n", move.Row, move.Col)
	}

	switch board.Winner() {
	case game.PlayerX:
		fmt.Println("Ganaste! Felicidades.")
	case game.PlayerO:
		fmt.Println("La IA gano. Mejor suerte la proxima vez.")
	default:
		fmt.Println("Empate!")
	}
}
