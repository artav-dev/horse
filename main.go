package main

import (
	"fmt"
)

type Cell struct {
	X int
	Y int
}
type Figure struct {
	Position Cell
	Moves    []Cell
}

func NewFigure(c Cell) *Figure {
	return &Figure{
		Position: c,
	}
}

func (f *Figure) NextMoves(maxX, maxY int) {
	Offset := 0
	rule := []int{-2, -1, 1, 2, 2, 1, -1, -2}
	f.Moves = make([]Cell, 0)
	for i := range rule {

		if f.Position.X <= maxX/2 && f.Position.Y <= maxY/2 {
			Offset = 0
		}
		if f.Position.X > maxX/2 && f.Position.Y <= maxY/2 {
			Offset = 2
		}
		if f.Position.X > maxX/2 && f.Position.Y > maxY/2 {
			Offset = 4
		}
		if f.Position.X <= maxX/2 && f.Position.Y > maxY/2 {
			Offset = 6
		}

		i = (i + Offset) % 8
		x := f.Position.X + rule[i]
		y := f.Position.Y + rule[(i+6)%8]
		switch {
		case x < 0, y < 0, x >= maxX, y >= maxY:
			continue
		}
		f.Moves = append(f.Moves, Cell{X: x, Y: y})
	}
}

type Chessboard struct {
	lenX     int
	lenY     int
	attempts int
	isDone   bool
	log      map[Cell]int
	horse    *Figure
}

func (cb *Chessboard) IsValidCell(c Cell) bool {
	isValidX := c.X >= 0 && c.X < cb.lenX
	isValidY := c.Y >= 0 && c.Y < cb.lenY
	return isValidX && isValidY
}
func (cb *Chessboard) IsVisited(c Cell) bool {
	i, ok := cb.log[c]
	return ok && i > -1
}

func NewChessboard(lenX, lenY int, f *Figure) *Chessboard {
	cb := &Chessboard{
		lenX:     lenX,
		lenY:     lenY,
		isDone:   false,
		attempts: 0,
		log:      make(map[Cell]int, lenX*lenY),
		horse:    f,
	}
	return cb
}

func (cb *Chessboard) MoveHorseC(c Cell, step int) bool {
	cb.attempts = cb.attempts + 1
	cb.log[c] = step
	if step >= (cb.lenX*cb.lenY - 1) {
		cb.isDone = true
		return true
	}

	cb.horse.Position = c
	cb.horse.NextMoves(cb.lenX, cb.lenY)

	for _, m := range cb.horse.Moves {

		if !cb.IsVisited(m) {

			ok := cb.MoveHorseC(m, step+1)
			if ok {
				cb.isDone = true
				return true
			}
		}
	}
	cb.log[c] = -1
	return false
}

func (cb *Chessboard) PrintLog() {
	fmt.Println("Is Done: ", cb.isDone)
	fmt.Println("Attempts: ", cb.attempts)
	for i := range cb.lenY {
		fmt.Println()
		for j := range cb.lenX {
			fmt.Printf("%02d ", cb.log[Cell{j, i}])
		}
	}
	fmt.Println()
}

func main() {
	lenX := 10
	lenY := 10

	cb := NewChessboard(lenX, lenY, NewFigure(Cell{0, 0}))
	cb.MoveHorseC(Cell{0, 0}, 0)
	cb.PrintLog()
}
