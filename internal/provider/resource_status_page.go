package provider

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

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
	_ resource.Resource                = &statusPageResource{}
	_ resource.ResourceWithImportState = &statusPageResource{}
)

type statusPageResource struct {
	client *client.Client
}

type statusPageResourceModel struct {
	ID                    types.String `tfsdk:"id"`
	Slug                  types.String `tfsdk:"slug"`
	Title                 types.String `tfsdk:"title"`
	CustomDomain          types.String `tfsdk:"custom_domain"`
	MonitorIDs            types.List   `tfsdk:"monitor_ids"`
	IsPublic              types.Bool   `tfsdk:"is_public"`
	Noindex               types.Bool   `tfsdk:"noindex"`
	WhiteLabel            types.Bool   `tfsdk:"white_label"`
	CollapseHealthyLayers types.Bool   `tfsdk:"collapse_healthy_layers"`
	ServiceLayersJSON     types.String `tfsdk:"service_layers_json"`
	PublicURL             types.String `tfsdk:"public_url"`
}

func NewStatusPageResource() resource.Resource {
	return &statusPageResource{}
}

func (r *statusPageResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_status_page"
}

func (r *statusPageResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages an ImpulseWatch Status Page v2 (subdomain or Cloudflare-for-SaaS custom domain).",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:      true,
				Description:   "Unique UUID of the status page.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"slug": schema.StringAttribute{
				Required:    true,
				Description: "Subdomain slug (e.g., acme -> https://acme.status.impulsewatch.io).",
			},
			"title": schema.StringAttribute{
				Required:    true,
				Description: "Display title of the status page.",
			},
			"custom_domain": schema.StringAttribute{
				Optional:    true,
				Description: "Optional custom domain (e.g., status.acme.com CNAME -> fallback.status.impulsewatch.io).",
			},
			"monitor_ids": schema.ListAttribute{
				ElementType: types.StringType,
				Optional:    true,
				Description: "Monitor UUIDs displayed on this status page.",
			},
			"is_public": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Default:     booldefault.StaticBool(true),
				Description: "Whether the status page is publicly accessible.",
			},
			"noindex": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Default:     booldefault.StaticBool(false),
				Description: "Emit X-Robots-Tag: noindex, nofollow on the status page.",
			},
			"white_label": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Default:     booldefault.StaticBool(false),
				Description: "Hide ImpulseWatch footer branding (Agency/Scale plans).",
			},
			"collapse_healthy_layers": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Default:     booldefault.StaticBool(false),
				Description: "Auto-collapse healthy hierarchical Service Layers by default on the public status page.",
			},
			"service_layers_json": schema.StringAttribute{
				Optional:    true,
				Description: "Optional JSON array defining hierarchical Service Layers (Scale/Agency plans), e.g. jsonencode([{name=\"Core\", monitor_ids=[...], children=[...]}]).",
			},
			"public_url": schema.StringAttribute{
				Computed:    true,
				Description: "Resolved public HTTPS URL for the status page.",
			},
		},
	}
}

func (r *statusPageResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *statusPageResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan statusPageResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	payload := map[string]any{
		"slug":        plan.Slug.ValueString(),
		"title":       plan.Title.ValueString(),
		"is_public":   plan.IsPublic.ValueBool(),
		"noindex":     plan.Noindex.ValueBool(),
		"white_label": plan.WhiteLabel.ValueBool(),
	}
	if !plan.CustomDomain.IsNull() && !plan.CustomDomain.IsUnknown() {
		payload["custom_domain"] = plan.CustomDomain.ValueString()
	}
	if !plan.MonitorIDs.IsNull() && !plan.MonitorIDs.IsUnknown() {
		var ids []string
		resp.Diagnostics.Append(plan.MonitorIDs.ElementsAs(ctx, &ids, false)...)
		if resp.Diagnostics.HasError() {
			return
		}
		payload["monitor_ids"] = ids
	}
	if cfg, err := buildStatusPageConfigPayload(plan); err != nil {
		resp.Diagnostics.AddError("Invalid service_layers_json", err.Error())
		return
	} else if len(cfg) > 0 {
		payload["config"] = cfg
	}

	created, err := r.client.CreateStatusPage(ctx, payload)
	if err != nil {
		resp.Diagnostics.AddError("Error creating ImpulseWatch status page", err.Error())
		return
	}
	syncStatusPageState(ctx, &plan, created)
	resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
}

func (r *statusPageResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state statusPageResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	sp, err := r.client.GetStatusPage(ctx, state.ID.ValueString())
	if errors.Is(err, client.ErrNotFound) {
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Error reading ImpulseWatch status page", err.Error())
		return
	}
	syncStatusPageState(ctx, &state, sp)
	resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
}

func (r *statusPageResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan statusPageResourceModel
	var state statusPageResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	payload := map[string]any{
		"slug":        plan.Slug.ValueString(),
		"title":       plan.Title.ValueString(),
		"is_public":   plan.IsPublic.ValueBool(),
		"noindex":     plan.Noindex.ValueBool(),
		"white_label": plan.WhiteLabel.ValueBool(),
	}
	if !plan.CustomDomain.IsNull() && !plan.CustomDomain.IsUnknown() {
		payload["custom_domain"] = plan.CustomDomain.ValueString()
	}
	if !plan.MonitorIDs.IsNull() && !plan.MonitorIDs.IsUnknown() {
		var ids []string
		resp.Diagnostics.Append(plan.MonitorIDs.ElementsAs(ctx, &ids, false)...)
		if resp.Diagnostics.HasError() {
			return
		}
		payload["monitor_ids"] = ids
	}
	if cfg, err := buildStatusPageConfigPayload(plan); err != nil {
		resp.Diagnostics.AddError("Invalid service_layers_json", err.Error())
		return
	} else if len(cfg) > 0 {
		payload["config"] = cfg
	}

	updated, err := r.client.UpdateStatusPage(ctx, state.ID.ValueString(), payload)
	if err != nil {
		resp.Diagnostics.AddError("Error updating ImpulseWatch status page", err.Error())
		return
	}
	syncStatusPageState(ctx, &plan, updated)
	resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
}

func (r *statusPageResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state statusPageResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.client.DeleteStatusPage(ctx, state.ID.ValueString()); err != nil {
		resp.Diagnostics.AddError("Error deleting ImpulseWatch status page", err.Error())
	}
}

func (r *statusPageResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

func buildStatusPageConfigPayload(plan statusPageResourceModel) (map[string]any, error) {
	cfg := map[string]any{}
	if !plan.CollapseHealthyLayers.IsNull() && !plan.CollapseHealthyLayers.IsUnknown() {
		cfg["collapse_healthy_layers"] = plan.CollapseHealthyLayers.ValueBool()
	}
	if !plan.ServiceLayersJSON.IsNull() && !plan.ServiceLayersJSON.IsUnknown() {
		raw := strings.TrimSpace(plan.ServiceLayersJSON.ValueString())
		if raw != "" {
			var layers []any
			if err := json.Unmarshal([]byte(raw), &layers); err != nil {
				return nil, fmt.Errorf("service_layers_json must be a valid JSON array: %w", err)
			}
			cfg["service_layers"] = layers
		}
	}
	return cfg, nil
}

func syncStatusPageState(ctx context.Context, model *statusPageResourceModel, sp *client.StatusPage) {
	model.ID = types.StringValue(sp.ID)
	model.Slug = types.StringValue(sp.Slug)
	model.Title = types.StringValue(sp.Title)
	syncStringList(ctx, &model.MonitorIDs, sp.MonitorIDs)
	model.IsPublic = types.BoolValue(sp.IsPublic)
	model.Noindex = types.BoolValue(sp.Noindex)
	model.WhiteLabel = types.BoolValue(sp.WhiteLabel)
	collapse := false
	if sp.Config != nil {
		if v, ok := sp.Config["collapse_healthy_layers"].(bool); ok {
			collapse = v
		}
		if layers, ok := sp.Config["service_layers"]; ok && layers != nil && model.ServiceLayersJSON.IsNull() {
			if raw, err := json.Marshal(layers); err == nil && string(raw) != "[]" && string(raw) != "null" {
				model.ServiceLayersJSON = types.StringValue(string(raw))
			}
		}
	}
	model.CollapseHealthyLayers = types.BoolValue(collapse)
	if sp.CustomDomain != "" {
		model.CustomDomain = types.StringValue(sp.CustomDomain)
		model.PublicURL = types.StringValue("https://" + sp.CustomDomain)
	} else {
		model.PublicURL = types.StringValue("https://" + sp.Slug + ".status.impulsewatch.io")
	}
}
