---
page_title: "ImpulseWatch Provider"
description: |-
  Manage ImpulseWatch monitors, alert channels, status pages, maintenance windows, monitor groups, Vendor Radar subscriptions, and static probe IP allowlists as code.
---

# ImpulseWatch Provider

The official **ImpulseWatch** Terraform Provider lets platform and SRE teams manage 5-region quorum uptime monitors, alert channels, Status Pages v2, maintenance windows, monitor groups, Vendor Radar subscriptions, and static probe IP firewall allowlists declaratively as code.

## Example Usage

```hcl
terraform {
  required_providers {
    impulsewatch = {
      source  = "ImpulseHosting/impulsewatch"
      version = "~> 1.1"
    }
  }
}

provider "impulsewatch" {
  # Reads IMPULSEWATCH_API_KEY from environment by default
}

data "impulsewatch_probe_ips" "all" {}

resource "impulsewatch_alert_channel" "ops_email" {
  name        = "SRE On-Call"
  type        = "email"
  config_json = jsonencode({ to = ["oncall@example.com"] })
}

resource "impulsewatch_monitor" "api" {
  name              = "Production API"
  type              = "http"
  target            = "https://api.example.com/healthz"
  interval_sec      = 30
  regions           = ["us-central", "us-east", "eu-central"]
  alert_channel_ids = [impulsewatch_alert_channel.ops_email.id]
}

resource "impulsewatch_status_page" "public" {
  slug        = "acme-status"
  title       = "Acme System Status"
  monitor_ids = [impulsewatch_monitor.api.id]
}
```

## Schema

### Optional

- `api_key` (String, Sensitive) — ImpulseWatch organization API key (`editor` or `admin`). Defaults to `IMPULSEWATCH_API_KEY`.
- `api_base_url` (String) — Control Plane API base URL (default `https://api.impulsewatch.io`). Defaults to `IMPULSEWATCH_BASE_URL`.
- `probe_ips_url` (String) — Static Probe IPs JSON feed URL (default `https://fallback.status.impulsewatch.io/probe-ips.json`).

## Resources & Data Sources

- `impulsewatch_monitor` — Multi-region uptime, API, heartbeat, security, DNS, domain, DNSBL, TCP, ICMP, UDP, and mail monitors
- `impulsewatch_alert_channel` — Email, Slack, Discord, PagerDuty, Twilio, and signed webhook destinations
- `impulsewatch_status_page` — Public & private Status Pages v2 with custom CNAMEs and Service Layers
- `impulsewatch_maintenance_window` — Scheduled alert-suppressing maintenance windows
- `impulsewatch_group` — Monitor & Vendor Radar groups
- `impulsewatch_vendor_radar_monitor` — External SaaS/Cloud/AI provider monitoring & Early Warning Signals
- `data.impulsewatch_probe_ips` — Live IPv4/IPv6 CIDR feed for firewall allowlisting
