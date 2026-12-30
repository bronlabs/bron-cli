package main

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spf13/cobra"

	"github.com/bronlabs/bron-cli/internal/auth"
	"github.com/bronlabs/bron-cli/internal/client"
)

func TestListDateFiltersWithEmbed(t *testing.T) {
	var queries []url.Values
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		queries = append(queries, r.URL.Query())
		_, _ = w.Write([]byte(`{}`))
	}))
	defer srv.Close()

	pair, err := auth.GenerateKeyPair()
	if err != nil {
		t.Fatal(err)
	}
	jwk, err := pair.Private.MarshalCompact()
	if err != nil {
		t.Fatal(err)
	}
	keyFile := filepath.Join(t.TempDir(), "key.jwk")
	if err := os.WriteFile(keyFile, []byte(jwk), 0o600); err != nil {
		t.Fatal(err)
	}

	t.Setenv("BRON_CONFIG", filepath.Join(t.TempDir(), "config.yaml"))
	t.Setenv("BRON_PROFILE", "")
	t.Setenv("BRON_PROXY", "")
	t.Setenv("BRON_BASE_URL", srv.URL)
	t.Setenv("BRON_WORKSPACE_ID", "wexample")
	t.Setenv("BRON_API_KEY_FILE", keyFile)

	cases := []struct{ resource, embed, dateFlag string }{
		{"tx", "", "createdAtFrom"},
		{"tx", "assets", "createdAtFrom"},
		{"balances", "", "updatedSince"},
		{"balances", "prices", "updatedSince"},
		{"balances", "networks", "updatedSince"},
	}
	for _, c := range cases {
		t.Run(c.resource+" embed="+c.embed, func(t *testing.T) {
			run := func(date string) error {
				queries = nil
				gf := &globalFlags{embed: c.embed}
				root := &cobra.Command{Use: "bron", SilenceErrors: true, SilenceUsage: true}
				root.AddGroup(&cobra.Group{ID: "api", Title: "API commands:"})
				registerAPICommands(root, func() (*client.Client, error) { return buildClient(gf) })
				wrapBalancesListEmbeds(root, gf)
				wrapTxListEmbedAssets(root, gf)
				root.SetArgs([]string{c.resource, "list", "--" + c.dateFlag, date, "--limit", "5"})
				return root.Execute()
			}

			for date, want := range map[string]string{"2026-04-01": "1775001600000", "1777311599505": "1777311599505"} {
				if err := run(date); err != nil {
					t.Fatal(err)
				}
				if len(queries) != 1 {
					t.Fatalf("got %d requests, want 1", len(queries))
				}
				if got := queries[0].Get(c.dateFlag); got != want {
					t.Errorf("%s %s sent as %q, want %q", c.dateFlag, date, got, want)
				}
				if got := queries[0].Get("limit"); got != "5" {
					t.Errorf("limit = %q, want 5", got)
				}
			}

			if err := run("not-a-date"); err == nil || !strings.Contains(err.Error(), c.dateFlag) {
				t.Errorf("bad date: got error %v, want one naming %s", err, c.dateFlag)
			}
			if len(queries) != 0 {
				t.Errorf("bad date still sent a request: %v", queries)
			}
		})
	}
}
