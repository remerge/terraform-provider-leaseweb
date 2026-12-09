package utils

import (
	"net"
	"strings"
)

// IPAddress returns the address part of an interface IP the API returns
// with a prefix length ("95.211.20.42/26" becomes "95.211.20.42"), for API
// endpoints that take the bare address. A value that is not an IP address
// is returned unchanged.
func IPAddress(value string) string {
	ip := net.ParseIP(strings.SplitN(value, "/", 2)[0])
	if ip == nil {
		return value
	}
	return ip.String()
}
