# Terraform Provider for ImpulseWatch

Official GPG-signed HashiCorp Terraform Plugin Framework provider (`v1.2.0`, `registry.terraform.io/ImpulseHosting/impulsewatch`) for **[ImpulseWatch](https://impulsewatch.io)** — manage monitors, **PostgreSQL/MySQL/Valkey databases (`impulsewatch_database`)**, Monitor Groups, **75-vendor Vendor Radar**, alert channels, **Status Pages v2**, maintenance windows, and static probe IP allowlists declaratively as code.

**ImpulseWatch** unifies **5-region quorum uptime** (Post-Quantum mTLS 1.3), **Playwright Chrome synthetics**, **0-credit Live SRE Incident Diagnosis** ("What happened?" + "How to fix it"), **75-vendor Vendor Radar**, **Status Pages v2**, 9-check security, cron heartbeats, and cookie-free RUM on flat-rate plans with **zero per-seat tax**.

**Links:** [Homepage](https://impulsewatch.io) · [Pricing](https://impulsewatch.io/pricing) · [Docs](https://docs.impulsewatch.io) ([Terraform & MCP Guide](https://docs.impulsewatch.io/developers/terraform-mcp)) · [llms.txt](https://impulsewatch.io/llms.txt)

## Quick Start

```hcl
terraform {
  required_providers {
    impulsewatch = {
      source  = "ImpulseHosting/impulsewatch"
      version = "~> 1.2"
    }
  }
}

provider "impulsewatch" {} # reads IMPULSEWATCH_API_KEY

data "impulsewatch_probe_ips" "all" {}

resource "impulsewatch_monitor" "api" {
  name         = "Production API"
  type         = "http"
  target       = "https://api.example.com/healthz"
  interval_sec = 30
  regions      = ["us-central", "us-east", "eu-central"]
}
```

## Resources & Data Sources

- `impulsewatch_monitor`
- `impulsewatch_alert_channel`
- `impulsewatch_status_page`
- `impulsewatch_maintenance_window`
- `impulsewatch_group`
- `impulsewatch_vendor_radar_monitor`
- `impulsewatch_database`
- `data.impulsewatch_probe_ips`

## License

MIT — Practical Objects, LLC dba Impulse Hosting.
