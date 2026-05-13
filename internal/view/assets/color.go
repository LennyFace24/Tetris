package assets

import (
	"image/color"
)


var colorMap = map[int]color.RGBA{
	1: color.RGBA{255, 0, 0, 255}, // Red
	2: color.RGBA{0, 255, 0, 255}, // Green
	3: color.RGBA{0, 0, 255, 255}, // Blue
	4: color.RGBA{255, 255, 0, 255}, // Yellow
	5: color.RGBA{255, 0, 255, 255}, // Magenta
	6: color.RGBA{0, 255, 255, 255}, // Cyan
}

func GetColor(colorID int) color.RGBA {
	if clr, exists := colorMap[colorID]; exists {
		return clr
	}
	return color.RGBA{0, 0, 0, 255} // Default to black if colorID not found
}