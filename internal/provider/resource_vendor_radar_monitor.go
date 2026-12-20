package provider

import (
	"context"
	"errors"
	"fmt"

	"github.com/ImpulseHosting/terraform-provider-impulsewatch/internal/client"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var (
	_ resource.Resource                = &vendorRadarMonitorResource{}
	_ resource.ResourceWithImportState = &vendorRadarMonitorResource{}
)

type vendorRadarMonitorResource struct {
	client *client.Client
}

type vendorRadarMonitorResourceModel struct {
	ID                           types.String `tfsdk:"id"`
	VendorSlug                   types.String `tfsdk:"vendor_slug"`
	DisplayName                  types.String `tfsdk:"display_name"`
	SelectedComponents           types.List   `tfsdk:"selected_components"`
	AlertChannelIDs              types.List   `tfsdk:"alert_channel_ids"`
	StatusPageIDs                types.List   `tfsdk:"status_page_ids"`
	NotifyOnDegraded             types.Bool   `tfsdk:"notify_on_degraded"`
	NotifyOnOutage               types.Bool   `tfsdk:"notify_on_outage"`
	NotifyOnMaintenance          types.Bool   `tfsdk:"notify_on_maintenance"`
	NotifyOnRecovery             types.Bool   `tfsdk:"notify_on_recovery"`
	NotifyOnEarlyWarning         types.Bool   `tfsdk:"notify_on_early_warning"`
	EarlyWarningSensitivity      types.String `tfsdk:"early_warning_sensitivity"`
	ShowEarlyWarningOnStatusPage types.Bool   `tfsdk:"show_early_warning_on_status_page"`
	Paused                       types.Bool   `tfsdk:"paused"`
}

func NewVendorRadarMonitorResource() resource.Resource {
	return &vendorRadarMonitorResource{}
}

func (r *vendorRadarMonitorResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_vendor_radar_monitor"
}

func (r *vendorRadarMonitorResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Subscribes an ImpulseWatch workspace to an external SaaS, Cloud, VPS, Payment, or AI provider in Vendor Radar.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:      true,
				Description:   "Unique UUID of the Vendor Radar monitor subscription.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"vendor_slug": schema.StringAttribute{
				Required:      true,
				Description:   "Catalog slug of the external provider (e.g., stripe, cloudflare, aws, openai, vultr, impulse-platform).",
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"display_name": schema.StringAttribute{
				Optional:    true,
				Description: "Optional custom label for this vendor in the dashboard and status pages.",
			},
			"selected_components": schema.ListAttribute{
				ElementType: types.StringType,
				Optional:    true,
				Description: "Optional component names or IDs to filter alerts (omit or empty to track all components).",
			},
			"alert_channel_ids": schema.ListAttribute{
				ElementType: types.StringType,
				Optional:    true,
				Description: "Alert channel UUIDs notified on vendor state transitions and Early Warning Signals.",
			},
			"status_page_ids": schema.ListAttribute{
				ElementType: types.StringType,
				Optional:    true,
				Description: "Status Page v2 UUIDs where this provider is embedded under Third-Party Dependencies.",
			},
			"notify_on_degraded": schema.BoolAttribute{
				Optional: true, Computed: true, Default: booldefault.StaticBool(true),
				Description: "Send alerts when the vendor transitions to Degraded.",
			},
			"notify_on_outage": schema.BoolAttribute{
				Optional: true, Computed: true, Default: booldefault.StaticBool(true),
				Description: "Send alerts when the vendor enters Partial or Major Outage.",
			},
			"notify_on_maintenance": schema.BoolAttribute{
				Optional: true, Computed: true, Default: booldefault.StaticBool(false),
				Description: "Send alerts for planned upstream maintenance windows.",
			},
			"notify_on_recovery": schema.BoolAttribute{
				Optional: true, Computed: true, Default: booldefault.StaticBool(true),
				Description: "Send recovery alerts when the vendor returns to Operational.",
			},
			"notify_on_early_warning": schema.BoolAttribute{
				Optional: true, Computed: true, Default: booldefault.StaticBool(true),
				Description: "Send pre-official Early Warning Signals when ImpulseWatch probes detect anomalies before the vendor status page updates.",
			},
			"early_warning_sensitivity": schema.StringAttribute{
				Optional: true, Computed: true, Default: stringdefault.StaticString("high_confidence"),
				Validators:  []validator.String{stringOneOf("high_confidence", "all", "off")},
				Description: "Early Warning Signal sensitivity: high_confidence, all, or off.",
			},
			"show_early_warning_on_status_page": schema.BoolAttribute{
				Optional: true, Computed: true, Default: booldefault.StaticBool(false),
				Description: "Display Early Warning badges on linked public status pages.",
			},
			"paused": schema.BoolAttribute{
				Optional: true, Computed: true, Default: booldefault.StaticBool(false),
				Description: "Pause alert notifications for this vendor subscription.",
			},
		},
	}
}

func (r *vendorRadarMonitorResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *vendorRadarMonitorResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan vendorRadarMonitorResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	payload, ok := buildVendorRadarPayload(ctx, plan, &resp.Diagnostics)
	if !ok {
		return
	}
	payload["vendor_slug"] = plan.VendorSlug.ValueString()

	created, err := r.client.CreateVendorRadarMonitor(ctx, payload)
	if err != nil {
		resp.Diagnostics.AddError("Error creating Vendor Radar monitor", err.Error())
		return
	}
	if plan.Paused.ValueBool() && !created.Paused {
		updated, patchErr := r.client.UpdateVendorRadarMonitor(ctx, created.ID, map[string]any{"paused": true})
		if patchErr != nil {
			resp.Diagnostics.AddError("Error applying initial paused state on Vendor Radar monitor", patchErr.Error())
			return
		}
		created = updated
	}
	syncVendorRadarState(ctx, &plan, created)
	resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
}

func (r *vendorRadarMonitorResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state vendorRadarMonitorResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	m, err := r.client.GetVendorRadarMonitor(ctx, state.ID.ValueString())
	if errors.Is(err, client.ErrNotFound) {
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Error reading Vendor Radar monitor", err.Error())
		return
	}
	syncVendorRadarState(ctx, &state, m)
	resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
}

func (r *vendorRadarMonitorResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state vendorRadarMonitorResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	payload, ok := buildVendorRadarPayload(ctx, plan, &resp.Diagnostics)
	if !ok {
		return
	}
	updated, err := r.client.UpdateVendorRadarMonitor(ctx, state.ID.ValueString(), payload)
	if err != nil {
		resp.Diagnostics.AddError("Error updating Vendor Radar monitor", err.Error())
		return
	}
	syncVendorRadarState(ctx, &plan, updated)
	resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
}

func (r *vendorRadarMonitorResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state vendorRadarMonitorResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.client.DeleteVendorRadarMonitor(ctx, state.ID.ValueString()); err != nil {
		resp.Diagnostics.AddError("Error deleting Vendor Radar monitor", err.Error())
	}
}

func (r *vendorRadarMonitorResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

func buildVendorRadarPayload(ctx context.Context, plan vendorRadarMonitorResourceModel, diags *diag.Diagnostics) (map[string]any, bool) {
	payload := map[string]any{
		"notify_on_degraded":                plan.NotifyOnDegraded.ValueBool(),
		"notify_on_outage":                  plan.NotifyOnOutage.ValueBool(),
		"notify_on_maintenance":             plan.NotifyOnMaintenance.ValueBool(),
		"notify_on_recovery":                plan.NotifyOnRecovery.ValueBool(),
		"notify_on_early_warning":           plan.NotifyOnEarlyWarning.ValueBool(),
		"early_warning_sensitivity":         plan.EarlyWarningSensitivity.ValueString(),
		"show_early_warning_on_status_page": plan.ShowEarlyWarningOnStatusPage.ValueBool(),
		"paused":                            plan.Paused.ValueBool(),
	}
	if !plan.DisplayName.IsNull() && !plan.DisplayName.IsUnknown() {
		payload["display_name"] = plan.DisplayName.ValueString()
	}
	if !plan.SelectedComponents.IsNull() && !plan.SelectedComponents.IsUnknown() {
		var vals []string
		diags.Append(plan.SelectedComponents.ElementsAs(ctx, &vals, false)...)
		if diags.HasError() {
			return nil, false
		}
		payload["selected_components"] = vals
	}
	if !plan.AlertChannelIDs.IsNull() && !plan.AlertChannelIDs.IsUnknown() {
		var vals []string
		diags.Append(plan.AlertChannelIDs.ElementsAs(ctx, &vals, false)...)
		if diags.HasError() {
			return nil, false
		}
		payload["alert_channel_ids"] = vals
	}
	if !plan.StatusPageIDs.IsNull() && !plan.StatusPageIDs.IsUnknown() {
		var vals []string
		diags.Append(plan.StatusPageIDs.ElementsAs(ctx, &vals, false)...)
		if diags.HasError() {
			return nil, false
		}
		payload["status_page_ids"] = vals
	}
	return payload, true
}

func syncVendorRadarState(ctx context.Context, model *vendorRadarMonitorResourceModel, m *client.VendorRadarMonitor) {
	model.ID = types.StringValue(m.ID)
	model.VendorSlug = types.StringValue(m.VendorSlug)
	if m.DisplayName != "" || !model.DisplayName.IsNull() {
		model.DisplayName = types.StringValue(m.DisplayName)
	}
	syncStringList(ctx, &model.SelectedComponents, m.SelectedComponents)
	syncStringList(ctx, &model.AlertChannelIDs, m.AlertChannelIDs)
	syncStringList(ctx, &model.StatusPageIDs, m.StatusPageIDs)
	model.NotifyOnDegraded = types.BoolValue(m.NotifyOnDegraded)
	model.NotifyOnOutage = types.BoolValue(m.NotifyOnOutage)
	model.NotifyOnMaintenance = types.BoolValue(m.NotifyOnMaintenance)
	model.NotifyOnRecovery = types.BoolValue(m.NotifyOnRecovery)
	model.NotifyOnEarlyWarning = types.BoolValue(m.NotifyOnEarlyWarning)
	if m.EarlyWarningSensitivity != "" {
		model.EarlyWarningSensitivity = types.StringValue(m.EarlyWarningSensitivity)
	}
	model.ShowEarlyWarningOnStatusPage = types.BoolValue(m.ShowEarlyWarningOnStatusPage)
	model.Paused = types.BoolValue(m.Paused)
}
