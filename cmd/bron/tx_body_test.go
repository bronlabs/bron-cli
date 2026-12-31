package main

import (
	"io"
	"maps"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/spf13/cobra"

	"github.com/bronlabs/bron-api-toolkit/catalog"
	"github.com/bronlabs/bron-cli/internal/auth"
	"github.com/bronlabs/bron-cli/internal/client"
	"github.com/bronlabs/bron-cli/internal/config"
)

func TestWithdrawalKeepsStringFields(t *testing.T) {
	var body string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		body = string(b)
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
	cli, err := client.New(&config.Profile{Workspace: "wexample", BaseURL: srv.URL, APIKey: jwk})
	if err != nil {
		t.Fatal(err)
	}

	const want = `{"accountId":"a","externalId":"123","params":{"amount":"0.10","includeFee":true,"memo":"1e5"},"transactionType":"withdrawal"}`

	t.Run("cli", func(t *testing.T) {
		root := &cobra.Command{Use: "bron", SilenceErrors: true, SilenceUsage: true}
		root.AddGroup(&cobra.Group{ID: "api", Title: "API commands:"})
		registerAPICommands(root, func() (*client.Client, error) { return cli, nil })
		root.SetArgs([]string{"tx", "withdrawal", "--accountId", "a", "--externalId", "123",
			"--params.amount", "0.10", "--params.includeFee", "true", "--params.memo", "1e5"})
		if err := root.Execute(); err != nil {
			t.Fatal(err)
		}
		if body != want {
			t.Errorf("got  %s\nwant %s", body, want)
		}
	})

	t.Run("cli warns about an unknown field in --json", func(t *testing.T) {
		for path, args := range map[string][]string{
			"params.memoo": {"tx", "withdrawal", "--json", `{"params":{"memoo":"777"}}`},
			"memoo":        {"address-book", "create", "--json", `{"externalId":"1","name":"x","memoo":"777"}`},
			"":             {"tx", "withdrawal", "--json", `{"params":{"memo":"777"}}`},
		} {
			var stderr strings.Builder
			root := &cobra.Command{Use: "bron", SilenceErrors: true, SilenceUsage: true}
			root.AddGroup(&cobra.Group{ID: "api", Title: "API commands:"})
			registerAPICommands(root, func() (*client.Client, error) { return cli, nil })
			root.SetErr(&stderr)
			root.SetArgs(args)
			body = ""
			if err := root.Execute(); err != nil {
				t.Fatal(err)
			}

			if !strings.Contains(body, "777") {
				t.Errorf("%v: the request must still go out, got %q", args, body)
			}
			if path == "" && stderr.Len() > 0 || path != "" && !strings.Contains(stderr.String(), "unknown field(s) "+path+";") {
				t.Errorf("%v: got warning %q", args, stderr.String())
			}
		}
	})

	t.Run("mcp", func(t *testing.T) {
		params := map[string]any{"amount": "0.10", "includeFee": true, "memo": "1e5"}
		for name, in := range map[string]map[string]any{
			"flat":             maps.Clone(params),
			"dotted":           {"params.amount": "0.10", "params.includeFee": true, "params.memo": "1e5"},
			"nested":           {"params": params},
			"body":             {"body": map[string]any{"params": params}},
			"transaction type": {"params": params, "transactionType": "withdrawal"},
		} {
			in["accountId"], in["externalId"] = "a", "123"
			body = ""
			if _, err := runTxShortcut(t.Context(), cli, "withdrawal", catalog.TxShortcuts["withdrawal"], in); err != nil {
				t.Fatalf("%s: %v", name, err)
			}
			if body != want {
				t.Errorf("%s:\ngot  %s\nwant %s", name, body, want)
			}
		}
	})

	t.Run("mcp refuses unknown and repeated fields", func(t *testing.T) {
		body = ""
		for want, in := range map[string]map[string]any{
			"unknown field(s) params.memoo; accepted: ":           {"memoo": "777"},
			"unknown field(s) params.destinationTag; accepted: ":  {"destinationTag": "777"},
			"unknown field(s) params.memoo, params.tag; accepted": {"params": map[string]any{"memoo": "1", "tag": "2"}},
			"unknown field(s) params.networkFees.gas; accepted: ": {"networkFees.gas": "1"},
			"unknown field(s) params.tokenId; accepted: ":         {"body": map[string]any{"params": map[string]any{"tokenId": "1"}}},
			"unknown field(s) params.transactionType; accepted: ": {"transactionType": "bridge"},
			"params.memo is passed twice":                         {"memo": "1", "params.memo": "2"},
		} {
			in["accountId"], in["externalId"] = "a", "123"
			_, err := runTxShortcut(t.Context(), cli, "withdrawal", catalog.TxShortcuts["withdrawal"], in)
			if err == nil || !strings.Contains(err.Error(), want) {
				t.Errorf("want %q, got %v", want, err)
			}
		}
		if body != "" {
			t.Errorf("a refused call sent a request: %s", body)
		}
	})
}

func TestShortcutParamsDoNotShadowTopFields(t *testing.T) {
	for key, sc := range catalog.TxShortcuts {
		for _, p := range sc.Params {
			if slices.Contains(sc.TopFields, p) {
				t.Errorf("%s: %q is both a top-level field and a param, bron_tx_%s cannot set the param", key, p, key)
			}
		}
	}
}
