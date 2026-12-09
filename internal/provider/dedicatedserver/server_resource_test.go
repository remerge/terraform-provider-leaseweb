package dedicatedserver

import (
	"context"
	"errors"
	"net/http"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/leaseweb/leaseweb-go-sdk/dedicatedserver/v2"
	"github.com/stretchr/testify/assert"
)

func TestPublicNetworkInterfaceOpened(t *testing.T) {
	ctx := context.Background()
	open := dedicatedserver.OperationNetworkInterface{}
	open.SetStatus("open")
	apiErr := errors.New("api error")
	response := func(code int) *http.Response {
		return &http.Response{StatusCode: code, Status: http.StatusText(code), Body: http.NoBody}
	}

	t.Run("reads the status", func(t *testing.T) {
		got, diags := publicNetworkInterfaceOpened(ctx, types.BoolNull(), &open, response(200), nil)
		assert.False(t, diags.HasError())
		assert.Equal(t, types.BoolValue(true), got)
	})

	t.Run("a server without public interface is not opened", func(t *testing.T) {
		got, diags := publicNetworkInterfaceOpened(ctx, types.BoolValue(true), nil, response(404), apiErr)
		assert.Empty(t, diags)
		assert.Equal(t, types.BoolValue(false), got)
	})

	t.Run("a 5xx warns and keeps the previous value", func(t *testing.T) {
		got, diags := publicNetworkInterfaceOpened(ctx, types.BoolValue(true), nil, response(503), apiErr)
		assert.False(t, diags.HasError())
		assert.Equal(t, 1, diags.WarningsCount())
		assert.Equal(t, types.BoolValue(true), got)
	})

	t.Run("a 5xx on import leaves the value unset", func(t *testing.T) {
		got, diags := publicNetworkInterfaceOpened(ctx, types.BoolNull(), nil, response(503), apiErr)
		assert.False(t, diags.HasError())
		assert.True(t, got.IsNull())
	})

	t.Run("other client errors fail", func(t *testing.T) {
		_, diags := publicNetworkInterfaceOpened(ctx, types.BoolNull(), nil, response(403), apiErr)
		assert.True(t, diags.HasError())
	})
}
