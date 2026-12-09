package utils

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestIPAddress(t *testing.T) {
	for in, want := range map[string]string{
		"95.211.20.42/26":   "95.211.20.42",
		"95.211.20.42":      "95.211.20.42",
		"2001:db8::1/64":    "2001:db8::1",
		"not an ip address": "not an ip address",
		"":                  "",
	} {
		assert.Equal(t, want, IPAddress(in), in)
	}
}
