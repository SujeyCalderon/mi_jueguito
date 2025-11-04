package model

type Tower struct {
	ID       ID
	Pos      Position
	Range    float64
	FireRate float64 
	Cooldown float64 
	Damage   int
	Cost     int
}
