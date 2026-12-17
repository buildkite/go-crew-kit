// Package s3url parses S3 bucket locations without loading AWS configuration
// or contacting the endpoint.
package s3url

import (
	"errors"
	"fmt"
	"net/netip"
	"net/url"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/buildkite/go-crew-kit/hostname"
)

// Location identifies a bucket and an optional object key prefix.
type Location struct {
	Bucket   string
	Prefix   string // Decoded path without a leading or trailing slash.
	Endpoint string // HTTPS URL, or empty for AWS.
}

// Parse reads s3://bucket[/prefix][?endpoint=host[:port]]. Callers handle
// empty settings before parsing and reserve space for their object names by
// setting maxPrefixBytes to the remaining byte budget, including zero.
// The decoded prefix must be valid UTF-8 without controls or empty segments.
// Parse rejects . and .. segments because stores and proxies may normalize
// them to a different path.
//
// An endpoint accepts an ASCII hostname, IPv4 address or bracketed IPv6
// address, optionally followed by a port from 1 to 65535. To avoid ambiguous
// IPv4 spellings, a hostname can't end in a decimal or 0x hexadecimal label.
// Parse checks syntax only. Errors never include the input value.
func Parse(raw string, maxPrefixBytes int) (Location, error) {
	const form = "must be an s3://bucket[/prefix][?endpoint=host[:port]] URL"
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "s3" || u.Opaque != "" {
		return Location{}, errors.New(form)
	}
	if u.User != nil || u.Fragment != "" {
		return Location{}, errors.New("must not contain credentials or a fragment")
	}
	if !validBucket(u.Host) {
		return Location{}, errors.New("bucket must be a valid S3 bucket name: 3 to 63 lowercase letters, digits, dots, or hyphens")
	}

	prefix := strings.TrimPrefix(u.Path, "/")
	switch {
	case !utf8.ValidString(prefix):
		return Location{}, errors.New("prefix must be valid UTF-8")
	case strings.ContainsFunc(prefix, unicode.IsControl):
		return Location{}, errors.New("prefix must not contain control characters")
	case len(prefix) > maxPrefixBytes:
		return Location{}, fmt.Errorf("prefix must be at most %d bytes", maxPrefixBytes)
	case strings.HasPrefix(prefix, "/") || strings.HasSuffix(u.Path, "/"):
		return Location{}, errors.New("prefix must not start or end with a slash")
	case strings.Contains(prefix, "//"):
		return Location{}, errors.New("prefix must not contain empty path segments")
	}

	for _, segment := range strings.Split(prefix, "/") {
		if segment == "." || segment == ".." {
			return Location{}, errors.New("prefix must not contain . or .. path segments")
		}
	}

	query, err := url.ParseQuery(u.RawQuery)
	if err != nil {
		return Location{}, errors.New(form)
	}

	loc := Location{Bucket: u.Host, Prefix: prefix}
	if len(query) == 0 {
		return loc, nil
	}
	if len(query) != 1 || len(query["endpoint"]) != 1 {
		return Location{}, errors.New("endpoint must be the only query parameter, given once")
	}

	endpoint := query.Get("endpoint")
	if !validEndpoint(endpoint) {
		return Location{}, errors.New("endpoint must be a host and optional port from 1 to 65535, without a scheme, path, or credentials")
	}
	loc.Endpoint = "https://" + endpoint
	return loc, nil
}

func validBucket(name string) bool {
	if len(name) < 3 || len(name) > 63 || !hostname.Valid(name) || strings.ToLower(name) != name {
		return false
	}

	_, err := netip.ParseAddr(name)
	return err != nil
}
