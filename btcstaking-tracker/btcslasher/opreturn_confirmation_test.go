package btcslasher_test

// Reproduction of the reported worker-permit starvation in the BTC slasher.
//
// On a chain whose btcstaking param `slashing_pk_script` is an OP_RETURN burn
// script (bbn-1 mainnet uses 6a07626162796c6f6e = OP_RETURN PUSH7 "babylon"),
// the confirmation wait that follows a broadcast slashing tx can never
// complete:
//
//   slasher_utils.go:261  pkScript := slashingMsgTxWithWitness.TxOut[0].PkScript
//   -> btcclient.Client.TxDetails -> chainntnfs.NewConfRequest -> txscript.ParsePkScript
//   -> "unsupported script type"
//
// waitForTxKDeep retries with retry.Attempts(0), so it never returns, so
// slashBTCDelegation never returns, so the deferred sem.Release(1) in
// SlashFinalityProvider (slasher.go) never runs. With N delegations and
// max-slashing-concurrency = M, only M slashing txs are ever broadcast.
//
// The BTC client mock below is faithful to production: its TxDetails uses the
// real chainntnfs.NewConfRequest and returns its error, exactly as
// btcclient.Client.TxDetails does.
//
// go test ./btcstaking-tracker/btcslasher/ -run TestSlasher_ConfirmationScriptOnOpReturnBurn -v

import (
	"context"
	"math/rand"
	"strings"
	"sync"
	"testing"
	"time"

	sdkmath "cosmossdk.io/math"
	"github.com/babylonlabs-io/babylon/v4/testutil/datagen"
	bbn "github.com/babylonlabs-io/babylon/v4/types"
	btcctypes "github.com/babylonlabs-io/babylon/v4/x/btccheckpoint/types"
	bstypes "github.com/babylonlabs-io/babylon/v4/x/btcstaking/types"
	"github.com/btcsuite/btcd/btcec/v2"
	"github.com/btcsuite/btcd/btcjson"
	"github.com/btcsuite/btcd/chaincfg"
	"github.com/btcsuite/btcd/chaincfg/chainhash"
	"github.com/btcsuite/btcd/txscript"
	"github.com/btcsuite/btcd/wire"
	"github.com/cosmos/cosmos-sdk/types/query"
	"github.com/golang/mock/gomock"
	"github.com/lightningnetwork/lnd/chainntnfs"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	"github.com/babylonlabs-io/vigilante/btcclient"
	"github.com/babylonlabs-io/vigilante/btcstaking-tracker/btcslasher"
	"github.com/babylonlabs-io/vigilante/config"
	"github.com/babylonlabs-io/vigilante/metrics"
	"github.com/babylonlabs-io/vigilante/testutil"
	"github.com/babylonlabs-io/vigilante/testutil/mocks"
)

const (
	opBestBlock = uint32(1000)
	opConfDepth = uint32(1)
)

// opMainnetSlashingPkScript is bbn-1 mainnet's btcstaking `slashing_pk_script`:
// base64 "agdiYWJ5bG9u" = OP_RETURN PUSH7 "babylon".
var opMainnetSlashingPkScript = []byte{
	txscript.OP_RETURN, 0x07, 'b', 'a', 'b', 'y', 'l', 'o', 'n',
}

type opResult struct {
	// number of distinct slashing txs handed to Bitcoin
	broadcast int
	// number of distinct slashing txs whose confirmation request could be built
	confRequested int
	// number of TxDetails calls that failed with an unsupported script type
	unsupported int
	// number of distinct delegations that were never handed to Bitcoin
	notBroadcast map[chainhash.Hash]struct{}
}

// opRun drives one full SlashFinalityProvider call with n active delegations
// whose slashing output pays to slashingPkScript, using the given
// max-slashing-concurrency. When neverConfirms is set the Bitcoin node reports
// the slashing txs as mempool-only forever, which exercises the k-deep wait.
func opRun(
	t *testing.T, n int, concurrency uint8, slashingPkScript []byte, neverConfirms bool,
) *opResult {
	t.Helper()

	r := rand.New(rand.NewSource(int64(42)))
	net := &chaincfg.SimNetParams
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockBBQ := btcslasher.NewMockBabylonQueryClient(ctrl)
	mockBTC := mocks.NewMockBTCClient(ctrl)

	// covenant keys
	covSKs := make([]*btcec.PrivateKey, 0, 1)
	covBTCPKs := make([]*btcec.PublicKey, 0, 1)
	covPKs := make([]bbn.BIP340PubKey, 0, 1)
	covSK, covPK, err := datagen.GenRandomBTCKeyPair(r)
	require.NoError(t, err)
	covSKs = append(covSKs, covSK)
	covBTCPKs = append(covBTCPKs, covPK)
	covPKs = append(covPKs, *bbn.NewBIP340PubKeyFromBTCPK(covPK))

	btccParams := &btcctypes.QueryParamsResponse{Params: btcctypes.Params{
		BtcConfirmationDepth:          opConfDepth,
		CheckpointFinalizationTimeout: 100,
	}}
	mockBBQ.EXPECT().BTCCheckpointParams().Return(btccParams, nil).AnyTimes()

	slashingRate := sdkmath.LegacyMustNewDecFromStr("0.1")
	bsParams := &bstypes.QueryParamsByVersionResponse{Params: bstypes.Params{
		CovenantQuorum:   1,
		CovenantPks:      covPKs,
		SlashingRate:     slashingRate,
		SlashingPkScript: slashingPkScript,
	}}
	mockBBQ.EXPECT().BTCStakingParamsByVersion(gomock.Any()).Return(bsParams, nil).AnyTimes()

	// the finality provider that gets slashed
	fpSK, fpPK, err := datagen.GenRandomBTCKeyPair(r)
	require.NoError(t, err)
	fpBTCPK := bbn.NewBIP340PubKeyFromBTCPK(fpPK)

	// n active delegations; the slashing tx of each pays to slashingPkScript
	dels := make([]*bstypes.BTCDelegationResponse, 0, n)
	stakingOutpoints := make(map[chainhash.Hash]struct{}, n)
	slashingTxHashes := make(map[chainhash.Hash]struct{}, n)
	unbondingTime := uint16(btccParams.Params.CheckpointFinalizationTimeout + 1)
	for i := 0; i < n; i++ {
		delSK, _, err := datagen.GenRandomBTCKeyPair(r)
		require.NoError(t, err)
		del, err := datagen.GenRandomBTCDelegation(
			r, t, net,
			[]bbn.BIP340PubKey{*fpBTCPK},
			delSK, covSKs, covBTCPKs, bsParams.Params.CovenantQuorum,
			slashingPkScript,
			100,    // staking time
			1000,   // start height
			1100,   // end height
			100000, // total sat
			slashingRate,
			unbondingTime,
		)
		require.NoError(t, err)
		dels = append(dels, bstypes.NewBTCDelegationResponse(del, bstypes.BTCDelegationStatus_ACTIVE))

		stakingMsgTx, err := bbn.NewBTCTxFromBytes(del.StakingTx)
		require.NoError(t, err)
		stakingOutpoints[stakingMsgTx.TxHash()] = struct{}{}

		slashingTxHashes[*del.SlashingTx.MustGetTxHash()] = struct{}{}
	}
	require.Len(t, slashingTxHashes, n)

	mockBBQ.EXPECT().FinalityProviderDelegations(gomock.Eq(fpBTCPK.MarshalHex()), gomock.Any()).
		Return(&bstypes.QueryFinalityProviderDelegationsResponse{
			BtcDelegatorDelegations: []*bstypes.BTCDelegatorDelegationsResponse{{Dels: dels}},
			Pagination:              &query.PageResponse{NextKey: nil},
		}, nil).Times(1)

	res := &opResult{notBroadcast: make(map[chainhash.Hash]struct{})}
	confRequested := make(map[chainhash.Hash]struct{}, n)
	broadcast := make(map[chainhash.Hash]struct{}, n)
	var mu sync.Mutex
	var lastErr error

	// production behaviour: a slashing tx is not on Bitcoin yet
	mockBTC.EXPECT().GetRawTransaction(gomock.Any()).
		Return(nil, context.DeadlineExceeded).AnyTimes()

	// staking outputs are unspent (slashable); unbonding outputs do not exist
	mockBTC.EXPECT().GetTxOut(gomock.Any(), gomock.Any(), gomock.Any()).
		DoAndReturn(func(h *chainhash.Hash, _ uint32, _ bool) (*btcjson.GetTxOutResult, error) {
			if _, ok := stakingOutpoints[*h]; ok {
				return &btcjson.GetTxOutResult{}, nil
			}

			return nil, nil
		}).AnyTimes()

	mockBTC.EXPECT().GetBestBlock().Return(opBestBlock, nil).AnyTimes()

	mockBTC.EXPECT().SendRawTransactionWithBurnLimit(gomock.Any(), gomock.Eq(true), gomock.Any()).
		DoAndReturn(func(tx *wire.MsgTx, _ bool, _ float64) (*chainhash.Hash, error) {
			h := tx.TxHash()
			mu.Lock()
			broadcast[h] = struct{}{}
			mu.Unlock()

			return &h, nil
		}).AnyTimes()

	// faithful to btcclient.Client.TxDetails: build the confirmation request
	// with the real chainntnfs helper and surface its error
	mockBTC.EXPECT().TxDetails(gomock.Any(), gomock.Any()).
		DoAndReturn(func(h *chainhash.Hash, pkScript []byte) (*chainntnfs.TxConfirmation, btcclient.TxStatus, error) {
			if _, err := chainntnfs.NewConfRequest(h, pkScript); err != nil {
				mu.Lock()
				lastErr = err
				mu.Unlock()

				return nil, btcclient.TxNotFound, err
			}
			mu.Lock()
			confRequested[*h] = struct{}{}
			mu.Unlock()
			if neverConfirms {
				return nil, btcclient.TxInMemPool, nil
			}

			blockHash := chainhash.Hash{}

			return &chainntnfs.TxConfirmation{
				BlockHash:   &blockHash,
				BlockHeight: opBestBlock - opConfDepth,
			}, btcclient.TxInChain, nil
		}).AnyTimes()

	commonCfg := config.DefaultCommonConfig()
	slasher, err := btcslasher.New(
		zap.NewNop(),
		mockBTC,
		mockBBQ,
		net,
		commonCfg.RetrySleepTime,
		commonCfg.MaxRetrySleepTime,
		commonCfg.MaxRetryTimes,
		concurrency,
		make(chan *btcec.PrivateKey, 10),
		metrics.NewBTCStakingTrackerMetrics().SlasherMetrics,
		5*time.Second,
		testutil.MakeTestBackend(t),
	)
	require.NoError(t, err)
	require.NoError(t, slasher.LoadParams())

	// returns immediately: the per-delegation work runs in goroutines
	require.NoError(t, slasher.SlashFinalityProvider(fpSK))

	// let the workers settle (the slasher retries every RetrySleepTime)
	time.Sleep(5 * time.Second)

	mu.Lock()
	for h := range slashingTxHashes {
		if _, ok := broadcast[h]; !ok {
			res.notBroadcast[h] = struct{}{}
		}
		if _, ok := confRequested[h]; ok {
			res.confRequested++
		}
	}
	res.broadcast = len(broadcast)
	if lastErr != nil && strings.Contains(lastErr.Error(), "unsupported script type") {
		res.unsupported = 1
	}
	mu.Unlock()

	// the slasher must still shut down cleanly; the stuck goroutines unblock
	// only because their context is cancelled
	done := make(chan struct{})
	go func() {
		_ = slasher.Stop()
		slasher.WaitForShutdown()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(30 * time.Second):
		t.Log("slasher did not shut down within 30s")
	}

	return res
}

func TestSlasher_ConfirmationScriptOnOpReturnBurn(t *testing.T) {
	t.Parallel()

	n := int(config.MaxSlashingConcurrency) + 1 // 21 with the default of 20

	t.Run("mainnet OP_RETURN slashing script", func(t *testing.T) {
		t.Parallel()

		res := opRun(t, n, config.MaxSlashingConcurrency, opMainnetSlashingPkScript, false)

		t.Logf("broadcast=%d confirmation-requests-built=%d unsupported-script-type=%v starved=%d",
			res.broadcast, res.confRequested, res.unsupported != 0, len(res.notBroadcast))

		// an OP_RETURN burn output must not stop the workers: every delegation
		// gets a slashing tx and a buildable confirmation request
		require.Equal(t, n, res.broadcast,
			"every delegation must be handed to Bitcoin, not only max-slashing-concurrency")
		require.Empty(t, res.notBroadcast,
			"no delegation may be starved of a slashing tx")
		require.Equal(t, n, res.confRequested,
			"a confirmation request must be buildable for every slashing tx")
		require.Zero(t, res.unsupported,
			"the confirmation request must never fail on an unsupported script type")
	})

	t.Run("control: parseable slashing script", func(t *testing.T) {
		t.Parallel()

		script, err := datagen.GenRandomPubKeyHashScript(rand.New(rand.NewSource(7)), &chaincfg.SimNetParams)
		require.NoError(t, err)

		res := opRun(t, n, config.MaxSlashingConcurrency, script, false)

		t.Logf("broadcast=%d confirmation-requests-built=%d unsupported-script-type=%v starved=%d",
			res.broadcast, res.confRequested, res.unsupported != 0, len(res.notBroadcast))

		require.Equal(t, n, res.broadcast, "every delegation must be handed to Bitcoin")
		require.Equal(t, n, res.confRequested, "every confirmation request must be buildable")
		require.Empty(t, res.notBroadcast)
		require.Zero(t, res.unsupported)
	})
}

// TestSlasher_WaitDoesNotHoldPermits is the regression test for the permit
// lifecycle: with the k-deep wait inside the permit a provider with more
// delegations than permits would only ever broadcast max-slashing-concurrency
// slashing txs. Here nothing ever confirms, so the test only passes if the
// permit is released before the wait.
func TestSlasher_WaitDoesNotHoldPermits(t *testing.T) {
	t.Parallel()

	const (
		concurrency = uint8(2)
		delegations = 10
	)

	res := opRun(t, delegations, concurrency, opMainnetSlashingPkScript, true)

	t.Logf("broadcast=%d/%d with max-slashing-concurrency=%d and no tx ever confirming",
		res.broadcast, delegations, concurrency)

	require.Equal(t, delegations, res.broadcast,
		"every delegation must be broadcast even while none of them confirms")
	require.Empty(t, res.notBroadcast)
}
