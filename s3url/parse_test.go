package s3url_test

import (
	"strings"
	"testing"

	"github.com/buildkite/go-crew-kit/s3url"
)

func TestParse(t *testing.T) {
	longBucket := strings.Repeat("a", 63)
	for _, tc := range []struct {
		raw   string
		limit int
		want  s3url.Location
	}{
		{"s3://ci.seeds", 0, s3url.Location{Bucket: "ci.seeds"}},
		{"s3://a-1", 0, s3url.Location{Bucket: "a-1"}},
		{"s3://" + longBucket, 0, s3url.Location{Bucket: longBucket}},
		{"s3://seeds/.cache/git.v2", 64, s3url.Location{Bucket: "seeds", Prefix: ".cache/git.v2"}},
		{"s3://seeds/team%20a/git%3F", 11, s3url.Location{Bucket: "seeds", Prefix: "team a/git?"}},
		{"s3://seeds/%C3%A9", 2, s3url.Location{Bucket: "seeds", Prefix: "é"}},
		{"s3://ci-cache/team/git?endpoint=minio.example:9000", 8, s3url.Location{Bucket: "ci-cache", Prefix: "team/git", Endpoint: "https://minio.example:9000"}},
	} {
		t.Run(tc.raw, func(t *testing.T) {
			got, err := s3url.Parse(tc.raw, tc.limit)
			if err != nil {
				t.Fatal(err)
			}
			if got != tc.want {
				t.Errorf("Parse = %+v, want %+v", got, tc.want)
			}
		})
	}
}

func TestParseInvalid(t *testing.T) {
	for _, raw := range []string{
		"", "https://seeds", "s3:seeds", "s3://key:secret%zz@seeds", "s3://key:secret@seeds", "s3://seeds#secret",
		"s3://", "s3:///team", "s3://ab", "s3://" + strings.Repeat("a", 64),
		"s3://Secret", "s3://-seeds", "s3://seeds-", "s3://se_eds", "s3://ci..seeds", "s3://ci.-seeds", "s3://ci-.seeds",
		"s3://192.168.1.1", "s3://seeds:9000",
		"s3://seeds/", "s3://seeds/team/", "s3://seeds//team", "s3://seeds/team//git", "s3://seeds/team%2F",
		"s3://seeds/./git", "s3://seeds/team/../git", "s3://seeds/team/%2e%2E",
		"s3://seeds/secret%00", "s3://seeds/team%C2%85", "s3://seeds/team%FF",
		"s3://seeds?secret=x", "s3://seeds?endpoint=minio.example;secret=x", "s3://seeds?endpoint=a.example&endpoint=b.example",
		"s3://seeds?endpoint=minio.example&region=us-east-1",
	} {
		t.Run(raw, func(t *testing.T) {
			checkInvalid(t, raw, 64)
		})
	}

	checkInvalid(t, "s3://seeds/%C3%A9", 1)
	checkInvalid(t, "s3://seeds/a", 0)
}

func TestParseEndpoint(t *testing.T) {
	for _, endpoint := range []string{
		"s3.us-east-1.example", "0xproxy", "123.example", "minio.example:65535",
		"10.0.0.1:1", "[::1]", "[2001:0DB8::1]:443",
	} {
		t.Run(endpoint, func(t *testing.T) {
			got, err := s3url.Parse("s3://seeds?endpoint="+endpoint, 64)
			if err != nil {
				t.Fatal(err)
			}

			want := s3url.Location{Bucket: "seeds", Endpoint: "https://" + endpoint}
			if got != want {
				t.Errorf("Parse = %+v, want %+v", got, want)
			}
		})
	}

	for _, endpoint := range []string{
		"", ":9000", "https://minio.example", "minio.example/seeds", "key:secret@minio.example", "bad..host",
		"minio.example?", "minio.example%23", "minio.example:", "minio.example:abc", "minio.example:0", "minio.example:65536",
		"2001:db8::1", "[minio.example]", "[10.0.0.1]:9000", "[fe80::1%25eth0]",
		"minio.example.", "K.example",
		"010.0.0.1", "999.0.0.1:9000", "10.1", "167772161:9000", "0x0a.0.0.1",
		"proxy.123", "proxy.0xff", "proxy.0XAF:443",
	} {
		t.Run(endpoint, func(t *testing.T) {
			checkInvalid(t, "s3://seeds/team?endpoint="+endpoint, 64)
		})
	}
}

func checkInvalid(t *testing.T, raw string, limit int) {
	t.Helper()

	got, err := s3url.Parse(raw, limit)
	if err == nil {
		t.Fatalf("Parse(%q, %d) succeeded, want error", raw, limit)
	}
	if got != (s3url.Location{}) {
		t.Errorf("Parse(%q, %d) = %+v, want zero location on error", raw, limit, got)
	}

	message := strings.ToLower(err.Error())
	if strings.Contains(message, "secret") || strings.Contains(message, "minio") || strings.Contains(message, "seeds") {
		t.Errorf("error repeats a URL value: %v", err)
	}
}
