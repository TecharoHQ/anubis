package metarefresh

import (
	"log/slog"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/TecharoHQ/anubis/lib/challenge"
	"github.com/TecharoHQ/anubis/lib/challenge/challengetest"
	_ "github.com/TecharoHQ/anubis/lib/challenge/extension/css-load"
	_ "github.com/TecharoHQ/anubis/lib/challenge/extension/module-chain"
	"github.com/TecharoHQ/anubis/lib/config"
	"github.com/TecharoHQ/anubis/lib/policy"
)

func TestExtensionRedirectWaits(t *testing.T) {
	for _, native := range []string{"a", "b"} {
		for _, enabled := range []bool{false, true} {
			t.Run(native+"/"+map[bool]string{false: "native", true: "extensions"}[enabled], func(t *testing.T) {
				ch := challengetest.New(t)
				ch.RandomData = native + ch.RandomData[1:]
				if enabled {
					ch.Extensions = []string{"module-chain"}
				}
				w := httptest.NewRecorder()
				page, err := (&Impl{}).Issue(w, httptest.NewRequest("GET", "/", nil), slog.Default(), &challenge.IssueInput{
					Challenge: ch,
					Rule:      &policy.Bot{Challenge: &config.ChallengeRules{Algorithm: "metarefresh", Difficulty: 1}},
				})
				if err != nil {
					t.Fatal(err)
				}
				var body strings.Builder
				if err := page.Render(t.Context(), &body); err != nil {
					t.Fatal(err)
				}
				if enabled {
					if w.Header().Get("Refresh") != "" {
						t.Fatal("native header can race extension completion")
					}
					if !strings.Contains(body.String(), "/static/js/metarefresh.mjs") {
						t.Fatal("missing extension-aware redirect")
					}
					if !strings.Contains(body.String(), "<noscript>") {
						t.Fatal("missing native fallback for JavaScript-free extensions")
					}
				} else {
					if strings.Contains(body.String(), "/static/js/metarefresh.mjs") {
						t.Fatal("default challenge now requires JavaScript")
					}
					if native == "a" && w.Header().Get("Refresh") == "" {
						t.Fatal("missing native Refresh header")
					}
					if native == "b" && !strings.Contains(body.String(), `http-equiv="refresh"`) {
						t.Fatal("missing native refresh element")
					}
				}
			})
		}
	}
}

func TestCSSOnlyExtensionKeepsNativeRefresh(t *testing.T) {
	ch := challengetest.New(t)
	ch.RandomData = "a" + ch.RandomData[1:]
	ch.Extensions = []string{"css-load"}
	w := httptest.NewRecorder()
	_, err := (&Impl{}).Issue(w, httptest.NewRequest("GET", "/", nil), slog.Default(), &challenge.IssueInput{
		Challenge: ch,
		Rule:      &policy.Bot{Challenge: &config.ChallengeRules{Algorithm: "metarefresh", Difficulty: 1}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if w.Header().Get("Refresh") == "" {
		t.Fatal("CSS-only extension lost its native refresh")
	}
}
