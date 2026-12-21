package provider

import (
	"context"
	"os"
	"strings"

	"github.com/ImpulseHosting/terraform-provider-impulsewatch/internal/client"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ provider.Provider = &ImpulseWatchProvider{}

type ImpulseWatchProvider struct {
	version string
}

type impulseWatchProviderModel struct {
	APIKey      types.String `tfsdk:"api_key"`
	APIBaseURL  types.String `tfsdk:"api_base_url"`
	ProbeIPsURL types.String `tfsdk:"probe_ips_url"`
}

func New(version string) func() provider.Provider {
	return func() provider.Provider {
		return &ImpulseWatchProvider{version: version}
	}
}

func (p *ImpulseWatchProvider) Metadata(_ context.Context, _ provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "impulsewatch"
	resp.Version = p.version
}

func (p *ImpulseWatchProvider) Schema(_ context.Context, _ provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manage ImpulseWatch monitors, alert channels, status pages, maintenance windows, and static probe IP allowlists as code.",
		Attributes: map[string]schema.Attribute{
			"api_key": schema.StringAttribute{
				Description: "ImpulseWatch organization API key (editor/admin scope). May also be set via IMPULSEWATCH_API_KEY.",
				Optional:    true,
				Sensitive:   true,
			},
			"api_base_url": schema.StringAttribute{
				Description: "Optional ImpulseWatch Control Plane API base URL (default: https://api.impulsewatch.io). May also be set via IMPULSEWATCH_BASE_URL.",
				Optional:    true,
			},
			"probe_ips_url": schema.StringAttribute{
				Description: "Optional Static Probe IPs JSON feed URL (default: https://fallback.status.impulsewatch.io/probe-ips.json).",
				Optional:    true,
			},
		},
	}
}

func (p *ImpulseWatchProvider) Configure(ctx context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	var cfg impulseWatchProviderModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &cfg)...)
	if resp.Diagnostics.HasError() {
		return
	}

	apiKey := strings.TrimSpace(os.Getenv("IMPULSEWATCH_API_KEY"))
	if !cfg.APIKey.IsNull() && !cfg.APIKey.IsUnknown() {
		apiKey = strings.TrimSpace(cfg.APIKey.ValueString())
	}
	baseURL := strings.TrimSpace(os.Getenv("IMPULSEWATCH_BASE_URL"))
	if !cfg.APIBaseURL.IsNull() && !cfg.APIBaseURL.IsUnknown() {
		baseURL = strings.TrimSpace(cfg.APIBaseURL.ValueString())
	}
	probeIPsURL := ""
	if !cfg.ProbeIPsURL.IsNull() && !cfg.ProbeIPsURL.IsUnknown() {
		probeIPsURL = strings.TrimSpace(cfg.ProbeIPsURL.ValueString())
	}

	cl := client.New(apiKey, baseURL, probeIPsURL, p.version)
	resp.DataSourceData = cl
	resp.ResourceData = cl
}

func (p *ImpulseWatchProvider) Resources(_ context.Context) []func() resource.Resource {
	return []func() resource.Resource{
		NewMonitorResource,
		NewAlertChannelResource,
		NewStatusPageResource,
		NewMaintenanceWindowResource,
		NewGroupResource,
		NewVendorRadarMonitorResource,
		NewDatabaseResource,
	}
}

func (p *ImpulseWatchProvider) DataSources(_ context.Context) []func() datasource.DataSource {
	return []func() datasource.DataSource{
		NewProbeIPsDataSource,
	}
}
