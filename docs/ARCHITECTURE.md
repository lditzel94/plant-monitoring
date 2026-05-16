# Architecture

## Philosophy

This project applies **Ports & Adapters** (Hexagonal Architecture) shaped by Go's own idioms. Two principles guide every structural decision:

**Interfaces belong to the consumer, not the implementer.** A package that needs a database declares the interface it requires; the infrastructure package that satisfies it never dictates the contract. This is why all ports live in `internal/domain/`, not in `internal/infrastructure/`.

**Accept interfaces, return structs.** Constructors take interfaces as arguments (enabling substitution) and return concrete types (avoiding unnecessary indirection). Callers depend on what they actually need, nothing more.

These two rules together make the domain and application layers framework-free and straightforward to test.

---

## Layer structure

```
cmd/server/main.go       ← wiring only, no business logic
internal/
  domain/                ← pure Go; imports only the standard library
  application/           ← use cases; imports domain only
  infrastructure/        ← adapters; imports domain + external packages
pkg/                     ← shared utilities with no domain knowledge
```

Dependencies flow inward. `infrastructure` may import `application` and `domain`; `application` may import `domain`; `domain` imports nothing outside the standard library. Breaking this rule is a compile-time error if you keep the layers disciplined.

---

## Domain layer (`internal/domain/`)

Each subdirectory is a **bounded context** — an autonomous slice of the business with its own language and rules:

| Package | Responsibility |
|---|---|
| `plant` | Plant instances and species metadata |
| `sensor` | IoT sensor readings and ingestion |
| `care` | Care events and recurring schedules |
| `alert` | Alert rules and dispatching |
| `health` | AI-generated health assessments |
| `agent` | AI agent coordination |

### Entities

Entities have identity that persists over time. They are plain Go structs — no embedding of framework types, no struct tags for serialisation. Serialisation concerns belong to the infrastructure layer.

```go
// internal/domain/plant/entity.go
type Plant struct {
    ID         string
    SpeciesID  string
    Name       string
    Location   string
    AcquiredAt time.Time
    Status     Status
    Metadata   map[string]string
    CreatedAt  time.Time
    UpdatedAt  time.Time
}
```

### Value objects

Value objects carry meaning without a persistent identity. They are compared by value, not by reference. In Go this maps naturally to named types and plain structs:

- `plant.Status` — a named `string` type with an `IsValid()` method encoding the allowed states
- `plant.CareInstructions` — species-level care guidance; replaced as a whole, never partially mutated
- `plant.OptimalConditions` — sensor thresholds for a species; pure data, no behaviour
- `sensor.ReadingType` — typed constant distinguishing temperature from humidity, light, and soil moisture

### Ports

Ports are interfaces that allow the domain and application layers to reach outward without depending on external systems. Because interfaces in Go are **defined by the consumer**, ports live in the package that uses them — the domain layer — not in the package that implements them.

```go
// internal/domain/plant/repository.go
// Consumed by the application layer. Implemented in internal/infrastructure/database/.
type Repository interface {
    Create(ctx context.Context, plant *Plant) error
    GetByID(ctx context.Context, id string) (*Plant, error)
    Update(ctx context.Context, plant *Plant) error
    Delete(ctx context.Context, id string) error
    List(ctx context.Context, filter ListFilter) ([]*Plant, error)
    GetByLocation(ctx context.Context, location string) ([]*Plant, error)
}
```

**Persistence ports**

- `plant.Repository`, `plant.SpeciesRepository`
- `sensor.Repository`, `sensor.SensorRepository`
- `care.Repository`, `care.ScheduleRepository`
- `alert.Repository`, `alert.RuleRepository`
- `health.Repository`

**External service ports**

- `sensor.IngestionService`, `sensor.MessageHandler` — MQTT ingestion
- `alert.Dispatcher` — alert notification channels
- `agent.Orchestrator` — AI task coordination
- `agent.LLMClient` — large language model interactions
- `agent.VisionAnalyzer` — image-based plant health analysis
- `agent.ToolRegistry` — MCP-style tool registration for agent actions
- `agent.ResourceProvider` — exposes system resources to agents

---

## Application layer (`internal/application/`)

Services implement use cases by orchestrating domain entities through ports. A service is a stateless struct; its constructor accepts domain ports and returns a concrete type:

```go
// internal/application/plant/service.go
type Service struct {
    plantRepo   plant.Repository
    speciesRepo plant.SpeciesRepository
    uuidGen     uuid.Generator
}

// Returns *Service (concrete), not an interface.
// Callers depend on the concrete type; only internals depend on abstractions.
func NewService(
    plantRepo plant.Repository,
    speciesRepo plant.SpeciesRepository,
    uuidGen uuid.Generator,
) *Service {
    return &Service{plantRepo: plantRepo, speciesRepo: speciesRepo, uuidGen: uuidGen}
}
```

Input to service methods is expressed as Go structs (e.g. `CreatePlantRequest`), not as flat parameter lists. This keeps call sites readable and makes adding optional fields backward-compatible.

Services contain no HTTP, SQL, or MQTT knowledge. They call ports; ports call the outside world.

---

## Infrastructure layer (`internal/infrastructure/`)

Adapters implement domain ports using real external systems:

| Package | What it implements |
|---|---|
| `database/` | All repository ports — raw SQL via `pgx/v5` |
| `mqtt/` | `sensor.IngestionService` — Eclipse Paho client |
| `http/` | Chi HTTP server, JSON handlers, request/response middleware |
| `agent/` | No-op `LLMClient`, `VisionAnalyzer`, `ToolRegistry` (placeholders) |
| `alert/` | `alert.Dispatcher` — log-based dispatcher for development |
| `observability/` | Zap logger, Prometheus metrics, OpenTelemetry tracing |
| `config/` | Viper configuration loader |

Adapters translate between external representations and domain types. A PostgreSQL adapter scans rows into domain structs; an HTTP handler decodes JSON into request types and encodes domain results back to JSON. Each adapter is responsible for this translation at its own boundary.

Adapters must never let infrastructure details leak upward. SQL errors are wrapped with context before they reach the application layer; they must not appear in HTTP responses.

---

## Data flows

### HTTP request

```
HTTP request
  → Chi middleware (logging, metrics)
  → Handler  (infrastructure/http/handlers/)
  → Application service  (application/<context>/service.go)
  → Domain port  (domain/<context>/repository.go)
  → PostgreSQL adapter  (infrastructure/database/)
  → PostgreSQL
```

### MQTT sensor ingestion

```
MQTT message
  → Paho client  (infrastructure/mqtt/client.go)
  → SensorIngestionHandler  (application/sensor/ingestion_handler.go)
  → SensorService  (application/sensor/service.go)
  → sensor.Repository port → PostgreSQL adapter
```

### AI health assessment

```
Health assessment request
  → HealthService  (application/health/service.go)
  → agent.Orchestrator port
  → agent.LLMClient + agent.VisionAnalyzer ports
  → External API adapters  (infrastructure/agent/)
```

---

## Dependency injection

All wiring happens in `cmd/server/main.go` via **uber/fx**. Every component is an `fx.Provide` function; fx resolves the dependency graph at startup and fails fast if anything is missing or ambiguous.

```go
fx.Provide(
    database.NewPostgresPlantRepository,  // satisfies plant.Repository
    plantapp.NewService,                  // receives plant.Repository; returns *Service
    handlers.NewPlantHandler,             // receives *plantapp.Service
)
```

Lifecycle hooks (start, stop) are registered with `fx.Lifecycle`. Components never start themselves; fx calls the hooks in the correct order and reverses them on shutdown.

---

## Error handling

Errors are values. They flow up the call stack explicitly and carry context added at each boundary:

```go
// Wrap with context at every layer crossing.
return nil, fmt.Errorf("create plant: %w", err)
```

- Use `errors.Is()` and sentinel errors for known failure conditions
- Domain errors must not contain infrastructure details (no SQL state, no HTTP codes)
- HTTP handlers map domain errors to status codes at the edge; nothing below the handler layer knows about HTTP

---

## Concurrency

Go's concurrency model shapes the whole runtime behaviour of this service:

**Context propagation.** Every exported function accepts `context.Context` as its first argument. Cancellation, deadlines, and trace metadata flow automatically from the HTTP or MQTT entry point all the way to the database query.

**Goroutine ownership.** Each goroutine has exactly one owner. Shutdown is signaled via `context.Done()` or a dedicated done channel — never by killing goroutines externally. The MQTT client manages its own receive goroutine; the HTTP server drains in-flight requests before closing.

**Stateless services.** Application services hold no mutable state. The database connection pool (`pgxpool.Pool`) is safe for concurrent use by design. There are no application-level mutexes protecting shared data.

**Prefer channels over mutexes.** When goroutines need to coordinate, the first choice is a channel. A mutex is appropriate only when protecting a small, well-defined critical section with no blocking operations inside.

---

## Testability

Because domain and application layers depend only on interfaces, unit tests require no infrastructure. A mock is a plain Go struct:

```go
type mockPlantRepo struct {
    plants map[string]*plant.Plant
}

func (m *mockPlantRepo) Create(_ context.Context, p *plant.Plant) error {
    m.plants[p.ID] = p
    return nil
}
```

`pkg/clock` and `pkg/uuid` expose interfaces for the same reason — time and ID generation are deterministic in tests, realistic in production.
