package render

import (
	"fmt"
	"image/color"
	"math"

	model "juego/domain/model"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/text"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"golang.org/x/image/font/basicfont"
)

func RenderSnapshot(screen *ebiten.Image, s model.GameStateSnapshot) {
	screen.Fill(color.RGBA{R: 85, G: 170, B: 85, A: 255})
	drawBackground(screen)

	// Camino
	drawPath(screen)

	// Base
	drawBase(screen)

	// Torres con efectos
	for _, t := range s.Towers {
		drawTowerImproved(screen, t)
	}

	// Enemigos con mejor diseño
	for _, e := range s.Enemies {
		drawEnemyImproved(screen, e)
	}

	// Balas más visibles
	for _, b := range s.Bullets {
		drawBulletImproved(screen, b)
	}

	drawHUD(screen, s)

	// Instrucciones (solo si el juego no ha terminado)
	gameOver := s.Life <= 0
	victory := s.Wave >= s.MaxWaves && len(s.Enemies) == 0 && s.Life > 0
	if !gameOver && !victory {
		drawInstructions(screen)
	}

	// Estados especiales (Victoria/Derrota)
	drawGameStatus(screen, s)
}

func drawBackground(screen *ebiten.Image) {
	// Textura de pasto con diferentes tonos de verde
	grassDark := color.RGBA{R: 65, G: 150, B: 65, A: 255}
	grassMedium := color.RGBA{R: 85, G: 170, B: 85, A: 255}
	grassLight := color.RGBA{R: 105, G: 190, B: 105, A: 255}
	
	// Manchas de pasto para dar textura natural
	for i := 0; i < 120; i++ {
		x := float32((i * 37) % 900)
		y := float32((i * 53) % 600)
		radius := float32(20 + (i%8)*4)
		
		var grassColor color.RGBA
		switch i % 3 {
		case 0:
			grassColor = grassDark
		case 1:
			grassColor = grassMedium
		default:
			grassColor = grassLight
		}
		
		vector.DrawFilledCircle(screen, x, y, radius, grassColor, false)
	}
	
	// Dibujar árboles
	drawTrees(screen)
	
	// Flores pequeñas para decoración
	drawFlowers(screen)
}

func drawTrees(screen *ebiten.Image) {
	// Árboles en la parte superior
	topTrees := []struct{ x, y, scale float32 }{
		{100, 60, 1.0},
		{250, 55, 1.1},
		{400, 50, 1.0},
		{550, 58, 1.2},
		{700, 52, 1.0},
		{830, 60, 1.1},
	}
	
	for _, pos := range topTrees {
		drawTree(screen, pos.x, pos.y, pos.scale)
	}
	
	// Árboles en la parte inferior
	bottomTrees := []struct{ x, y, scale float32 }{
		{120, 500, 1.3},
		{300, 520, 1.4},
		{480, 510, 1.3},
		{650, 525, 1.5},
		{820, 515, 1.3},
	}
	
	for _, pos := range bottomTrees {
		drawTree(screen, pos.x, pos.y, pos.scale)
	}
	
	// Árboles en los laterales
	drawTree(screen, 40, 250, 1.0)
	drawTree(screen, 35, 380, 1.1)
	drawTree(screen, 860, 270, 1.0)
	drawTree(screen, 865, 400, 1.0)
}

func drawTree(screen *ebiten.Image, x, y, scale float32) {
	// Sombra del árbol
	vector.DrawFilledCircle(screen, x+3*scale, y+25*scale, 20*scale, color.RGBA{R: 0, G: 0, B: 0, A: 60}, false)
	
	// Tronco
	trunkWidth := 8 * scale
	trunkHeight := 28 * scale
	trunkColor := color.RGBA{R: 101, G: 67, B: 33, A: 255}
	trunkShadow := color.RGBA{R: 80, G: 50, B: 25, A: 255}
	
	vector.DrawFilledRect(screen, x-trunkWidth/2, y, trunkWidth, trunkHeight, trunkColor, false)
	// Sombra del tronco (lado derecho)
	vector.DrawFilledRect(screen, x+trunkWidth/2-2*scale, y, 2*scale, trunkHeight, trunkShadow, false)
	
	// Copa del árbol - múltiples capas para volumen
	foliageDark := color.RGBA{R: 34, G: 139, B: 34, A: 255}
	foliageMedium := color.RGBA{R: 50, G: 170, B: 50, A: 255}
	foliageLight := color.RGBA{R: 70, G: 200, B: 70, A: 255}
	foliageBright := color.RGBA{R: 100, G: 230, B: 100, A: 255}
	
	// Capa inferior (más oscura)
	vector.DrawFilledCircle(screen, x, y+12*scale, 18*scale, foliageDark, false)
	
	// Capas medias
	vector.DrawFilledCircle(screen, x-7*scale, y+5*scale, 16*scale, foliageMedium, false)
	vector.DrawFilledCircle(screen, x+7*scale, y+5*scale, 16*scale, foliageMedium, false)
	
	// Capa superior
	vector.DrawFilledCircle(screen, x, y, 15*scale, foliageLight, false)
	vector.DrawFilledCircle(screen, x, y-5*scale, 13*scale, foliageLight, false)
	
	// Puntos de luz (hojas iluminadas)
	vector.DrawFilledCircle(screen, x-4*scale, y-7*scale, 5*scale, foliageBright, false)
	vector.DrawFilledCircle(screen, x+3*scale, y-3*scale, 4*scale, foliageBright, false)
}

func drawFlowers(screen *ebiten.Image) {
	flowers := []struct {
		x, y  float32
		color color.RGBA
	}{
		{180, 280, color.RGBA{R: 255, G: 100, B: 100, A: 255}},
		{320, 300, color.RGBA{R: 255, G: 200, B: 50, A: 255}},
		{480, 290, color.RGBA{R: 200, G: 100, B: 255, A: 255}},
		{640, 310, color.RGBA{R: 255, G: 150, B: 200, A: 255}},
		{750, 295, color.RGBA{R: 255, G: 255, B: 100, A: 255}},
		{200, 450, color.RGBA{R: 255, G: 100, B: 100, A: 255}},
		{400, 470, color.RGBA{R: 200, G: 100, B: 255, A: 255}},
		{600, 460, color.RGBA{R: 255, G: 200, B: 50, A: 255}},
		{750, 480, color.RGBA{R: 255, G: 150, B: 200, A: 255}},
	}
	
	for _, f := range flowers {
		// Tallo verde
		vector.StrokeLine(screen, f.x, f.y, f.x, f.y+6, 1, color.RGBA{R: 50, G: 120, B: 50, A: 255}, false)
		
		// Centro amarillo
		vector.DrawFilledCircle(screen, f.x, f.y, 2, color.RGBA{R: 255, G: 220, B: 50, A: 255}, false)
		
		// Pétalos alrededor
		for i := 0; i < 5; i++ {
			angle := float64(i) * (2 * math.Pi / 5)
			px := f.x + float32(math.Cos(angle))*3.5
			py := f.y + float32(math.Sin(angle))*3.5
			vector.DrawFilledCircle(screen, px, py, 2.5, f.color, false)
		}
	}
}

func drawPath(screen *ebiten.Image) {
	// Camino principal
	pathColor := color.RGBA{R: 90, G: 90, B: 100, A: 255}
	borderColor := color.RGBA{R: 60, G: 60, B: 70, A: 255}
	
	// Borde superior
	ebitenutil.DrawRect(screen, 0, 110, 900, 2, borderColor)
	// Camino
	ebitenutil.DrawRect(screen, 0, 112, 900, 20, pathColor)
	// Borde inferior
	ebitenutil.DrawRect(screen, 0, 132, 900, 2, borderColor)
	
	// Líneas punteadas en el camino
	for i := 0; i < 900; i += 40 {
		ebitenutil.DrawRect(screen, float64(i), 121, 20, 2, color.RGBA{R: 150, G: 150, B: 150, A: 100})
	}
}

func drawBase(screen *ebiten.Image) {
	// Base con forma de casa
	baseX := float32(860)
	baseY := float32(90)
	
	// Sombra de la base
	vector.DrawFilledRect(screen, baseX+2, baseY+2, 35, 50, color.RGBA{R: 0, G: 0, B: 0, A: 80}, false)
	
	// Edificio principal
	vector.DrawFilledRect(screen, baseX, baseY, 35, 50, color.RGBA{R: 139, G: 90, B: 43, A: 255}, false)
	
	// Techo
	vector.StrokeLine(screen, baseX, baseY, baseX+17, baseY-15, 3, color.RGBA{R: 178, G: 34, B: 34, A: 255}, false)
	vector.StrokeLine(screen, baseX+17, baseY-15, baseX+35, baseY, 3, color.RGBA{R: 178, G: 34, B: 34, A: 255}, false)
	
	// Puerta
	vector.DrawFilledRect(screen, baseX+12, baseY+30, 10, 20, color.RGBA{R: 101, G: 67, B: 33, A: 255}, false)
	vector.StrokeRect(screen, baseX+12, baseY+30, 10, 20, 1, color.RGBA{R: 50, G: 30, B: 10, A: 255}, false)
	
	// Ventanas
	vector.DrawFilledRect(screen, baseX+5, baseY+10, 8, 8, color.RGBA{R: 135, G: 206, B: 235, A: 255}, false)
	vector.DrawFilledRect(screen, baseX+22, baseY+10, 8, 8, color.RGBA{R: 135, G: 206, B: 235, A: 255}, false)
	
	// Texto BASE
	text.Draw(screen, "BASE", basicfont.Face7x13, int(baseX+2), int(baseY+65), color.RGBA{R: 255, G: 215, B: 0, A: 255})
}

func drawTowerImproved(screen *ebiten.Image, t *model.Tower) {
	x := float32(t.Pos.X)
	y := float32(t.Pos.Y)
	
	// Sombra de la torre
	vector.DrawFilledCircle(screen, x+2, y+2, 15, color.RGBA{R: 0, G: 0, B: 0, A: 60}, false)
	
	// Base de la torre (plataforma)
	vector.DrawFilledCircle(screen, x, y, 15, color.RGBA{R: 70, G: 70, B: 70, A: 255}, false)
	
	// Cuerpo de la torre
	vector.DrawFilledRect(screen, x-8, y-8, 16, 16, color.RGBA{R: 200, G: 180, B: 50, A: 255}, false)
	
	// Borde oscuro
	vector.StrokeRect(screen, x-8, y-8, 16, 16, 2, color.RGBA{R: 150, G: 130, B: 20, A: 255}, false)
	
	// Cañón apuntando hacia arriba
	vector.DrawFilledRect(screen, x-3, y-15, 6, 10, color.RGBA{R: 80, G: 80, B: 80, A: 255}, false)
	
	// Punta del cañón
	vector.DrawFilledCircle(screen, x, y-15, 3, color.RGBA{R: 255, G: 100, B: 100, A: 255}, false)
}

func drawEnemyImproved(screen *ebiten.Image, e *model.Enemy) {
	x := float32(e.Pos.X)
	y := float32(e.Pos.Y)
	
	// Sombra
	shadowColor := color.RGBA{R: 0, G: 0, B: 0, A: 50}
	vector.DrawFilledCircle(screen, x+2, y+12, 10, shadowColor, false)
	
	// Cuerpo del enemigo (forma de monstruo)
	bodyColor := color.RGBA{R: 220, G: 50, B: 50, A: 255}
	vector.DrawFilledCircle(screen, x, y, 12, bodyColor, false)
	
	// Ojos
	eyeColor := color.RGBA{R: 255, G: 255, B: 50, A: 255}
	vector.DrawFilledCircle(screen, x-4, y-3, 3, eyeColor, false)
	vector.DrawFilledCircle(screen, x+4, y-3, 3, eyeColor, false)
	
	// Pupilas
	pupilColor := color.RGBA{R: 0, G: 0, B: 0, A: 255}
	vector.DrawFilledCircle(screen, x-4, y-3, 1.5, pupilColor, false)
	vector.DrawFilledCircle(screen, x+4, y-3, 1.5, pupilColor, false)
	
	// Boca 
	vector.StrokeLine(screen, x-5, y+4, x+5, y+4, 2, color.RGBA{R: 100, G: 20, B: 20, A: 255}, false)
	
	// Cuernos pequeños
	vector.StrokeLine(screen, x-8, y-8, x-10, y-12, 2, color.RGBA{R: 150, G: 30, B: 30, A: 255}, false)
	vector.StrokeLine(screen, x+8, y-8, x+10, y-12, 2, color.RGBA{R: 150, G: 30, B: 30, A: 255}, false)
	
	// Barra de vida (fondo negro)
	hpBarY := y - 18
	vector.DrawFilledRect(screen, x-12, hpBarY, 24, 4, color.RGBA{R: 30, G: 30, B: 30, A: 255}, false)
	
	// Barra de vida (proporcional)
	hpPercent := float32(e.HP) / float32(50+15*5) // HP máximo aproximado
	if hpPercent > 1 {
		hpPercent = 1
	}
	if hpPercent < 0 {
		hpPercent = 0
	}
	
	// Color de vida (verde a rojo según HP)
	var hpColor color.RGBA
	if hpPercent > 0.6 {
		hpColor = color.RGBA{R: 100, G: 255, B: 100, A: 255}
	} else if hpPercent > 0.3 {
		hpColor = color.RGBA{R: 255, G: 200, B: 50, A: 255}
	} else {
		hpColor = color.RGBA{R: 255, G: 50, B: 50, A: 255}
	}
	
	vector.DrawFilledRect(screen, x-12, hpBarY, 24*hpPercent, 4, hpColor, false)
}

func drawBulletImproved(screen *ebiten.Image, b *model.Bullet) {
	x := float32(b.Pos.X)
	y := float32(b.Pos.Y)
	
	// Estela de la bala
	vector.DrawFilledCircle(screen, x, y, 4, color.RGBA{R: 255, G: 200, B: 50, A: 100}, false)
	
	// Bala principal
	vector.DrawFilledCircle(screen, x, y, 3, color.RGBA{R: 255, G: 220, B: 100, A: 255}, false)
	
	// Brillo central
	vector.DrawFilledCircle(screen, x-1, y-1, 1.5, color.RGBA{R: 255, G: 255, B: 200, A: 255}, false)
}

func drawHUD(screen *ebiten.Image, s model.GameStateSnapshot) {
	// Panel superior con fondo semi-transparente
	vector.DrawFilledRect(screen, 0, 0, 900, 40, color.RGBA{R: 0, G: 0, B: 0, A: 180}, false)
	
	// Oro
	goldText := fmt.Sprintf("Oro: %d", s.Money)
	text.Draw(screen, goldText, basicfont.Face7x13, 15, 15, color.RGBA{R: 255, G: 215, B: 0, A: 255})
	
	// Vida
	lifeText := fmt.Sprintf("Vida: %d", s.Life)
	lifeColor := color.RGBA{R: 255, G: 100, B: 100, A: 255}
	if s.Life < 30 {
		lifeColor = color.RGBA{R: 255, G: 50, B: 50, A: 255}
	}
	text.Draw(screen, lifeText, basicfont.Face7x13, 180, 15, lifeColor)
	
	// Oleada
	waveText := fmt.Sprintf("Oleada: %d/%d", s.Wave, s.MaxWaves)
	text.Draw(screen, waveText, basicfont.Face7x13, 330, 15, color.RGBA{R: 150, G: 200, B: 255, A: 255})
	
	// Goroutines (indicador de concurrencia)
	goroutineText := fmt.Sprintf("Goroutines: %d", s.Goroutines)
	text.Draw(screen, goroutineText, basicfont.Face7x13, 520, 15, color.RGBA{R: 100, G: 255, B: 150, A: 255})
	
	// Contador de enemigos y torres
	enemyCount := fmt.Sprintf("Enemigos: %d", len(s.Enemies))
	text.Draw(screen, enemyCount, basicfont.Face7x13, 15, 30, color.RGBA{R: 255, G: 150, B: 150, A: 255})
	
	towerCount := fmt.Sprintf("Torres: %d", len(s.Towers))
	text.Draw(screen, towerCount, basicfont.Face7x13, 180, 30, color.RGBA{R: 200, G: 200, B: 100, A: 255})
}

func drawInstructions(screen *ebiten.Image) {
	// Panel inferior
	vector.DrawFilledRect(screen, 0, 560, 900, 40, color.RGBA{R: 0, G: 0, B: 0, A: 180}, false)
	
	instructions := "Click para colocar TORRE (100 oro, +15 por enemigo) | Puedes construir hasta 6 torres"
	text.Draw(screen, instructions, basicfont.Face7x13, 10, 580, color.RGBA{R: 200, G: 200, B: 200, A: 255})
}

func drawGameStatus(screen *ebiten.Image, s model.GameStateSnapshot) {
	if s.Life <= 0 {
		// Overlay oscuro
		vector.DrawFilledRect(screen, 0, 0, 900, 600, color.RGBA{R: 0, G: 0, B: 0, A: 200}, false)
		
		// Mensaje de GAME OVER
		gameOverText := "GAME OVER"
		text.Draw(screen, gameOverText, basicfont.Face7x13, 350, 280, color.RGBA{R: 255, G: 50, B: 50, A: 255})
		
		subtitle := "Los enemigos destruyeron tu base"
		text.Draw(screen, subtitle, basicfont.Face7x13, 300, 310, color.RGBA{R: 200, G: 200, B: 200, A: 255})
		
		instruction := "Cierra la ventana para salir"
		text.Draw(screen, instruction, basicfont.Face7x13, 320, 340, color.RGBA{R: 150, G: 150, B: 150, A: 255})
	}
	
	if s.Wave >= s.MaxWaves && len(s.Enemies) == 0 && s.Life > 0 {
		// Overlay claro
		vector.DrawFilledRect(screen, 0, 0, 900, 600, color.RGBA{R: 0, G: 50, B: 0, A: 200}, false)
		
		// Mensaje de VICTORIA
		victoryText := "¡VICTORIA!"
		text.Draw(screen, victoryText, basicfont.Face7x13, 350, 280, color.RGBA{R: 100, G: 255, B: 100, A: 255})
		
		subtitle := "Defendiste la base exitosamente"
		text.Draw(screen, subtitle, basicfont.Face7x13, 300, 310, color.RGBA{R: 200, G: 255, B: 200, A: 255})
		
		stats := fmt.Sprintf("Vida restante: %d | Oro final: %d", s.Life, s.Money)
		text.Draw(screen, stats, basicfont.Face7x13, 310, 340, color.RGBA{R: 200, G: 200, B: 200, A: 255})
	}
}