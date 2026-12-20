---
page_title: "impulsewatch_monitor Resource"
description: |-
  Manages an ImpulseWatch monitor (HTTP/TLS, API Chain, Heartbeat, Security, DNS, Domain, DNSBL, TCP, ICMP, Mail [SMTP/IMAP/POP3], UDP).
---

# impulsewatch_monitor (Resource)

Manages a multi-region monitor in ImpulseWatch. Valid `type` values are `http`, `api`, `heartbeat`, `security`, `dns`, `domain`, `dnsbl`, `tcp`, `icmp`, `udp`, `smtp`, `imap`, and `pop3` (TLS/SSL expiry checks are configured via `config_json` on `http` monitors).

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
