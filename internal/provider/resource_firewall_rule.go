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

var _ resource.Resource = &firewallRuleResource{}

type firewallRuleResource struct{ client *client.Client }

type firewallRuleModel struct {
	ID           types.String `tfsdk:"id"`
	TenantID     types.String `tfsdk:"tenant_id"`
	Position     types.Int64  `tfsdk:"position"`
	Description  types.String `tfsdk:"description"`
	Expression   types.String `tfsdk:"expression"`
	ActionType   types.String `tfsdk:"action_type"`
	ActionStatus types.Int64  `tfsdk:"action_status"`
	Enabled      types.Bool   `tfsdk:"enabled"`
}

// NewFirewallRuleResource returns the opngw_firewall_rule resource.
func NewFirewallRuleResource() resource.Resource { return &firewallRuleResource{} }

func (r *firewallRuleResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_firewall_rule"
}

func (r *firewallRuleResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages a custom opngw WAF rule.",
		Attributes: map[string]schema.Attribute{
			"id":            schema.StringAttribute{Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
			"tenant_id":     schema.StringAttribute{Optional: true, Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
			"position":      schema.Int64Attribute{Optional: true, Computed: true, Default: int64default.StaticInt64(10)},
			"description":   schema.StringAttribute{Required: true},
			"expression":    schema.StringAttribute{Required: true},
			"action_type":   schema.StringAttribute{Optional: true, Computed: true, Default: stringdefault.StaticString("block")},
			"action_status": schema.Int64Attribute{Optional: true, Computed: true, Default: int64default.StaticInt64(403)},
			"enabled":       schema.BoolAttribute{Optional: true, Computed: true, Default: booldefault.StaticBool(true)},
		},
	}
}

func (r *firewallRuleResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func toRuleInput(m *firewallRuleModel) client.FirewallRuleInput {
	action := client.RuleAction{Type: m.ActionType.ValueString()}
	if action.Type == "block" {
		st := m.ActionStatus.ValueInt64()
		action.Status = &st
	}
	return client.FirewallRuleInput{
		Position:    m.Position.ValueInt64(),
		Description: m.Description.ValueString(),
		Expression:  m.Expression.ValueString(),
		Action:      action,
		Enabled:     m.Enabled.ValueBool(),
	}
}

func (r *firewallRuleResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan firewallRuleModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	created, err := r.client.CreateFirewallRule(ctx, plan.TenantID.ValueString(), toRuleInput(&plan))
	if err != nil {
		resp.Diagnostics.AddError("Create firewall rule failed", err.Error())
		return
	}
	plan.ID = types.StringValue(created.ID)
	plan.TenantID = types.StringValue(created.TenantID)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *firewallRuleResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state firewallRuleModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	rules, err := r.client.ListFirewallRules(ctx, state.TenantID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Read firewall rule failed", err.Error())
		return
	}
	for _, rule := range rules {
		if rule.ID == state.ID.ValueString() {
			state.TenantID = types.StringValue(rule.TenantID)
			state.Position = types.Int64Value(rule.Position)
			state.Description = types.StringValue(rule.Description)
			state.Expression = types.StringValue(rule.Expression)
			state.ActionType = types.StringValue(rule.Action.Type)
			state.Enabled = types.BoolValue(rule.Enabled)
			if rule.Action.Status != nil {
				state.ActionStatus = types.Int64Value(*rule.Action.Status)
			}
			resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
			return
		}
	}
	resp.State.RemoveResource(ctx)
}

func (r *firewallRuleResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan firewallRuleModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	updated, err := r.client.UpdateFirewallRule(ctx, plan.TenantID.ValueString(), plan.ID.ValueString(), toRuleInput(&plan))
	if err != nil {
		resp.Diagnostics.AddError("Update firewall rule failed", err.Error())
		return
	}
	plan.TenantID = types.StringValue(updated.TenantID)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *firewallRuleResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state firewallRuleModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.client.DeleteFirewallRule(ctx, state.TenantID.ValueString(), state.ID.ValueString()); err != nil && err != client.ErrNotFound {
		resp.Diagnostics.AddError("Delete firewall rule failed", err.Error())
	}
}
