package provider

import (
	"context"
	"fmt"

	"github.com/ImpulseHosting/terraform-provider-impulsewatch/internal/client"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ datasource.DataSource = &probeIPsDataSource{}

type probeIPsDataSource struct {
	client *client.Client
}

type probeIPsDataSourceModel struct {
	ID            types.String `tfsdk:"id"`
	UpdatedAt     types.String `tfsdk:"updated_at"`
	IPv4CIDRs     types.List   `tfsdk:"ipv4_cidrs"`
	IPv6CIDRs     types.List   `tfsdk:"ipv6_cidrs"`
	IPv4Addresses types.List   `tfsdk:"ipv4_addresses"`
	IPv6Addresses types.List   `tfsdk:"ipv6_addresses"`
}

func NewProbeIPsDataSource() datasource.DataSource {
	return &probeIPsDataSource{}
}

func (d *probeIPsDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_probe_ips"
}

func (d *probeIPsDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Fetches live ImpulseWatch static global probe IPv4 and IPv6 addresses & CIDRs for AWS Security Groups, Cloudflare WAF, and firewall allowlists.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "Feed identifier.",
			},
			"updated_at": schema.StringAttribute{
				Computed:    true,
				Description: "RFC 3339 timestamp when the probe IP allowlist was last updated.",
			},
			"ipv4_cidrs": schema.ListAttribute{
				ElementType: types.StringType,
				Computed:    true,
				Description: "Static IPv4 /32 CIDRs of active ImpulseWatch global probes.",
			},
			"ipv6_cidrs": schema.ListAttribute{
				ElementType: types.StringType,
				Computed:    true,
				Description: "Static IPv6 /128 CIDRs of active ImpulseWatch global probes.",
			},
			"ipv4_addresses": schema.ListAttribute{
				ElementType: types.StringType,
				Computed:    true,
				Description: "Bare static IPv4 addresses of active ImpulseWatch global probes.",
			},
			"ipv6_addresses": schema.ListAttribute{
				ElementType: types.StringType,
				Computed:    true,
				Description: "Bare static IPv6 addresses of active ImpulseWatch global probes.",
			},
		},
	}
}

func (d *probeIPsDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	cl, ok := req.ProviderData.(*client.Client)
	if !ok {
		resp.Diagnostics.AddError("Unexpected DataSource Configure Type", fmt.Sprintf("Expected *client.Client, got %T", req.ProviderData))
		return
	}
	d.client = cl
}

func (d *probeIPsDataSource) Read(ctx context.Context, _ datasource.ReadRequest, resp *datasource.ReadResponse) {
	feed, err := d.client.FetchProbeIPs(ctx)
	if err != nil {
		resp.Diagnostics.AddError("Error fetching ImpulseWatch probe IPs", err.Error())
		return
	}

	var v4Addrs, v6Addrs []string
	for _, r := range feed.Regions {
		if !r.Active {
			continue
		}
		if r.IPv4 != "" {
			v4Addrs = append(v4Addrs, r.IPv4)
		}
		if r.IPv6 != "" {
			v6Addrs = append(v6Addrs, r.IPv6)
		}
	}

	v4CIDRs, diags := types.ListValueFrom(ctx, types.StringType, feed.IPv4CIDRs)
	resp.Diagnostics.Append(diags...)
	v6CIDRs, diags := types.ListValueFrom(ctx, types.StringType, feed.IPv6CIDRs)
	resp.Diagnostics.Append(diags...)
	v4List, diags := types.ListValueFrom(ctx, types.StringType, v4Addrs)
	resp.Diagnostics.Append(diags...)
	v6List, diags := types.ListValueFrom(ctx, types.StringType, v6Addrs)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	state := probeIPsDataSourceModel{
		ID:            types.StringValue("probe-ips-" + feed.Version),
		UpdatedAt:     types.StringValue(feed.UpdatedAt),
		IPv4CIDRs:     v4CIDRs,
		IPv6CIDRs:     v6CIDRs,
		IPv4Addresses: v4List,
		IPv6Addresses: v6List,
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}
