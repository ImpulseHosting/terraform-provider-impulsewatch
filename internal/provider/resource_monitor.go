package provider

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/ImpulseHosting/terraform-provider-impulsewatch/internal/client"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64default"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var (
	_ resource.Resource                = &monitorResource{}
	_ resource.ResourceWithImportState = &monitorResource{}
)

type monitorResource struct {
	client *client.Client
}

type monitorResourceModel struct {
	ID              types.String `tfsdk:"id"`
	Name            types.String `tfsdk:"name"`
	Type            types.String `tfsdk:"type"`
	Target          types.String `tfsdk:"target"`
	IntervalSec     types.Int64  `tfsdk:"interval_sec"`
	TimeoutMS       types.Int64  `tfsdk:"timeout_ms"`
	Regions         types.List   `tfsdk:"regions"`
	AlertChannelIDs types.List   `tfsdk:"alert_channel_ids"`
	ConfigJSON      types.String `tfsdk:"config_json"`
	Status          types.String `tfsdk:"status"`
	HeartbeatToken  types.String `tfsdk:"heartbeat_token"`
}

func NewMonitorResource() resource.Resource {
	return &monitorResource{}
}

func (r *monitorResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_monitor"
}

func (r *monitorResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages an ImpulseWatch monitor (HTTP/TLS, API Chain, Heartbeat, Security, DNS, Domain, DNSBL, TCP, ICMP, Mail [SMTP/IMAP/POP3], UDP).",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:      true,
				Description:   "Unique UUID of the monitor.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"name": schema.StringAttribute{
				Required:    true,
				Description: "Display name of the monitor.",
			},
			"type": schema.StringAttribute{
				Required:      true,
				Description:   "Monitor type: http, api, heartbeat, security, dns, domain, dnsbl, tcp, icmp, udp, smtp, imap, or pop3 (TLS expiry checks are configured via config_json on http monitors).",
				Validators:    []validator.String{stringOneOf("http", "api", "heartbeat", "security", "dns", "domain", "dnsbl", "tcp", "icmp", "udp", "smtp", "imap", "pop3")},
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"target": schema.StringAttribute{
				Required:    true,
				Description: "Target URL, hostname, IP, or identifier.",
			},
			"interval_sec": schema.Int64Attribute{
				Optional:    true,
				Computed:    true,
				Default:     int64default.StaticInt64(60),
				Description: "Check interval in seconds (plan minimum applies: 60s Free, 30s Pro, 15s Agency, 10s Scale).",
			},
			"timeout_ms": schema.Int64Attribute{
				Optional:    true,
				Computed:    true,
				Default:     int64default.StaticInt64(10000),
				Description: "Per-probe timeout in milliseconds.",
			},
			"regions": schema.ListAttribute{
				ElementType: types.StringType,
				Optional:    true,
				Computed:    true,
				Description: "Probe regions (e.g., [\"us-central\", \"us-east\", \"eu-central\"]).",
			},
			"alert_channel_ids": schema.ListAttribute{
				ElementType: types.StringType,
				Optional:    true,
				Description: "Alert channel UUIDs attached to this monitor.",
			},
			"config_json": schema.StringAttribute{
				Optional:    true,
				Sensitive:   true,
				Description: "Optional JSON-encoded monitor type-specific configuration (headers, expected_status, assertions, secret_refs).",
			},
			"status": schema.StringAttribute{
				Computed:    true,
				Description: "Current live monitor status (up, suspect, down, paused, maintenance).",
			},
			"heartbeat_token": schema.StringAttribute{
				Computed:      true,
				Sensitive:     true,
				Description:   "Generated heartbeat ingest token (populated for heartbeat monitors).",
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
		},
	}
}

func (r *monitorResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	cl, ok := req.ProviderData.(*client.Client)
	if !ok {
		resp.Diagnostics.AddError("Unexpected Resource Configure Type", fmt.Sprintf("Expected *client.Client, got %T", req.ProviderData))
		return
	}
	r.client = cl
}

func (r *monitorResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan monitorResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	payload := map[string]any{
		"name":         plan.Name.ValueString(),
		"type":         plan.Type.ValueString(),
		"target":       plan.Target.ValueString(),
		"interval_sec": plan.IntervalSec.ValueInt64(),
		"timeout_ms":   plan.TimeoutMS.ValueInt64(),
	}
	if !plan.Regions.IsNull() && !plan.Regions.IsUnknown() {
		var regions []string
		resp.Diagnostics.Append(plan.Regions.ElementsAs(ctx, &regions, false)...)
		if resp.Diagnostics.HasError() {
			return
		}
		payload["regions"] = regions
	} else {
		payload["regions"] = []string{"us-central", "us-east"}
	}
	if !plan.AlertChannelIDs.IsNull() && !plan.AlertChannelIDs.IsUnknown() {
		var chIDs []string
		resp.Diagnostics.Append(plan.AlertChannelIDs.ElementsAs(ctx, &chIDs, false)...)
		if resp.Diagnostics.HasError() {
			return
		}
		payload["alert_channel_ids"] = chIDs
	}
	if !plan.ConfigJSON.IsNull() && !plan.ConfigJSON.IsUnknown() && plan.ConfigJSON.ValueString() != "" {
		var cfg map[string]any
		if err := json.Unmarshal([]byte(plan.ConfigJSON.ValueString()), &cfg); err != nil {
			resp.Diagnostics.AddError("Invalid config_json", err.Error())
			return
		}
		payload["config"] = cfg
	}

	created, err := r.client.CreateMonitor(ctx, payload)
	if err != nil {
		resp.Diagnostics.AddError("Error creating ImpulseWatch monitor", err.Error())
		return
	}
	syncMonitorState(ctx, &plan, created)
	resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
}

func (r *monitorResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state monitorResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	mon, err := r.client.GetMonitor(ctx, state.ID.ValueString())
	if errors.Is(err, client.ErrNotFound) {
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Error reading ImpulseWatch monitor", err.Error())
		return
	}
	syncMonitorState(ctx, &state, mon)
	resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
}

func (r *monitorResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan monitorResourceModel
	var state monitorResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	payload := map[string]any{
		"name":         plan.Name.ValueString(),
		"target":       plan.Target.ValueString(),
		"interval_sec": plan.IntervalSec.ValueInt64(),
		"timeout_ms":   plan.TimeoutMS.ValueInt64(),
	}
	if !plan.Regions.IsNull() && !plan.Regions.IsUnknown() {
		var regions []string
		resp.Diagnostics.Append(plan.Regions.ElementsAs(ctx, &regions, false)...)
		if resp.Diagnostics.HasError() {
			return
		}
		payload["regions"] = regions
	}
	if !plan.AlertChannelIDs.IsNull() && !plan.AlertChannelIDs.IsUnknown() {
		var chIDs []string
		resp.Diagnostics.Append(plan.AlertChannelIDs.ElementsAs(ctx, &chIDs, false)...)
		if resp.Diagnostics.HasError() {
			return
		}
		payload["alert_channel_ids"] = chIDs
	}
	if !plan.ConfigJSON.IsNull() && !plan.ConfigJSON.IsUnknown() && plan.ConfigJSON.ValueString() != "" {
		var cfg map[string]any
		if err := json.Unmarshal([]byte(plan.ConfigJSON.ValueString()), &cfg); err != nil {
			resp.Diagnostics.AddError("Invalid config_json", err.Error())
			return
		}
		payload["config"] = cfg
	}

	updated, err := r.client.UpdateMonitor(ctx, state.ID.ValueString(), payload)
	if err != nil {
		resp.Diagnostics.AddError("Error updating ImpulseWatch monitor", err.Error())
		return
	}
	syncMonitorState(ctx, &plan, updated)
	resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
}

func (r *monitorResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state monitorResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.client.DeleteMonitor(ctx, state.ID.ValueString()); err != nil {
		resp.Diagnostics.AddError("Error deleting ImpulseWatch monitor", err.Error())
	}
}

func (r *monitorResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

func syncMonitorState(ctx context.Context, model *monitorResourceModel, mon *client.Monitor) {
	model.ID = types.StringValue(mon.ID)
	model.Name = types.StringValue(mon.Name)
	model.Type = types.StringValue(mon.Type)
	model.Target = types.StringValue(mon.Target)
	if mon.IntervalSec > 0 {
		model.IntervalSec = types.Int64Value(mon.IntervalSec)
	}
	if mon.TimeoutMS > 0 {
		model.TimeoutMS = types.Int64Value(mon.TimeoutMS)
	}
	model.Status = types.StringValue(mon.Status)
	if len(mon.Regions) > 0 {
		if listVal, d := types.ListValueFrom(ctx, types.StringType, mon.Regions); !d.HasError() {
			model.Regions = listVal
		}
	}
	if mon.AlertChannelIDs != nil {
		syncStringList(ctx, &model.AlertChannelIDs, mon.AlertChannelIDs)
	}
	if mon.Heartbeat != nil && mon.Heartbeat.IngestToken != "" {
		model.HeartbeatToken = types.StringValue(mon.Heartbeat.IngestToken)
	} else if model.HeartbeatToken.IsUnknown() {
		model.HeartbeatToken = types.StringNull()
	}
}
