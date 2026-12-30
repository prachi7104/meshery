package models

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestEnvironmentNoContentObservation(t *testing.T) {
	for _, collection := range []string{"environments", "connections"} {
		t.Run(collection, func(t *testing.T) {
			path := "/environments"
			if collection == "connections" {
				path += "/environment-id/connections"
			}
			body := `{"page":2,"pageSize":1,"totalCount":1,"` + collection + `":[{"name":"demo"}]}`
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodGet || r.URL.Path != path || r.URL.Query().Get("page") != "2" || r.URL.Query().Get("pagesize") != "10" {
					w.WriteHeader(http.StatusBadRequest)
					return
				}
				switch r.URL.Query().Get("search") {
				case "present":
					_, _ = io.WriteString(w, body)
				case "unavailable":
					w.WriteHeader(http.StatusServiceUnavailable)
				default:
					w.WriteHeader(http.StatusNoContent)
				}
			}))
			defer srv.Close()
			p := newTestRemoteProvider(t, srv.URL)
			p.Capabilities = Capabilities{{Feature: PersistEnvironments, Endpoint: "/environments"}}
			get := func(search string) ([]byte, error) {
				if collection == "environments" {
					return p.GetEnvironments("token", "2", "10", search, "", "", "org-id")
				}
				req := httptest.NewRequest(http.MethodGet, "http://meshery.local"+path, nil)
				req.AddCookie(&http.Cookie{Name: TokenCookieName, Value: "token"})
				return p.GetConnectionsOfEnvironment(req, "environment-id", "2", "10", search, "", "")
			}
			t.Run("OK", func(t *testing.T) {
				if data, err := get("present"); err != nil || string(data) != body {
					t.Fatalf("unexpected 200 result %q, %v", data, err)
				}
			})
			t.Run("Unavailable", func(t *testing.T) {
				if data, err := get("unavailable"); err == nil || data != nil {
					t.Fatalf("unexpected 503 result %q, %v", data, err)
				}
			})
			t.Run("NoContent", func(t *testing.T) {
				data, err := get("")
				if err != nil {
					t.Fatal(err)
				}
				var page map[string]json.RawMessage
				decodeErr := json.Unmarshal(data, &page)
				t.Logf("Observed 204: %d bytes, JSON error: %v", len(data), decodeErr)
				if len(data) != 0 || decodeErr == nil {
					t.Fatalf("reported empty response not reproduced: %q", data)
				}
			})
		})
	}
}
