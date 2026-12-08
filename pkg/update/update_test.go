package update

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestParseVersion(t *testing.T) {
	tests := []struct {
		in   string
		want [3]int
		ok   bool
	}{
		{"v1.0.2", [3]int{1, 0, 2}, true},
		{"1.2.3", [3]int{1, 2, 3}, true},
		{"v2.5", [3]int{2, 5, 0}, true},
		{"v3", [3]int{3, 0, 0}, true},
		{"v1.2.3-beta.1", [3]int{1, 2, 3}, true},
		{"v1.2.3+build7", [3]int{1, 2, 3}, true},
		{"dev", [3]int{}, false},
		{"", [3]int{}, false},
		{"v1.2.3.4", [3]int{}, false},
		{"v1.x.3", [3]int{}, false},
	}

	for _, tt := range tests {
		got, ok := ParseVersion(tt.in)
		if ok != tt.ok || got != tt.want {
			t.Errorf("ParseVersion(%q) = %v, %v; want %v, %v", tt.in, got, ok, tt.want, tt.ok)
		}
	}
}

func TestCompare(t *testing.T) {
	tests := []struct {
		a, b string
		want int
		ok   bool
	}{
		{"v1.0.3", "v1.0.2", 1, true},
		{"v1.0.2", "v1.0.3", -1, true},
		{"v1.0.2", "1.0.2", 0, true},
		{"v1.10.0", "v1.9.9", 1, true},
		{"v2.0.0", "v1.99.99", 1, true},
		{"dev", "v1.0.2", 0, false},
		{"v1.0.2", "dev", 0, false},
	}

	for _, tt := range tests {
		got, ok := Compare(tt.a, tt.b)
		if got != tt.want || ok != tt.ok {
			t.Errorf("Compare(%q, %q) = %d, %v; want %d, %v", tt.a, tt.b, got, ok, tt.want, tt.ok)
		}
	}
}

func TestClientLatest(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/repos/internetson/ToothTray-go/releases/latest" {
			t.Errorf("unexpected path: %s", r.URL.Path)
			rw.WriteHeader(http.StatusNotFound)
			return
		}
		if r.Header.Get("User-Agent") == "" {
			t.Errorf("missing User-Agent header")
		}
		rw.Header().Set("Content-Type", "application/json")
		_, _ = rw.Write([]byte(`{"tag_name":"v1.0.3","html_url":"https://github.com/internetson/ToothTray-go/releases/tag/v1.0.3"}`))
	}))
	defer srv.Close()

	c := &Client{HTTP: srv.Client(), apiBase: srv.URL}
	rel, err := c.Latest()
	if err != nil {
		t.Fatalf("Latest failed: %v", err)
	}
	if rel.Tag != "v1.0.3" {
		t.Fatalf("unexpected tag: %q", rel.Tag)
	}
	if rel.URL != "https://github.com/internetson/ToothTray-go/releases/tag/v1.0.3" {
		t.Fatalf("unexpected url: %q", rel.URL)
	}
}

func TestClientLatestError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		rw.WriteHeader(http.StatusForbidden)
	}))
	defer srv.Close()

	c := &Client{HTTP: srv.Client(), apiBase: srv.URL}
	if _, err := c.Latest(); err == nil {
		t.Fatalf("expected an error for HTTP 403")
	}
}
