package provider

import (
	"context"
	"errors"
	"fmt"

	"github.com/ImpulseHosting/terraform-provider-impulsewatch/internal/client"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/listplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var (
	_ resource.Resource                = &maintenanceWindowResource{}
	_ resource.ResourceWithImportState = &maintenanceWindowResource{}
)

type maintenanceWindowResource struct {
	client *client.Client
}

type maintenanceWindowResourceModel struct {
	ID         types.String `tfsdk:"id"`
	Name       types.String `tfsdk:"name"`
	Title      types.String `tfsdk:"title"`
	StartsAt   types.String `tfsdk:"starts_at"`
	EndsAt     types.String `tfsdk:"ends_at"`
	MonitorIDs types.List   `tfsdk:"monitor_ids"`
	Message    types.String `tfsdk:"message"`
}

func NewMaintenanceWindowResource() resource.Resource {
	return &maintenanceWindowResource{}
}

func (r *maintenanceWindowResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_maintenance_window"
}

func (r *maintenanceWindowResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages a scheduled ImpulseWatch maintenance window (suppresses alerts and publishes maintenance banners).",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:      true,
				Description:   "Unique UUID of the maintenance window.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"name": schema.StringAttribute{
				Optional:      true,
				Computed:      true,
				Description:   "Name of the maintenance window.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace(), stringplanmodifier.UseStateForUnknown()},
			},
			"title": schema.StringAttribute{
				Optional:           true,
				DeprecationMessage: "Use `name` instead. `title` is kept as a backwards-compatible alias.",
				Description:        "Deprecated alias for `name`.",
				PlanModifiers:      []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"starts_at": schema.StringAttribute{
				Required:      true,
				Description:   "RFC 3339 UTC start timestamp (e.g., 2026-12-10T04:00:00Z).",
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"ends_at": schema.StringAttribute{
				Required:      true,
				Description:   "RFC 3339 UTC end timestamp (e.g., 2026-12-10T05:00:00Z).",
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"monitor_ids": schema.ListAttribute{
				ElementType:   types.StringType,
				Optional:      true,
				Description:   "Optional monitor UUIDs scoped to this maintenance window (omit for org-wide maintenance).",
				PlanModifiers: []planmodifier.List{listplanmodifier.RequiresReplace()},
			},
			"message": schema.StringAttribute{
				Optional:      true,
				Description:   "Optional maintenance message displayed on status pages.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
		},
	}
}

func (r *maintenanceWindowResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *maintenanceWindowResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan maintenanceWindowResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	windowName := ""
	if !plan.Name.IsNull() && !plan.Name.IsUnknown() {
		windowName = plan.Name.ValueString()
	}
	if windowName == "" && !plan.Title.IsNull() && !plan.Title.IsUnknown() {
		windowName = plan.Title.ValueString()
	}
	if windowName == "" {
		resp.Diagnostics.AddError("Missing Maintenance Window Name", "Either `name` (recommended) or `title` must be set.")
		return
	}
	payload := map[string]any{
		"name":      windowName,
		"starts_at": plan.StartsAt.ValueString(),
		"ends_at":   plan.EndsAt.ValueString(),
	}
	if !plan.Message.IsNull() && !plan.Message.IsUnknown() {
		payload["message"] = plan.Message.ValueString()
	}
	if !plan.MonitorIDs.IsNull() && !plan.MonitorIDs.IsUnknown() {
		var ids []string
		resp.Diagnostics.Append(plan.MonitorIDs.ElementsAs(ctx, &ids, false)...)
		if resp.Diagnostics.HasError() {
			return
		}
		payload["monitor_ids"] = ids
	}

	created, err := r.client.CreateMaintenanceWindow(ctx, payload)
	if err != nil {
		resp.Diagnostics.AddError("Error creating ImpulseWatch maintenance window", err.Error())
		return
	}
	plan.ID = types.StringValue(created.ID)
	resolvedName := created.EffectiveName()
	if resolvedName == "" {
		resolvedName = windowName
	}
	plan.Name = types.StringValue(resolvedName)
	if !plan.Title.IsNull() {
		plan.Title = types.StringValue(resolvedName)
	}
	syncStringList(ctx, &plan.MonitorIDs, created.MonitorIDs)
	resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
}

func (r *maintenanceWindowResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state maintenanceWindowResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	mw, err := r.client.GetMaintenanceWindow(ctx, state.ID.ValueString())
	if errors.Is(err, client.ErrNotFound) {
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Error reading ImpulseWatch maintenance window", err.Error())
		return
	}
	resolvedName := mw.EffectiveName()
	if resolvedName != "" {
		state.Name = types.StringValue(resolvedName)
		if !state.Title.IsNull() {
			state.Title = types.StringValue(resolvedName)
		}
	}
	if mw.StartsAt != "" {
		state.StartsAt = types.StringValue(mw.StartsAt)
	}
	if mw.EndsAt != "" {
		state.EndsAt = types.StringValue(mw.EndsAt)
	}
	syncStringList(ctx, &state.MonitorIDs, mw.MonitorIDs)
	resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
}

func (r *maintenanceWindowResource) Update(_ context.Context, _ resource.UpdateRequest, resp *resource.UpdateResponse) {
	resp.Diagnostics.AddError("Update Not Supported", "Maintenance windows are immutable; Terraform will replace on change.")
}

func (r *maintenanceWindowResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state maintenanceWindowResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.client.DeleteMaintenanceWindow(ctx, state.ID.ValueString()); err != nil {
		resp.Diagnostics.AddError("Error deleting ImpulseWatch maintenance window", err.Error())
	}
}

func (r *maintenanceWindowResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}
