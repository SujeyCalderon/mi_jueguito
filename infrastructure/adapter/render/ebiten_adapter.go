package render

import (
	"time"

	model "juego/domain/model"
	port "juego/domain/port"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

// Adaptador que conecta Ebiten con el GameService y controla cierre/fin de juego.
type EbitenAdapter struct {
	service port.GameService
	last    time.Time
	
	gameEnded     bool
	gameEndTime   time.Time
	shouldClose   bool
}

// Crea un nuevo adaptador de Ebiten para el servicio de juego dado.
func NewEbitenAdapter(s port.GameService) *EbitenAdapter {
	return &EbitenAdapter{
		service:     s,
		last:        time.Now(),
		gameEnded:   false,
		shouldClose: false,
	}
}

// Actualiza input y lógica:
func (e *EbitenAdapter) Update() error {
	if e.shouldClose {
		return ebiten.Termination
	}
	
	now := time.Now()
	dt := now.Sub(e.last).Seconds()
	e.last = now

	snap := e.service.Snapshot()
	
	gameOver := snap.Life <= 0
	victory := snap.Wave >= snap.MaxWaves && len(snap.Enemies) == 0 && snap.Life > 0
	
	if (gameOver || victory) && !e.gameEnded {
		e.gameEnded = true
		e.gameEndTime = now
	}
	
	if e.gameEnded {
		if now.Sub(e.gameEndTime) >= 6*time.Second {
			e.shouldClose = true
		}
		return nil
	}

	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		x, y := ebiten.CursorPosition()
		
		if y < 118 || y > 126 {
			cmd := model.UICommand{
				Kind: model.UIPlaceTower,
				Pos:  model.Position{X: float64(x), Y: float64(y)},
			}
			e.service.CommandFromUI(cmd)
		}
	}

	e.service.Update(dt)
	return nil
}

// Dibuja el snapshot actual en la pantalla usando RenderSnapshot.
func (e *EbitenAdapter) Draw(screen *ebiten.Image) {
	snap := e.service.Snapshot()
	RenderSnapshot(screen, snap)
}

// Define el tamaño lógico de la pantalla.
func (e *EbitenAdapter) Layout(outsideWidth, outsideHeight int) (screenWidth, screenHeight int) {
	return 900, 600
}