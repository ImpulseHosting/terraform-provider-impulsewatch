---
page_title: "impulsewatch_alert_channel Resource"
description: |-
  Manages an ImpulseWatch alert channel (Email, Slack, Discord, Teams, PagerDuty, Opsgenie, Twilio SMS/Voice, Webhook).
---

# impulsewatch_alert_channel (Resource)

Manages an alert delivery channel in ImpulseWatch. Channel configuration secrets are marked `Sensitive`.

## Example Usage

```hcl
resource "impulsewatch_alert_channel" "pagerduty" {
  name        = "PagerDuty Primary"
  type        = "pagerduty"
  enabled     = true
  config_json = jsonencode({ routing_key = var.pagerduty_routing_key })
}
```
