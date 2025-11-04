package main

import (
	"context"
	"log"
	"time"

	"juego/application/service"
	"juego/infrastructure/adapter/render"

	"github.com/hajimehoshi/ebiten/v2"
)

func main() {
	//Crear un contexto cancelable para controlar la vida de goroutines y poder detener todo.
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	gameService := service.NewGameService()

	// Iniciar el servicio; si falla, terminar el programa con error
	if err := gameService.Start(ctx); err != nil {
		log.Fatalf("failed to start game service: %v", err)
	}

	// Crear el adaptador de Ebiten que conectará la UI con el GameService.
	ebitenGame := render.NewEbitenAdapter(gameService)

	ebiten.SetWindowSize(900, 600)
	ebiten.SetWindowTitle("Tower Defense Concurrente - Suje")

	if err := ebiten.RunGame(ebitenGame); err != nil {
		log.Fatalf("ebiten run: %v", err)
	}

	gameService.Stop()
	time.Sleep(200 * time.Millisecond)
}
