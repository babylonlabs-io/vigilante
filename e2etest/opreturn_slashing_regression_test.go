//go:build e2e

package e2etest

// Regression test: the BTC slasher must slash a finality provider's delegations
// beyond its worker limit when the chain's slashing_pk_script is an OP_RETURN
// burn script, as on bbn-1 mainnet (base64 "agdiYWJ5bG9u", i.e.
// 6a07626162796c6f6e = OP_RETURN PUSH7 "babylon").
//
// Before the fix, after broadcasting a slashing tx the slasher asked the Bitcoin
// node whether that tx was buried k blocks deep and identified it by the script
// of slashing output 0. chainntnfs.NewConfRequest rejects an OP_RETURN script
// ("unsupported script type"), and waitForTxKDeep retried without limit, so the
// wait never returned. Each parked goroutine held one of the slasher's
// max-slashing-concurrency permits, and once all of them were held no further
// delegation of that provider was ever handed to Bitcoin.
//
// This test therefore creates max-slashing-concurrency+1 delegations (21 with
// the default of 20) and requires that every one of them, i.e. strictly more
// than the limit, is handed to Bitcoin and reported as slashed.
//
//   go test -tags e2e ./e2etest/ -run TestSlasher_SlashesBeyondWorkerLimitOnOpReturnBurn -count=1 -v -timeout 90m

import (
	"context"
	"testing"
	"time"

	"github.com/btcsuite/btcd/chaincfg"
	"github.com/btcsuite/btcd/chaincfg/chainhash"
	"github.com/btcsuite/btcd/txscript"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"go.uber.org/zap/zaptest/observer"

	"github.com/babylonlabs-io/vigilante/btcclient"
	bst "github.com/babylonlabs-io/vigilante/btcstaking-tracker"
	"github.com/babylonlabs-io/vigilante/config"
	"github.com/babylonlabs-io/vigilante/metrics"
	"github.com/babylonlabs-io/vigilante/testutil"
)

// e2eMainnetSlashingPkScript is bbn-1 mainnet's btcstaking slashing_pk_script:
// OP_RETURN PUSH7 "babylon".
var e2eMainnetSlashingPkScript = []byte{
	txscript.OP_RETURN, 0x07, 'b', 'a', 'b', 'y', 'l', 'o', 'n',
}

func TestSlasher_SlashesBeyondWorkerLimitOnOpReturnBurn(t *testing.T) {
	// runs with the other e2e tests: the suite has a per-package timeout and
	// this one creates 21 delegations, so overlap it rather than serialize it
	t.Parallel()

	// the slasher's default worker limit, 20
	bstCfg := config.DefaultBTCStakingTrackerConfig()
	numDels := int(bstCfg.MaxSlashingConcurrency) + 1
	require.Greater(t, numDels, int(bstCfg.MaxSlashingConcurrency))

	tm := StartManager(t,
		WithNumMatureOutputs(300),
		WithEpochInterval(5),
		WithSlashingPkScript(e2eMainnetSlashingPkScript),
	)
	defer tm.Stop(t)

	require.NoError(t, tm.BabylonClient.Start())
	tm.CatchUpBTCLightClient(t)

	// the chain must be configured the way mainnet is
	bsParams, err := tm.BabylonClient.BTCStakingParams()
	require.NoError(t, err)
	require.Equal(t, e2eMainnetSlashingPkScript, bsParams.Params.SlashingPkScript,
		"chain must run with the bbn-1 mainnet slashing script")
	_, err = txscript.ParsePkScript(bsParams.Params.SlashingPkScript)
	require.Error(t, err, "the mainnet slashing script must be unparseable")
	t.Logf("[setup] chain slashing_pk_script = %x (class %v), max-slashing-concurrency = %d, delegations = %d",
		bsParams.Params.SlashingPkScript,
		txscript.GetScriptClass(bsParams.Params.SlashingPkScript),
		bstCfg.MaxSlashingConcurrency, numDels)

	// the real BTC staking tracker, production defaults, with a log observer
	backend, err := btcclient.NewNodeBackend(
		btcclient.ToBitcoindConfig(tm.Config.BTC),
		&chaincfg.RegressionNetParams,
		&btcclient.EmptyHintCache{},
	)
	require.NoError(t, err)
	require.NoError(t, backend.Start())

	commonCfg := config.DefaultCommonConfig()
	bstCfg.CheckDelegationsInterval = 1 * time.Second
	bstCfg.FetchEvidenceInterval = 3 * time.Second
	bstCfg.IndexerAddr = tm.Config.BTCStakingTracker.IndexerAddr

	core, logs := observer.New(zapcore.DebugLevel)
	tracker := bst.NewBTCStakingTracker(
		tm.BTCClient,
		backend,
		tm.BabylonClient,
		&bstCfg,
		&commonCfg,
		zap.New(core),
		metrics.NewBTCStakingTrackerMetrics(),
		testutil.MakeTestBackend(t),
	)
	require.NoError(t, tracker.Bootstrap(0))
	go func() { _ = tracker.Start() }()
	defer func() {
		_ = tracker.Stop()
		backend.Stop()
	}()

	// one finality provider and max-slashing-concurrency+1 real delegations
	_, fpSK := tm.CreateFinalityProvider(t)

	type delInfo struct {
		stakingHash chainhash.Hash
		slashingTx  chainhash.Hash
	}
	dels := make([]delInfo, 0, numDels)
	for i := 0; i < numDels; i++ {
		ssi, _, _ := tm.CreateBTCDelegation(t, fpSK)
		slashTx, err := ssi.SlashingTx.ToMsgTx()
		require.NoError(t, err)
		require.Equal(t, txscript.NullDataTy, txscript.GetScriptClass(slashTx.TxOut[0].PkScript),
			"slashing output 0 must be the burn output")
		dels = append(dels, delInfo{
			stakingHash: ssi.StakingTx.TxHash(),
			slashingTx:  slashTx.TxHash(),
		})
		t.Logf("[setup] delegation %2d/%d: staking %s, slashing tx %s",
			i+1, numDels, ssi.StakingTx.TxHash(), slashTx.TxHash())
	}

	for _, d := range dels {
		require.Eventually(t, func() bool {
			resp, err := tm.BabylonClient.BTCDelegation(d.stakingHash.String())
			return err == nil && resp.BtcDelegation.Active
		}, eventuallyWaitTimeOut, eventuallyPollTime)
	}
	t.Logf("[setup] all %d delegations ACTIVE", len(dels))

	// equivocate: Babylon slashes the provider and publishes the evidence.
	// The pub-rand window starts at the current tip: with 21 delegations the
	// setup runs long enough that a commit starting at height 1 no longer
	// covers the tip, and the provider would never get voting power.
	st, err := tm.BabylonClient.RPCClient.Status(context.Background())
	require.NoError(t, err)
	tip := uint64(st.SyncInfo.LatestBlockHeight)
	t.Logf("[step] committing public randomness from Babylon height %d", tip)
	tm.VoteAndEquivocateFrom(t, fpSK, tip, 1000)
	t.Logf("[step] finality provider equivocated and is slashed on Babylon")

	// every delegation must reach Bitcoin, not just the first
	// max-slashing-concurrency of them
	counted := make(map[int]bool, len(dels))
	count := func() int {
		for i, d := range dels {
			if counted[i] {
				continue
			}
			if _, err := tm.BTCClient.GetRawTransaction(&d.slashingTx); err == nil {
				counted[i] = true
			}
		}
		return len(counted)
	}

	// blocks are mined on demand, so this budget only covers Babylon finality
	// plus the slasher's evidence poll interval - no real-time confirmation
	deadline := time.Now().Add(3 * time.Minute)
	for time.Now().Before(deadline) && count() < numDels {
		tm.mineBlock(t)
		time.Sleep(time.Second)
	}
	broadcast := count()
	t.Logf("[step] slashing txs handed to Bitcoin: %d of %d (max-slashing-concurrency = %d)",
		broadcast, numDels, bstCfg.MaxSlashingConcurrency)

	require.Equal(t, numDels, broadcast,
		"all %d delegations must get a slashing tx, i.e. strictly more than max-slashing-concurrency (%d)",
		numDels, bstCfg.MaxSlashingConcurrency)
	require.Greater(t, broadcast, int(bstCfg.MaxSlashingConcurrency),
		"the slasher must go beyond its worker limit")

	// and every one of them must be reported as slashed after being buried
	completions := 0
	deadline = time.Now().Add(3 * time.Minute)
	for time.Now().Before(deadline) && completions < numDels {
		tm.mineBlock(t)
		time.Sleep(time.Second)
		completions = len(logs.FilterMessageSnippet("successfully slash BTC delegation").All())
	}
	t.Logf("[step] slashings completed: %d of %d", completions, numDels)
	require.Equal(t, numDels, completions,
		"all %d slashings must complete, not only max-slashing-concurrency (%d)",
		numDels, bstCfg.MaxSlashingConcurrency)
	retries := len(logs.FilterMessageSnippet("unsupported script type").All())
	t.Logf("[result] slashing txs broadcast = %d/%d (limit %d), completed = %d, unsupported-script-type log lines = %d",
		broadcast, numDels, bstCfg.MaxSlashingConcurrency, completions, retries)

	require.Zero(t, retries,
		"the confirmation request must never fail on the OP_RETURN burn output")
}
