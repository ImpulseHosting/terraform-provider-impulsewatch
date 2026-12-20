---
page_title: "impulsewatch_group Resource"
description: |-
  Manages an ImpulseWatch Monitor Group for dashboard filtering, bulk actions, and Vendor Radar grouping.
---

# impulsewatch_group (Resource)

Manages an ImpulseWatch Monitor Group that organizes monitors and Vendor Radar dependencies under a shared label and badge color.

## Example Usage

```hcl
resource "impulsewatch_group" "production_core" {
  name               = "Production Core"
  description        = "Customer-facing APIs and critical payment dependencies"
  color              = "#2563eb"
  monitor_ids        = [impulsewatch_monitor.checkout_api.id]
  vendor_monitor_ids = [impulsewatch_vendor_radar_monitor.stripe.id]
}
```

## Schema

### Required

- `name` (String) — Display name of the monitor group.

### Optional

- `description` (String) — Optional description of the services in this group.
- `color` (String) — Badge hex color shown on dashboard pills (default `#2563eb`).
- `monitor_ids` (List of String) — Monitor UUIDs belonging to this group.
- `vendor_monitor_ids` (List of String) — Vendor Radar monitor UUIDs belonging to this group.

### Read-Only

- `id` (String) — Unique UUID of the monitor group.

## Import

```bash
terraform import impulsewatch_group.production_core <group_uuid>
```
