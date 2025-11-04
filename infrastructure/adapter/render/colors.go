package render

import "image/color"


func colorBackground() color.RGBA { 
	return color.RGBA{R: 15, G: 20, B: 30, A: 255} 
}

func colorTower() color.RGBA { 
	return color.RGBA{R: 200, G: 180, B: 50, A: 255} 
}

func colorEnemy() color.RGBA { 
	return color.RGBA{R: 220, G: 50, B: 50, A: 255} 
}

func colorBullet() color.RGBA { 
	return color.RGBA{R: 255, G: 220, B: 100, A: 255} 
}

func colorText() color.RGBA { 
	return color.RGBA{R: 240, G: 240, B: 240, A: 255} 
}

func colorPath() color.RGBA { 
	return color.RGBA{R: 90, G: 90, B: 100, A: 255} 
}

func colorGrass() color.RGBA {
	return color.RGBA{R: 34, G: 139, B: 34, A: 255} 
}

func colorBase() color.RGBA {
	return color.RGBA{R: 139, G: 90, B: 43, A: 255} 
}

func colorRoof() color.RGBA {
	return color.RGBA{R: 178, G: 34, B: 34, A: 255} 
}

func colorGold() color.RGBA {
	return color.RGBA{R: 255, G: 215, B: 0, A: 255}
}

func colorLife() color.RGBA {
	return color.RGBA{R: 255, G: 100, B: 100, A: 255} 
}

func colorWave() color.RGBA {
	return color.RGBA{R: 150, G: 200, B: 255, A: 255} 
}

func colorGoroutine() color.RGBA {
	return color.RGBA{R: 100, G: 255, B: 150, A: 255} 
}