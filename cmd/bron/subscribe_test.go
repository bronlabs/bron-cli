package main

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/bronlabs/bron-api-toolkit/catalog"
)

func txFilterJSON(t *testing.T, withHistory bool, flags map[string]string) (string, error) {
	t.Helper()
	filter, err := buildTxFilter(flags, withHistory)
	if err != nil {
		return "", err
	}
	b, err := json.Marshal(filter)
	if err != nil {
		t.Fatal(err)
	}
	return string(b), nil
}

func TestSubscribeOffersEveryListFilter(t *testing.T) {
	flags := newTxSubscribeCmd(&globalFlags{}).Flags()
	listed := map[string]bool{}
	for _, q := range catalog.HelpEntries["tx"]["list"].QueryParams {
		listed[q.Name] = true

		f := flags.Lookup(q.Name)
		if notTxFilters[q.Name] {
			if f != nil {
				t.Errorf("--%s has no meaning in a stream", q.Name)
			}
			continue
		}
		if f == nil {
			t.Errorf("--%s of tx list is missing", q.Name)
			continue
		}
		if historyOnly := strings.HasPrefix(f.Usage, "history only"); historyOnly == liveTxFilters[q.Name] {
			t.Errorf("--%s: wrong help %q", q.Name, f.Usage)
		}
	}

	for name := range liveTxFilters {
		if !listed[name] && name != "riskScoreThreshold" {
			t.Errorf("%s is not a tx list filter anymore", name)
		}
	}
}

func TestBuildTxFilter(t *testing.T) {
	cases := []struct {
		name        string
		withHistory bool
		flags       map[string]string
		want        string
	}{
		{"live only", false, nil, `{"limit":0}`},
		{"history", true, nil, `{}`},
		{"live filters", false, map[string]string{"externalId": "e1", "accountTypes": "vault, external", "transactionStatuses": "signed", "updatedAtFrom": "2026-04-01"},
			`{"accountTypes":["vault","external"],"externalId":"e1","limit":0,"transactionStatuses":["signed"],"updatedAtFrom":"1775001600000"}`},
		{"history filters", true, map[string]string{"assetIds": "1,2", "isTestnet": "false", "toAddress": "x"},
			`{"assetIds":["1","2"],"isTestnet":false,"toAddress":"x"}`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := txFilterJSON(t, c.withHistory, c.flags)
			if err != nil {
				t.Fatal(err)
			}
			if got != c.want {
				t.Errorf("got  %s\nwant %s", got, c.want)
			}
		})
	}
}

func TestBuildTxFilterErrors(t *testing.T) {
	cases := []struct {
		flag, value string
		withHistory bool
		want        string
	}{
		{"assetIds", "5005", false, "--assetIds narrows only the history: add --with-history"},
		{"assetIds", "", false, "--assetIds narrows only the history"},
		{"isTerminated", "true", false, "--isTerminated narrows only the history"},
		{"isTestnet", "yes", true, `--isTestnet: "yes" is not true or false`},
		{"createdAtFrom", "yesterday", false, "--createdAtFrom"},
	}
	for _, c := range cases {
		if _, err := txFilterJSON(t, c.withHistory, map[string]string{c.flag: c.value}); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("--%s=%s: got %v, want %q", c.flag, c.value, err, c.want)
		}
	}
}
