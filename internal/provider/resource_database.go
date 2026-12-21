package provider

import (
	"context"
	"errors"
	"fmt"

	"github.com/ImpulseHosting/terraform-provider-impulsewatch/internal/client"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64default"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var (
	_ resource.Resource                = &databaseResource{}
	_ resource.ResourceWithImportState = &databaseResource{}
)

type databaseResource struct {
	client *client.Client
}

type databaseResourceModel struct {
	ID              types.String `tfsdk:"id"`
	Name            types.String `tfsdk:"name"`
	Engine          types.String `tfsdk:"engine"`
	CollectionMode  types.String `tfsdk:"collection_mode"`
	DSN             types.String `tfsdk:"dsn"`
	IntervalSec     types.Int64  `tfsdk:"interval_sec"`
	Paused          types.Bool   `tfsdk:"paused"`
	AlertPreset     types.String `tfsdk:"alert_preset"`
	NotifyOnWarning types.Bool   `tfsdk:"notify_on_warning"`
	HostDisplay     types.String `tfsdk:"host_display"`
	Port            types.Int64  `tfsdk:"port"`
	DatabaseName    types.String `tfsdk:"database_name"`
	Status          types.String `tfsdk:"status"`
	PushToken       types.String `tfsdk:"push_token"`
}

func NewDatabaseResource() resource.Resource {
	return &databaseResource{}
}

func (r *databaseResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_database"
}

func (r *databaseResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages an ImpulseWatch zero-PII Database Monitor (PostgreSQL, MySQL/MariaDB, or Valkey/Redis) via Remote TLS or Outbound Agent-Push.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:      true,
				Description:   "Unique UUID of the monitored database.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"name": schema.StringAttribute{
				Required:    true,
				Description: "Display name for the monitored database (e.g., Production Postgres).",
			},
			"engine": schema.StringAttribute{
				Optional:      true,
				Computed:      true,
				Default:       stringdefault.StaticString("postgres"),
				Description:   "Database engine: postgres, mysql, or valkey.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"collection_mode": schema.StringAttribute{
				Optional:      true,
				Computed:      true,
				Default:       stringdefault.StaticString("remote_tls"),
				Description:   "Telemetry collection mode: remote_tls or agent_push.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"dsn": schema.StringAttribute{
				Optional:    true,
				Sensitive:   true,
				Description: "Encrypted TLS connection URI (required for remote_tls mode; encrypted with tenant-bound AES-256-GCM at rest and never returned by the API).",
			},
			"interval_sec": schema.Int64Attribute{
				Optional:    true,
				Computed:    true,
				Default:     int64default.StaticInt64(60),
				Description: "Polling interval in seconds (30 to 3600).",
			},
			"paused": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Default:     booldefault.StaticBool(false),
				Description: "Pause monitoring without deleting stored telemetry snapshots.",
			},
			"alert_preset": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Default:     stringdefault.StaticString("standard"),
				Description: "Curated Warning vs Critical alert preset: standard, intermediate, or full.",
			},
			"notify_on_warning": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Default:     booldefault.StaticBool(false),
				Description: "Also dispatch Alert Channel notifications on Warning transitions (Critical/Down always notify).",
			},
			"host_display": schema.StringAttribute{
				Computed:    true,
				Description: "Sanitized database hostname.",
			},
			"port": schema.Int64Attribute{
				Computed:    true,
				Description: "Database port.",
			},
			"database_name": schema.StringAttribute{
				Computed:    true,
				Description: "Monitored database or keyspace name.",
			},
			"status": schema.StringAttribute{
				Computed:    true,
				Description: "Current evaluated health status (pending, up, warning, down, paused).",
			},
			"push_token": schema.StringAttribute{
				Computed:      true,
				Sensitive:     true,
				Description:   "Scoped Outbound Agent-Push token (populated once on creation when collection_mode = agent_push).",
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
		},
	}
}

func (r *databaseResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *databaseResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan databaseResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	payload := map[string]any{
		"name":            plan.Name.ValueString(),
		"engine":          plan.Engine.ValueString(),
		"collection_mode": plan.CollectionMode.ValueString(),
		"interval_sec":    plan.IntervalSec.ValueInt64(),
		"alert_preset":    plan.AlertPreset.ValueString(),
	}
	if !plan.DSN.IsNull() && !plan.DSN.IsUnknown() && plan.DSN.ValueString() != "" {
		payload["dsn"] = plan.DSN.ValueString()
	}

	created, err := r.client.CreateDatabase(ctx, payload)
	if err != nil {
		resp.Diagnostics.AddError("Error creating ImpulseWatch database monitor", err.Error())
		return
	}
	db := &created.Database
	if plan.Paused.ValueBool() || plan.NotifyOnWarning.ValueBool() {
		patch := map[string]any{
			"paused": plan.Paused.ValueBool(),
			"alert_rules": map[string]any{
				"preset":            plan.AlertPreset.ValueString(),
				"notify_on_warning": plan.NotifyOnWarning.ValueBool(),
			},
		}
		if updated, uErr := r.client.UpdateDatabase(ctx, db.ID, patch); uErr == nil {
			db = updated
		}
	}
	syncDatabaseState(&plan, db, created.PushToken)
	resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
}

func (r *databaseResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state databaseResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	db, err := r.client.GetDatabase(ctx, state.ID.ValueString())
	if errors.Is(err, client.ErrNotFound) {
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Error reading ImpulseWatch database monitor", err.Error())
		return
	}
	syncDatabaseState(&state, db, state.PushToken.ValueString())
	resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
}

func (r *databaseResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state databaseResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	payload := map[string]any{
		"name":         plan.Name.ValueString(),
		"interval_sec": plan.IntervalSec.ValueInt64(),
		"paused":       plan.Paused.ValueBool(),
		"alert_preset": plan.AlertPreset.ValueString(),
	}
	if !plan.DSN.IsNull() && !plan.DSN.IsUnknown() && plan.DSN.ValueString() != "" && plan.DSN.ValueString() != state.DSN.ValueString() {
		payload["dsn"] = plan.DSN.ValueString()
	}
	updated, err := r.client.UpdateDatabase(ctx, state.ID.ValueString(), payload)
	if err != nil {
		resp.Diagnostics.AddError("Error updating ImpulseWatch database monitor", err.Error())
		return
	}
	syncDatabaseState(&plan, updated, state.PushToken.ValueString())
	resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
}

func (r *databaseResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state databaseResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.client.DeleteDatabase(ctx, state.ID.ValueString()); err != nil {
		resp.Diagnostics.AddError("Error deleting ImpulseWatch database monitor", err.Error())
	}
}

func (r *databaseResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

func syncDatabaseState(m *databaseResourceModel, db *client.DatabaseMonitor, pushToken string) {
	m.ID = types.StringValue(db.ID)
	m.Name = types.StringValue(db.Name)
	if db.Engine != "" {
		m.Engine = types.StringValue(db.Engine)
	}
	if db.CollectionMode != "" {
		m.CollectionMode = types.StringValue(db.CollectionMode)
	}
	if db.IntervalSec > 0 {
		m.IntervalSec = types.Int64Value(int64(db.IntervalSec))
	}
	m.Paused = types.BoolValue(db.Paused)
	if db.AlertRules.Preset != "" {
		m.AlertPreset = types.StringValue(db.AlertRules.Preset)
	}
	m.NotifyOnWarning = types.BoolValue(db.AlertRules.NotifyOnWarning)
	m.HostDisplay = types.StringValue(db.HostDisplay)
	m.Port = types.Int64Value(int64(db.Port))
	m.DatabaseName = types.StringValue(db.DatabaseName)
	m.Status = types.StringValue(db.Status)
	m.PushToken = types.StringValue(pushToken)
}
