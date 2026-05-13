package game

import (
	// 导入 ebiten
	"fmt"
	"image/color"
	"log"
	"math/rand"

	"tetris/internal/rules"
	"tetris/internal/view/assets"
	"tetris/internal/view/block"
	"tetris/internal/view/board"

	ebiten "github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// 碰撞情况
const (
	noCollide = 0
	hasBlock = 1 << iota
	hasWall 
)

type Game struct {
	dropTimer float64
	gameState string

	// block and board
	cur_block block.Block
	board     *board.Board

	block_store *block.BlockStore
}

// Update 游戏状态更新
func (g *Game) Update() error {

	g.MoveBlock()
	g.dropTimer += 1.0 / 60.0 // 假设每秒更新60次
	switch g.gameState {
		case "block_droping":
			if g.dropTimer >= 0.8 { // 每秒下降一次
				g.dropTimer = 0
				g.MoveBlockDown()
			}
		case "block_dropped":
			g.NewBlock()
			g.gameState = "block_droping"
		case "game_over":
			// 游戏结束逻辑
			// 例如，显示游戏结束画面
			fmt.Println("游戏结束！")
			return nil
		default:
			fmt.Errorf("未知错误，游戏结束！")
			return fmt.Errorf("asdasd")
	}
	// 检测碰撞
	rules.Collide(g.cur_block, *g.board)
	// 处理输入
	return nil
}

// Draw 游戏渲染
func (g *Game) Draw(screen *ebiten.Image) {
	//dst *ebiten.Image, x, y, width, height float32, clr color.Color, antialias bool
	// vector.FillRect(screen, 100, 0, 200, 400, color.RGBA{0, 255, 0, 255}, false)
	// 绘制板子
	for x := range g.board.Grid {
		// 绘制棋盘上的方块
		for y := range g.board.Grid[x] {
			if g.board.Grid[x][y] != 0 {
				vector.FillRect(screen, float32(x*40+100), float32(y*40), 40, 40, assets.GetColor(g.board.Grid[x][y]), false)
			}else{
				vector.FillRect(screen, float32(x*40+100), float32(y*40), 40, 40, color.RGBA{128, 128, 128, 255}, false)
			}
		}
	}

	// 绘制当前方块
	for _, pos := range g.cur_block.Pos {
		x, y := pos[0], pos[1]
		vector.FillRect(screen, float32(x*40+100), float32(y*40), 40, 40, assets.GetColor(g.cur_block.Color), false)
	}

}

// Layout 游戏布局
func (g *Game) Layout(outsideWidth int, outsideHeight int) (screenWidth int, screenHeight int) {
	// 20 像素一个方块 10 * 20 = 200 * 400
	return 900, 900
}


// 创建新方块
func (g *Game) NewBlock() {
	blocks := []string{"I", "O", "T", "S", "Z", "J", "L"}
	// 随机生成一个方块
	blockType := blocks[rand.Intn(len(blocks))]
	g.cur_block = block.GetBlock(blockType, g.block_store)
}

func GameLoop() {
	blockstore := block.InitBlockStore()
	game_board := board.NewBoard()

	// 渲染board
	ebiten.SetWindowTitle("Tetris")
	ebiten.SetWindowSize(400, 400)

	
	game := &Game{
		board: game_board,
		 block_store: blockstore,
		 gameState: "block_droping",
		}
	game.NewBlock()
	if err := ebiten.RunGame(game); err != nil {
		log.Fatal(err)
	}
}
