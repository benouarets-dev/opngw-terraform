// Package provider implements the opngw Terraform and OpenTofu provider.
package provider

import (
	"context"
	"os"

	"github.com/benouarets-dev/terraform-provider-opngw/internal/client"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ provider.Provider = &OpngwProvider{}

// OpngwProvider defines the provider implementation.
type OpngwProvider struct {
	version string
}

type providerModel struct {
	Endpoint types.String `tfsdk:"endpoint"`
	Token    types.String `tfsdk:"token"`
	TenantID types.String `tfsdk:"tenant_id"`
}

// New returns a constructor function for providerserver.Serve.
func New(version string) func() provider.Provider {
	return func() provider.Provider {
		return &OpngwProvider{version: version}
	}
}

func (p *OpngwProvider) Metadata(_ context.Context, _ provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "opngw"
	resp.Version = p.version
}

func (p *OpngwProvider) Schema(_ context.Context, _ provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manage opngw pools, APIs, routes, firewall rules, developer portals, and deployments.",
		Attributes: map[string]schema.Attribute{
			"endpoint": schema.StringAttribute{
				Optional:    true,
				Description: "Base URL of the opngw control plane (falls back to OPNGW_ENDPOINT).",
			},
			"token": schema.StringAttribute{
				Optional:    true,
				Sensitive:   true,
				Description: "Bearer API token for the opngw Management API (falls back to OPNGW_TOKEN).",
			},
			"tenant_id": schema.StringAttribute{
				Optional:    true,
				Description: "Default tenant UUID (falls back to OPNGW_TENANT_ID).",
			},
		},
	}
}

func (p *OpngwProvider) Configure(ctx context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	var data providerModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	endpoint := envOr(data.Endpoint, "OPNGW_ENDPOINT")
	token := envOr(data.Token, "OPNGW_TOKEN")
	tenantID := envOr(data.TenantID, "OPNGW_TENANT_ID")

	c, err := client.New(endpoint, token, tenantID)
	if err != nil {
		resp.Diagnostics.AddError("Unable to configure opngw client", err.Error())
		return
	}
	resp.DataSourceData = c
	resp.ResourceData = c
}

func (p *OpngwProvider) Resources(_ context.Context) []func() resource.Resource {
	return []func() resource.Resource{
		NewPoolResource,
		NewAPIResource,
		NewRouteResource,
		NewFirewallRuleResource,
		NewPortalResource,
		NewDeploymentResource,
	}
}

func (p *OpngwProvider) DataSources(_ context.Context) []func() datasource.DataSource {
	return []func() datasource.DataSource{
		NewUsageDataSource,
	}
}

func envOr(val types.String, env string) string {
	if !val.IsNull() && !val.IsUnknown() && val.ValueString() != "" {
		return val.ValueString()
	}
	return os.Getenv(env)
}
