# Changelog

## 0.3.26 — 2026-12-31

### Added
- `bron tx confidential-withdrawal`, `nft-allowance`, `nft-withdrawal`, `raw-message`, `raw-transaction`, `shield`, `stake-take-reward`, `unshield` and `zama-decrypt` transaction types.
- `bron workspace list` — the workspace of the API key; it works before a workspace ID is configured.
- `bron tx subscribe` takes the filters of `bron tx list`. The server does not apply asset, address, loan, testnet, device, blockchain hash and `isTerminated` filters to live updates: these flags narrow only the replayed history and need `--with-history`.
- `bron tx list --includeArchivedAccounts` and `--excludeFeeOnly`.
- Events carry `riskScore`; more transaction statuses, event types and intent statuses are described.
- A warning on stderr when the body in `--json` or `--file` has a field the API does not know. The request is still sent.

### Changed
- Built on bron-api-toolkit v0.4.8 (OpenAPI spec of 2026-12-31).
- Text fields are sent exactly as typed: `--params.memo=1e5` and an all-digit `--externalId` used to go out as numbers, and the memo came back as `1E+5`.
- MCP: a write tool refuses a field the API does not know and lists the accepted ones. `memoo` instead of `memo` used to create a transfer without a memo.
- MCP: `bron_tx_<type>` tools accept a nested `params` object. A number longer than 15 digits in a text field is refused: pass it as a string.
- MCP: `bron_tx_approve` is described as a tool for `waiting-approval` only.
- `bron tx subscribe` honors `--base-url`, `--key-file` and `--proxy`, and rejects an invalid date.

### Fixed
- `bron tx approve`, `decline` and `cancel` work without flags, over MCP too.
- `bron tx list --embed assets` and `bron balances list --embed prices|networks` convert dates like the plain commands and reject an invalid one.
- MCP: the 50-transaction cap of `bron_tx_bulk_create` covers every input shape.
- MCP: the net flow recipes no longer count loyalty rewards twice, and they include holding fees, refunds, confidential transfers and Bron Lock tokens.
- `--schema` and `--help` show examples of numbers, booleans, lists and objects.

### Removed
- `bron tx defi`, `defi-message` and `stake-withdrawal` with their MCP tools: an API key cannot create these transactions.
- MCP: the `reason` argument of `bron_tx_accept_deposit_offer` and `bron_tx_reject_outgoing_offer`; the API never read it.

## 0.3.25 — 2026-12-15

### Added
- Account status `private-key-recovered`.

### Changed
- Built on bron-api-toolkit v0.4.7 and bron-sdk-go v0.1.27 (OpenAPI spec of 2026-12-15).

### Fixed
- Unquoted numbers in `--json`, `--file` and field flags such as `--params.amount` keep every digit; they were rounded through float64 before sending. Trailing data after the JSON value in `--json` or `--file` is now an error.

### Removed
- `--assetIds`, `--limit`, `--offset` and `--symbolIds` of `bron symbols get`; the API never read them.

## 0.3.24 — 2026-12-10

### Added
- `bron hyperliquid orders|fills|positions|position-history|markets|trading-status` — read Hyperliquid orders, fills, positions and markets of a workspace.
- `bron tx hyperliquid-order`, `hyperliquid-cancel`, `hyperliquid-update-leverage` and `hyperliquid-update-isolated-margin` transaction types.
- Transaction limits carry `toHighRiskRecipients` in their destinations.
- Address-book records carry `archivedAt` and `archivedBy`; `--sortBy` accepts `last-used` and `usage-count`.
- Intent pair assets carry `symbolId`.

### Changed
- Built on bron-api-toolkit v0.4.5 and bron-sdk-go v0.1.26 (OpenAPI spec of 2026-12-10).
- `toAddress` is required in NFT allowance params.

### Fixed
- MCP: `bron_tx_wait_for_state` and the `bron_tx_<type>` creators mark counterparty-written transaction fields as untrusted text.

### Removed
- `icon` of accounts, user profiles and workspaces, `imageId` of address-book records, `fromWorkspaceIcon` and `toWorkspaceIcon` of transactions; the API no longer returns them.

## 0.3.23 — 2026-11-18

### Changed
- Built on bron-api-toolkit v0.4.4 and bron-sdk-go v0.1.25 (OpenAPI spec of 2026-11-18).

### Removed
- `primitivesVersion` body field of `bron tx create-signing-request` and `bron tx recreate-signing-request`, and the same field in `messagesForSigning`; the API no longer reads it.

## 0.3.22 — 2026-11-17

### Changed
- Built on bron-api-toolkit v0.4.3 and bron-sdk-go v0.1.24 (OpenAPI spec of 2026-11-17).
- `--schema` and `bron_help` show the maximum number of items for array fields: address-book accounts and labels, bulk transactions, raw and DeFi transaction payloads, transaction limit sources, destinations and approvers.

## 0.3.21 — 2026-11-17

### Added
- `bron intent-pairs quote <fromAssetId> <toAssetId> --fromAmount|--toAmount [--broadcasterFeePercent]` — indicative quote for an intent swap pair; works without an API key.
- `bron tx recreate-signing-request` and `bron tx dry-run-recreate-signing-request`.
- Address-book records carry `note`; NFT send params carry `recipientEmail`; transactions can embed `estimations`.

### Changed
- Built on bron-api-toolkit v0.4.2 and bron-sdk-go v0.1.23 (OpenAPI spec of 2026-11-17).
- MCP responses mark address-book notes as untrusted text.

### Removed
- `bron intents quote` — the workspace-scoped quote endpoint was removed from the API; use `bron intent-pairs quote`.

## 0.3.20 — 2026-10-21

### Added
- `bron tx swap-route` — quote a swap route without creating the transaction; the reply has the dry-run transaction shape.
- `bron address-book list --label`, `--isFavorite`, `--includeLabels`; address-book records carry `email`, `isFavorite`, `labels`, `activatedAt`.
- `bron tx list --loanId`; loan, fiat-ramp and quote details (`extra.loan`, `extra.fiatRamp`, `extra.quoteDetails`, `extra.price`) in transaction responses.

### Changed
- Built on bron-api-toolkit v0.4.1 and bron-sdk-go v0.1.22 (OpenAPI spec of 2026-10-21).
- `--schema` and `bron_help` list transaction and quote extras under their wire key `_embedded`.
- MCP responses mark more counterparty-supplied text as untrusted: address-book emails, recipient emails, fiat-ramp bank names and references, asset symbols in events and portfolio summaries.

## 0.3.16 — 2026-07-23

### Changed
- The CLI command tree and the MCP tool layer are now built at runtime from the [bron-api-toolkit](https://github.com/bronlabs/bron-api-toolkit) catalog — spec-distilled data shared across Bron clients — instead of Go source generated in this repo. Command surface, flags, help output and MCP tool schemas are unchanged.
- `--embed prices` / `--embed assets` enrichment now runs through the toolkit's shared augmentors; behaviour is unchanged.

### Removed
- `accounts list --isDefiVault` — the filter was dropped from the public API spec.

## 0.3.15 — 2026-06-04

### Security
- Harden the `<untrusted source="…">…</untrusted>` annotation of free-form fields in MCP tool responses. Field values are now entity-escaped before they are wrapped, so a value's own content can no longer affect the surrounding envelope. The set of annotated counterparty-supplied fields is widened to cover cross-workspace names and tags, member display names, address-book tags, and activity titles.

## 0.3.13 — 2026-06-01

### Added
- `bron_help` now resolves a `bron_tx_<type>` shortcut to its request payload: the shared top-level fields plus the per-type `params.*` (names, types, descriptions) read from the spec, the recipient-exclusivity note, and a dry-run pointer. One discovery call covers every transaction type instead of memorising 15 shortcut schemas. `bron_tx_create` / shortcut descriptions point at it.

### Changed
- `bron_tx_<type>` shortcut params are typed from the spec (today that means `boolean` flags like `unlimited` / `includeFee`), not blanket `string` — agents send a real `true` without quoting. `amount` and other decimals stay `string` to preserve precision.

### Fixed
- `bron_tx_get` description no longer claims an `includeEvents` argument it doesn't accept — it now points at `bron_tx_events` for settlement amounts.
- `bron_tx_<type>` shortcut `body` argument: corrected the precedence note — the individual fields override matching keys in `body`, not the reverse.
- MCP server instructions tool-routing map now covers staking (read), deposits, and fiat on/off-ramp.

## 0.3.12 — 2026-06-01

### Fixed
- `bron_help` `tx-aggregation` recipes used postfix `tonumber?`, which silently drops a whole object on a null/non-numeric input. Switched to null-safe `(.x // "0" | tonumber)`.

## 0.3.11 — 2026-06-01

### Added
- MCP response shaping on every read tool. `fields` projects the reply to a comma-separated list of dot-paths (array-aware: a path that crosses an array applies to every element); `jq` runs a [gojq](https://github.com/itchyny/gojq)-compatible program server-side for filtering, aggregation and reshaping. Both compose (`jq` after `fields`) and trim the response before it reaches an agent's context. The `jq` sandbox has no environment, stdin or module access and is time- and size-bounded.
- `bron_help` MCP tool — read-only discovery: the data model, a tool's response shape resolved from the OpenAPI spec, and worked `jq` recipes, on demand. Keeps per-tool descriptions short.
- Pitfall hints on `bron_tx_list` / `bron_tx_get`: for financial totals pass `includeEvents: true` and aggregate `_embedded.events`, not `params.amount`.

### Changed
- Slimmer MCP tool schemas — dead documentation links and oversized enum lists are dropped from tool descriptions, lowering the constant context every session pays.

## 0.3.10 — 2026-05-31

### Changed
- `bron mcp` documents its tool-routing logic in the server instructions.
- `Makefile`: drop the `help` target and its output.

## 0.3.9 — 2026-05-02

### Changed
- `bron tx subscribe`: full filter set. `bron tx dry-run`: typed per-type subcommands.
- OpenAPI spec synced to the 2026-05-02 build.

## 0.3.8 — 2026-05-02

### Added
- `bron mcp install --target <claude-code|claude-desktop|cursor|cline>` registers `bron mcp` with the host's `mcp.json` (or runs `claude mcp add` for Claude Code). Supports `--name`, `--read-only`, `--dry-run`. Idempotent atomic write.
- `bron config init` interactive flow auto-resolves `workspaceId`: after you paste the public JWK in Bron Settings → API keys and press Enter, the CLI calls `GET /workspaces` to validate the registration and pick up the workspace ID from the response.
- Client-side enum validation for query flags (`--statuses`, `--transactionTypes`, …). Bad values fail with `error: --<flag>: invalid value "<bad>" (allowed: …)`, exit 1, no API call made.
- ANSI-colorised JSON output for `bron config init` public-JWK print on TTY (matches the `--output json` palette). Workspace name highlighted in green when `Resolved workspace from /workspaces:` prints.

### Changed (breaking)
- `bron auth keygen` removed — folded into `bron config init` (`--key-file` pointing at a non-existent path generates a fresh keypair).
- `--query` global flag removed — pipe to `jq` for transformations.
- `bron tx subscribe` default flipped: live-only by default. Pass `--with-history` for an initial replay of every currently-matching transaction. The old `--no-history` flag is removed.
- `bron config path` removed — the resolved config-file path is now part of `bron config show` output as `configPath`.
- Bare `bron config` prints cobra help (was: equivalent to `bron config show`). Use `bron config show` explicitly.
- Error envelope on stderr: the `trace:` field is renamed to `id:` (CLI surface only). The SDK `APIError.RequestID` field and the MCP error payload `requestId` keep their names.
- `bron config init` no longer prompts interactively for `--key-file`. If omitted, the CLI falls back to `~/.config/bron/keys/<name>.jwk`. Pass `--key-file` to override.
- `bron config init` profile-name prompt suggests `default` only when no `default` profile exists yet; otherwise the suggestion is empty so a stray Enter can't silently overwrite the active profile.
- `bron config init` requires `--workspace` in non-interactive runs (no TTY on stdin) — the auto-discovery prompt has no scripted equivalent.
- JSON output keys camelCase. `bron config show` / `bron config list`: `base_url` → `baseUrl`, `key_file` → `keyFile`, `config_path` → `configPath`, `key_source` → `keySource`. `bron --schema` `x-bron-cli` block: `tx_shortcuts` → `txShortcuts`, `path_args` → `pathArgs`, `params_ref` → `paramsRef`, `top_fields` → `topFields`. The on-disk YAML config schema is unchanged (still snake_case `active_profile` / `key_file` / `base_url`) — existing user files keep loading.
- `bron config set <key>=<value>` accepts canonical camelCase keys (`workspaceId`, `keyFile`, `baseUrl`); legacy snake_case kept for back-compat.

### Fixed
- The "(paste the trace ID into a support ticket — …)" hint no longer trails every API error envelope.
