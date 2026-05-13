package board

type Board struct {
	// 10 * 20 : x,y
	
	// board 二维数组是用来检测是否有方块的
	Grid [10][20] int
	// int 值会改变颜色，用于区分不同方块
}

func NewBoard() *Board {
	return &Board{}
}
