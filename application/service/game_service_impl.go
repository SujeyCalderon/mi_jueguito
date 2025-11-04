package service

import (
	"context"
	"log"
	"runtime"
	"sync"
	"time"

	model "juego/domain/model"
	"juego/domain/port"
	"juego/infrastructure/concurrent"
)

type gameService struct {
	gs *model.GameState

	//canales 
	spawnCh     chan concurrent.SpawnEvent
	towerFireCh chan concurrent.TowerFireRequest
	shotCh      chan model.Bullet
	collisionCh chan model.Bullet

	//contexto para cancelar todas las goroutines lanzadas por el servicio
	ctx    context.Context
	cancel context.CancelFunc
	wg     sync.WaitGroup

	mu      sync.Mutex
	stopped bool
}

//Constructor que inicializa GameState, canales y contexto base.
func NewGameService() port.GameService {
	gs := model.NewGameState()
	ctx, cancel := context.WithCancel(context.Background())
	return &gameService{
		gs:          gs,
		spawnCh:     make(chan concurrent.SpawnEvent, 32),
		towerFireCh: make(chan concurrent.TowerFireRequest, 64),
		shotCh:      make(chan model.Bullet, 256),
		collisionCh: make(chan model.Bullet, 256),
		ctx:         ctx,
		cancel:      cancel,
	}
}

//arranca todas las goroutines necesarias para la lógica del juego.
func (s *gameService) Start(parentCtx context.Context) error {
	ctx, cancel := context.WithCancel(parentCtx)
	s.ctx = ctx
	s.cancel = cancel

	// Lanzamiento de 6 goroutines
	s.wg.Add(1)
	go s.runWaveGenerator() 

	s.wg.Add(1)
	go s.runTowerWorkerPool()

	s.wg.Add(1)
	go s.runCollisionWorkers()

	s.wg.Add(1)
	go s.runSpawnConsumer()

	s.wg.Add(1)
	go s.runEnemyMovement()

	s.wg.Add(1)
	go s.runMetricsLoop()

	return nil
}

func (s *gameService) Stop() {
	s.mu.Lock()
	if s.stopped {
		s.mu.Unlock()
		return
	}
	s.stopped = true
	s.mu.Unlock()

	// Cancela el contexto para indicar a todas las goroutines que deben salir.
	s.cancel()


	//FAN-IN: Esperar que TODAS las goroutines terminen
	done := make(chan struct{})
	go s.spawnWaiter(done)

	select {
	case <-done: //Todas terminaron
		log.Println("All goroutines stopped gracefully")
	case <-time.After(2 * time.Second):
		log.Println("Timeout waiting for workers")
	}
}

//helper que espera a que WaitGroup llegue a 0 y notifica cerrando el canal done.
func (s *gameService) spawnWaiter(done chan struct{}) {
	s.wg.Wait()
	close(done)
}

//devuelve una copia del estado actual del juego.
func (s *gameService) Snapshot() model.GameStateSnapshot {
	return s.gs.Snapshot()
}

// procesa comandos desde la interfaz (productor de tareas)
func (s *gameService) CommandFromUI(cmd model.UICommand) {
	if cmd.Kind == model.UIPlaceTower {
		t := &model.Tower{
			Pos:      cmd.Pos,
			Range:    100,
			FireRate: 2.0,
			Damage:   25,
			Cost:     100,
		}
		id, ok := s.gs.TryPlaceTower(t)
		if ok {
			log.Printf("Torre colocada con ID %d en (%.0f, %.0f)", id, cmd.Pos.X, cmd.Pos.Y)
		} else {
			log.Println("No hay suficiente dinero para colocar torre")
		}
	}
}

func (s *gameService) Update(dt float64) {
	towers := s.gs.GetTowers()
	// Para cada torre, enviar petición al Worker Pool
	//peteciones de disparo
	for _, t := range towers {
		req := concurrent.TowerFireRequest{
			TowerID:  t.ID,
			Pos:      t.Pos,
			Range:    t.Range,
			Damage:   t.Damage,
			FireRate: t.FireRate,
		}
		select {
		case s.towerFireCh <- req:
			// Para cada torre, enviar petición al Worker Pool
		default:
			// canal lleno -> solicitud descartada (decisión de diseño)
		}
	}
}

// ejecuta el generador de oleadas que emite SpawnEvents al spawnCh.
func (s *gameService) runWaveGenerator() {
	defer s.wg.Done()
	concurrent.WaveGenerator(s.ctx, s.spawnCh)
}

//ejecuta el pool de trabajadores que procesa requests de torres y emite balas
func (s *gameService) runTowerWorkerPool() {
	defer s.wg.Done()
	concurrent.TowerWorkerPool(s.ctx, s.towerFireCh, s.shotCh, s.gs)
}

//ejecuta workers que detectan colisiones entre balas y enemigos, emitiendo resultados.
func (s *gameService) runCollisionWorkers() {
	defer s.wg.Done()
	concurrent.CollisionWorkers(s.ctx, s.shotCh, s.collisionCh, s.gs)
}

//añade enemigos al GameState (consumidor)
func (s *gameService) runSpawnConsumer() {
	defer s.wg.Done()
	for {
		select {
		case <-s.ctx.Done():
			return
		case ev := <-s.spawnCh:
			e := model.NewEnemy(0, ev.Pos.X, ev.Pos.Y, ev.HP, ev.Speed)
			s.gs.AddEnemy(e)
			s.gs.SetWave(ev.Wave)
		}
	}
}

//loop que actualiza la posición de los enemigos
func (s *gameService) runEnemyMovement() {
	defer s.wg.Done()
	ticker := time.NewTicker(16 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-s.ctx.Done():
			return
		case <-ticker.C:
			s.gs.MoveEnemies(0.016)
		}
	}
}

//loop periódico que actualiza métricas 
func (s *gameService) runMetricsLoop() {
	defer s.wg.Done()
	ticker := time.NewTicker(500 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case <-s.ctx.Done():
			return
		case <-ticker.C:
			s.gs.SetMetrics(runtime.NumGoroutine(), 60)
		}
	}
}
