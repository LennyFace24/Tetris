package rules

import (
	"tetris/internal/view/board"

)


func DeleteFullLines(board *board.Board) {
	for y := 19; y >= 0; y-- {
		isFull := true
		for x := 0; x < 10; x++ {
			if board.Grid[x][y] == 0 {
				isFull = false
				break
			}
		}
		if isFull {
			for row := y; row > 0; row-- {
				for x := 0; x < 10; x++ {
					board.Grid[x][row] = board.Grid[x][row-1]
				}
			}
			for x := 0; x < 10; x++ {
				board.Grid[x][0] = 0
			}
			y++ // 当前行被上面的行覆盖了，需要重新检查这一行
		}
	}
}