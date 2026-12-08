# Terraform Provider for ImpulseWatch

Official HashiCorp Terraform Plugin Framework provider for **ImpulseWatch** (`registry.terraform.io/ImpulseHosting/impulsewatch`).

Docs: https://docs.impulsewatch.io/developers/terraform-mcp

## Quick Start

```hcl
terraform {
  required_providers {
    impulsewatch = {
      source  = "ImpulseHosting/impulsewatch"
      version = "~> 1.0"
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

## License

MIT — Practical Objects, LLC dba Impulse Hosting.
