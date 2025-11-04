package model

import (
	"sync"
	"time"
)

type GameState struct {
	mu sync.RWMutex

	NextID   ID
	Enemies  map[ID]*Enemy
	Towers   map[ID]*Tower
	Bullets  map[ID]*Bullet
	Money    int
	Life     int
	Wave     int
	MaxWaves int

	Goroutines int
	FPS        int
	LastTick   time.Time
}

func NewGameState() *GameState {
	// Crea y devuelve un estado de juego inicializado.
	return &GameState{
		NextID:   1,
		Enemies:  make(map[ID]*Enemy),
		Towers:   make(map[ID]*Tower),
		Bullets:  make(map[ID]*Bullet),
		Money:    600,
		Life:     100,
		Wave:     0,
		MaxWaves: 5,
	}
}

func (s *GameState) nextID() ID {
	// Genera y devuelve el siguiente ID único.
	s.NextID++
	return s.NextID - 1
}

func (s *GameState) AddEnemy(e *Enemy) ID {
	// Añade un enemigo al estado y devuelve su ID.
	s.mu.Lock()
	defer s.mu.Unlock()
	id := s.nextID()
	e.ID = id
	s.Enemies[id] = e
	return id
}

func (s *GameState) AddTower(t *Tower) ID {
	// Añade una torre al estado y devuelve su ID.
	s.mu.Lock()
	defer s.mu.Unlock()
	id := s.nextID()
	t.ID = id
	s.Towers[id] = t
	return id
}

func (s *GameState) AddBullet(b *Bullet) ID {
	// Añade una bala al estado y devuelve su ID.
	s.mu.Lock()
	defer s.mu.Unlock()
	id := s.nextID()
	b.ID = id
	s.Bullets[id] = b
	return id
}

func (s *GameState) RemoveEnemy(id ID) {
	// Elimina un enemigo por su ID.
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.Enemies, id)
}

func (s *GameState) RemoveBullet(id ID) {
	// Elimina una bala por su ID.
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.Bullets, id)
}

func (s *GameState) MoveEnemies(dt float64) {
	// Actualiza la posición de los enemigos y aplica daños si cruzan.
	s.mu.Lock()
	defer s.mu.Unlock()

	toRemove := make([]ID, 0)

	for id, e := range s.Enemies {
		if !e.Alive {
			continue
		}

		e.Pos.X += e.Speed * dt

		if e.Pos.X > 850 {
			s.Life -= 10
			e.Alive = false
			toRemove = append(toRemove, id)
		}
	}

	for _, id := range toRemove {
		delete(s.Enemies, id)
	}
}

type GameStateSnapshot struct {
	Enemies    []*Enemy
	Towers     []*Tower
	Bullets    []*Bullet
	Money      int
	Life       int
	Wave       int
	MaxWaves   int
	Goroutines int
	FPS        int
}

func (s *GameState) Snapshot() GameStateSnapshot {
	// Devuelve una copia inmutable del estado actual.
	s.mu.RLock()
	defer s.mu.RUnlock()
	snap := GameStateSnapshot{
		Enemies:    make([]*Enemy, 0, len(s.Enemies)),
		Towers:     make([]*Tower, 0, len(s.Towers)),
		Bullets:    make([]*Bullet, 0, len(s.Bullets)),
		Money:      s.Money,
		Life:       s.Life,
		Wave:       s.Wave,
		MaxWaves:   s.MaxWaves,
		Goroutines: s.Goroutines,
		FPS:        s.FPS,
	}
	for _, e := range s.Enemies {
		snap.Enemies = append(snap.Enemies, &Enemy{
			ID:    e.ID,
			Pos:   e.Pos,
			HP:    e.HP,
			Speed: e.Speed,
			Alive: e.Alive,
		})
	}
	for _, t := range s.Towers {
		snap.Towers = append(snap.Towers, &Tower{
			ID:       t.ID,
			Pos:      t.Pos,
			Range:    t.Range,
			FireRate: t.FireRate,
			Damage:   t.Damage,
		})
	}
	for _, b := range s.Bullets {
		snap.Bullets = append(snap.Bullets, &Bullet{
			ID:      b.ID,
			Pos:     b.Pos,
			Vel:     b.Vel,
			Damage:  b.Damage,
			OwnerID: b.OwnerID,
			Alive:   b.Alive,
		})
	}
	return snap
}

func (s *GameState) GetTowers() []*Tower {
	// Devuelve copias de las torres actuales.
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]*Tower, 0, len(s.Towers))
	for _, t := range s.Towers {
		out = append(out, &Tower{
			ID:       t.ID,
			Pos:      t.Pos,
			Range:    t.Range,
			FireRate: t.FireRate,
			Damage:   t.Damage,
			Cost:     t.Cost,
		})
	}
	return out
}

func (s *GameState) GetEnemies() []*Enemy {
	// Devuelve copias de los enemigos actuales.
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]*Enemy, 0, len(s.Enemies))
	for _, e := range s.Enemies {
		out = append(out, &Enemy{
			ID:    e.ID,
			Pos:   e.Pos,
			HP:    e.HP,
			Speed: e.Speed,
			Alive: e.Alive,
		})
	}
	return out
}

func (s *GameState) GetBullets() []*Bullet {
	// Devuelve copias de las balas actuales.
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]*Bullet, 0, len(s.Bullets))
	for _, b := range s.Bullets {
		out = append(out, &Bullet{
			ID:      b.ID,
			Pos:     b.Pos,
			Vel:     b.Vel,
			Damage:  b.Damage,
			OwnerID: b.OwnerID,
			Alive:   b.Alive,
		})
	}
	return out
}

func (s *GameState) TryPlaceTower(t *Tower) (ID, bool) {
	// Intenta colocar una torre si hay dinero
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.Money < t.Cost {
		return 0, false
	}
	id := s.nextID()
	t.ID = id
	s.Towers[id] = t
	s.Money -= t.Cost
	return id, true
}

func (s *GameState) SetWave(w int) {
	// Actualiza la ola actual.
	s.mu.Lock()
	defer s.mu.Unlock()
	s.Wave = w
}

func (s *GameState) AddMoney(amount int) {
	// Añade dinero al jugador.
	s.mu.Lock()
	defer s.mu.Unlock()
	s.Money += amount
}

func (s *GameState) ApplyDamageToEnemy(id ID, dmg int) bool {
	// Aplica daño a un enemigo y maneja su muerte; devuelve si murió.
	s.mu.Lock()
	defer s.mu.Unlock()
	e, ok := s.Enemies[id]
	if !ok || !e.Alive {
		return false
	}
	e.HP -= dmg
	if e.HP <= 0 {
		e.Alive = false
		delete(s.Enemies, id)
		s.Money += 15
		return true
	}
	return false
}

func (s *GameState) SetMetrics(goroutines, fps int) {
	// Actualiza métricas internas (goroutines y fps).
	s.mu.Lock()
	defer s.mu.Unlock()
	s.Goroutines = goroutines
	s.FPS = fps
}
