# schema

`schema` declares portable, domain-neutral DDL. It renders table, column,
index, and ALTER operations for SQLite, PostgreSQL, and MySQL without adding
product or Record conventions.

```go
table := schema.NewTable(renderer, "migration_lock").
    Columns(
        schema.Column("name", schema.TextKey(255)).NotNull(),
        schema.Column("acquired_at", schema.BigInt()).NotNull(), // UTC Unix milliseconds
    ).
    PrimaryKey("name")
```

Use `recordschema.NewTable` when a table is a Domainry Record and therefore
requires the canonical workspace, identity, timestamp, deletion, extension,
and actor columns.

Tables declaring an auto-increment `id` use a stable physical field order:
`id`, single-column unique business IDs, scope IDs, references, business
attributes, state/concurrency fields, audit timestamps, audit actors, and
large payloads. Fields within a group retain their source order. The same
ordering is used by `Build` and `PhysicalTable`. `OrderColumnNames` exposes
this policy to source-owned DDL adapters. Use `IdentityColumns` for business
identities whose unique index is declared separately. JSON payload fields
(`*_json`) are grouped at the end. Generic tables without a generated
row ID retain their declared order.
