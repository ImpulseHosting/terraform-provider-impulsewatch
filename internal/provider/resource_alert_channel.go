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
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var (
	_ resource.Resource                = &alertChannelResource{}
	_ resource.ResourceWithImportState = &alertChannelResource{}
)

type alertChannelResource struct {
	client *client.Client
}

type alertChannelResourceModel struct {
	ID         types.String `tfsdk:"id"`
	Name       types.String `tfsdk:"name"`
	Type       types.String `tfsdk:"type"`
	Enabled    types.Bool   `tfsdk:"enabled"`
	ConfigJSON types.String `tfsdk:"config_json"`
}

func NewAlertChannelResource() resource.Resource {
	return &alertChannelResource{}
}

func (r *alertChannelResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_alert_channel"
}

func (r *alertChannelResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages an ImpulseWatch alert channel (email, slack, discord, teams, pagerduty, opsgenie, telegram, webhook, sms, voice, etc.).",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:      true,
				Description:   "Unique UUID of the alert channel.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"name": schema.StringAttribute{
				Required:    true,
				Description: "Display name of the alert channel.",
			},
			"type": schema.StringAttribute{
				Required:      true,
				Description:   "Channel type (email, slack, discord, teams, webhook, pagerduty, opsgenie, telegram, sms, voice).",
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"enabled": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Default:     booldefault.StaticBool(true),
				Description: "Whether alert delivery is enabled for this channel.",
			},
			"config_json": schema.StringAttribute{
				Required:    true,
				Sensitive:   true,
				Description: "JSON-encoded channel configuration (e.g., webhook URL, signing secret, recipient emails, PagerDuty routing key).",
			},
		},
	}
}

func (r *alertChannelResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *alertChannelResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan alertChannelResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var cfg map[string]any
	if err := json.Unmarshal([]byte(plan.ConfigJSON.ValueString()), &cfg); err != nil {
		resp.Diagnostics.AddError("Invalid config_json", err.Error())
		return
	}
	created, err := r.client.CreateAlertChannel(ctx, map[string]any{
		"name":    plan.Name.ValueString(),
		"type":    plan.Type.ValueString(),
		"enabled": plan.Enabled.ValueBool(),
		"config":  cfg,
	})
	if err != nil {
		resp.Diagnostics.AddError("Error creating ImpulseWatch alert channel", err.Error())
		return
	}
	plan.ID = types.StringValue(created.ID)
	plan.Name = types.StringValue(created.Name)
	plan.Type = types.StringValue(created.Type)
	plan.Enabled = types.BoolValue(created.Enabled)
	resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
}

func (r *alertChannelResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state alertChannelResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	ch, err := r.client.GetAlertChannel(ctx, state.ID.ValueString())
	if errors.Is(err, client.ErrNotFound) {
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Error reading ImpulseWatch alert channel", err.Error())
		return
	}
	state.Name = types.StringValue(ch.Name)
	state.Type = types.StringValue(ch.Type)
	state.Enabled = types.BoolValue(ch.Enabled)
	// Preserve sensitive config_json in state since API redacts secrets on read.
	resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
}

func (r *alertChannelResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan alertChannelResourceModel
	var state alertChannelResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var cfg map[string]any
	if err := json.Unmarshal([]byte(plan.ConfigJSON.ValueString()), &cfg); err != nil {
		resp.Diagnostics.AddError("Invalid config_json", err.Error())
		return
	}
	updated, err := r.client.UpdateAlertChannel(ctx, state.ID.ValueString(), map[string]any{
		"name":    plan.Name.ValueString(),
		"enabled": plan.Enabled.ValueBool(),
		"config":  cfg,
	})
	if err != nil {
		resp.Diagnostics.AddError("Error updating ImpulseWatch alert channel", err.Error())
		return
	}
	plan.ID = types.StringValue(updated.ID)
	plan.Name = types.StringValue(updated.Name)
	plan.Type = types.StringValue(updated.Type)
	plan.Enabled = types.BoolValue(updated.Enabled)
	resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
}

func (r *alertChannelResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state alertChannelResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.client.DeleteAlertChannel(ctx, state.ID.ValueString()); err != nil {
		resp.Diagnostics.AddError("Error deleting ImpulseWatch alert channel", err.Error())
	}
}

func (r *alertChannelResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}
