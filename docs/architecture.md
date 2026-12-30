# Architecture and engineering decisions

Each service has its own Go module, HTTP listener and Docker image. A caller chooses a port.
The [shared HTTP package](../httpkit/) is compiled into each binary through a local module
replacement. Build Docker images from the repository root so that Go can resolve that dependency.

```mermaid
flowchart LR
    C[HTTP client] --> H[Holidays 8080]
    C --> I[Invoice 8081]
    C --> P[Postal 8082]
    C --> J[JLPT 8083]
    C --> K[Kintai 8084]
    C --> T[Price tracker 8085]
    C --> F[Furigana 8086]
    CSV[Japan Post CSV] -. startup .-> P
    V[Embedded quiz data] --> J
    J -. optional .-> S[JSON checkpoint or PostgreSQL]
    K -. optional .-> D[(Kintai PostgreSQL)]
    T -. scrape .-> M[Marketplace pages]
    F --> A[Dictionary annotator]
```

The [API reference](openapi/README.md) lists each listener and its operations. The JLPT server
serves its browser demo. The Kintai and price dashboards run independently with embedded examples.

## Shared HTTP behavior

A small shared package keeps server timeouts, request limits, JSON errors, logging and graceful
shutdown consistent. Each service still owns its routing, validation and domain model.
A change to the package affects seven binaries, so [CI](../.github/workflows/go-verify.yml)
builds, tests and vets all eight modules. Request logs omit raw paths, queries and bodies to
avoid recording employee and quiz data. That limits diagnostics for individual requests.

## Kintai writes and concurrent approvals

The [server](../kintai-api/server.go) checks bearer roles and employee scope before executing
an operation. The explicit local demo bypasses authentication. Configured tokens are practical for a
small deployment, but operators must handle provisioning and rotation. Use TLS outside loopback.

```mermaid
sequenceDiagram
    participant C as Client
    participant A as Kintai API
    participant DB as PostgreSQL
    C->>A: Submit clock event or leave decision
    A->>A: Check token, role and scope
    A->>DB: Begin and select state FOR UPDATE
    DB-->>A: Current organization state
    A->>A: Validate transition and buffer response
    alt Valid transition
        A->>DB: Update JSONB state and insert any clock events
        A->>DB: Commit
        DB-->>A: Commit acknowledged
        A-->>C: Success
    else Invalid transition
        A->>DB: Roll back
        A-->>C: Validation or conflict error
    end
```

The [PostgreSQL backend](../kintai-api/storage.go) locks one organization row for writes.
Two concurrent approvers therefore cannot both deduct the same leave. The second sees the
completed request and gets a conflict. Separate clock events preserve the original punches.
A database failure returns a service error before the buffered success reaches the caller.

This keeps the same business rules in memory and PostgreSQL. The cost is serializing all
writers and reading the whole organization for each request. For larger organizations, split
employees, attendance and balances into indexed rows and lock only the records in each operation.

## JLPT session durability

The default store loses sessions on restart. A single writer can enable [JSON checkpoints](../jlpt-quiz-api/SESSION_PERSISTENCE.md)
every 30 seconds and on graceful shutdown. A crash can lose the latest answers. For several
replicas, build with `-tags postgres` and configure the PostgreSQL repository. A revision check
prevents two submissions based on the same session state from overwriting each other.

```mermaid
sequenceDiagram
    participant A as Request A
    participant DB as Session repository
    participant B as Request B
    A->>DB: Read session
    DB-->>A: Revision n
    B->>DB: Read session
    DB-->>B: Revision n
    A->>DB: Save if revision equals n
    DB-->>A: Saved at revision n+1
    B->>DB: Save if revision equals n
    DB-->>B: Conflict
```

## Data and calculation choices

| Service | Decision | Consequence |
|---|---|---|
| [Holidays](../holidays-api/) | Calculate dates from calendar rules and equinox approximations. | Check historical exceptions, one-off changes and future dates against the official calendar. |
| [Invoice](../invoice-gen/) | Group whole-yen line totals by tax rate and round tax once per rate. | Summing individually rounded line taxes can give a different total. |
| [Postal](../postal-api/) | Decode the CSV at startup and index normalized codes in memory. | Code lookup uses a map. Substring search scans the data. The 15 fallback records only support a demo. |
| [Price tracker](../price-tracker/) | Fetch outside the store lock. Under the write lock, compare against prior history and publish the price with any alert. | Slow requests leave readers free. History retains 500 observations per product and platform, so older lows eventually drop out. A restart loses changes. |
| [Furigana](../furigana/) | Walk the HTML and annotate eligible text with a replaceable dictionary. | Code and existing ruby markup are preserved. Unknown words and context-dependent readings may require a morphological analyzer. |

See the [coverage and benchmarks](measurements.md) for the measured workloads and their limits.
