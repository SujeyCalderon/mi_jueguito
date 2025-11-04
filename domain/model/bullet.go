package model

type Bullet struct {
	ID       ID
	Pos      Position
	Vel      Vector 
	Damage   int
	OwnerID  ID 
	Alive    bool
	TargetID ID 
}
