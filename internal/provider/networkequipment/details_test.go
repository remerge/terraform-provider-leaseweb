package networkequipment

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/leaseweb/leaseweb-go-sdk/networkequipment/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The shape the API returns for a firewall with a public IP address.
const firewall = `{
	"id": "12345",
	"name": "10070836-SIN-11-DC1-01-008-FW01",
	"type": "FIREWALL",
	"location": {"site": "SIN-11", "suite": "DC1-01", "rack": "008", "unit": "040"},
	"rack": {"id": "11706116", "type": "DEDICATED"},
	"specs": {"brand": "CISCO", "model": "ASA5515-BUN-K9"},
	"serialNumber": "FCH18377FXN",
	"networkInterfaces": {
		"public": {"mac": null, "ip": "192.0.2.10/29", "nullRouted": false, "gateway": "192.0.2.9", "ports": [{"name": "PUB-SW01", "port": "0-0-12"}], "locationId": null},
		"internal": {"mac": null, "ip": null, "nullRouted": null, "gateway": null, "ports": []},
		"remoteManagement": {"mac": null, "ip": null, "gateway": null, "ports": [], "locationId": null}
	},
	"powerPorts": [{"name": "PDU01", "port": "7"}],
	"contract": {"id": "49704019000400", "deliveryStatus": "ACTIVE", "reference": null},
	"managed": false
}`

func TestNewDetails(t *testing.T) {
	var equipment networkequipment.NetworkEquipment
	require.NoError(t, json.Unmarshal([]byte(firewall), &equipment))

	d, diags := newDetails(context.Background(), &equipment)
	require.False(t, diags.HasError(), diags)

	assert.Equal(t, types.StringValue("12345"), d.ID)
	assert.Equal(t, types.StringValue("FIREWALL"), d.Type)
	assert.Equal(t, types.StringValue("CISCO"), d.Brand)
	assert.Equal(t, types.StringValue("ASA5515-BUN-K9"), d.Model)
	assert.Equal(t, types.StringValue("FCH18377FXN"), d.SerialNumber)
	assert.Equal(t, types.StringValue("040"), d.LocationUnit)
	assert.Equal(t, types.StringValue("11706116"), d.RackID)
	assert.Equal(t, types.StringValue("DEDICATED"), d.RackType)
	assert.True(t, d.RackCapacity.IsNull())
	assert.Equal(t, types.StringValue("192.0.2.10/29"), d.PublicIP, "kept as the API returns it")
	assert.Equal(t, types.BoolValue(false), d.PublicIPNullRouted)
	assert.True(t, d.PublicMAC.IsNull())
	assert.True(t, d.Reference.IsNull(), "a contract without reference")
	assert.Len(t, d.PublicPorts.Elements(), 1)
	assert.Empty(t, d.InternalPorts.Elements())
	assert.Len(t, d.PowerPorts.Elements(), 1)
}

func TestNewDetailsWithoutInterfaces(t *testing.T) {
	var equipment networkequipment.NetworkEquipment
	require.NoError(t, json.Unmarshal([]byte(`{"id": "1", "contract": {"reference": "sw-core1.dw2.example.net"}}`), &equipment))

	d, diags := newDetails(context.Background(), &equipment)
	require.False(t, diags.HasError(), diags)

	assert.Equal(t, types.StringValue("sw-core1.dw2.example.net"), d.Reference)
	assert.True(t, d.PublicPorts.IsNull())
	assert.True(t, d.RemotePorts.IsNull())
	assert.Empty(t, d.PowerPorts.Elements())
	assert.True(t, d.Model.IsNull())
}

func TestDetailsAttributesAreDescribed(t *testing.T) {
	assert.Len(t, detailsDescriptions, len(detailsAttrTypes))
	for name := range detailsAttrTypes {
		assert.NotEmpty(t, detailsDescriptions[name], name)
	}
}

func TestDetailsFitTheDataSourceList(t *testing.T) {
	var equipment networkequipment.NetworkEquipment
	require.NoError(t, json.Unmarshal([]byte(firewall), &equipment))
	d, diags := newDetails(context.Background(), &equipment)
	require.False(t, diags.HasError(), diags)

	_, diags = types.ListValueFrom(context.Background(), types.ObjectType{AttrTypes: detailsAttrTypes}, []details{d})
	assert.False(t, diags.HasError(), diags)
}
