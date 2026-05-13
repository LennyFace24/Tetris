package game

import (
	"fmt"

	"tetris/internal/rules"
	"tetris/internal/input"

	"tetris/internal/view/block"

)

func (g *Game) CheckCollide(block block.Block) {

	switch rules.Collide(block, *g.board){
		case hasBlock :
			// 停止移动，更新棋盘状态
			for _, pos := range g.cur_block.Pos {
				x, y := pos[0], pos[1]
				// 把板子上对应的坐标标设置为有方块
				g.board.Grid[x][y] = g.cur_block.Color
				// 检查是否有满行
				rules.DeleteFullLines(g.board)
			}
			g.gameState = "block_dropped"
		case hasWall :
			g.cur_block = block
		case noCollide :
			g.cur_block = block
		case hasWall | hasBlock :
			// 停止移动，更新棋盘状态
			for _, pos := range g.cur_block.Pos {
				x, y := pos[0], pos[1]
				// 把板子上对应的坐标设置为有方块
				g.board.Grid[x][y] = g.cur_block.Color
				// 检查是否有满行
				rules.DeleteFullLines(g.board)
			}
			g.gameState = "block_dropped"
		default :
			fmt.Errorf("未知错误，游戏结束！")
		}
}


// 方块下降
func (g *Game) MoveBlockDown() {
	// 方块下落逻辑
	// 看下落后的方块会不会碰撞
	temp_block := g.cur_block
	out := false
    for i := range temp_block.Pos {
        temp_block.Pos[i][1] += 1
		if temp_block.Pos[i][1] >= 20 {
			// 超出边界，停止移动
			out = true
		}
    }
	if out {
		// 停止移动，更新棋盘状态
		for _, pos := range g.cur_block.Pos {
			x, y := pos[0], pos[1]
			// 把板子上对应的坐标标设置为有方块
			g.board.Grid[x][y] = g.cur_block.Color
			// 检查是否有满行
			rules.DeleteFullLines(g.board)
		}
		g.gameState = "block_dropped"
		return 
	}

	// 
	g.CheckCollide(temp_block)
		
}




func (g *Game) MoveBlock() {
	where := input.HandleInput()
	switch where {
	case "move_left":
		g.MoveLeft()
	case "move_right":
		g.MoveRight()
	case "hard_drop":
		g.HardDrop()
	case "rotate_left":
		g.RotateLeft(g.cur_block)
	case "rotate_right":
		g.RotateRight(g.cur_block)
	case "soft_drop":
		g.SoftDrop()
	case "rotate_180":
		g.Flip(g.cur_block)
	// case "hold":
	// 	g.Hold()
	// }
	}
}


func (g *Game) MoveLeft() {
	temp_block := g.cur_block
	isWall := false
	for i := range g.cur_block.Pos {
		temp_block.Pos[i][0] -= 1
		if temp_block.Pos[i][0] < 0 {
			isWall = true
		}
	}
	if isWall {
		return
	}
	g.CheckCollide(temp_block)
}
func (g *Game) MoveRight() {
	temp_block := g.cur_block
	isWall := false
	for i := range g.cur_block.Pos {
		temp_block.Pos[i][0] += 1
		if temp_block.Pos[i][0] >= 10 {
			isWall = true
		}
	}
	if isWall {
		return
	}
	g.CheckCollide(temp_block)
}
func (g *Game) HardDrop() {
	// 硬降落逻辑
	for {
		temp_block := g.cur_block
		for i := range temp_block.Pos {
			temp_block.Pos[i][1] += 1
		}
		if rules.Collide(temp_block, *g.board) & hasBlock != 0 || rules.Collide(temp_block, *g.board) & hasWall != 0 {
			break
		}
		g.cur_block = temp_block
	}
}

func (g *Game) SoftDrop() {
	// 加速下落逻辑
	g.MoveBlockDown()
}

func (g *Game) RotateLeft(temp_block block.Block) {
	newBlock := block.Rotate(temp_block, "counterclockwise")
	g.CheckCollide(newBlock)
}


func (g *Game) RotateRight(temp_block block.Block) {
	newBlock := block.Rotate(temp_block, "clockwise")
	g.CheckCollide(newBlock)
}


func (g *Game) Flip(temp_block block.Block) {
	newBlock := block.Rotate(temp_block, "180")
	g.CheckCollide(newBlock)
}