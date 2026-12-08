package dedicatedserver

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/leaseweb/leaseweb-go-sdk/dedicatedserver/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewServerDetails(t *testing.T) {
	var server dedicatedserver.Server
	require.NoError(t, json.Unmarshal([]byte(`{
		"id": "12345678",
		"networkInterfaces": {
			"public": {"mac": "AA:BB:CC:DD:EE:FF", "ports": [{"name": "PUB-SW01", "port": "0-0-39"}]}
		},
		"specs": {
			"hardwareRaidNvmeCapable": true,
			"hdd": [{"id": "U2_3.84TBMU", "amount": 8, "size": 3.84, "unit": "TB", "type": "NVME", "performanceType": null}]
		}
	}`), &server))

	details, diags := newServerDetails(context.Background(), &server)
	require.False(t, diags.HasError(), diags)

	t.Run("keeps the disk size the API sent", func(t *testing.T) {
		var disks []diskModel
		require.False(t, details.Disks.ElementsAs(context.Background(), &disks, false).HasError())
		require.Len(t, disks, 1)
		assert.Equal(t, types.Float64Value(3.84), disks[0].Size)
		assert.Equal(t, types.Int32Value(8), disks[0].Amount)
		assert.True(t, disks[0].PerformanceType.IsNull())
	})

	t.Run("reads hardwareRaidNvmeCapable the SDK model lacks", func(t *testing.T) {
		assert.Equal(t, types.BoolValue(true), details.HardwareRaidNvmeCapable)
		assert.True(t, details.HardwareRaidCapable.IsNull())
	})

	t.Run("ports of a missing interface are null", func(t *testing.T) {
		assert.Len(t, details.PublicPorts.Elements(), 1)
		assert.True(t, details.InternalPorts.IsNull())
		assert.True(t, details.RemotePorts.IsNull())
		assert.Empty(t, details.PowerPorts.Elements())
	})

	t.Run("pci cards are empty when specs list none", func(t *testing.T) {
		assert.Empty(t, details.PCICards.Elements())
		assert.False(t, details.PCICards.IsNull())
	})
}
