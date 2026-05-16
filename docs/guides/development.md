# Development Guide

## Daily workflow

```bash
make dev        # docker-up + migrate-up + run (one command for full stack)
make test       # unit tests with race detection and coverage
make lint       # golangci-lint
make fmt        # gofmt + goimports
make vet        # go vet
make build      # compile to bin/plant-monitoring
make clean      # remove build artifacts and coverage files
```

## Adding a new feature

The project follows Clean Architecture. Every feature touches three layers in this order:

### 1. Domain — define the entity and its port

Create or extend files in `internal/domain/<context>/`:

```go
// internal/domain/plant/entity.go
type Plant struct {
    ID        string
    Name      string
    SpeciesID string
    CreatedAt time.Time
}
```

Define the port (interface) your infrastructure will implement:

```go
// internal/domain/plant/repository.go
type Repository interface {
    Create(ctx context.Context, plant *Plant) error
    GetByID(ctx context.Context, id string) (*Plant, error)
    List(ctx context.Context) ([]*Plant, error)
}
```

**Rule:** no imports from `application/` or `infrastructure/` here.

### 2. Application — implement the use case

Add a service in `internal/application/<context>/service.go` that depends only on domain ports:

```go
type Service struct {
    repo  plant.Repository
    clock clock.Clock
    uuid  uuid.Generator
}

func (s *Service) CreatePlant(ctx context.Context, name, speciesID string) (*plant.Plant, error) {
    p := &plant.Plant{
        ID:        s.uuid.New(),
        Name:      name,
        SpeciesID: speciesID,
        CreatedAt: s.clock.Now(),
    }
    if err := s.repo.Create(ctx, p); err != nil {
        return nil, fmt.Errorf("create plant: %w", err)
    }
    return p, nil
}
```

### 3. Infrastructure — implement the adapter

Add a repository in `internal/infrastructure/database/`:

```go
type PlantRepository struct {
    db *pgxpool.Pool
}

func (r *PlantRepository) Create(ctx context.Context, p *plant.Plant) error {
    _, err := r.db.Exec(ctx,
        `INSERT INTO plants (id, name, species_id, created_at) VALUES ($1, $2, $3, $4)`,
        p.ID, p.Name, p.SpeciesID, p.CreatedAt,
    )
    return err
}
```

Add an HTTP handler in `internal/infrastructure/http/handlers/`, following the pattern in `plant_handler.go`.

### 4. Wire everything in main.go

Register providers and hook up the handler in `cmd/server/main.go`:

```go
fx.Provide(
    func(db *pgxpool.Pool) plant.Repository {
        return database.NewPlantRepository(db)
    },
    plant.NewService,
    handlers.NewPlantHandler,
),
```

## Database migrations

```bash
make migrate-create NAME=add_plant_images  # creates migrations/NNNNNN_add_plant_images.{up,down}.sql
make migrate-up                            # apply all pending migrations
make migrate-down                          # roll back the last migration
```

Edit the generated SQL files before running `migrate-up`.

## Testing approach

Unit tests live next to the code they test (`_test.go` suffix). Mock domain ports with simple structs — no mocking frameworks are used:

```go
type mockPlantRepo struct {
    plants map[string]*plant.Plant
}

func (m *mockPlantRepo) Create(_ context.Context, p *plant.Plant) error {
    m.plants[p.ID] = p
    return nil
}
```

Domain and application layers are straightforward to test because they have no external dependencies — only interfaces.

## Implementing AI adapters

The domain defines three ports for AI features in `internal/domain/agent/`:

- `LLMClient` — text completion and chat
- `VisionAnalyzer` — image-based plant health analysis
- `ToolRegistry` — MCP-style tool registration for agent actions

No-op implementations live in `internal/infrastructure/agent/noop.go`. Replace them with real adapters (OpenAI, Anthropic, etc.) by implementing the interface and swapping the provider in `cmd/server/main.go`.

## Code conventions

- Wrap errors with context: `fmt.Errorf("list plants: %w", err)`
- Use sentinel errors and `errors.Is()` for known failure modes
- Domain errors must not expose infrastructure details to callers
- Always pass `context.Context` as the first argument
- Prefer channels over mutexes for goroutine communication
- Every goroutine must have a clear shutdown path via context cancellation or a done channel
