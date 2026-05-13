package input

import (
	ebiten "github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

func HandleInput() string {
	if inpututil.IsKeyJustPressed(ebiten.KeyA) {
		// 左移动
		return "move_left"
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyD) {
		// 右移动
		return "move_right"
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyW) {
		// 硬降落
		return "hard_drop"
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyJ) {
		// 旋转
		return "rotate_left"
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyK) {
		// 旋转
		return "rotate_right"
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyS) {
		// 加速下落
		return "soft_drop"
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyL) {
		// 180度旋转
		return "rotate_180"
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyH) {
		// HOLD
		return "hold"
	}
	return "no_input"
}