---
page_title: "impulsewatch_monitor Resource"
description: |-
  Manages an ImpulseWatch monitor (HTTP, API Chain, Chrome Synthetic, Heartbeat, SSL, Security, DNS, Domain, DNSBL, TCP, ICMP, UDP).
---

# impulsewatch_monitor (Resource)

Manages a multi-region monitor in ImpulseWatch.

## Example Usage

```hcl
resource "impulsewatch_monitor" "checkout_api" {
  name         = "Checkout API"
  type         = "http"
  target       = "https://api.example.com/v1/health"
  interval_sec = 30
  timeout_ms   = 8000
  regions      = ["us-central", "us-east", "eu-central"]
  config_json  = jsonencode({ expected_status = [200] })
}
```

## Import

```bash
terraform import impulsewatch_monitor.checkout_api <monitor_uuid>
```
