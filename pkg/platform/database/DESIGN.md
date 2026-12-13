# Database library

The database library connects a lab service to its PostgreSQL database and applies the service's migrations. It traces database calls without query arguments or error messages, because they can contain CDR data and personal information.

## Context

```mermaid
flowchart LR
  service["Lab service<br>[External system]"]
  library["Database library<br>[System]"]
  postgres["PostgreSQL<br>[External system]"]

  service -- "Opens its database and applies its migrations<br>Go calls" --> library
  library -- "Runs the queries and migrations<br>PostgreSQL protocol" --> postgres

  classDef system fill:#1168bd,color:#fff,stroke:#0b4884
  classDef external fill:#999,color:#fff,stroke:#6b6b6b
  class library system
  class service,postgres external
```

## Library specifications

| Library | Specification |
|---|---|
| `pkg/platform/telemetry` | [Telemetry library](../telemetry/DESIGN.md) |

## Goals

- One way for every lab service to connect to its database and apply its migrations.
- No CDR data or personal information in database spans.

## Non-goals

- A service's migrations, roles and tables. The service supplies them ([ADR 0020][adr-0020]).
- A deployment's databases and users. The deployment's operator supplies them ([ADR 0020][adr-0020]).

## Connection

- <a id="dbase-0001"></a>**DBASE-0001** A service takes its database connection from the libpq environment variables. For example, `PGHOST` sets the server and `PGDATABASE` sets the database. ([Judgement: one PostgreSQL database for each service (ADR 0002)](../../../docs/adr/0002-data-store.md))

## Migrations

- <a id="dbase-0002"></a>**DBASE-0002** A service applies its migrations at its start only when `DATABASE_MIGRATE_ON_START` is `true`. When the variable is unset or `false`, the service does not migrate. ([Judgement: one PostgreSQL database for each service (ADR 0002)](../../../docs/adr/0002-data-store.md); [Judgement: the migrations of a service create its roles (ADR 0020)](../../../docs/adr/0020-service-migrations-create-roles-and-the-operator-creates-users.md))
- <a id="dbase-0003"></a>**DBASE-0003** The migrations hold a PostgreSQL advisory lock while they run. For example, when two processes migrate the same database at the same time, the second process waits and each migration applies once. ([Judgement: one PostgreSQL database for each service (ADR 0002)](../../../docs/adr/0002-data-store.md))

## Telemetry

- <a id="dbase-0004"></a>**DBASE-0004** A database span contains the SQL text with its placeholders, and no query arguments. ([Judgement: one PostgreSQL database for each service (ADR 0002)](../../../docs/adr/0002-data-store.md); [Judgement: OpenTelemetry for traces, metrics and logs (ADR 0006)](../../../docs/adr/0006-telemetry.md))
- <a id="dbase-0005"></a>**DBASE-0005** The span of a failed query contains the error's SQLSTATE, not its message. For example, a value that is not a UUID produces `22P02` in the span, with no value. ([Judgement: one PostgreSQL database for each service (ADR 0002)](../../../docs/adr/0002-data-store.md); [Judgement: OpenTelemetry for traces, metrics and logs (ADR 0006)](../../../docs/adr/0006-telemetry.md))
- <a id="dbase-0006"></a>**DBASE-0006** The pool sends its statistics as metrics, one series each, and no per-query metrics: `pgxpool.acquires`, `pgxpool.acquire_duration`, `pgxpool.acquired_connections`, `pgxpool.canceled_acquires`, `pgxpool.constructing_connections`, `pgxpool.empty_acquire`, `pgxpool.empty_acquire_wait_time`, `pgxpool.idle_connections`, `pgxpool.max_connections`, `pgxpool.max_idle_destroys`, `pgxpool.max_lifetime_destroys`, `pgxpool.new_connections` and `pgxpool.total_connections`. A query's span records its duration. ([Judgement: metrics only for the state of the process](../telemetry/DESIGN.md#tele-0013))

## Judgements

None.

## Withdrawn

None.

[adr-0020]: ../../../docs/adr/0020-service-migrations-create-roles-and-the-operator-creates-users.md
