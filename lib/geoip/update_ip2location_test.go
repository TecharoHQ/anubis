package geoip_test

import (
	"archive/zip"
	"bytes"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"path/filepath"
	"testing"

	"github.com/TecharoHQ/anubis/lib/config"
	"github.com/TecharoHQ/anubis/lib/geoip"
	"github.com/TecharoHQ/anubis/lib/geoip/geoiptest"
)

func makeZIP(t *testing.T, files map[string][]byte) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for name, content := range files {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write(content); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestIP2LocationAutoUpdate(t *testing.T) {
	asnMMDB := geoiptest.ASNDatabase(t, geoiptest.DefaultRecords)
	countryMMDB := geoiptest.CountryDatabase(t, geoiptest.DefaultRecords)

	asnZIP := makeZIP(t, map[string][]byte{
		"LICENSE-CC-BY-SA-4.0.TXT": []byte("CC BY-SA 4.0"),
		"IP2LOCATION-LITE-ASN.MMDB": asnMMDB,
	})
	countryZIP := makeZIP(t, map[string][]byte{
		"LICENSE-CC-BY-SA-4.0.TXT":  []byte("CC BY-SA 4.0"),
		"IP2LOCATION-LITE-DB1.MMDB": countryMMDB,
	})

	const token = "test-ip2l-token"
	var requests int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
		if r.URL.Query().Get("token") != token {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		switch r.URL.Query().Get("file") {
		case config.DefaultIP2LocationASNEditionID:
			w.Header().Set("Content-Type", "application/zip")
			_, _ = w.Write(asnZIP)
		case config.DefaultIP2LocationCountryEditionID:
			w.Header().Set("Content-Type", "application/zip")
			_, _ = w.Write(countryZIP)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	t.Setenv("ANUBIS_TEST_IP2L_TOKEN", token)
	provider := config.GeoIPUpdateProviderIP2Location
	dir := t.TempDir()

	cfg := &config.GeoIPDatabases{
		ASN:     &config.GeoIPDatabase{Path: filepath.Join(dir, "IP2LOCATION-LITE-ASN.MMDB")},
		Country: &config.GeoIPDatabase{Path: filepath.Join(dir, "IP2LOCATION-LITE-DB1.MMDB")},
		AutoUpdate: &config.GeoIPAutoUpdate{
			Provider:      &provider,
			LicenseKeyEnv: "ANUBIS_TEST_IP2L_TOKEN",
			Endpoint:      new(srv.URL),
		},
	}

	if err := cfg.Valid(); err != nil {
		t.Fatalf("config invalid: %v", err)
	}

	db, err := geoip.New(t.Context(), discardLogger(), cfg)
	if err != nil {
		t.Fatalf("geoip.New: %v", err)
	}

	if requests != 2 {
		t.Fatalf("expected 2 initial downloads, got %d", requests)
	}

	addr := netip.MustParseAddr("1.1.1.1")
	asn, org, ok := db.LookupASN(addr)
	if !ok || asn != 13335 || org != "Cloudflare, Inc." {
		t.Errorf("LookupASN(1.1.1.1): got (%d, %q, %v)", asn, org, ok)
	}

	cc, ok := db.LookupCountry(addr)
	if !ok || cc != "us" {
		t.Errorf("LookupCountry(1.1.1.1): got (%q, %v)", cc, ok)
	}
}

func TestIP2LocationAutoUpdateErrors(t *testing.T) {
	t.Run("missing mmdb in archive", func(t *testing.T) {
		badZIP := makeZIP(t, map[string][]byte{
			"README.TXT": []byte("no database here"),
		})
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, _ = w.Write(badZIP)
		}))
		defer srv.Close()

		t.Setenv("ANUBIS_TEST_IP2L_TOKEN", "tok")
		provider := config.GeoIPUpdateProviderIP2Location
		cfg := &config.GeoIPDatabases{
			Country: &config.GeoIPDatabase{Path: filepath.Join(t.TempDir(), "country.mmdb")},
			AutoUpdate: &config.GeoIPAutoUpdate{
				Provider:      &provider,
				LicenseKeyEnv: "ANUBIS_TEST_IP2L_TOKEN",
				Endpoint:      new(srv.URL),
			},
		}

		_, err := geoip.New(t.Context(), discardLogger(), cfg)
		if !errors.Is(err, geoip.ErrMissingMMDBInArchive) {
			t.Fatalf("want ErrMissingMMDBInArchive, got: %v", err)
		}
	})

	t.Run("non-zip response", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, _ = w.Write([]byte("NO PERMISSION"))
		}))
		defer srv.Close()

		t.Setenv("ANUBIS_TEST_IP2L_TOKEN", "tok")
		provider := config.GeoIPUpdateProviderIP2Location
		cfg := &config.GeoIPDatabases{
			Country: &config.GeoIPDatabase{Path: filepath.Join(t.TempDir(), "country.mmdb")},
			AutoUpdate: &config.GeoIPAutoUpdate{
				Provider:      &provider,
				LicenseKeyEnv: "ANUBIS_TEST_IP2L_TOKEN",
				Endpoint:      new(srv.URL),
			},
		}

		_, err := geoip.New(t.Context(), discardLogger(), cfg)
		if err == nil {
			t.Fatal("expected error for non-zip response, got nil")
		}
	})
}
