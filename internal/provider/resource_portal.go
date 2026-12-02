package provider

import (
	"context"
	"fmt"

	"github.com/benouarets-dev/terraform-provider-opngw/internal/client"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64default"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ resource.Resource = &portalResource{}

type portalResource struct{ client *client.Client }

type portalModel struct {
	TenantID          types.String `tfsdk:"tenant_id"`
	Enabled           types.Bool   `tfsdk:"enabled"`
	Title             types.String `tfsdk:"title"`
	Description       types.String `tfsdk:"description"`
	PublicDocs        types.Bool   `tfsdk:"public_docs"`
	SelfServiceKeys   types.Bool   `tfsdk:"self_service_keys"`
	AllowedScopes     types.List   `tfsdk:"allowed_scopes"`
	MaxKeysPerUser    types.Int64  `tfsdk:"max_keys_per_user"`
	DefaultKeyTTLDays types.Int64  `tfsdk:"default_key_ttl_days"`
}

// NewPortalResource returns the opngw_portal resource.
func NewPortalResource() resource.Resource { return &portalResource{} }

func (r *portalResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_portal"
}

func (r *portalResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages a tenant's self-hosted developer portal settings (M13).",
		Attributes: map[string]schema.Attribute{
			"tenant_id":            schema.StringAttribute{Optional: true, Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
			"enabled":              schema.BoolAttribute{Required: true},
			"title":                schema.StringAttribute{Optional: true, Computed: true, Default: stringdefault.StaticString("")},
			"description":          schema.StringAttribute{Optional: true, Computed: true, Default: stringdefault.StaticString("")},
			"public_docs":          schema.BoolAttribute{Optional: true, Computed: true, Default: booldefault.StaticBool(true)},
			"self_service_keys":    schema.BoolAttribute{Optional: true, Computed: true, Default: booldefault.StaticBool(false)},
			"allowed_scopes":       schema.ListAttribute{Optional: true, ElementType: types.StringType},
			"max_keys_per_user":    schema.Int64Attribute{Optional: true, Computed: true, Default: int64default.StaticInt64(5)},
			"default_key_ttl_days": schema.Int64Attribute{Optional: true, Computed: true, Default: int64default.StaticInt64(90)},
		},
	}
}

func (r *portalResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *portalResource) upsert(ctx context.Context, plan *portalModel) error {
	var scopes []string
	if !plan.AllowedScopes.IsNull() && !plan.AllowedScopes.IsUnknown() {
		if diags := plan.AllowedScopes.ElementsAs(ctx, &scopes, false); diags.HasError() {
			return fmt.Errorf("invalid allowed_scopes")
		}
	}
	if scopes == nil {
		scopes = []string{}
	}
	saved, err := r.client.UpdatePortal(ctx, plan.TenantID.ValueString(), client.PortalSettings{
		Enabled:           plan.Enabled.ValueBool(),
		Title:             plan.Title.ValueString(),
		Description:       plan.Description.ValueString(),
		PublicDocs:        plan.PublicDocs.ValueBool(),
		SelfServiceKeys:   plan.SelfServiceKeys.ValueBool(),
		AllowedScopes:     scopes,
		MaxKeysPerUser:    plan.MaxKeysPerUser.ValueInt64(),
		DefaultKeyTTLDays: plan.DefaultKeyTTLDays.ValueInt64(),
	})
	if err != nil {
		return err
	}
	plan.TenantID = types.StringValue(saved.TenantID)
	return nil
}

func (r *portalResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan portalModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.upsert(ctx, &plan); err != nil {
		resp.Diagnostics.AddError("Save portal failed", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *portalResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state portalModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	got, err := r.client.GetPortal(ctx, state.TenantID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Read portal failed", err.Error())
		return
	}
	state.TenantID = types.StringValue(got.TenantID)
	state.Enabled = types.BoolValue(got.Enabled)
	state.Title = types.StringValue(got.Title)
	state.Description = types.StringValue(got.Description)
	state.PublicDocs = types.BoolValue(got.PublicDocs)
	state.SelfServiceKeys = types.BoolValue(got.SelfServiceKeys)
	state.MaxKeysPerUser = types.Int64Value(got.MaxKeysPerUser)
	state.DefaultKeyTTLDays = types.Int64Value(got.DefaultKeyTTLDays)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *portalResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan portalModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.upsert(ctx, &plan); err != nil {
		resp.Diagnostics.AddError("Update portal failed", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *portalResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state portalModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	_, err := r.client.UpdatePortal(ctx, state.TenantID.ValueString(), client.PortalSettings{
		Enabled:           false,
		PublicDocs:        false,
		SelfServiceKeys:   false,
		AllowedScopes:     []string{},
		MaxKeysPerUser:    5,
		DefaultKeyTTLDays: 90,
	})
	if err != nil && err != client.ErrNotFound {
		resp.Diagnostics.AddError("Disable portal failed", err.Error())
	}
}
