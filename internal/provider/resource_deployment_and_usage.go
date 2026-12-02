package provider

import (
	"context"
	"fmt"

	"github.com/benouarets-dev/terraform-provider-opngw/internal/client"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	dschema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/mapplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// ----------------------------------------------------------------------------- opngw_deployment

var _ resource.Resource = &deploymentResource{}

type deploymentResource struct{ client *client.Client }

type deploymentModel struct {
	ID            types.String `tfsdk:"id"`
	TenantID      types.String `tfsdk:"tenant_id"`
	Triggers      types.Map    `tfsdk:"triggers"`
	Revision      types.Int64  `tfsdk:"revision"`
	ConfigVersion types.Int64  `tfsdk:"config_version"`
	Routes        types.Int64  `tfsdk:"routes"`
}

// NewDeploymentResource returns the opngw_deployment resource that publishes signed snapshots.
func NewDeploymentResource() resource.Resource { return &deploymentResource{} }

func (r *deploymentResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_deployment"
}

func (r *deploymentResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Deploys a tenant's draft configuration as a signed snapshot whenever triggers change.",
		Attributes: map[string]schema.Attribute{
			"id":             schema.StringAttribute{Computed: true},
			"tenant_id":      schema.StringAttribute{Optional: true, Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
			"triggers":       schema.MapAttribute{Optional: true, ElementType: types.StringType, PlanModifiers: []planmodifier.Map{mapplanmodifier.RequiresReplace()}},
			"revision":       schema.Int64Attribute{Computed: true},
			"config_version": schema.Int64Attribute{Computed: true},
			"routes":         schema.Int64Attribute{Computed: true},
		},
	}
}

func (r *deploymentResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	c, ok := req.ProviderData.(*client.Client)
	if !ok {
		resp.Diagnostics.AddError("Unexpected provider data", fmt.Sprintf("expected *client.Client, got %T", req.ProviderData))
		return
	}
	r.client = c
}

func (r *deploymentResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan deploymentModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	res, err := r.client.Deploy(ctx, plan.TenantID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Deploy failed", err.Error())
		return
	}
	tenant := plan.TenantID.ValueString()
	if tenant == "" {
		tenant = r.client.TenantID
	}
	plan.TenantID = types.StringValue(tenant)
	plan.Revision = types.Int64Value(res.Deployment.Revision)
	plan.ConfigVersion = types.Int64Value(res.Deployment.ConfigVersion)
	plan.Routes = types.Int64Value(res.Deployment.Routes)
	plan.ID = types.StringValue(fmt.Sprintf("%s/%d", tenant, res.Deployment.Revision))
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *deploymentResource) Read(_ context.Context, _ resource.ReadRequest, _ *resource.ReadResponse) {
}
func (r *deploymentResource) Update(_ context.Context, _ resource.UpdateRequest, _ *resource.UpdateResponse) {
}
func (r *deploymentResource) Delete(_ context.Context, _ resource.DeleteRequest, _ *resource.DeleteResponse) {
}

// ----------------------------------------------------------------------------- data.opngw_usage

var _ datasource.DataSource = &usageDataSource{}

type usageDataSource struct{ client *client.Client }

type usageModel struct {
	TenantID      types.String `tfsdk:"tenant_id"`
	Days          types.Int64  `tfsdk:"days"`
	Since         types.String `tfsdk:"since"`
	TotalRequests types.Int64  `tfsdk:"total_requests"`
}

// NewUsageDataSource returns the opngw_usage data source.
func NewUsageDataSource() datasource.DataSource { return &usageDataSource{} }

func (d *usageDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_usage"
}

func (d *usageDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = dschema.Schema{
		Description: "Reads tenant-wide API usage metering totals (M13).",
		Attributes: map[string]dschema.Attribute{
			"tenant_id":      dschema.StringAttribute{Optional: true, Computed: true},
			"days":           dschema.Int64Attribute{Optional: true},
			"since":          dschema.StringAttribute{Computed: true},
			"total_requests": dschema.Int64Attribute{Computed: true},
		},
	}
}

func (d *usageDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	c, ok := req.ProviderData.(*client.Client)
	if !ok {
		resp.Diagnostics.AddError("Unexpected provider data", fmt.Sprintf("expected *client.Client, got %T", req.ProviderData))
		return
	}
	d.client = c
}

func (d *usageDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var cfg usageModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &cfg)...)
	if resp.Diagnostics.HasError() {
		return
	}
	days := int64(30)
	if !cfg.Days.IsNull() && !cfg.Days.IsUnknown() {
		days = cfg.Days.ValueInt64()
	}
	summary, err := d.client.GetUsage(ctx, cfg.TenantID.ValueString(), days)
	if err != nil {
		resp.Diagnostics.AddError("Read usage failed", err.Error())
		return
	}
	cfg.TenantID = types.StringValue(summary.TenantID)
	cfg.Days = types.Int64Value(summary.Days)
	cfg.Since = types.StringValue(summary.Since)
	cfg.TotalRequests = types.Int64Value(summary.TotalRequests)
	resp.Diagnostics.Append(resp.State.Set(ctx, &cfg)...)
}
