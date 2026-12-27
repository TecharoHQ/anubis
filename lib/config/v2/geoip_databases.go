package config

import (
	"fmt"
	"net/url"
	"os"
	"time"

	"github.com/hashicorp/hcl/v2"
	"github.com/hashicorp/hcl/v2/gohcl"
)

const (
	DefaultGeoIPASNEditionID     = "GeoLite2-ASN"
	DefaultGeoIPCountryEditionID = "GeoLite2-Country"
	DefaultGeoIPUpdateInterval   = 24 * time.Hour
	MinimumGeoIPUpdateInterval   = time.Hour
	DefaultGeoIPCountryField     = CountryFieldCountry
)

// CountryField selects which country record in a MaxMind country database is
// used for geoip rules.
type CountryField string

const (
	// CountryFieldCountry is the country where MaxMind believes the IP address is located.
	CountryFieldCountry CountryField = "country"
	// CountryFieldRegisteredCountry is the country the IP address is registered to.
	CountryFieldRegisteredCountry CountryField = "registered_country"
)

// GeoIPDatabases configures the MaxMind databases used for asns and geoip
// rules and ASN logging.
type GeoIPDatabases struct {
	ASN        *GeoIPDatabase   `json:"asn,omitempty" jsonschema:"title=ASN database,description=Maps IP addresses to autonomous systems. The default edition is GeoLite2-ASN."`
	Country    *GeoIPDatabase   `json:"country,omitempty" jsonschema:"title=Country database,description=Maps IP addresses to countries. The default edition is GeoLite2-Country."`
	AutoUpdate *GeoIPAutoUpdate `json:"auto_update,omitempty" jsonschema:"title=Automatic updates,description=Download the configured databases from MaxMind at regular intervals."`
}

// ASNEditionID returns the MaxMind edition ID for the ASN database.
func (g *GeoIPDatabases) ASNEditionID() string {
	return g.ASN.editionID(DefaultGeoIPASNEditionID)
}

// CountryEditionID returns the MaxMind edition ID for the country database.
func (g *GeoIPDatabases) CountryEditionID() string {
	return g.Country.editionID(DefaultGeoIPCountryEditionID)
}

// GeoIPDatabase is a single MaxMind database on disk.
type GeoIPDatabase struct {
	Path         string        `json:"path" jsonschema:"title=Database path,description=Path to the MaxMind database file.,minLength=1,example=/var/lib/anubis/GeoLite2-ASN.mmdb,required"`
	EditionID    *string       `json:"edition_id,omitempty" jsonschema:"title=MaxMind edition ID,description=The database edition to download during automatic updates.,minLength=1,example=GeoIP2-Country"`
	CountryField *CountryField `json:"country_field,omitempty" jsonschema:"title=Country field,description=The record used for country lookups. Only valid in the country block.,enum=country,enum=registered_country,default=country"`
}

// GetCountryField returns the configured country field or the default.
func (g *GeoIPDatabase) GetCountryField() CountryField {
	if g == nil || g.CountryField == nil {
		return DefaultGeoIPCountryField
	}

	return *g.CountryField
}

func (g *GeoIPDatabase) editionID(def string) string {
	if g == nil || g.EditionID == nil {
		return def
	}

	return *g.EditionID
}

// GeoIPAutoUpdate configures automatic database updates from MaxMind.
type GeoIPAutoUpdate struct {
	AccountID     int     `json:"account_id" jsonschema:"title=MaxMind account ID,description=The numeric account ID used to download databases.,minimum=1,required"`
	LicenseKeyEnv string  `json:"license_key_env" jsonschema:"title=License key environment variable,description=Name of the environment variable containing the MaxMind license key.,minLength=1,example=MAXMIND_LICENSE_KEY,required"`
	Interval      *string `json:"interval,omitempty" jsonschema:"title=Update interval,description=Time between updates as a Go duration of at least one hour.,default=24h,example=72h"`
	Endpoint      *string `json:"endpoint,omitempty" jsonschema:"title=Update endpoint,description=Absolute HTTP or HTTPS URL for database downloads.,format=uri,example=https://updates.maxmind.com"`
}

// GetInterval returns the parsed update interval or the default.
func (g *GeoIPAutoUpdate) GetInterval() time.Duration {
	if g.Interval == nil {
		return DefaultGeoIPUpdateInterval
	}

	// The decoder validates the interval before returning the configuration.
	d, _ := time.ParseDuration(*g.Interval)
	return d
}

// LicenseKey reads the license key from the configured environment variable.
func (g *GeoIPAutoUpdate) LicenseKey() string {
	return os.Getenv(g.LicenseKeyEnv)
}

var geoIPSchema = &hcl.BodySchema{
	Blocks: []hcl.BlockHeaderSchema{
		{Type: "asn"},
		{Type: "country"},
		{Type: "auto_update"},
	},
}

var geoIPDatabaseSchema = &hcl.BodySchema{
	Attributes: []hcl.AttributeSchema{
		{Name: "path", Required: true},
		{Name: "edition_id"},
		{Name: "country_field"},
	},
}

var geoIPAutoUpdateSchema = &hcl.BodySchema{
	Attributes: []hcl.AttributeSchema{
		{Name: "account_id", Required: true},
		{Name: "license_key_env", Required: true},
		{Name: "interval"},
		{Name: "endpoint"},
	},
}

func decodeGeoIP(ctx *hcl.EvalContext, block *hcl.Block) (*GeoIPDatabases, hcl.Diagnostics) {
	result := new(GeoIPDatabases)
	content, diags := block.Body.Content(geoIPSchema)
	seen := make(singletons)
	for _, child := range content.Blocks {
		if !seen.accept(child, &diags) {
			continue
		}

		switch child.Type {
		case "asn", "country":
			db := new(GeoIPDatabase)
			fields := decodeGeoIPFields(ctx, child, geoIPDatabaseSchema, &diags)
			fields.decode("path", &db.Path)
			fields.decode("edition_id", &db.EditionID)
			fields.decode("country_field", &db.CountryField)
			if db.Path == "" {
				fields.report("path", "Database must define path.")
			}
			if db.EditionID != nil && *db.EditionID == "" {
				fields.report("edition_id", "Database edition_id must not be empty.")
			}
			if cf := db.CountryField; cf != nil && *cf != CountryFieldCountry && *cf != CountryFieldRegisteredCountry {
				fields.report("country_field", fmt.Sprintf("Invalid country_field %q. Choose %q or %q.", *cf, CountryFieldCountry, CountryFieldRegisteredCountry))
			}

			if child.Type == "asn" {
				if db.CountryField != nil {
					fields.report("country_field", "The country_field attribute can only be set on the country database.")
				}
				result.ASN = db
			} else {
				result.Country = db
			}
		case "auto_update":
			update := new(GeoIPAutoUpdate)
			fields := decodeGeoIPFields(ctx, child, geoIPAutoUpdateSchema, &diags)
			fields.decode("account_id", &update.AccountID)
			fields.decode("license_key_env", &update.LicenseKeyEnv)
			fields.decode("interval", &update.Interval)
			fields.decode("endpoint", &update.Endpoint)
			fields.validateAutoUpdate(update)
			result.AutoUpdate = update
		}
	}

	if result.ASN == nil && result.Country == nil {
		diags = append(diags, &hcl.Diagnostic{
			Severity: hcl.DiagError,
			Summary:  "Missing GeoIP database",
			Detail:   "Define at least one asn or country block inside geoip.",
			Subject:  block.DefRange.Ptr(),
		})
	}
	return result, diags
}

type geoIPFields struct {
	ctx   *hcl.EvalContext
	attrs hcl.Attributes
	diags *hcl.Diagnostics
}

func decodeGeoIPFields(ctx *hcl.EvalContext, block *hcl.Block, schema *hcl.BodySchema, diags *hcl.Diagnostics) geoIPFields {
	content, d := block.Body.Content(schema)
	*diags = append(*diags, d...)
	return geoIPFields{ctx, content.Attributes, diags}
}

func (f geoIPFields) decode(name string, dst any) {
	if attr := f.attrs[name]; attr != nil {
		d := gohcl.DecodeExpression(attr.Expr, f.ctx, dst)
		*f.diags = append(*f.diags, d...)
		if d.HasErrors() {
			delete(f.attrs, name)
		}
	}
}

func (f geoIPFields) report(name, detail string) {
	// HCL already diagnosed missing arguments and failed expressions.
	if attr := f.attrs[name]; attr != nil {
		*f.diags = append(*f.diags, &hcl.Diagnostic{
			Severity: hcl.DiagError,
			Summary:  fmt.Sprintf("Invalid GeoIP %s", name),
			Detail:   detail,
			Subject:  attr.Range.Ptr(),
		})
	}
}

func (f geoIPFields) validateAutoUpdate(update *GeoIPAutoUpdate) {
	if update.AccountID <= 0 {
		f.report("account_id", "The account_id must be a positive integer.")
	}
	switch {
	case update.LicenseKeyEnv == "":
		f.report("license_key_env", "You must define license_key_env.")
	case update.LicenseKey() == "":
		f.report("license_key_env", fmt.Sprintf("Environment variable %q is not set or is empty.", update.LicenseKeyEnv))
	}
	if update.Interval != nil {
		d, err := time.ParseDuration(*update.Interval)
		switch {
		case err != nil:
			f.report("interval", fmt.Sprintf("Invalid interval. %s", err))
		case d < MinimumGeoIPUpdateInterval:
			f.report("interval", fmt.Sprintf("The interval %s is too short. The minimum is %s.", d, MinimumGeoIPUpdateInterval))
		}
	}
	if update.Endpoint != nil {
		u, err := url.Parse(*update.Endpoint)
		switch {
		case err != nil:
			f.report("endpoint", fmt.Sprintf("Invalid endpoint. %s", err))
		case u.Scheme != "http" && u.Scheme != "https", u.Host == "":
			f.report("endpoint", "The endpoint must be an absolute http or https URL.")
		}
	}
}
