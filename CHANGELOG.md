<!--
Guiding Principles:

Changelogs are for humans, not machines.
There should be an entry for every single version.
The same types of changes should be grouped.
Versions and sections should be linkable.
The latest version comes first.
The release date of each version is displayed.
Mention whether you follow Semantic Versioning.

Usage:

Change log entries are to be added to the Unreleased section under the
appropriate stanza (see below). Each entry should have following format:

* [#PullRequestNumber](PullRequestLink) message

Types of changes (Stanzas):

"Features" for new features.
"Improvements" for changes in existing functionality.
"Deprecated" for soon-to-be removed features.
"Bug Fixes" for any bug fixes.
"Client Breaking" for breaking CLI commands and REST routes used by end-users.
"API Breaking" for breaking exported APIs used by developers building on SDK.
"State Machine Breaking" for any changes that result in a different AppState
given same genesisState and txList.
Ref: https://keepachangelog.com/en/1.0.0/
-->

# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/)

## Unreleased

### Bug Fixes

* [#561](https://github.com/babylonlabs-io/vigilante/pull/561) fix(slasher): build Bitcoin confirmation requests from a parseable output, so the `OP_RETURN` slashing output used on Babylon Genesis mainnet no longer pins a `max-slashing-concurrency` permit forever and starves the remaining delegations of a slashed provider
* [#560](https://github.com/babylonlabs-io/vigilante/pull/560) fix: patch CVEs in the Docker image (Go 1.26.11, alpine 3.24.4, grpc, x/net, x/crypto, x/text, go-ethereum, otel, go-jose, go-getter, klauspost/compress, msgpack, babylon v4.8.0 (cosmos-sdk v0.53.8, wasmd v0.60.9, ibc-go v10.5.0, wasmvm v2.3.5; drops x/crisis from the binary), cometbft v0.38.23, pgx/v5, lnd/kvdb v1.4.18 and lnd/sqldb v1.0.14 (drop pgx/v4, pgconn, pgproto3/v2), etcd v3.5.33, mapstructure, edwards25519, gorilla/websocket, dockertest/docker/runc test deps). GO-2026-5932 remains: x/crypto v0.59.0 moves openpgp to the deprecated golang.org/x/crypto/openpgp module, which cosmos-sdk still imports, and there is no fix
* [#541](https://github.com/babylonlabs-io/vigilante/pull/541) fix: rehydrate submitter `lastSubmittedCheckpoint` from store on restart so the RBF path has valid Tx1/Tx2 info instead of panicking / looping on a nil Tx2
* [#513](https://github.com/babylonlabs-io/vigilante/pull/513) fix: replace panic with error return for non-unbonding spending paths
* [#537](https://github.com/babylonlabs-io/vigilante/pull/537) fix(slasher): use correct tx output index in slashing confirmation
* [#549](https://github.com/babylonlabs-io/vigilante/pull/549) ci: fix goreleaser by running it inside `goreleaser-cross` so the darwin/arm64 pre-hook can write to `/lib` and use `oa64-clang`; add `workflow_dispatch` trigger to re-run releases for already-pushed tags and source the wasmvm version from `go.mod` instead of hardcoding it

### Improvements

* [#508](https://github.com/babylonlabs-io/vigilante/pull/508) chore: update sample-vigilante.yml
* [#506](https://github.com/babylonlabs-io/vigilante/pull/506) chore(deps): bump the go_modules group

## v0.24.2

### Bug Fixes

* [GHSA-wcr8-g34v-7565](https://github.com/babylonlabs-io/babylon/security/advisories/GHSA-wcr8-g34v-7565) fix: add possibility to unbond parent of stake expansion child transaction that unbonds before being `ACTIVE`

## v0.24.1

### Improvements

* [#490](https://github.com/babylonlabs-io/vigilante/pull/490) chore: skip genesis val

## v0.24.0

### Improvements

* [#473](https://github.com/babylonlabs-io/vigilante/pull/473) chore: use counter
* [#477](https://github.com/babylonlabs-io/vigilante/pull/477) chore: bump babylon to `v4.0.0-rc.3`
* [#482](https://github.com/babylonlabs-io/vigilante/pull/482) chore: add tx hash to logs
* [#483](https://github.com/babylonlabs-io/vigilante/pull/483) chore: bump babylon to `v4.0.0`

## v0.24.0-rc.4

### Improvements

* [#434](https://github.com/babylonlabs-io/vigilante/pull/434) chore: avoid adding to pending tracker
* [#438](https://github.com/babylonlabs-io/vigilante/pull/438) chore: better slash building
* [#442](https://github.com/babylonlabs-io/vigilante/pull/442) chore: many slashing transactions
* [#445](https://github.com/babylonlabs-io/vigilante/pull/445) chore: bump go to 1.25
* [#449](https://github.com/babylonlabs-io/vigilante/pull/449) chore: complete integration with cursor
* [#451](https://github.com/babylonlabs-io/vigilante/pull/451) feat: stateful slasher
* [#455](https://github.com/babylonlabs-io/vigilante/pull/455) chore: ignore warnings from utils package
* [#461](https://github.com/babylonlabs-io/vigilante/pull/461) chore: bbn to v4 and remove phase 3 BSN things

## v0.24.0-rc.3

### Improvements

* [#425](https://github.com/babylonlabs-io/vigilante/pull/425) chore: add more logs in retries

### Bug Fixes

* [#423](https://github.com/babylonlabs-io/vigilante/pull/423) Fix nil pointer panic in calculateBumpedFee when lastSubmittedCheckpoint.Tx2 is nil
* [#427](https://github.com/babylonlabs-io/vigilante/pull/427) fix: slashing multistaked
* [#428](https://github.com/babylonlabs-io/vigilante/pull/428) fix: try fix activating stk exp

## v0.24.0-rc.2

### Improvements

* [#415](https://github.com/babylonlabs-io/vigilante/pull/415) chore: bump bbn v3rc0

## v0.24.0-rc.1

### Bug Fixes

* [#406](https://github.com/babylonlabs-io/vigilante/pull/406) fix: getting tx raw for stk expansion
* [#410](https://github.com/babylonlabs-io/vigilante/pull/410) fix: handle missing change output in transaction resend to prevent index out of range panic

### Improvements

* [#380](https://github.com/babylonlabs-io/vigilante/pull/380) feat: add support for stake expansion
* [#408](https://github.com/babylonlabs-io/vigilante/pull/408) chore: bump go1.24
* [#412](https://github.com/babylonlabs-io/vigilante/pull/412) chore: add cfg option for reconnect

## v0.23.10

* [#399](https://github.com/babylonlabs-io/vigilante/pull/399) feat: adds a reconnect mechanism for btc notifier

## v0.23.9

### Bug Fixes

* [#395](https://github.com/babylonlabs-io/vigilante/pull/395) fix: remove mutex on pk in slasher

## v0.23.8

### Improvements

* [#376](https://github.com/babylonlabs-io/vigilante/pull/376) chore: bump babylon node dep to v2 rc
* [#381](https://github.com/babylonlabs-io/vigilante/pull/381) chore: bump babylon node dep to v2
* [#386](https://github.com/babylonlabs-io/vigilante/pull/386) change methods of retrieving
events

## v0.23.7

### Improvements

* [#357](https://github.com/babylonlabs-io/vigilante/pull/357) imp: handle modules genesis changes
* [#363](https://github.com/babylonlabs-io/vigilante/pull/363) chore: potential race fix
* [#364](https://github.com/babylonlabs-io/vigilante/pull/364) chore: enforce monotonic block height in unbonding watcher
* [#362](https://github.com/babylonlabs-io/vigilante/pull/362) chore: manage overlap block range
* [#369](https://github.com/babylonlabs-io/vigilante/pull/369) chore: do not reprocess block heights - but for real now
* [#370](https://github.com/babylonlabs-io/vigilante/pull/370) chore: staking event watcher add retry

### Bug Fixes
* [#359](https://github.com/babylonlabs-io/vigilante/pull/359) fix: correctly increment page for stk hash query

## v0.23.6

### Improvements

* [#345](https://github.com/babylonlabs-io/vigilante/pull/345) feat: delegation retrieval through tx events

## v0.23.5

### Improvements

* [#330](https://github.com/babylonlabs-io/vigilante/pull/330) fix: Prevent reporter retry loop on ErrForkStartWithKnownHeader
* [#327](https://github.com/babylonlabs-io/vigilante/pull/327) chore: bootstrap only once
* [#336](https://github.com/babylonlabs-io/vigilante/pull/336) chore: bump btcd to v28.0
* [#340](https://github.com/babylonlabs-io/vigilante/pull/340) chore: update reporter metric for checkpoints
* [#340](https://github.com/babylonlabs-io/vigilante/pull/340) chore: avoid increasing the fail metrics for duplicate submissions
* [#349](https://github.com/babylonlabs-io/vigilante/pull/349) chore: handle err and metrics in unbonding watcher

## v0.23.4

### Improvements

* [#328](https://github.com/babylonlabs-io/vigilante/pull/328) feat: inf slash attempts
* [#331](https://github.com/babylonlabs-io/vigilante/pull/331) feat: adds send raw tx with burn amount

## v0.23.3

### Bug Fixes
* [#315](https://github.com/babylonlabs-io/vigilante/pull/315) fix: default config saving in `dump-cfg` command

### Improvements

* [#303](https://github.com/babylonlabs-io/vigilante/pull/303) chore: sew reduce logs
* [#308](https://github.com/babylonlabs-io/vigilante/pull/308) chore: reporter handle duplicate submissions
* [#318](https://github.com/babylonlabs-io/vigilante/pull/318) fix: start metrics server before blocking reporter execution
* [#323](https://github.com/babylonlabs-io/vigilante/pull/323) feat: improve reporter bootstrapping performance and reliability in checkpoint submission

## v0.23.2

### Improvements

* [#304](https://github.com/babylonlabs-io/vigilante/pull/304) chore: bump bbn v1.0.0

## v0.23.1

### Improvements

* [#294](https://github.com/babylonlabs-io/vigilante/pull/294) chore: version cmd
* [#295](https://github.com/babylonlabs-io/vigilante/pull/295) chore: remove grpc server
* [#258](https://github.com/babylonlabs-io/vigilante/pull/258) fix: Reject non-negative value and Zero for time Interval used by time.ticker
* [#296](https://github.com/babylonlabs-io/vigilante/pull/296) chore: tm retry container start
* [#297](https://github.com/babylonlabs-io/vigilante/pull/297) chore: unbonding watcher block metrics
* [#298](https://github.com/babylonlabs-io/vigilante/pull/298) chore: log binary version

## v0.23.0

### Improvements

* [#278](https://github.com/babylonlabs-io/vigilante/pull/278) chore: metrics for censorship detection
* [#271](https://github.com/babylonlabs-io/vigilante/pull/271) chore: sync the sample config
* [#289](https://github.com/babylonlabs-io/vigilante/pull/289) chore: additional check for getFundingtx
* [#290](https://github.com/babylonlabs-io/vigilante/pull/290) chore: dump config command
* [#291](https://github.com/babylonlabs-io/vigilante/pull/291) chore: bump bbn to rc.9

## v0.22.1

### Bug Fixes

* [#271](https://github.com/babylonlabs-io/vigilante/pull/271) fix: support old and new genesis formats

## v0.22.0

### Improvements

* [#255](https://github.com/babylonlabs-io/vigilante/pull/255) chore: disable tls in config
* [#257](https://github.com/babylonlabs-io/vigilante/pull/257) chore: change default max
* [#260](https://github.com/babylonlabs-io/vigilante/pull/260) chore: add fetch-evidence-interval to sample config
* [#262](https://github.com/babylonlabs-io/vigilante/pull/262) chore: submitter e2e for tx values bellow dust
* [#263](https://github.com/babylonlabs-io/vigilante/pull/260) chore: Update zmq endpoints in sample config
* [#265](https://github.com/babylonlabs-io/vigilante/pull/265) chore: unit tests for relayer
* [#266](https://github.com/babylonlabs-io/vigilante/pull/266) chore: bump bbn to rc8

### Bug Fixes

* [#250](https://github.com/babylonlabs-io/vigilante/pull/250) fix: handle rpc errors in maybeResendFromStore
* [#252](https://github.com/babylonlabs-io/vigilante/pull/252) fix: rbf compliant
* [#257](https://github.com/babylonlabs-io/vigilante/pull/257) fix: rbf fee calculation
* [#241](https://github.com/babylonlabs-io/vigilante/pull/241) chore: limit response read
* [#256](https://github.com/babylonlabs-io/vigilante/pull/256) fix: genesis parsing
* [#236](https://github.com/babylonlabs-io/vigilante/pull/236) fix: handle has inclusion proof err
* [#261](https://github.com/babylonlabs-io/vigilante/pull/261) fix: tweak fund tx

## v0.21.0

### Improvements

* [#249](https://github.com/babylonlabs-io/vigilante/pull/249) chore: adapt unbonding to new babylon version

## v0.20.0

### Improvements

* [#211](https://github.com/babylonlabs-io/vigilante/pull/211) feat: adds indexer to btc staking tracker
* [#229](https://github.com/babylonlabs-io/vigilante/pull/229) chore: bigger batch size for fetching delegations
* [#233](https://github.com/babylonlabs-io/vigilante/pull/233) chore: cleanup ckpt cache
* [#235](https://github.com/babylonlabs-io/vigilante/pull/233) chore: use file based lock to allocate ports
* [#232](https://github.com/babylonlabs-io/vigilante/pull/232) chore: comply to rbf policy
* [#224](https://github.com/babylonlabs-io/vigilante/pull/224) chore: poll for evidence

### Bug Fixes

* [#209](https://github.com/babylonlabs-io/vigilante/pull/209) fix: wait until slashing tx k-deep
* [#223](https://github.com/babylonlabs-io/vigilante/pull/223) fix: consider minimal fee for bump
* [#226](https://github.com/babylonlabs-io/vigilante/pull/226) fix: reselect inputs after adding manual output
* [#229](https://github.com/babylonlabs-io/vigilante/pull/229) chore: lax unecessary btc tx checks
* [#237](https://github.com/babylonlabs-io/vigilante/pull/237) fix: send on closed chan

## v0.19.9

### Improvements

* [#211](https://github.com/babylonlabs-io/vigilante/pull/211) feat: adds indexer to btc staking tracker

### Bug Fixes

* [#202](https://github.com/babylonlabs-io/vigilante/pull/202) fix: bump down btcd

## v0.19.8

### Improvements

* [#194](https://github.com/babylonlabs-io/vigilante/pull/194) fix: reduce locks
* [#195](https://github.com/babylonlabs-io/vigilante/pull/195) chore: bump bbn to rc4
* [#196](https://github.com/babylonlabs-io/vigilante/pull/196) fix: reporter ensure bootstrap happens on error

## v0.19.7

### Improvements

* [#190](https://github.com/babylonlabs-io/vigilante/pull/190) chore: additional metric for tracker, less logs

## v0.19.6

### Bug Fixes

* [#184](https://github.com/babylonlabs-io/vigilante/pull/184) fix: removing from metrics tracker

## v0.19.5

### Improvements

* [#178](https://github.com/babylonlabs-io/vigilante/pull/178) chore: better bucket range
* [#179](https://github.com/babylonlabs-io/vigilante/pull/179) chore: metrics for bs tracker

## v0.19.4

### Bug Fixes

* [#171](https://github.com/babylonlabs-io/vigilante/pull/171) fix: delegation iter

## v0.19.3

### Bug Fixes

* [#166](https://github.com/babylonlabs-io/vigilante/pull/166) fix: refactor checkpoint tx submission,
fix change addr creation

## v0.19.2

### Bug Fixes

* [#160](https://github.com/babylonlabs-io/vigilante/pull/160) fix: resubmit interval

## v0.19.1

### Bug Fixes

* [#154](https://github.com/babylonlabs-io/vigilante/pull/154) fix: panic in maybeResendSecondTxOfCheckpointToBTC

### Improvements

* [#155](https://github.com/babylonlabs-io/vigilante/pull/155) chore: increase retry attempts for header reporter

## v0.19.0

### Bug Fixes

* [#138](https://github.com/babylonlabs-io/vigilante/pull/138) fix: panic in SendCheckpointToBTC

### Improvements

* [#139](https://github.com/babylonlabs-io/vigilante/pull/139) add opcc slashing event
* [#136](https://github.com/babylonlabs-io/vigilante/pull/136) rate limit activations
* [#141](https://github.com/babylonlabs-io/vigilante/pull/141) decrement tracked delegations in atomic slasher
* [#143](https://github.com/babylonlabs-io/vigilante/pull/143) adds nlreturn linter rule
* [#145](https://github.com/babylonlabs-io/vigilante/pull/145) fix: tracked delegation mutex
* [#147](https://github.com/babylonlabs-io/vigilante/pull/147) babylon to v1.0.0-rc.1

## v0.18.0

### Improvements

* [#132](https://github.com/babylonlabs-io/vigilante/pull/132) bump bbn v0.18.0

## v0.17.3

### Improvements

* [#127](https://github.com/babylonlabs-io/vigilante/pull/127) fix long lock time

## v0.17.2

### Improvements

* [#123](https://github.com/babylonlabs-io/vigilante/pull/123) more metrics for bstracker

## v0.17.1

### Improvements

* [#113](https://github.com/babylonlabs-io/vigilante/pull/113) goreleaser wasm version
* [#115](https://github.com/babylonlabs-io/vigilante/pull/115) updates bbn to v0.17.1


## v0.17.0

### Improvements

* [#100](https://github.com/babylonlabs-io/vigilante/pull/100) bump docker workflow to 0.10.2,
fix some dockerfile issue
* [#111](https://github.com/babylonlabs-io/vigilante/pull/111) updates bbn to v0.17.0

## v0.16.1

### Improvements

* [#105](https://github.com/babylonlabs-io/vigilante/pull/105) Measure latency
* [#106](https://github.com/babylonlabs-io/vigilante/pull/106) Wait for stacking tx to be k-deep


## v0.16.0

* [#94](https://github.com/babylonlabs-io/vigilante/pull/94) adds gosec and fixes gosec issues
* [#96](https://github.com/babylonlabs-io/vigilante/pull/96) fixes potential stale data read
* [#98](https://github.com/babylonlabs-io/vigilante/pull/98) fixes golangci configuration
* [#102](https://github.com/babylonlabs-io/vigilante/pull/102) babylon v0.16.0 upgrade

## v0.15.0

* [#90](https://github.com/babylonlabs-io/vigilante/pull/90) upgrade babylon to v0.15.0

## v0.14.0

### Bug Fixes

* [#84](https://github.com/babylonlabs-io/vigilante/pull/84) fix spawning more go routines than needed when activating
delegations, add more logging

### Improvements
* [#87](https://github.com/babylonlabs-io/vigilante/pull/87) adr 029 for generalized unbonding

## v0.13.0

### Improvements

* [#80](https://github.com/babylonlabs-io/vigilante/pull/80) bump babylon to use
uint32 in BTC block heights and BLS valset response
* [#79](https://github.com/babylonlabs-io/vigilante/pull/79) handle no change output when building tx
* [#77](https://github.com/babylonlabs-io/vigilante/pull/77) add arm64 static build
* [#76](https://github.com/babylonlabs-io/vigilante/pull/76) add goreleaser
  setup and move out changelog reminder
