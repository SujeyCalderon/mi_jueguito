package port

import (
	"context"

	model "juego/domain/model"
)

//Interfaz del servicio del juego con las operaciones principales.
type GameService interface {
	Start(ctx context.Context) error
	Stop()
	Snapshot() model.GameStateSnapshot
	CommandFromUI(cmd model.UICommand)
	Update(dt float64)
}
