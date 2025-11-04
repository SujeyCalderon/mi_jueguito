package concurrent

import (
	"context"
	"math"
	"time"

	model "juego/domain/model"
)

type TowerFireRequest struct {
	TowerID  model.ID
	Pos      model.Position
	Range    float64
	Damage   int
	FireRate float64
}

//gestiona solicitudes de disparo de torres, busca objetivos, genera balas y aplica tiempos de espera.
func TowerWorkerPool(ctx context.Context, reqCh <-chan TowerFireRequest, shotCh chan<- model.Bullet, gs *model.GameState) {
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()

	cooldowns := make(map[model.ID]time.Time) // Control de disparo por torre

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		Loop:
			for {
				select {
				case req := <-reqCh:
					now := time.Now()
					last, ok := cooldowns[req.TowerID]
					if ok && now.Sub(last) < time.Duration(float64(time.Second)/req.FireRate) {
						continue
					}
					enemies := gs.GetEnemies()
					var target *model.Enemy
					minDist := math.MaxFloat64
					for _, e := range enemies {
						if !e.Alive {
							continue
						}
						dx := e.Pos.X - req.Pos.X
						dy := e.Pos.Y - req.Pos.Y
						dist := math.Hypot(dx, dy)
						if dist <= req.Range && dist < minDist {
							minDist = dist
							target = e
						}
					}
					if target != nil {
						dirX := target.Pos.X - req.Pos.X
						dirY := target.Pos.Y - req.Pos.Y
						len := math.Hypot(dirX, dirY)
						if len == 0 {
							len = 1
						}
						speed := 220.0
						vel := model.Vector{X: dirX / len * speed, Y: dirY / len * speed}
						b := model.Bullet{
							Pos:      req.Pos,
							Vel:      vel,
							Damage:   req.Damage,
							OwnerID:  req.TowerID,
							Alive:    true,
							TargetID: target.ID,
						}
						select {
						case shotCh <- b:
						default:
						}
						cooldowns[req.TowerID] = now
					}
				default:
					break Loop
				}
			}
		}
	}
}
