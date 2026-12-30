package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/bronlabs/bron-api-toolkit/mcptools"
	"github.com/bronlabs/bron-api-toolkit/output"
)

// The backend has no includePrices/includeNetworks on the balances endpoint,
// so these embeds are client-side joins.
func wrapBalancesListEmbeds(root *cobra.Command, gf *globalFlags) {
	var bal *cobra.Command
	for _, res := range root.Commands() {
		if res.Name() != "balances" {
			continue
		}
		for _, sub := range res.Commands() {
			if sub.Name() == "list" {
				bal = sub
				break
			}
		}
	}
	if bal == nil {
		return
	}
	orig := bal.RunE
	bal.RunE = func(cmd *cobra.Command, args []string) error {
		wantsPrices := embedHasToken(gf.embed, "prices")
		wantsNetworks := embedHasToken(gf.embed, "networks")
		if !wantsPrices && !wantsNetworks {
			return orig(cmd, args)
		}
		return runBalancesWithEmbeds(cmd, gf, wantsPrices, wantsNetworks)
	}
}

func runBalancesWithEmbeds(cmd *cobra.Command, gf *globalFlags, wantsPrices, wantsNetworks bool) error {
	cli, err := buildClient(gf)
	if err != nil {
		return err
	}
	ctx := cmd.Context()

	balances, err := fetchList(ctx, cli, cmd, "balances")
	if err != nil {
		return err
	}

	if wantsPrices {
		if assetIds := mcptools.UniqueAssetIds(balances); len(assetIds) > 0 {
			priceByAsset, err := mcptools.FetchAssetPrices(ctx, cli, assetIds)
			if err != nil {
				fmt.Fprintf(os.Stderr, "warning: --embed prices: could not fetch market prices: %v\n", err)
			} else {
				mcptools.MergeBalancePrices(balances, priceByAsset)
			}
		}
	}

	if wantsNetworks {
		if networkIds := mcptools.UniqueNetworkIds(balances); len(networkIds) > 0 {
			testnetById, err := mcptools.FetchNetworkTestnetFlags(ctx, cli, networkIds)
			if err != nil {
				fmt.Fprintf(os.Stderr, "warning: --embed networks: could not fetch networks: %v\n", err)
			} else {
				mcptools.MergeBalanceNetworks(balances, testnetById)
			}
		}
	}

	return output.Print(balances)
}
