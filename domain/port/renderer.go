package port

import "juego/domain/model"

//Interfaz para renderizar el estado del juego
type Renderer interface {
	Render(s model.GameStateSnapshot)
}
