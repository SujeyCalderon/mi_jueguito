package concurrent

import (
	"context"
	"log"
	"time"

	model "juego/domain/model"
)

type SpawnEvent struct {
	Wave  int
	Pos   model.Position
	HP    int
	Speed float64
}

// genera eventos de spawn por oleada, los envía por el canal y respeta la cancelación por contexto.
func WaveGenerator(ctx context.Context, out chan<- SpawnEvent) {
	log.Println("Wave Generator iniciado")
	
	waves := 5
	for w := 1; w <= waves; w++ {
		select {
		case <-ctx.Done():
			log.Println("Wave Generator detenido por contexto")
			return
		default:
		}
		
		log.Printf("Generando oleada %d de %d", w, waves)
		
		// Cantidad de enemigos progresiva con aumento en oleadas finales
		var count int
		switch w {
		case 1:
			count = 5  
		case 2:
			count = 7  
		case 3:
			count = 9  
		case 4:
			count = 13 
		case 5:
			count = 13 
		default:
			count = 3 + w*2
		}
		
		for i := 0; i < count; i++ {
			// HP y velocidad
			var hp int
			var speed float64
			
			if w <= 3 {
				hp = 40 + w*10
				speed = 45 + float64(w*5)
			} else {
				hp = 70 + (w-3)*10 
				speed = 65          
			}
			
			ev := SpawnEvent{
				Wave:  w,
				Pos:   model.Position{X: 10, Y: 122},
				HP:    hp,
				Speed: speed,
			}
			
			select {
			case <-ctx.Done():
				log.Println("Wave Generator detenido durante spawn")
				return
			case out <- ev:
			}
			
			var spawnDelay time.Duration
			if w >= 4 {
				spawnDelay = 500 * time.Millisecond 
			} else {
				spawnDelay = 600 * time.Millisecond 
			}
			time.Sleep(spawnDelay)
		}
		
		log.Printf("Oleada %d completada (%d enemigos), esperando antes de siguiente oleada...", w, count)
		
		time.Sleep(5 * time.Second)
	}
	
	log.Println("Wave Generator: Todas las oleadas generadas")
}