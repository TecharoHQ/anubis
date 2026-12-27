package config

import (
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/hashicorp/hcl/v2"
)

func loadGeoIP(t *testing.T, src string) Result {
	t.Helper()
	src += `
version = 2
honeypot {
  enabled = true
  implementation = "naive"
}
status_codes {}
`
	return loadWithFS(fstest.MapFS{"test.hcl": {Data: []byte(src)}}, "test.hcl")
}

func TestGeoIPOptional(t *testing.T) {
	result := loadGeoIP(t, "")
	if result.Diagnostics.HasErrors() || result.Config.GeoIP != nil {
		t.Fatalf("omitted geoip: got %+v with %v", result.Config.GeoIP, result.Diagnostics)
	}

	result = loadGeoIP(t, `geoip {
  asn {
    path = "asn.mmdb"
    edition_id = "GeoIP2-ASN"
  }
}`)
	g := result.Config.GeoIP
	if result.Diagnostics.HasErrors() || g == nil || g.ASNEditionID() != "GeoIP2-ASN" ||
		g.Country != nil || g.AutoUpdate != nil {
		t.Fatalf("ASN only: got %+v with %v", g, result.Diagnostics)
	}
}

func TestGeoIP(t *testing.T) {
	t.Setenv("TEST_MAXMIND_KEY", "test")
	result := loadGeoIP(t, `geoip {
  asn { path = "asn.mmdb" }
  country {
    path = "country.mmdb"
    edition_id = "GeoIP2-Country"
    country_field = "registered_country"
  }
  auto_update {
    account_id = 123
    license_key_env = "TEST_MAXMIND_KEY"
    interval = "1h"
    endpoint = "https://updates.example.com"
  }
}`)
	if result.Diagnostics.HasErrors() {
		t.Fatal(result.Diagnostics)
	}
	g := result.Config.GeoIP
	if g == nil || g.ASN == nil || g.Country == nil || g.AutoUpdate == nil {
		t.Fatalf("incomplete geoip: %+v", g)
	}
	if g.ASN.Path != "asn.mmdb" || g.ASNEditionID() != "GeoLite2-ASN" ||
		g.Country.Path != "country.mmdb" || g.CountryEditionID() != "GeoIP2-Country" ||
		g.Country.GetCountryField() != CountryFieldRegisteredCountry {
		t.Errorf("unexpected databases: %+v %+v", g.ASN, g.Country)
	}
	u := g.AutoUpdate
	if u.AccountID != 123 || u.LicenseKeyEnv != "TEST_MAXMIND_KEY" || u.GetInterval() != time.Hour ||
		u.Endpoint == nil || *u.Endpoint != "https://updates.example.com" {
		t.Errorf("unexpected update settings: %+v", u)
	}
}

func TestGeoIPJSONDefaults(t *testing.T) {
	src := `{
  "version": 2,
  "honeypot": {"enabled": true, "implementation": "naive"},
  "status_codes": {},
  "geoip": {
    "country": {"path": "country.mmdb"},
    "auto_update": {"account_id": 42, "license_key_env": "TEST_MAXMIND_KEY"}
  }
}`
	t.Setenv("TEST_MAXMIND_KEY", "test")
	result := loadWithFS(fstest.MapFS{"test.json": {Data: []byte(src)}}, "test.json")
	if result.Diagnostics.HasErrors() {
		t.Fatal(result.Diagnostics)
	}
	g := result.Config.GeoIP
	if g == nil || g.ASN != nil || g.Country == nil || g.CountryEditionID() != "GeoLite2-Country" ||
		g.Country.GetCountryField() != "country" || g.AutoUpdate == nil || g.AutoUpdate.GetInterval() != 24*time.Hour {
		t.Fatalf("unexpected defaults: %+v", g)
	}
}

func TestGeoIPDiagnostics(t *testing.T) {
	t.Setenv("TEST_MAXMIND_KEY", "")
	type diagnostic struct {
		line int
		text string
	}
	for _, tt := range []struct {
		name string
		src  string
		want []diagnostic
	}{
		{"empty", "geoip {}", []diagnostic{{1, "Missing GeoIP database"}}},
		{"duplicates", `geoip {
  asn { path = "a" }
  asn { path = "b" }
}
geoip {}`, []diagnostic{{3, "Duplicate block"}, {5, "Duplicate block"}}},
		{"required", `geoip {
  country {}
  auto_update {}
}`, []diagnostic{{2, "path"}, {3, "account_id"}, {3, "license_key_env"}}},
		{"invalid fields", `geoip {
  asn {
    path = ""
    edition_id = ""
    country_field = "country"
  }
  country {
    path = "b"
    country_field = "continent"
  }
  auto_update {
    account_id = 0
    license_key_env = "TEST_MAXMIND_KEY"
    interval = "59m"
    endpoint = "ftp://example.com"
  }
}`, []diagnostic{
			{3, "must define path"}, {4, "edition_id must not be empty"},
			{5, "only be set on the country database"}, {9, "Invalid country_field"},
			{12, "account_id"}, {13, "is not set"}, {14, "too short"}, {15, "absolute http"},
		}},
		{"mixed errors", `geoip {
  asn { path = [] }
  auto_update {
    account_id = false
    license_key_env = ""
    interval = "soon"
    endpoint = "://"
  }
}`, []diagnostic{
			{2, "Unsuitable value type"}, {4, "Unsuitable value type"},
			{6, "Invalid interval"}, {5, "must define license_key_env"}, {7, "Invalid endpoint"},
		}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			result := loadGeoIP(t, tt.src)
			if len(result.Diagnostics) != len(tt.want) {
				t.Fatalf("got %d diagnostics, want %d: %v", len(result.Diagnostics), len(tt.want), result.Diagnostics)
			}
			for i, want := range tt.want {
				d := result.Diagnostics[i]
				if d.Severity != hcl.DiagError || d.Subject == nil || d.Subject.Filename != "test.hcl" ||
					d.Subject.Start.Line != want.line || !strings.Contains(d.Summary+" "+d.Detail, want.text) {
					t.Errorf("want %q on line %d, got %v", want.text, want.line, d)
				}
			}
		})
	}
}
