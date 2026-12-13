package releasewatch

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func src(name string) Source {
	for _, s := range Sources {
		if s.Component == name {
			return s
		}
	}
	panic(name)
}

func TestEvaluate(t *testing.T) {
	cases := []struct {
		name, current string
		tags          []string
		line, latest  string
		typ           string
	}{
		{"openssl", "3.5.8", []string{"openssl-3.5.8", "openssl-3.5.10", "openssl-3.5.9", "openssl-4.1.1", "openssl-4.1.0-beta2", "OpenSSL_1_1_1w"}, "3.5.10", "4.1.1", "major"},
		{"nginx", "1.30.9", []string{"release-1.30.9", "release-1.31.11", "release-1.31.10"}, "1.30.9", "1.31.11", "minor"},
		{"guacamole", "1.6.0", []string{"1.6.0", "1.6.0-RC3", "1.5.5"}, "1.6.0", "1.6.0", "none"},
		{"openbao-plugin-auth-ldap", "0.2.0", []string{"auth-ldap-v0.1.0", "auth-ldap-v0.2.1", "secrets-ldap-v0.9.0"}, "0.2.1", "0.2.1", "patch"},
	}
	for _, c := range cases {
		r := Evaluate(src(c.name), c.current, c.tags)
		if r.LatestLine != c.line || r.Latest != c.latest || r.UpdateType != c.typ || r.Error != "" {
			t.Errorf("%s: %+v", c.name, r)
		}
	}
	if r := Evaluate(src("openssl"), "3.5", nil); r.Error == "" {
		t.Error("ungültige aktuelle Version nicht gemeldet")
	}
}

func TestClientTags(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/repos/openssl/openssl/git/matching-refs/tags/openssl-" {
			http.NotFound(w, r)
			return
		}
		if r.Header.Get("X-GitHub-Api-Version") != APIVersion || r.Header.Get("Authorization") != "Bearer test-token-value" {
			http.Error(w, "Header fehlen", http.StatusBadRequest)
			return
		}
		_, _ = w.Write([]byte(`[{"ref":"refs/tags/openssl-3.5.8"},{"ref":"refs/tags/openssl-3.5.10"}]`))
	}))
	defer srv.Close()
	c := &Client{BaseURL: srv.URL, Token: "test-token-value"}
	tags, err := c.Tags(context.Background(), "openssl/openssl", "openssl-")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(tags, ",") != "openssl-3.5.8,openssl-3.5.10" {
		t.Fatalf("Tags: %v", tags)
	}
	if _, err := c.Tags(context.Background(), "x/y", ""); err == nil {
		t.Fatal("404 nicht gemeldet")
	}
}

func TestMarkdown(t *testing.T) {
	md := Markdown([]Result{{Component: "openssl", Repo: "openssl/openssl", Current: "3.5.8", LatestLine: "3.5.10", Latest: "4.1.1", UpdateType: "major", Docs: "https://x"}})
	if !strings.Contains(md, "| openssl | 3.5.8 | 3.5.10 | 4.1.1 | major (Patch in Linie verfügbar) |") {
		t.Fatal(md)
	}
}
