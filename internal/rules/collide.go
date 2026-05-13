package rules

import (
	"tetris/internal/view/block"
	"tetris/internal/view/board"
)

// 碰撞情况
const (
	noCollide = 0
	hasBlock = 1 << iota
	hasWall
)

// 检查碰撞
func Collide(b block.Block, bd board.Board) int {
	// 检查方块的每个坐标是否与棋盘上的非零格子重叠
	result := noCollide
	for _, pos := range b.Pos {
		x, y := pos[0], pos[1]
		
		// 边界内
		if x > 0 && x < 10 && y > 0 {
			result |= noCollide
		}

		// 超出边界
		if x < 0 || x >= 10 || y >= 20{
			result |= hasWall
		}

		// 与已有方块重叠
		if bd.Grid[x][y] != 0 {
			result |= hasBlock
		}
	}
	return result
}