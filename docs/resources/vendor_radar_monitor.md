---
page_title: "impulsewatch_vendor_radar_monitor Resource"
description: |-
  Subscribes an ImpulseWatch workspace to an external SaaS, Cloud, VPS, Payment, or AI provider in Vendor Radar.
---

# impulsewatch_vendor_radar_monitor (Resource)

Subscribes an ImpulseWatch workspace to an external provider in Vendor Radar for outage alerting, pre-official Early Warning Signals, and status page dependency embedding.

## Example Usage

```hcl
resource "impulsewatch_vendor_radar_monitor" "stripe" {
  vendor_slug                      = "stripe"
  display_name                     = "Stripe Payments"
  selected_components              = ["API", "Checkout"]
  alert_channel_ids                = [impulsewatch_alert_channel.ops_email.id]
  status_page_ids                  = [impulsewatch_status_page.public.id]
  early_warning_sensitivity        = "high_confidence"
  notify_on_early_warning          = true
  show_early_warning_on_status_page = false
}
```

## Schema

### Required

- `vendor_slug` (String) — Catalog slug of the external provider (e.g., `stripe`, `cloudflare`, `aws`, `openai`, `vultr`). Changing this forces replacement.

### Optional

- `display_name` (String) — Custom label for this vendor in the dashboard and status pages.
- `selected_components` (List of String) — Optional component names or IDs to filter alerts (omit to track all components).
- `alert_channel_ids` (List of String) — Alert channel UUIDs notified on transitions and Early Warning Signals.
- `status_page_ids` (List of String) — Status Page v2 UUIDs where this provider is embedded under Third-Party Dependencies.
- `notify_on_degraded` (Boolean, default `true`) — Send alerts on Degraded status.
- `notify_on_outage` (Boolean, default `true`) — Send alerts on Partial or Major Outage.
- `notify_on_maintenance` (Boolean, default `false`) — Send alerts for planned upstream maintenance.
- `notify_on_recovery` (Boolean, default `true`) — Send alerts on recovery to Operational.
- `notify_on_early_warning` (Boolean, default `true`) — Send pre-official Early Warning Signals.
- `early_warning_sensitivity` (String, default `high_confidence`) — Allowed values: `high_confidence`, `all`, `off`.
- `show_early_warning_on_status_page` (Boolean, default `false`) — Show Early Warning badges on linked public status pages.
- `paused` (Boolean, default `false`) — Pause alert notifications for this vendor subscription.

### Read-Only

- `id` (String) — Unique UUID of the Vendor Radar monitor subscription.

## Import

```bash
terraform import impulsewatch_vendor_radar_monitor.stripe <vendor_radar_monitor_uuid>
```
