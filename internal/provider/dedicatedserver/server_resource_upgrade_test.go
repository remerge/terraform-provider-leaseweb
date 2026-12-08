package dedicatedserver

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestServerResourceUpgradeStateV0(t *testing.T) {
	ctx := context.Background()
	r := &serverResource{}

	var current resource.SchemaResponse
	r.Schema(ctx, resource.SchemaRequest{}, &current)
	require.Equal(t, int64(1), current.Schema.Version)

	upgrader := r.UpgradeState(ctx)[0]
	priorType, ok := upgrader.PriorSchema.Type().TerraformType(ctx).(tftypes.Object)
	require.True(t, ok)
	locationType := priorType.AttributeTypes["location"]
	str := func(v string) tftypes.Value { return tftypes.NewValue(tftypes.String, v) }
	boolean := func(v bool) tftypes.Value { return tftypes.NewValue(tftypes.Bool, v) }

	prior := tftypes.NewValue(priorType, map[string]tftypes.Value{
		"id":                              str("12345678"),
		"reference":                       str("drn01.dw2.rmge.net"),
		"reverse_lookup":                  str("drn01.dw2.rmge.net"),
		"dhcp_lease":                      str(""),
		"powered_on":                      boolean(true),
		"public_network_interface_opened": boolean(true),
		"public_ip_null_routed":           boolean(false),
		"public_ip":                       str("95.211.20.42"),
		"remote_management_ip":            str("10.18.188.22"),
		"internal_mac":                    str("5C:6F:69:6E:C2:21"),
		"location": tftypes.NewValue(locationType, map[string]tftypes.Value{
			"rack":  str("KB08"),
			"site":  str("AMS-01"),
			"suite": str("HALL4"),
			"unit":  str("12"),
		}),
	})

	req := resource.UpgradeStateRequest{
		State: &tfsdk.State{Schema: *upgrader.PriorSchema, Raw: prior},
	}
	resp := resource.UpgradeStateResponse{
		State: tfsdk.State{
			Schema: current.Schema,
			Raw:    tftypes.NewValue(current.Schema.Type().TerraformType(ctx), nil),
		},
	}
	upgrader.StateUpgrader(ctx, req, &resp)
	require.False(t, resp.Diagnostics.HasError(), resp.Diagnostics)

	var got serverResourceModel
	require.False(t, resp.State.Get(ctx, &got).HasError())

	assert.Equal(t, types.StringValue("10.18.188.22"), got.RemoteIP)
	assert.Equal(t, types.StringValue("10.18.188.22"), got.RemoteManagementIP)
	assert.Equal(t, types.StringValue("KB08"), got.LocationRack)
	assert.Equal(t, types.StringValue("AMS-01"), got.LocationSite)
	assert.Equal(t, types.StringValue("HALL4"), got.LocationSuite)
	assert.Equal(t, types.StringValue("12"), got.LocationUnit)
	assert.False(t, got.Location.IsNull())
	assert.Equal(t, types.StringValue("drn01.dw2.rmge.net"), got.Reference)
	assert.Equal(t, types.BoolValue(true), got.PoweredOn)
	assert.True(t, got.PublicMAC.IsNull(), "attributes version 0 lacked stay null until refresh")
}
