---
page_title: "impulsewatch_probe_ips Data Source"
description: |-
  Fetches live ImpulseWatch static global probe IPv4 and IPv6 addresses and CIDRs.
---

# impulsewatch_probe_ips (Data Source)

Fetches live ImpulseWatch global probe static IPv4 & IPv6 CIDRs from `https://fallback.status.impulsewatch.io/probe-ips.json` for direct use in AWS Security Groups, Cloudflare WAF rules, and firewall allowlists.

## Example Usage

```hcl
data "impulsewatch_probe_ips" "all" {}

resource "aws_security_group_rule" "allow_impulsewatch_v4" {
  type              = "ingress"
  from_port         = 443
  to_port           = 443
  protocol          = "tcp"
  cidr_blocks       = data.impulsewatch_probe_ips.all.ipv4_cidrs
  security_group_id = aws_security_group.web.id
}
```
