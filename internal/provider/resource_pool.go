package provider

import (
	"context"
	"fmt"

	"github.com/benouarets-dev/terraform-provider-opngw/internal/client"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var (
	_ resource.Resource                = &poolResource{}
	_ resource.ResourceWithImportState = &poolResource{}
)

type poolResource struct{ client *client.Client }

type poolModel struct {
	ID          types.String `tfsdk:"id"`
	TenantID    types.String `tfsdk:"tenant_id"`
	Name        types.String `tfsdk:"name"`
	Targets     types.List   `tfsdk:"targets"`
	TLS         types.Bool   `tfsdk:"tls"`
	Protocol    types.String `tfsdk:"protocol"`
	SlowStartMS types.Int64  `tfsdk:"slow_start_ms"`
}

// NewPoolResource returns the opngw_pool resource.
func NewPoolResource() resource.Resource { return &poolResource{} }

func (r *poolResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_pool"
}

func (r *poolResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages an opngw upstream target pool.",
		Attributes: map[string]schema.Attribute{
			"id":            schema.StringAttribute{Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
			"tenant_id":     schema.StringAttribute{Optional: true, Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
			"name":          schema.StringAttribute{Required: true},
			"targets":       schema.ListAttribute{Required: true, ElementType: types.StringType},
			"tls":           schema.BoolAttribute{Optional: true, Computed: true, Default: booldefault.StaticBool(false)},
			"protocol":      schema.StringAttribute{Optional: true, Computed: true, Default: stringdefault.StaticString("http1")},
			"slow_start_ms": schema.Int64Attribute{Optional: true},
		},
	}
}

func (r *poolResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *poolResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan poolModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var targets []string
	resp.Diagnostics.Append(plan.Targets.ElementsAs(ctx, &targets, false)...)
	if resp.Diagnostics.HasError() {
		return
	}
	in := client.PoolInput{Name: plan.Name.ValueString(), Targets: targets, TLS: plan.TLS.ValueBool(), Protocol: plan.Protocol.ValueString()}
	if !plan.SlowStartMS.IsNull() && !plan.SlowStartMS.IsUnknown() {
		v := plan.SlowStartMS.ValueInt64()
		in.SlowStartMS = &v
	}
	created, err := r.client.CreatePool(ctx, plan.TenantID.ValueString(), in)
	if err != nil {
		resp.Diagnostics.AddError("Create pool failed", err.Error())
		return
	}
	plan.ID = types.StringValue(created.ID)
	plan.TenantID = types.StringValue(created.TenantID)
	plan.Protocol = types.StringValue(created.Protocol)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *poolResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state poolModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	pools, err := r.client.ListPools(ctx, state.TenantID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Read pool failed", err.Error())
		return
	}
	for _, p := range pools {
		if p.ID == state.ID.ValueString() {
			state.TenantID = types.StringValue(p.TenantID)
			state.Name = types.StringValue(p.Name)
			state.TLS = types.BoolValue(p.TLS)
			state.Protocol = types.StringValue(p.Protocol)
			listVal, diags := types.ListValueFrom(ctx, types.StringType, p.Targets)
			resp.Diagnostics.Append(diags...)
			state.Targets = listVal
			if p.SlowStartMS != nil {
				state.SlowStartMS = types.Int64Value(*p.SlowStartMS)
			} else {
				state.SlowStartMS = types.Int64Null()
			}
			resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
			return
		}
	}
	resp.State.RemoveResource(ctx)
}

func (r *poolResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan poolModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var targets []string
	resp.Diagnostics.Append(plan.Targets.ElementsAs(ctx, &targets, false)...)
	if resp.Diagnostics.HasError() {
		return
	}
	in := client.PoolInput{Name: plan.Name.ValueString(), Targets: targets, TLS: plan.TLS.ValueBool(), Protocol: plan.Protocol.ValueString()}
	if !plan.SlowStartMS.IsNull() && !plan.SlowStartMS.IsUnknown() {
		v := plan.SlowStartMS.ValueInt64()
		in.SlowStartMS = &v
	}
	updated, err := r.client.UpdatePool(ctx, plan.TenantID.ValueString(), plan.ID.ValueString(), in)
	if err != nil {
		resp.Diagnostics.AddError("Update pool failed", err.Error())
		return
	}
	plan.TenantID = types.StringValue(updated.TenantID)
	plan.Protocol = types.StringValue(updated.Protocol)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *poolResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state poolModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.client.DeletePool(ctx, state.TenantID.ValueString(), state.ID.ValueString()); err != nil && err != client.ErrNotFound {
		resp.Diagnostics.AddError("Delete pool failed", err.Error())
	}
}

func (r *poolResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}
