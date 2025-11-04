**Autor:** Sujey Calderón  
**Tecnologías:** Go 1.20+, Ebiten (github.com/hajimehoshi/ebiten/v2), golang.org/x/image  
**Propósito:** Implementar una aplicación concurrente en Go con UI 2D usando Ebiten para demostrar goroutines, canales, sincronización y patrones de concurrencia.

---

## Resumen del proyecto

Juego tipo *Tower Defense* donde oleadas de enemigos avanzan por un camino y el jugador coloca torres con el ratón para defender la base.  
El proyecto demuestra concurrencia real en Go:

- Enemigos generados por una goroutine productora (`WaveGenerator`).
- Torres que funcionan como *worker pool* y generan balas por canal.
- Detector/gestor de colisiones que procesa balas y aplica daño de forma concurrente.
- Movimiento de enemigos ejecutado en una goroutine separada (ticking ~60Hz).
- `GameState` protegido por mutex y métodos públicos para accesos seguros.
- Cancelación y cierre ordenado con `context.Context` y `sync.WaitGroup`.

Interfaz:
- Ebiten para render y captura de input.
- HUD con Oro, Vida, Oleada, Goroutines y FPS.
- Colocar torre con clic izquierdo en la zona de juego.

---


## Cómo ejecutar (paso a paso)

1. Asegúrate de tener Go 1.20+:
```bash
go version
# debe ser >= go1.20
```

2. En la raíz del proyecto (`juego/`) crea o verifica `go.mod` con algo como:
```go
module juego

go 1.20

require (
    github.com/hajimehoshi/ebiten/v2 v2.6.6
    golang.org/x/image v0.8.0
)
```


3. Descarga dependencias:
```bash
go get github.com/hajimehoshi/ebiten/v2@v2.6.6
go get golang.org/x/image@v0.8.0
go mod tidy
```

4. Ejecuta el juego:
```bash
go run main.go
```

5. Para detectar condiciones de carrera:
```bash
go run -race ./...
```

---

## Controles en el juego

- **Clic izquierdo**: colocar torre si tienes oro suficiente (por defecto: 100).
- HUD muestra:
  - Oro, Vida, Oleada / MaxOleadas
  - Goroutines activas y FPS estimado
- Tras victoria o derrota la ventana se cierra automáticamente después de unos segundos.

---

## Mapeo de responsabilidades (qué hace cada archivo)

- **main.go**: inicializa `GameService`, configura Ebiten y ejecuta el loop.
- **application/service/game_service_impl.go**: orquestador de concurrencia. Crea canales, arranca goroutines nombradas, recibe comandos UI y publica requests de torre.
- **domain/model/**: entidades (Enemy, Tower, Bullet, GameState) y métodos seguros de acceso a estado (`TryPlaceTower`, `GetEnemies`, `AddEnemy`, `ApplyDamageToEnemy`, `Snapshot`, etc.).
- **domain/port/**: interfaces (GameService, Renderer).
- **infrastructure/concurrent/**:
  - `wave_generator.go`: productor de `SpawnEvent` (oleadas).
  - `tower_worker.go`: worker pool que procesa solicitudes de disparo y envía bullets.
  - `collision_detector.go`: mueve balas, detecta colisiones y aplica daño a través de métodos seguros de `GameState`.
- **infrastructure/adapter/render/**:
  - `ebiten_adapter.go`: adapter que implementa el ciclo Update/Draw de Ebiten.
  - `ebiten_renderer.go`: dibuja snapshot del estado.
  - `colors.go`: funciones de color reutilizables para render.
  - `ui.go`: helpers (placeholder para botones/overlays).

---

## Diseño de concurrencia y decisiones clave

- **Canales principales**:
  - `spawnCh` (SpawnEvent) — productor → consumidor que añade enemigos al `GameState`.
  - `towerFireCh` (TowerFireRequest) — `Update()` → tower worker pool.
  - `shotCh` (model.Bullet) — worker → collision workers.
- **Patrones aplicados**:
  - **Producer-Consumer**: `WaveGenerator` → `spawnCh` → `spawnConsumer`.
  - **Worker Pool**: `TowerWorkerPool` (torres como workers).
  - **Fan-out/Fan-in**: balas disparadas por múltiples torres, procesadas por workers de colisión.
- **Sincronización**:
  - `GameState` usa `sync.RWMutex` internamente; **no** accedas a `mu` desde otros paquetes.
  - Métodos públicos para interacciones seguras (`GetEnemies`, `TryPlaceTower`, `ApplyDamageToEnemy`, `SetWave`, `SetMetrics`, `Snapshot`).
- **Cancelación y cierre**:
  - `context.Context` para propagar cancelación.
  - `sync.WaitGroup` para espera ordenada en `Stop()`.
  - Todas las goroutines principales usan funciones nombradas (facilita debugging y testing).

---

## Comandos útiles (resumen rápido)

```bash
# instalar dependencias
go get github.com/hajimehoshi/ebiten/v2@v2.6.6
go get golang.org/x/image@v0.8.0
go mod tidy

# compilar / ejecutar
go run ./...
# o
go run main.go

# detectar data races
go run -race ./...

# verificar build
go build ./...
```

---
