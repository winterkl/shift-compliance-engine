# Shift Compliance & Petition Engine

Backend service for managing employee shift requests (`petition`) and checking schedules against labor law rules (`tk_template`). Pet project implementing a Workforce Management (WFM) microservice in Go.

It handles three types of schedule requests (`exchange_shift`, `correction_schedule`, and `planned_activity`) using a shared state machine, and validates shift changes against labor regulations (inter-shift rest, weekly continuous rest, weekly hour limits, and monthly FTE hour balances).

## Project Structure

The project uses Clean Architecture. Domain logic and compliance rules are separated from HTTP handlers (`Gin`) and DB repositories (`uptrace/bun` + PostgreSQL). The root `internal/domain` package only holds shared interfaces and basic types without importing child packages.

```text
├── cmd/app/                        # Entrypoint & graceful shutdown
├── config/                         # YAML + ENV config loader (cleanenv)
├── internal/
│   ├── app/                        # DI container, OpenTelemetry & Prometheus setup
│   ├── apperrors/                  # Domain errors mapped to HTTP status codes
│   ├── controller/
│   │   ├── http/v1/                # Gin REST handlers (petitions, tk-template)
│   │   ├── listener/               # In-memory event bus (bell/v2) & event subscribers
│   │   └── middleware/             # Auth, RBAC, recovery, logging
│   ├── domain/
│   │   ├── employee/entity/        # Employee models, roles & exchange limits
│   │   ├── project/entity/         # Project models, settings & exchange links
│   │   ├── tk_template/            # Labor compliance rule engine (IRule, batch checks)
│   │   ├── petition/               # Petition workflows (correction_schedule, exchange_shift, planned_activity)
│   │   ├── schedule/               # Shift, ShiftDay, WorkShift entities & interval helpers
│   │   ├── primitives.go           # Shared types (UserIdentity, LogEvent, Notification)
│   │   ├── dto.go                  # Shared DTOs (pagination, sorting)
│   │   └── interfaces.go           # Infrastructure interfaces (TransactionManager, Logger, Dispatcher, Audit)
│   └── infrastructure/
│       ├── repo/                   # PostgreSQL / Bun repositories
│       └── webapi/                 # External OAuth2 client
├── migrations/                     # PostgreSQL schema migrations
└── pkg/
    ├── trmbun/                     # avito-tech/go-transaction-manager adapter for uptrace/bun
    ├── httpserver/                 # HTTP server wrapper
    ├── postgres/                   # pgdriver / bun setup
    └── types/                      # Custom JSON date/time types
```

## Key Implementation Details

### 1. Labor Compliance Rule Engine (`internal/domain/tk_template`)

Before a schedule change or shift swap is allowed, it is checked against a set of rules implementing the `IRule` interface ([`internal/domain/tk_template/models/model.go`](internal/domain/tk_template/models/model.go)):

* **Inter-Shift Rest ([`rule_inter_shift_rest.go`](internal/domain/tk_template/models/rule_inter_shift_rest.go))**: Checks that rest time between two shifts across adjacent days meets the minimum limit (e.g., >= 12h). If an employee has split shifts on the same day, intervals are merged first.
* **Weekly Continuous Rest ([`rule_continuous_rest.go`](internal/domain/tk_template/models/rule_continuous_rest.go))**: Uses a sliding window to make sure the employee has uninterrupted weekly rest (e.g., >= 42h in any 7-day period), including month boundaries.
* **Monthly Work Balance ([`rule_month_balance.go`](internal/domain/tk_template/models/rule_month_balance.go))**: Checks total scheduled hours against the monthly norm adjusted for the employee's rate (`0.25` - `1.0 FTE`) and subtracts absences (vacations, sick leaves).
* **Weekly Hours & Shift Duration ([`rule_hours_per_week.go`](internal/domain/tk_template/models/rule_hours_per_week.go), [`rule_shift_duration.go`](internal/domain/tk_template/models/rule_shift_duration.go))**: Checks max hours per week and min/max shift length.
* **Rule Priority & Batch Checking ([`service.go`](internal/domain/tk_template/models/service.go))**:
    * Settings are resolved by priority: `Employee Override -> Project Template -> Default Template`.
    * `CheckPetition` validates a single request, while `CheckBatchPetition` preloads schedules and templates into a local cache (`batchCheckCache`) to validate multiple shift exchange candidates at once without hitting N+1 queries.

### 2. Petition Workflows & State Machine (`internal/domain/petition`)

All requests share a base model ([`entity/petition.go`](internal/domain/petition/entity/petition.go)) with comments, watchers, approvers, and field-level audit history (`petition_changes`), with 3 specific workflows:

* **Shift Exchange (`exchange_shift`)** ([`usecase/exchange_shift/transition.go`](internal/domain/petition/usecase/exchange_shift/transition.go), [`participate.go`](internal/domain/petition/usecase/exchange_shift/participate.go)):
    * Status flow: `SearchPair -> WaitApprove -> Approved / Declined / Canceled`. Checks project exchange limits, monthly caps, and shift duration rules.
    * On approval, swaps shifts between two operators inside a DB transaction, updates monthly hours, and cancels conflicting open requests for the same dates.
* **Schedule Correction (`correction_schedule`)** ([`usecase/correction_schedule/correction_schedule.go`](internal/domain/petition/usecase/correction_schedule/correction_schedule.go), [`transition.go`](internal/domain/petition/usecase/correction_schedule/transition.go)):
    * Handles schedule edits and extra shifts (`Opened -> InProgress -> WaitFeedback / WaitBossApprove -> Approved / Declined / Delayed / Canceled`).
    * Runs labor compliance checks via `TKTemplateService.CheckPetition` before applying changes to the schedule.
* **Planned Activity (`planned_activity`)** ([`usecase/planned_activity/planned_activity.go`](internal/domain/petition/usecase/planned_activity/planned_activity.go), [`transition.go`](internal/domain/petition/usecase/planned_activity/transition.go)):
    * Schedules intraday events (trainings, meetings, coaching) for a group of employees and splits/inserts shift events (`ScheduleShiftDayEvent`) when approved.
* **Permissions**: Role and status checks for each action are defined in [`entity/exchange_shift/permission.go`](internal/domain/petition/entity/exchange_shift/permission.go), [`entity/correction_schedule/permission.go`](internal/domain/petition/entity/correction_schedule/permission.go), and [`entity/planned_activity/permission.go`](internal/domain/petition/entity/planned_activity/permission.go).

### 3. Transactions & Savepoints (`pkg/trmbun`)

[`pkg/trmbun`](pkg/trmbun) is a custom adapter for [`avito-tech/go-transaction-manager/trm`](https://github.com/avito-tech/go-transaction-manager) working with `uptrace/bun`:

* Use cases run transactions via `trm.Manager.Do(ctx, func(ctx context.Context) error { ... })` so the domain layer doesn't depend on `bun.Tx`.
* Repositories extract the current transaction from `context.Context` using `trmbun.DefaultCtxGetter.DefaultTrOrDB(ctx, r.db)`.
* Supports nested transactions via PostgreSQL `SAVEPOINT`.

### 4. Database & SQL Queries (`internal/infrastructure/repo`)

Repositories in [`internal/infrastructure/repo`](internal/infrastructure/repo) use `uptrace/bun` along with raw SQL for heavier operations:

* **Batch CTE Updates**: [`repo/schedule/shift.go`](internal/infrastructure/repo/schedule/shift.go) and [`repo/schedule/workshift.go`](internal/infrastructure/repo/schedule/workshift.go) use `WITH _data AS (VALUES ...) UPDATE ... FROM _data` to update multiple shifts in a single query.
* **Filtering & Relations**: Petition repositories ([`repo/petition/`](internal/infrastructure/repo/petition)) load related entities (approvers, watchers, comments, audit history, shift days) with role-based filtering subqueries.
* **Migrations**: Full PostgreSQL schema and indexes are in [`migrations/000001_init.up.sql`](migrations/000001_init.up.sql).

## Tech Stack

* **Go** (Gin, Clean Architecture)
* **PostgreSQL** (`uptrace/bun`, `pgdriver`)
* **Transactions**: `avito-tech/go-transaction-manager/trm` (`pkg/trmbun`)
* **Events**: `nuttech/bell/v2`
* **Observability**: OpenTelemetry, Prometheus, `log/slog`
* **Testing**: `stretchr/testify`, `go.uber.org/mock` (`gomock`)

## Running Tests & Building

Unit tests cover the compliance rules, permission checks, event subscribers, and use cases using `gomock` (no DB connection needed):

```bash
go test -count=1 ./...
```

Build the binary:

```bash
go build -o bin/app ./cmd/app
```

To run locally, copy `.env.example` to `.env` and `config/config.example.yaml` to `config/config.yaml`, apply [`migrations/000001_init.up.sql`](migrations/000001_init.up.sql) to PostgreSQL, and run `./bin/app`.