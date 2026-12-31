package main

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"slices"
	"strconv"
	"strings"
	"syscall"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"

	sdk "github.com/bronlabs/bron-sdk-go/sdk"
	"github.com/bronlabs/bron-sdk-go/sdk/realtime"
	"github.com/bronlabs/bron-sdk-go/sdk/types"

	"github.com/bronlabs/bron-api-toolkit/catalog"
	"github.com/bronlabs/bron-api-toolkit/output"
	"github.com/bronlabs/bron-api-toolkit/qparam"
)

// newTxSubscribeCmd builds `bron tx subscribe`.
//
// All wire-protocol logic (WS dial, JWT signing, envelope encoding, status
// decoding, shutdown coordination) lives in bron-sdk-go's `sdk/realtime` and
// `sdk/api/transactions.go`. This file is a thin CLI surface — flag parsing,
// signal handling, JSON-line output.
func newTxSubscribeCmd(gf *globalFlags) *cobra.Command {
	var withHistory bool
	cmd := &cobra.Command{
		Use:   "subscribe",
		Short: "Stream transaction updates over WebSocket (live-only by default)",
		Long: `Stream transaction updates from the Bron public API over a WebSocket.

The CLI connects to wss://<api-host>/ws and prints each pushed transaction as
one JSON line on stdout (newline-delimited, easy to pipe to jq / awk / fzf).

Output is always JSONL — the global --output flag is ignored for this command
(table/yaml don't make sense on an open-ended stream). Pipe to jq for any
reshaping you'd normally do with --output / --columns.

By default the CLI subscribes to live updates only, with no replay of existing
matching transactions on connect. This is the right default for long-running
watchers ("show me as transactions move into signing-required"). Pass
--with-history to also replay the currently matching transactions on connect,
one page of up to 1000, before the live stream begins. For a longer history page
through ` + "`bron tx list`" + `.

Filters are those of ` + "`bron tx list`" + `, but the server checks live updates only against
ids, externalId, account, account type, transaction type, status and dates. The
flags marked "history only" (asset, addresses, loan, testnet, device, blockchain
hash, isTerminated) narrow the --with-history replay and need that flag. Live
updates keep coming for every asset and address, so check each one yourself. The
asset is in params.assetId, and in fromAssetId, toAssetId or sourceAssetId of
transactions that exchange or bridge assets.`,
		Example: `  bron tx subscribe
  bron tx subscribe --with-history
  bron tx subscribe --transactionId <txId>                                  # follow one tx
  bron tx subscribe --transactionStatuses signing-required,waiting-approval
  bron tx subscribe --accountId <accountId> --transactionTypes withdrawal,bridge
  bron tx subscribe --transactionStatusNotIn canceled,expired,error
  bron tx subscribe --externalId <externalId>
  bron tx subscribe | jq 'select(.status=="signed") | .transactionId'
  bron tx subscribe | jq 'select(.params.assetId=="<assetId>")'            # main asset only`,
		RunE: func(c *cobra.Command, args []string) error {
			values := map[string]string{}
			c.Flags().Visit(func(f *pflag.Flag) { values[f.Name] = f.Value.String() })
			filter, err := buildTxFilter(values, withHistory)
			if err != nil {
				return err
			}

			profile, err := resolveProfile(gf)
			if err != nil {
				return err
			}
			if profile.Workspace == "" {
				return fmt.Errorf("workspace not set")
			}
			keyBytes, err := profile.LoadKey()
			if err != nil {
				return err
			}

			// Stay quiet on the happy reconnect path (instant 1-attempt
			// retry, zero backoff). Only surface real flapping — when we
			// hit any backoff at all or need >1 attempt — so the user
			// notices when something is actually wrong.
			lifecycle := func(evt realtime.LifecycleEvent) {
				switch evt.Kind {
				case realtime.EventReconnecting:
					if evt.Backoff > 0 || evt.Attempt > 1 {
						fmt.Fprintf(os.Stderr, "reconnecting (attempt %d, after %s): %v\n", evt.Attempt, evt.Backoff, evt.Err)
					}
				case realtime.EventReconnected:
					if evt.Attempt > 1 {
						fmt.Fprintf(os.Stderr, "reconnected (after %d attempts)\n", evt.Attempt)
					}
				}
			}

			sdkOpts := []sdk.ClientOption{sdk.WithRealtimeLifecycleHandler(lifecycle)}
			if gf.debug {
				h := slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelDebug})
				sdkOpts = append(sdkOpts, sdk.WithRealtimeLogger(slog.New(h)))
			}

			client := sdk.NewBronClientWithOptions(sdk.BronClientConfig{
				APIKey:      strings.TrimSpace(string(keyBytes)),
				WorkspaceID: profile.Workspace,
				BaseURL:     profile.BaseURL,
				Proxy:       profile.Proxy,
			}, sdkOpts...)

			ctx, cancel := signal.NotifyContext(c.Context(), os.Interrupt, syscall.SIGTERM)
			defer cancel()

			stream, err := client.Transactions.SubscribeWithFilter(ctx, filter)
			if err != nil {
				return fmt.Errorf("subscribe: %w", err)
			}
			defer func() { _ = stream.Close() }()

			fmt.Fprintln(os.Stderr, "subscribed; Ctrl-C to exit")

			enc := json.NewEncoder(os.Stdout)
			for batch := range stream.Updates() {
				if batch == nil {
					continue
				}
				for i := range batch.Transactions {
					_ = enc.Encode(output.HumanizeDates(asMap(&batch.Transactions[i])))
				}
			}
			return stream.Err()
		},
	}
	for _, q := range subscribeFilters() {
		help := flagHelp(q.Type, q.Format, q.Description, q.Enum, false)
		if !liveTxFilters[q.Name] {
			help = "history only, live updates ignore it: " + help
		}
		cmd.Flags().String(q.Name, "", help)
	}
	cmd.Flags().BoolVar(&withHistory, "with-history", false, "also replay up to 1000 currently matching transactions on connect, before the live stream begins (off by default — most watchers want live-only)")
	return cmd
}

// liveTxFilters are the filters the server applies to live updates. It ignores
// the rest there, so a filter missing here is announced as history only.
var liveTxFilters = map[string]bool{
	"transactionId":          true,
	"transactionIds":         true,
	"externalId":             true,
	"accountId":              true,
	"accountIds":             true,
	"accountTypes":           true,
	"transactionTypes":       true,
	"transactionStatuses":    true,
	"transactionStatusNotIn": true,
	"riskScoreThreshold":     true,
	"createdAtFrom":          true,
	"createdAtTo":            true,
	"updatedAtFrom":          true,
	"updatedAtTo":            true,
	"terminatedAtFrom":       true,
	"terminatedAtTo":         true,
}

var notTxFilters = map[string]bool{
	"limit":                        true,
	"offset":                       true,
	"sortBy":                       true,
	"sortDirection":                true,
	"includeEvents":                true,
	"includeCurrentSigningRequest": true,
	"includeAttestationSignature":  true,
}

func subscribeFilters() []catalog.HelpQueryParam {
	return slices.DeleteFunc(slices.Clone(catalog.HelpEntries["tx"]["list"].QueryParams), func(q catalog.HelpQueryParam) bool {
		return notTxFilters[q.Name]
	})
}

func buildTxFilter(values map[string]string, withHistory bool) (map[string]interface{}, error) {
	filter := map[string]interface{}{}
	for _, q := range subscribeFilters() {
		value, ok := values[q.Name]
		if !ok {
			continue
		}
		if !withHistory && !liveTxFilters[q.Name] {
			return nil, fmt.Errorf("--%s narrows only the history: add --with-history, and check live updates yourself, the server does not apply this filter to them", q.Name)
		}
		if value == "" {
			continue
		}

		switch {
		case q.Type == "array" || strings.HasSuffix(q.Type, "[]"):
			filter[q.Name] = splitCSV(value)

		case q.Type == "boolean":
			b, err := strconv.ParseBool(value)
			if err != nil {
				return nil, fmt.Errorf("--%s: %q is not true or false", q.Name, value)
			}
			filter[q.Name] = b

		default:
			coerced, err := qparam.MaybeDate(q.Name, value)
			if err != nil {
				return nil, err
			}
			filter[q.Name] = coerced
		}
	}

	if !withHistory {
		filter["limit"] = 0
	}
	return filter, nil
}

func splitCSV(s string) []string {
	parts := strings.Split(s, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

// asMap round-trips a typed Transaction through JSON so output.HumanizeDates
// can apply the same epoch-millis-to-ISO conversion the REST path uses. Falls
// back to the raw value if the round-trip fails (which it shouldn't for any
// generated DTO).
func asMap(v *types.Transaction) interface{} {
	b, err := json.Marshal(v)
	if err != nil {
		return v
	}
	var out interface{}
	if err := json.Unmarshal(b, &out); err != nil {
		return v
	}
	return out
}
