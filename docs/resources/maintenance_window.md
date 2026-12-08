---
page_title: "impulsewatch_maintenance_window Resource"
description: |-
  Manages a scheduled ImpulseWatch maintenance window.
---

# impulsewatch_maintenance_window (Resource)

Schedules a maintenance window that suppresses false-positive alerts and publishes maintenance banners on linked status pages.

## Example Usage

```hcl
resource "impulsewatch_maintenance_window" "db_upgrade" {
  title       = "TimescaleDB Primary Upgrade"
  starts_at   = "2026-12-15T04:00:00Z"
  ends_at     = "2026-12-15T05:00:00Z"
  monitor_ids = [impulsewatch_monitor.checkout_api.id]
  message     = "Scheduled database maintenance."
}
```
