---
page_title: "impulsewatch_database Resource - impulsewatch"
subcategory: ""
description: |-
  Manages an ImpulseWatch zero-PII Database Monitor (PostgreSQL, MySQL/MariaDB, or Valkey/Redis).
---

# impulsewatch_database (Resource)

Manages a monitored PostgreSQL, MySQL/MariaDB, or Valkey/Redis database in ImpulseWatch using either encrypted **Remote TLS** polling or **Outbound Agent-Push** for private VPC databases. Available on **Pro (1 DB)**, **Agency (10 DBs)**, and **Scale (50 DBs)** plans.

## Example Usage

```hcl
resource "impulsewatch_database" "prod_pg" {
  name              = "Production PostgreSQL"
  engine            = "postgres"
  collection_mode   = "remote_tls"
  dsn               = var.postgres_readonly_uri
  interval_sec      = 60
  alert_preset      = "intermediate"
  notify_on_warning = false
}

resource "impulsewatch_database" "cache_valkey" {
  name            = "Session Valkey"
  engine          = "valkey"
  collection_mode = "remote_tls"
  dsn             = var.valkey_tls_uri
  alert_preset    = "standard"
}
```

## Schema

### Required

- `name` (String) Display name for the monitored database.

### Optional

- `engine` (String) Database engine: `postgres` (default), `mysql`, or `valkey`. Changing forces replacement.
- `collection_mode` (String) `remote_tls` (default) or `agent_push`. Changing forces replacement.
- `dsn` (String, Sensitive) Encrypted TLS connection URI (required for `remote_tls`; encrypted with tenant-bound AES-256-GCM at rest).
- `interval_sec` (Number) Polling interval in seconds (`30` to `3600`, default `60`).
- `paused` (Boolean) Pause monitoring without deleting telemetry snapshots (default `false`).
- `alert_preset` (String) Warning vs Critical alert preset: `standard` (default), `intermediate`, or `full`.
- `notify_on_warning` (Boolean) Also notify Alert Channels on Warning transitions (default `false`; Critical/Down always notify).

### Read-Only

- `id` (String) Unique UUID of the monitored database.
- `host_display` (String) Sanitized database hostname.
- `port` (Number) Database port.
- `database_name` (String) Monitored database or keyspace name.
- `status` (String) Current evaluated health status (`pending`, `up`, `warning`, `down`, `paused`).
- `push_token` (String, Sensitive) Scoped Outbound Agent-Push token (populated once on creation when `collection_mode = "agent_push"`).
