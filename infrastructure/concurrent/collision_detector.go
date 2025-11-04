package concurrent

import (
	"context"
	"math"
	"time"
	model "juego/domain/model"
)

// procesa balas entrantes, actualiza su movimiento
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
			// Crear nueva bala con ID único
			nextID++
			newBullet := &model.Bullet{
				ID:       nextID,
				Pos:      b.Pos,
				Vel:      b.Vel,
				Damage:   b.Damage,
				OwnerID:  b.OwnerID,
				Alive:    true,
				TargetID: b.TargetID,
			}
			active[nextID] = newBullet
			
		case <-ticker.C:
			nowRemove := make([]model.ID, 0)
			
			// Crear lista de balas para sincronizar con GameState (solo para rendering)
			bulletsToSync := make([]*model.Bullet, 0, len(active))
			
			for id, b := range active {
				if !b.Alive {
					nowRemove = append(nowRemove, id)
					continue
				}

				dt := 16.0 / 1000.0
				
				// Actualizar posición directamente en el mapa local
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
						hit = true
						break
					}
				}

				if hit {
					continue
				}

				// Verificar límites del mapa
				if b.Pos.X < -50 || b.Pos.X > 2000 || b.Pos.Y < -50 || b.Pos.Y > 2000 {
					nowRemove = append(nowRemove, id)
					b.Alive = false
					continue
				}
				
				// Esto evita el data race porque GameState nunca accede a las balas originales
				bulletsToSync = append(bulletsToSync, &model.Bullet{
					ID:       b.ID,
					Pos:      model.Position{X: b.Pos.X, Y: b.Pos.Y},
					Vel:      model.Vector{X: b.Vel.X, Y: b.Vel.Y},
					Damage:   b.Damage,
					OwnerID:  b.OwnerID,
					Alive:    b.Alive,
					TargetID: b.TargetID,
				})
			}

			// Sincronizar balas con GameState de forma segura
			gs.SyncBullets(bulletsToSync)

			// Remover balas inactivas del mapa local
			for _, id := range nowRemove {
				delete(active, id)
			}
		}
	}
}