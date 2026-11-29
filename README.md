# Domainry ORM

`domainry-orm` provides the small, domain-neutral SQL infrastructure shared by
Domainry services and embedded modules.

It owns SQL execution contracts, safe identifier handling, schema-qualified
table names, placeholders, and statement fragments. Product repositories,
business schemas, migrations, workspace policy, and transaction workflows stay
with their owning modules.

## Packages

- `sqlhost`: narrow `database/sql` execution and transaction contracts.
- `dialect`: portable SQL identifier, table, placeholder, and insert behavior.
- `query`: parameterized SELECT/INSERT/UPDATE/DELETE construction across
  SQLite, PostgreSQL and MySQL. See [`query/README.md`](query/README.md).
- `schema`: portable, domain-neutral table, column, index, and ALTER declarations.
- `recordschema`: Domainry Record table conventions, including workspace and
  audit system columns.
- `batch`: database-parameter budget and statement batch calculation.
- `migration`: source-owned migration and physical baseline declarations.
- `postgres`: PostgreSQL capability probes, retry, and safe failure classification.

## Observability boundary

ORM is an embedded library, not a deployable service. It must not open an HTTP
listener, publish its own `/metrics` endpoint, register a Monitoring target, or
install a second tracing provider.

The host owns observability at the real SQL execution boundary. Database
handles passed to ORM execution packages must be opened through Foundation's
`telemetry.OpenObservedSQL` or `telemetry.WrapSQLConnector`. That single driver
boundary records bounded query and transaction latency/outcome histograms and
`SQL <operation>` client spans for ORM migrations, probes, transactions, and
queries. SQL values are excluded, and table, query, tenant, and resource names
are not metric labels.

This avoids both blind spots and duplicate counting: ORM renders and executes
through the host-owned database handle, while the host's one operations
endpoint exports the resulting SQL metrics. Monitoring discovers only the host
process; there is deliberately no `orm` service target.
