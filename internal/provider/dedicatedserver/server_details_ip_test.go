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

func TestServerDetailsIPAddresses(t *testing.T) {
	var server dedicatedserver.Server
	require.NoError(t, json.Unmarshal([]byte(`{
		"networkInterfaces": {
			"public": {"ip": "95.211.20.42/26", "gateway": "95.211.20.62"},
			"internal": {"mac": null, "ip": null},
			"remoteManagement": {"ip": "10.18.188.22/26"}
		}
	}`), &server))

	details, diags := newServerDetails(context.Background(), &server)
	require.False(t, diags.HasError(), diags)

	assert.Equal(t, types.StringValue("95.211.20.42/26"), details.PublicIP, "kept as the API returns it")
	assert.Equal(t, types.StringValue("10.18.188.22/26"), details.RemoteIP, "kept as the API returns it")
	assert.True(t, details.InternalIP.IsNull())
	assert.True(t, details.InternalMAC.IsNull())
}

func TestIPAddress(t *testing.T) {
	for in, want := range map[string]string{
		"95.211.20.42/26":   "95.211.20.42",
		"95.211.20.42":      "95.211.20.42",
		"2001:db8::1/64":    "2001:db8::1",
		"not an ip address": "not an ip address",
		"":                  "",
	} {
		assert.Equal(t, want, ipAddress(in), in)
	}
}
