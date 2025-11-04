package concurrent

import (
	"context"
	"math"
	"time"

	model "juego/domain/model"
)

//procesa balas entrantes, actualiza su movimiento 
// mueve las balas y detecta colisiones con enemigos
func CollisionWorkers(ctx context.Context, shotCh <-chan model.Bullet, collisionCh chan<- model.Bullet, gs *model.GameState) {
	active := make(map[model.ID]*model.Bullet)
	nextID := model.ID(10000)

	ticker := time.NewTicker(16 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case b := <-shotCh:
			nextID++
			b.ID = nextID
			nb := b
			active[nb.ID] = &nb
			gs.AddBullet(&nb) 
		case <-ticker.C:
			nowRemove := make([]model.ID, 0)
			for id, b := range active {
				if !b.Alive {
					nowRemove = append(nowRemove, id)
					continue
				}
				dt := 16.0 / 1000.0
				b.Pos.X += b.Vel.X * dt
				b.Pos.Y += b.Vel.Y * dt

				enemies := gs.GetEnemies()
				hit := false
				for _, e := range enemies {
					if !e.Alive {
						continue
					}
					dx := e.Pos.X - b.Pos.X
					dy := e.Pos.Y - b.Pos.Y
					if math.Hypot(dx, dy) < 8 { 
						gs.ApplyDamageToEnemy(e.ID, b.Damage)
						b.Alive = false
						nowRemove = append(nowRemove, id)
						gs.RemoveBullet(b.ID)
						hit = true
						break
					}
				}
				if hit {
					continue
				}

				if b.Pos.X < -50 || b.Pos.X > 2000 || b.Pos.Y < -50 || b.Pos.Y > 2000 {
					nowRemove = append(nowRemove, id)
					gs.RemoveBullet(b.ID)
				}
			}
			for _, id := range nowRemove {
				delete(active, id)
			}
		}
	}
}
