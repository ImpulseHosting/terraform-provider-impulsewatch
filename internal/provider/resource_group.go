package provider

import (
	"context"
	"errors"
	"fmt"

	"github.com/ImpulseHosting/terraform-provider-impulsewatch/internal/client"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var (
	_ resource.Resource                = &groupResource{}
	_ resource.ResourceWithImportState = &groupResource{}
)

type groupResource struct {
	client *client.Client
}

type groupResourceModel struct {
	ID               types.String `tfsdk:"id"`
	Name             types.String `tfsdk:"name"`
	Description      types.String `tfsdk:"description"`
	Color            types.String `tfsdk:"color"`
	MonitorIDs       types.List   `tfsdk:"monitor_ids"`
	VendorMonitorIDs types.List   `tfsdk:"vendor_monitor_ids"`
}

func NewGroupResource() resource.Resource {
	return &groupResource{}
}

func (r *groupResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_group"
}

func (r *groupResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages an ImpulseWatch Monitor Group for 1-click dashboard filtering, bulk actions, and Vendor Radar grouping.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:      true,
				Description:   "Unique UUID of the monitor group.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"name": schema.StringAttribute{
				Required:    true,
				Description: "Display name of the monitor group (e.g., Production Core).",
			},
			"description": schema.StringAttribute{
				Optional:    true,
				Description: "Optional description of the services in this group.",
			},
			"color": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Default:     stringdefault.StaticString("#2563eb"),
				Description: "Badge hex color shown on dashboard group pills and monitor cards.",
			},
			"monitor_ids": schema.ListAttribute{
				ElementType: types.StringType,
				Optional:    true,
				Description: "Monitor UUIDs belonging to this group (monitors may belong to multiple groups).",
			},
			"vendor_monitor_ids": schema.ListAttribute{
				ElementType: types.StringType,
				Optional:    true,
				Description: "Vendor Radar monitor UUIDs belonging to this group.",
			},
		},
	}
}

func (r *groupResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *groupResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan groupResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	payload := map[string]any{
		"name":  plan.Name.ValueString(),
		"color": plan.Color.ValueString(),
	}
	if !plan.Description.IsNull() && !plan.Description.IsUnknown() {
		payload["description"] = plan.Description.ValueString()
	}
	if !plan.MonitorIDs.IsNull() && !plan.MonitorIDs.IsUnknown() {
		var ids []string
		resp.Diagnostics.Append(plan.MonitorIDs.ElementsAs(ctx, &ids, false)...)
		if resp.Diagnostics.HasError() {
			return
		}
		payload["monitor_ids"] = ids
	}
	if !plan.VendorMonitorIDs.IsNull() && !plan.VendorMonitorIDs.IsUnknown() {
		var ids []string
		resp.Diagnostics.Append(plan.VendorMonitorIDs.ElementsAs(ctx, &ids, false)...)
		if resp.Diagnostics.HasError() {
			return
		}
		payload["vendor_monitor_ids"] = ids
	}

	created, err := r.client.CreateGroup(ctx, payload)
	if err != nil {
		resp.Diagnostics.AddError("Error creating ImpulseWatch monitor group", err.Error())
		return
	}
	syncGroupState(ctx, &plan, created)
	resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
}

func (r *groupResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state groupResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	g, err := r.client.GetGroup(ctx, state.ID.ValueString())
	if errors.Is(err, client.ErrNotFound) {
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Error reading ImpulseWatch monitor group", err.Error())
		return
	}
	syncGroupState(ctx, &state, g)
	resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
}

func (r *groupResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state groupResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	payload := map[string]any{
		"name":  plan.Name.ValueString(),
		"color": plan.Color.ValueString(),
	}
	if !plan.Description.IsNull() && !plan.Description.IsUnknown() {
		payload["description"] = plan.Description.ValueString()
	}
	if !plan.MonitorIDs.IsNull() && !plan.MonitorIDs.IsUnknown() {
		var ids []string
		resp.Diagnostics.Append(plan.MonitorIDs.ElementsAs(ctx, &ids, false)...)
		if resp.Diagnostics.HasError() {
			return
		}
		payload["monitor_ids"] = ids
	}
	if !plan.VendorMonitorIDs.IsNull() && !plan.VendorMonitorIDs.IsUnknown() {
		var ids []string
		resp.Diagnostics.Append(plan.VendorMonitorIDs.ElementsAs(ctx, &ids, false)...)
		if resp.Diagnostics.HasError() {
			return
		}
		payload["vendor_monitor_ids"] = ids
	}

	updated, err := r.client.UpdateGroup(ctx, state.ID.ValueString(), payload)
	if err != nil {
		resp.Diagnostics.AddError("Error updating ImpulseWatch monitor group", err.Error())
		return
	}
	syncGroupState(ctx, &plan, updated)
	resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
}

func (r *groupResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state groupResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.client.DeleteGroup(ctx, state.ID.ValueString()); err != nil {
		resp.Diagnostics.AddError("Error deleting ImpulseWatch monitor group", err.Error())
	}
}

func (r *groupResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

func syncGroupState(ctx context.Context, model *groupResourceModel, g *client.MonitorGroup) {
	model.ID = types.StringValue(g.ID)
	model.Name = types.StringValue(g.Name)
	if g.Color != "" {
		model.Color = types.StringValue(g.Color)
	}
	if g.Description != "" || !model.Description.IsNull() {
		model.Description = types.StringValue(g.Description)
	}
	syncStringList(ctx, &model.MonitorIDs, g.MonitorIDs)
	syncStringList(ctx, &model.VendorMonitorIDs, g.VendorMonitorIDs)
}
