package caddyanubis

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/TecharoHQ/anubis"
	libanubis "github.com/TecharoHQ/anubis/lib"
	"github.com/TecharoHQ/anubis/lib/policy"
	"github.com/caddyserver/caddy/v2"
	"github.com/caddyserver/caddy/v2/caddyconfig/caddyfile"
	"github.com/caddyserver/caddy/v2/caddyconfig/httpcaddyfile"
	"github.com/caddyserver/caddy/v2/modules/caddyhttp"
	"go.uber.org/zap"
)

func init() {
	caddy.RegisterModule(AnubisMiddleware{})
	httpcaddyfile.RegisterHandlerDirective("anubis", parseCaddyfile)
	httpcaddyfile.RegisterDirectiveOrder("anubis", httpcaddyfile.After, "templates")
}

type ctxKey struct{}

var ctxNextKey ctxKey

type AnubisMiddleware struct {
	Target               *string        `json:"target,omitempty"`
	ServeRobotsTxt       *bool          `json:"serve_robots_txt,omitempty"`
	Difficulty           *int           `json:"difficulty,omitempty"`
	CookieDomain         *string        `json:"cookie_domain,omitempty"`
	CookieDynamicDomain  *bool          `json:"cookie_dynamic_domain,omitempty"`
	CookieExpirationTime *time.Duration `json:"cookie_expiration_time,omitempty"`
	CookiePartitioned    *bool          `json:"cookie_partitioned,omitempty"`
	CookieSecure         *bool          `json:"cookie_secure,omitempty"`
	CookieHttpOnly       *bool          `json:"cookie_http_only,omitempty"`
	CookieSameSite       *http.SameSite `json:"cookie_same_site,omitempty"`

	AnubisPolicy *policy.ParsedConfig
	AnubisServer *libanubis.Server
	logger       *zap.Logger
}

// CaddyModule returns the Caddy module information.
func (AnubisMiddleware) CaddyModule() caddy.ModuleInfo {
	return caddy.ModuleInfo{
		ID:  "http.handlers.anubis",
		New: func() caddy.Module { return new(AnubisMiddleware) },
	}
}

// Provision implements caddy.Provisioner.
func (m *AnubisMiddleware) Provision(ctx caddy.Context) error {
	m.logger = ctx.Logger().Named("anubis")
	m.logger.Debug("Anubis middleware provisioning")

	difficulty := get_or_default(m.Difficulty, anubis.DefaultDifficulty)

	policy, err := libanubis.LoadPoliciesOrDefault(ctx.Context, "", difficulty, "INFO", false)
	if err != nil {
		return err
	}

	m.logger.Debug("Difficulty " + strconv.FormatInt(int64(policy.Bots[0].Challenge.Difficulty), 10))

	m.AnubisPolicy = policy

	m.AnubisServer, err = libanubis.New(libanubis.Options{
		Next: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			m.logger.Debug("Anubis middleware calling next")

			if m.Target != nil {
				http.Redirect(w, r, *m.Target, http.StatusTemporaryRedirect)
			} else {
				next := r.Context().Value(ctxNextKey).(caddyhttp.Handler)
				next.ServeHTTP(w, r)
			}
		}),
		Policy:              m.AnubisPolicy,
		ServeRobotsTXT:      get_or_default(m.ServeRobotsTxt, false),
		CookieDomain:        get_or_default(m.CookieDomain, ""),
		CookieDynamicDomain: get_or_default(m.CookieDynamicDomain, false),
		CookieExpiration:    get_or_default(m.CookieExpirationTime, anubis.CookieDefaultExpirationTime),
		CookieSecure:        get_or_default(m.CookieSecure, true),
		CookiePartitioned:   get_or_default(m.CookiePartitioned, false),
		CookieHttpOnly:      get_or_default(m.CookieHttpOnly, false),
		CookieSameSite:      get_or_default(m.CookieSameSite, http.SameSiteNoneMode),
	})
	if err != nil {
		return err
	}

	m.logger.Debug("Anubis middleware provisioned")
	return nil
}

func get_or_default[T any](ptr *T, def T) T {
	if ptr == nil {
		return def
	} else {
		return *ptr
	}
}

// Validate implements caddy.Validator.
func (m *AnubisMiddleware) Validate() error {
	return nil
}

// ServeHTTP implements caddyhttp.MiddlewareHandler.
func (m *AnubisMiddleware) ServeHTTP(w http.ResponseWriter, r *http.Request, next caddyhttp.Handler) error {
	m.logger.Debug("Anubis middleware processing request")
	m.logger.Debug("Anubis middleware sending request")
	r = r.WithContext(context.WithValue(r.Context(), ctxNextKey, next))
	ip, err := caddy.ParseNetworkAddress(r.RemoteAddr)
	if err != nil {
		return err
	}

	if r.Header.Get("X-Real-IP") == "" {
		m.logger.Debug("Set X-Real-IP")
		r.Header.Add("X-Real-IP", ip.Host)
	}
	if r.Header.Get("X-Forwarded-For") == "" {
		m.logger.Debug("Set X-Forwarded-For")
		r.Header.Add("X-Forwarded-For", ip.Host)
	}
	m.AnubisServer.ServeHTTP(w, r)
	return nil
}

// UnmarshalCaddyfile implements caddyfile.Unmarshaler.
func (m *AnubisMiddleware) UnmarshalCaddyfile(d *caddyfile.Dispenser) error {
	d.Next() // consume directive name

	// require an argument
	for nesting := d.Nesting(); d.NextBlock(nesting); {
		key := d.Val()
		switch key {
		case "target":
			unmarshalStringArg(d, &m.Target)
		case "serve_robots_txt":
			err := unmarshalArg(d, &m.ServeRobotsTxt, strconv.ParseBool)
			if err != nil {
				return err
			}
		case "difficulty":
			err := unmarshalArg(d, &m.Difficulty, func(x string) (int, error) {
				v, err := strconv.ParseInt(x, 10, 64)
				if err == nil {
					return int(v), nil
				}
				return 0, err
			})
			if err != nil {
				return err
			}
		case "cookie_domain":
			unmarshalStringArg(d, &m.CookieDomain)
		case "cookie_dynamic_domain":
			err := unmarshalArg(d, &m.CookieDynamicDomain, strconv.ParseBool)
			if err != nil {
				return err
			}
		case "cookie_expiration_time":
			var time_seconds *float64
			err := unmarshalArg(d, &time_seconds, func(x string) (float64, error) {
				return strconv.ParseFloat(x, 64)
			})
			if err != nil {
				return err
			}
			time_duration := time.Duration(*time_seconds * 1000_000)
			m.CookieExpirationTime = &time_duration

		case "cookie_partitioned":
			err := unmarshalArg(d, &m.CookiePartitioned, strconv.ParseBool)

			if err != nil {
				return err
			}

		case "cookie_secure":
			err := unmarshalArg(d, &m.CookieSecure, strconv.ParseBool)

			if err != nil {
				return err
			}

		case "cookie_http_only":
			err := unmarshalArg(d, &m.CookieHttpOnly, strconv.ParseBool)

			if err != nil {
				return err
			}
		case "cookie_same_site":
			var same_site_string string
			same_site_ptr := &same_site_string
			unmarshalStringArg(d, &same_site_ptr)
			var same_site http.SameSite

			switch same_site_string {
			case "default":
				same_site = http.SameSiteDefaultMode
			case "lax":
				same_site = http.SameSiteLaxMode
			case "strict":
				same_site = http.SameSiteStrictMode
			case "none":
				same_site = http.SameSiteNoneMode
			default:
				return fmt.Errorf("uknown value for cookie_same_site option: %v. Expected values are \"default\", \"lax\", \"strict\" or \"none\"", same_site_string)
			}
			m.CookieSameSite = &same_site

		default:
			return fmt.Errorf("unkown argument %v", key)
		}
	}

	return nil
}

func unmarshalStringArg(d *caddyfile.Dispenser, to **string) {
	_ = unmarshalArg(d, to, func(x string) (string, error) { return x, nil })
}

func unmarshalArg[T any](d *caddyfile.Dispenser, to **T, parser func(string) (T, error)) error {
	if d.NextArg() {
		val, err := parser(d.Val())
		if err != nil {
			return err
		}
		*to = &val
	}
	return nil
}

// parseCaddyfile unmarshals tokens from h into a new Middleware.
func parseCaddyfile(h httpcaddyfile.Helper) (caddyhttp.MiddlewareHandler, error) {
	var m AnubisMiddleware
	err := m.UnmarshalCaddyfile(h.Dispenser)
	return &m, err
}

// Interface guards
var (
	_ caddy.Provisioner           = (*AnubisMiddleware)(nil)
	_ caddy.Validator             = (*AnubisMiddleware)(nil)
	_ caddyhttp.MiddlewareHandler = (*AnubisMiddleware)(nil)
	_ caddyfile.Unmarshaler       = (*AnubisMiddleware)(nil)
)
