package handlers

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gorilla/mux"
	"github.com/meshery/meshery/server/models"
)

// CI-only probe. Drives the real handlers with a real RemoteProvider against an HTTP upstream.
func TestEnvironmentPagesEndToEnd27822(t *testing.T) {
	const org = "11111111-1111-1111-1111-111111111111"
	const id = "22222222-2222-2222-2222-222222222222"
	const ok = `{"page":2, "pageSize":1, "totalCount":1, "items":[{"name":"demo"}]}`
	for _, collection := range []string{"environments", "connections"} {
		for _, tc := range []struct {
			name, page, body string
			upstream, status int
			contains         []string
		}{
			{"204page2", "2", "", 204, 200, []string{`"page":2`, `"pageSize":0`, `"totalCount":0`, `"` + collection + `":[]`}},
			{"204noPage", "", "", 204, 200, []string{`"page":0`, `"` + collection + `":[]`}},
			{"204negative", "-2", "", 204, 400, []string{models.ErrPageNumberCode}},
			{"204invalid", "invalid", "", 204, 400, []string{models.ErrPageNumberCode}},
			{"200passthrough", "2", ok, 200, 200, []string{ok}},
			{"503", "2", "", 503, 503, nil},
		} {
			t.Run(collection+"/"+tc.name, func(t *testing.T) {
				hits := 0
				up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					hits++
					w.WriteHeader(tc.upstream)
					if tc.body != "" {
						_, _ = io.WriteString(w, tc.body)
					}
				}))
				defer up.Close()
				p := &models.RemoteProvider{RemoteProviderURL: up.URL, TokenStore: map[string]string{}, Log: newTestLogger(t)}
				p.Capabilities = models.Capabilities{{Feature: models.PersistEnvironments, Endpoint: "/environments"}}
				h := newTestHandler(t, map[string]models.Provider{}, "")
				req := httptest.NewRequest(http.MethodGet, "/api/environments?orgId="+org+"&pagesize=10&page="+tc.page, nil)
				req.AddCookie(&http.Cookie{Name: models.TokenCookieName, Value: "token"})
				req = req.WithContext(context.WithValue(req.Context(), models.TokenCtxKey, "token"))
				req = mux.SetURLVars(req, map[string]string{"environmentID": id})
				rec := httptest.NewRecorder()
				if collection == "environments" {
					h.GetEnvironments(rec, req, nil, nil, p)
				} else {
					h.GetConnectionsOfEnvironmentHandler(rec, req, nil, nil, p)
				}
				t.Logf("upstream %d page %q -> %d %s", tc.upstream, tc.page, rec.Code, rec.Body.String())
				if hits != 1 || rec.Code != tc.status {
					t.Fatalf("hits=%d status=%d want %d body=%q", hits, rec.Code, tc.status, rec.Body.String())
				}
				for _, s := range tc.contains {
					if !strings.Contains(rec.Body.String(), s) {
						t.Errorf("missing %q in %q", s, rec.Body.String())
					}
				}
				if tc.name == "200passthrough" && rec.Body.String() != ok {
					t.Errorf("body changed: %q", rec.Body.String())
				}
			})
		}
	}
}
