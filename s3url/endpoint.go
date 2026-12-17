package s3url

import (
	"net"
	"net/netip"
	"strconv"
	"strings"

	"github.com/buildkite/go-crew-kit/hostname"
)

func validEndpoint(endpoint string) bool {
	host := endpoint
	bracketed := strings.HasPrefix(endpoint, "[")
	if bracketed && strings.HasSuffix(endpoint, "]") {
		host = endpoint[1 : len(endpoint)-1]
	} else if strings.Contains(endpoint, ":") {
		name, port, err := net.SplitHostPort(endpoint)
		if err != nil {
			return false
		}

		n, err := strconv.ParseUint(port, 10, 16)
		if err != nil || n == 0 {
			return false
		}
		host = name
	}

	if ip, err := netip.ParseAddr(host); err == nil {
		return ip.Zone() == "" && ip.Is6() == bracketed
	}
	if bracketed || !hostname.Valid(host) {
		return false
	}

	// Resolvers can read names like 10.1 or 0x7f000001 as IPv4 addresses.
	last := strings.ToLower(host[strings.LastIndexByte(host, '.')+1:])
	if hex, ok := strings.CutPrefix(last, "0x"); ok {
		return strings.Trim(hex, "0123456789abcdef") != ""
	}
	return strings.Trim(last, "0123456789") != ""
}
