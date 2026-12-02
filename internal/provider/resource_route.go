package provider

import (
	"context"
	"fmt"

	"github.com/benouarets-dev/terraform-provider-opngw/internal/client"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64default"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var (
	_ resource.Resource                = &routeResource{}
	_ resource.ResourceWithImportState = &routeResource{}
)

type routeResource struct{ client *client.Client }

type routeModel struct {
	ID                     types.String `tfsdk:"id"`
	TenantID               types.String `tfsdk:"tenant_id"`
	APIID                  types.String `tfsdk:"api_id"`
	PoolID                 types.String `tfsdk:"pool_id"`
	Host                   types.String `tfsdk:"host"`
	Prefix                 types.String `tfsdk:"prefix"`
	StripPrefix            types.Bool   `tfsdk:"strip_prefix"`
	Public                 types.Bool   `tfsdk:"public"`
	APIKeyScopes           types.List   `tfsdk:"api_key_scopes"`
	WebSockets             types.Bool   `tfsdk:"websockets"`
	TimeoutMS              types.Int64  `tfsdk:"timeout_ms"`
	CacheEnabled           types.Bool   `tfsdk:"cache_enabled"`
	CacheDefaultTTLSeconds types.Int64  `tfsdk:"cache_default_ttl_seconds"`
	CacheTiered            types.Bool   `tfsdk:"cache_tiered"`
}

// NewRouteResource returns the opngw_route resource.
func NewRouteResource() resource.Resource { return &routeResource{} }

func (r *routeResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_route"
}

func (r *routeResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages an opngw gateway route with access control and optional tiered caching.",
		Attributes: map[string]schema.Attribute{
			"id":                        schema.StringAttribute{Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
			"tenant_id":                 schema.StringAttribute{Optional: true, Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
			"api_id":                    schema.StringAttribute{Required: true},
			"pool_id":                   schema.StringAttribute{Required: true},
			"host":                      schema.StringAttribute{Optional: true},
			"prefix":                    schema.StringAttribute{Required: true},
			"strip_prefix":              schema.BoolAttribute{Optional: true, Computed: true, Default: booldefault.StaticBool(false)},
			"public":                    schema.BoolAttribute{Optional: true, Computed: true, Default: booldefault.StaticBool(false)},
			"api_key_scopes":            schema.ListAttribute{Optional: true, ElementType: types.StringType},
			"websockets":                schema.BoolAttribute{Optional: true, Computed: true, Default: booldefault.StaticBool(false)},
			"timeout_ms":                schema.Int64Attribute{Optional: true},
			"cache_enabled":             schema.BoolAttribute{Optional: true, Computed: true, Default: booldefault.StaticBool(false)},
			"cache_default_ttl_seconds": schema.Int64Attribute{Optional: true, Computed: true, Default: int64default.StaticInt64(60)},
			"cache_tiered":              schema.BoolAttribute{Optional: true, Computed: true, Default: booldefault.StaticBool(true)},
		},
	}
}

func (r *routeResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func buildRouteInput(ctx context.Context, m *routeModel) (client.RouteInput, error) {
	in := client.RouteInput{
		APIID:       m.APIID.ValueString(),
		PoolID:      m.PoolID.ValueString(),
		Prefix:      m.Prefix.ValueString(),
		StripPrefix: m.StripPrefix.ValueBool(),
		WebSockets:  m.WebSockets.ValueBool(),
	}
	if !m.Host.IsNull() && !m.Host.IsUnknown() && m.Host.ValueString() != "" {
		h := m.Host.ValueString()
		in.Host = &h
	}
	if !m.TimeoutMS.IsNull() && !m.TimeoutMS.IsUnknown() {
		v := m.TimeoutMS.ValueInt64()
		in.TimeoutMS = &v
	}
	if m.Public.ValueBool() {
		in.Access.Public = true
	} else {
		var scopes []string
		if !m.APIKeyScopes.IsNull() && !m.APIKeyScopes.IsUnknown() {
			if diags := m.APIKeyScopes.ElementsAs(ctx, &scopes, false); diags.HasError() {
				return in, fmt.Errorf("invalid api_key_scopes")
			}
		}
		if scopes == nil {
			scopes = []string{}
		}
		in.Access.APIKey = &client.APIKeyAccess{Scopes: scopes}
	}
	if m.CacheEnabled.ValueBool() {
		ttl := m.CacheDefaultTTLSeconds.ValueInt64()
		maxTTL := int64(3600)
		if ttl > maxTTL {
			maxTTL = ttl
		}
		in.Cache = &client.RouteCache{
			Enabled:           true,
			DefaultTTLSeconds: ttl,
			MaxTTLSeconds:     maxTTL,
			Tiered:            m.CacheTiered.ValueBool(),
		}
	}
	return in, nil
}

func (r *routeResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan routeModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	in, err := buildRouteInput(ctx, &plan)
	if err != nil {
		resp.Diagnostics.AddError("Invalid route input", err.Error())
		return
	}
	created, err := r.client.CreateRoute(ctx, plan.TenantID.ValueString(), in)
	if err != nil {
		resp.Diagnostics.AddError("Create route failed", err.Error())
		return
	}
	plan.ID = types.StringValue(created.ID)
	plan.TenantID = types.StringValue(created.TenantID)
	plan.Prefix = types.StringValue(created.Prefix)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *routeResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state routeModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	routes, err := r.client.ListRoutes(ctx, state.TenantID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Read route failed", err.Error())
		return
	}
	for _, rt := range routes {
		if rt.ID == state.ID.ValueString() {
			state.TenantID = types.StringValue(rt.TenantID)
			state.APIID = types.StringValue(rt.APIID)
			state.PoolID = types.StringValue(rt.PoolID)
			state.Prefix = types.StringValue(rt.Prefix)
			state.StripPrefix = types.BoolValue(rt.StripPrefix)
			state.Public = types.BoolValue(rt.Access.Public)
			state.WebSockets = types.BoolValue(rt.WebSockets)
			if rt.Host != nil {
				state.Host = types.StringValue(*rt.Host)
			} else {
				state.Host = types.StringNull()
			}
			if rt.Cache != nil && rt.Cache.Enabled {
				state.CacheEnabled = types.BoolValue(true)
				state.CacheDefaultTTLSeconds = types.Int64Value(rt.Cache.DefaultTTLSeconds)
				state.CacheTiered = types.BoolValue(rt.Cache.Tiered)
			} else {
				state.CacheEnabled = types.BoolValue(false)
			}
			resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
			return
		}
	}
	resp.State.RemoveResource(ctx)
}

func (r *routeResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan routeModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	in, err := buildRouteInput(ctx, &plan)
	if err != nil {
		resp.Diagnostics.AddError("Invalid route input", err.Error())
		return
	}
	updated, err := r.client.UpdateRoute(ctx, plan.TenantID.ValueString(), plan.ID.ValueString(), in)
	if err != nil {
		resp.Diagnostics.AddError("Update route failed", err.Error())
		return
	}
	plan.TenantID = types.StringValue(updated.TenantID)
	plan.Prefix = types.StringValue(updated.Prefix)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *routeResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state routeModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.client.DeleteRoute(ctx, state.TenantID.ValueString(), state.ID.ValueString()); err != nil && err != client.ErrNotFound {
		resp.Diagnostics.AddError("Delete route failed", err.Error())
	}
}

func (r *routeResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}
