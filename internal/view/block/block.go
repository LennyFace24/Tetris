package block

type Block struct {
	// 四个相对坐标
	Pos [4][2]int
	// color
	Color int
}

// map 存储不同类型的方块
type BlockStore struct {
	blocks map[string]Block
}

func InitBlockStore() *BlockStore {
	blocks := map[string]Block{
		"I": Block{
			Pos:      [4][2]int{{0, 0}, {1, 0}, {2, 0}, {3, 0}},
			Color:    1,
		},
		"O": Block{
			Pos:      [4][2]int{{0, 0}, {1, 0}, {0, 1}, {1, 1}},
			Color:    2,
		},
		"T": Block{
			Pos:      [4][2]int{{1,0},{0,1},{1,1},{2,1}},
			Color:    3,
		},
		"S": Block{
			Pos:[4][2]int{{1,0},{2,0},{0,1},{1,1}},
			Color:    4,
		},
		"Z": Block{
			Pos:[4][2]int{{0,0},{1,0},{1,1},{2,1}},
			Color:    5,
		},
		"J": Block{
			Pos:[4][2]int{{0,0},{0,1},{1,1},{2,1}},
			Color:    6,
		},
		"L": Block{
			Pos:[4][2]int{{2,0},{0,1},{1,1},{2,1}},
			Color:    7,
		},
	}
	// 初始
	return &BlockStore{blocks: blocks}
}

// 获取方块
func GetBlock(blockType string, store *BlockStore) Block {
	// Implementation for retrieving a block by type
	return store.blocks[blockType]
}