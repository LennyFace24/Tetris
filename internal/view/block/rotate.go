package block

func Rotate(block Block, rotation string) Block {
	// 保存原位置
	origX, origY := block.Pos[0][0], block.Pos[0][1]

	// 移到棋盘中间上方 (5, -5)
	for i := range block.Pos {
		block.Pos[i][0] += 5 - origX
		block.Pos[i][1] += -5 - origY
	}

	// 在安全位置旋转
	for i := range block.Pos {
		x, y := block.Pos[i][0], block.Pos[i][1]
		switch rotation {
		case "counterclockwise":
			block.Pos[i][0], block.Pos[i][1] = y, -x
		case "clockwise":
			block.Pos[i][0], block.Pos[i][1] = -y, x
		case "180":
			block.Pos[i][0], block.Pos[i][1] = -x, -y
		}
	}

	// 移回原位
	newX, newY := block.Pos[0][0], block.Pos[0][1]
	for i := range block.Pos {
		block.Pos[i][0] += origX - newX
		block.Pos[i][1] += origY - newY
	}

	// 边界修正
	minX, minY := block.Pos[0][0], block.Pos[0][1]
	maxX, maxY := block.Pos[0][0], block.Pos[0][1]
	for i := range block.Pos {
		if block.Pos[i][0] < minX {
			minX = block.Pos[i][0]
		}
		if block.Pos[i][1] < minY {
			minY = block.Pos[i][1]
		}
		if block.Pos[i][0] > maxX {
			maxX = block.Pos[i][0]
		}
		if block.Pos[i][1] > maxY {
			maxY = block.Pos[i][1]
		}
	}
	if minX < 0 {
		for i := range block.Pos {
			block.Pos[i][0] -= minX
		}
	}
	if minY < 0 {
		for i := range block.Pos {
			block.Pos[i][1] -= minY
		}
	}
	if maxX >= 10 {
		for i := range block.Pos {
			block.Pos[i][0] -= maxX - 9
		}
	}
	if maxY >= 20 {
		for i := range block.Pos {
			block.Pos[i][1] -= maxY - 19
		}
	}

	return block
}
