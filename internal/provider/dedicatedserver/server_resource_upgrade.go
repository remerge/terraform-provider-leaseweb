package dedicatedserver

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
)

// serverResourceModelV0 is the state of schema version 0, the schema of the
// upstream provider up to v1.32.1.
type serverResourceModelV0 struct {
	ID                           types.String `tfsdk:"id"`
	Reference                    types.String `tfsdk:"reference"`
	ReverseLookup                types.String `tfsdk:"reverse_lookup"`
	DHCPLease                    types.String `tfsdk:"dhcp_lease"`
	PoweredOn                    types.Bool   `tfsdk:"powered_on"`
	PublicNetworkInterfaceOpened types.Bool   `tfsdk:"public_network_interface_opened"`
	PublicIPNullRouted           types.Bool   `tfsdk:"public_ip_null_routed"`
	PublicIP                     types.String `tfsdk:"public_ip"`
	RemoteManagementIP           types.String `tfsdk:"remote_management_ip"`
	InternalMAC                  types.String `tfsdk:"internal_mac"`
	Location                     types.Object `tfsdk:"location"`
}

func serverResourceSchemaV0() *schema.Schema {
	return &schema.Schema{
		Attributes: map[string]schema.Attribute{
			"id":                              schema.StringAttribute{Computed: true},
			"reference":                       schema.StringAttribute{Optional: true, Computed: true},
			"reverse_lookup":                  schema.StringAttribute{Optional: true, Computed: true},
			"dhcp_lease":                      schema.StringAttribute{Optional: true, Computed: true},
			"powered_on":                      schema.BoolAttribute{Optional: true, Computed: true},
			"public_network_interface_opened": schema.BoolAttribute{Optional: true, Computed: true},
			"public_ip_null_routed":           schema.BoolAttribute{Optional: true, Computed: true},
			"public_ip":                       schema.StringAttribute{Computed: true},
			"remote_management_ip":            schema.StringAttribute{Computed: true},
			"internal_mac":                    schema.StringAttribute{Computed: true},
			"location": schema.SingleNestedAttribute{
				Computed: true,
				Attributes: map[string]schema.Attribute{
					"rack":  schema.StringAttribute{Computed: true},
					"site":  schema.StringAttribute{Computed: true},
					"suite": schema.StringAttribute{Computed: true},
					"unit":  schema.StringAttribute{Computed: true},
				},
			},
		},
	}
}

// UpgradeState moves version 0 state to version 1: remote_management_ip is
// copied to remote_ip and the location object to the location_* attributes.
// The deprecated attributes keep their values. Attributes version 0 did not
// have stay null until the next refresh.
func (s *serverResource) UpgradeState(_ context.Context) map[int64]resource.StateUpgrader {
	return map[int64]resource.StateUpgrader{
		0: {
			PriorSchema: serverResourceSchemaV0(),
			StateUpgrader: func(
				ctx context.Context,
				req resource.UpgradeStateRequest,
				resp *resource.UpgradeStateResponse,
			) {
				var prior serverResourceModelV0
				resp.Diagnostics.Append(req.State.Get(ctx, &prior)...)
				if resp.Diagnostics.HasError() {
					return
				}

				location := locationResourceModel{
					Rack:  types.StringNull(),
					Site:  types.StringNull(),
					Suite: types.StringNull(),
					Unit:  types.StringNull(),
				}
				if !prior.Location.IsNull() && !prior.Location.IsUnknown() {
					resp.Diagnostics.Append(prior.Location.As(ctx, &location, basetypes.ObjectAsOptions{})...)
					if resp.Diagnostics.HasError() {
						return
					}
				}
				priorLocation := prior.Location
				if priorLocation.IsUnknown() {
					priorLocation = types.ObjectNull(locationAttrTypes)
				}

				resp.Diagnostics.Append(resp.State.Set(ctx, serverResourceModel{
					ID:                           prior.ID,
					Reference:                    prior.Reference,
					ReverseLookup:                prior.ReverseLookup,
					DHCPLease:                    prior.DHCPLease,
					PoweredOn:                    prior.PoweredOn,
					PublicNetworkInterfaceOpened: prior.PublicNetworkInterfaceOpened,
					PublicIPNullRouted:           prior.PublicIPNullRouted,
					PublicIP:                     prior.PublicIP,
					RemoteIP:                     prior.RemoteManagementIP,
					RemoteManagementIP:           prior.RemoteManagementIP,
					InternalMAC:                  prior.InternalMAC,
					Location:                     priorLocation,
					LocationRack:                 location.Rack,
					LocationSite:                 location.Site,
					LocationSuite:                location.Suite,
					LocationUnit:                 location.Unit,
					PublicPorts:                  types.ListNull(types.ObjectType{AttrTypes: portAttrTypes}),
					InternalPorts:                types.ListNull(types.ObjectType{AttrTypes: portAttrTypes}),
					RemotePorts:                  types.ListNull(types.ObjectType{AttrTypes: portAttrTypes}),
					PowerPorts:                   types.ListNull(types.ObjectType{AttrTypes: portAttrTypes}),
					Disks:                        types.ListNull(types.ObjectType{AttrTypes: diskAttrTypes}),
					PCICards:                     types.ListNull(types.StringType),
				})...)
			},
		},
	}
}
