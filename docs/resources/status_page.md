---
page_title: "impulsewatch_status_page Resource"
description: |-
  Manages an ImpulseWatch Status Page v2 (subdomain or custom domain).
---

# impulsewatch_status_page (Resource)

Manages a Cloudflare-Edge-cached Status Page v2 in ImpulseWatch.

## Example Usage

```hcl
resource "impulsewatch_status_page" "main" {
  slug          = "acme"
  title         = "Acme Cloud Status"
  custom_domain = "status.acme.com"
  white_label   = true
  monitor_ids   = [impulsewatch_monitor.checkout_api.id]
}
```
