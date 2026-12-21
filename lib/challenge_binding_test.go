package lib

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/TecharoHQ/anubis"
	"github.com/TecharoHQ/anubis/internal"

	"github.com/TecharoHQ/anubis/lib/challenge"
	"github.com/TecharoHQ/anubis/lib/policy/checker"
	"github.com/TecharoHQ/anubis/lib/store"
)

func TestChallengeCanTransferToAnotherRule(t *testing.T) {
	pol := loadPolicies(t, "testdata/rule_change.yaml", 0)
	srv := spawnAnubis(t, Options{Next: http.NewServeMux(), Policy: pol})
	req := httptest.NewRequest("GET", "/old", nil)
	req.Header.Set("X-Real-IP", "192.0.2.1")
	lg, req := srv.getRequestLogger(req)
	meta, err := checker.MetadataFromRequest(req)
	if err != nil {
		// Always fail
		t.Fatalf("MetadataFromRequest failed, err=%v", err)
	}
	cr, rule, err := srv.check(meta, lg)
	if err != nil {
		t.Fatal(err)
	}
	issued, err := srv.issueChallenge(req.Context(), req, lg, cr, rule)
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{"/old", "/new"} {
		pass := httptest.NewRequest("GET", "/?redir="+path+"&id="+issued.ID+"&nonce=0&elapsedTime=1&response="+internal.SHA256sum(issued.RandomData+"0"), nil)
		pass.Header.Set("X-Real-IP", "192.0.2.1")
		pass.AddCookie(&http.Cookie{Name: srv.cookieName(anubis.TestCookieName), Value: issued.ID})
		rec := httptest.NewRecorder()
		srv.PassChallenge(rec, pass)
		if path == "/old" {
			if rec.Code != http.StatusFound {
				t.Fatalf("same rule with omitted challenge config rejected: %d", rec.Code)
			}
			issued.Spent = false
			j := store.JSON[challenge.Challenge]{Underlying: srv.store}
			if err := j.Set(req.Context(), "challenge:"+issued.ID, *issued, time.Minute); err != nil {
				t.Fatal(err)
			}
		} else if rec.Code != http.StatusFound || authCookie(srv, rec.Result()) == nil {
			t.Fatalf("rule transfer rejected: %d", rec.Code)
		}
	}
}
