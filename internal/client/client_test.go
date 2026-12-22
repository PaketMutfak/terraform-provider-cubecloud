// SPDX-License-Identifier: MPL-2.0

package client

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestDoSendsAuthAndDecodes(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("Authorization"); got != "Bearer secret" {
			t.Errorf("Authorization = %q", got)
		}
		if got := r.Header.Get("User-Agent"); got != "test-agent" {
			t.Errorf("User-Agent = %q", got)
		}
		if r.Method != http.MethodPut || r.URL.Path != "/api/v1/deployments/1" {
			t.Errorf("request = %s %s", r.Method, r.URL.Path)
		}
		var in map[string]string
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil || in["name"] != "prod" {
			t.Errorf("body = %v, %v", in, err)
		}
		_, _ = w.Write([]byte(`{"id": 1}`))
	}))
	defer srv.Close()

	c, err := New(srv.URL+"/", "secret", "test-agent")
	if err != nil {
		t.Fatal(err)
	}
	var out struct {
		ID int `json:"id"`
	}
	if err := c.Do(context.Background(), http.MethodPut, "/api/v1/deployments/1", map[string]string{"name": "prod"}, &out); err != nil {
		t.Fatal(err)
	}
	if out.ID != 1 {
		t.Errorf("id = %d", out.ID)
	}
}

func TestDoReturnsAPIError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, `{"error":"no such deployment"}`, http.StatusNotFound)
	}))
	defer srv.Close()

	c, err := New(srv.URL, "secret", "")
	if err != nil {
		t.Fatal(err)
	}
	err = c.Do(context.Background(), http.MethodGet, "/api/v1/deployments/9", nil, nil)
	if !IsNotFound(err) {
		t.Fatalf("err = %v, want a 404 APIError", err)
	}
}

func TestNewRejectsBadInput(t *testing.T) {
	for _, tc := range []struct{ host, key string }{
		{"example.cubecloud.dev", "k"},
		{"https://", "k"},
		{"https://example.cubecloud.dev", ""},
	} {
		if _, err := New(tc.host, tc.key, ""); err == nil {
			t.Errorf("New(%q, %q) succeeded", tc.host, tc.key)
		}
	}
}
