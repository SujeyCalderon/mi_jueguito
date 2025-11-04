package model

import "sync/atomic"

type Enemy struct {
	ID       ID
	Pos      Position
	HP       int
	Speed    float64 
	Progress float64 
	Alive    bool
	hits int32
}


//crea y devuelve un Enemy inicializado.
func NewEnemy(id ID, x, y float64, hp int, speed float64) *Enemy {
	return &Enemy{
		ID:    id,
		Pos:   Position{X: x, Y: y},
		HP:    hp,
		Speed: speed,
		Alive: true,
	}
}


//aplica daño, actualiza hits atómico y retorna true si muere.
func (e *Enemy) TakeDamage(dmg int) bool {
	atomic.AddInt32(&e.hits, int32(dmg))
	e.HP -= dmg
	if e.HP <= 0 {
		e.Alive = false
		return true
	}
	return false
}
