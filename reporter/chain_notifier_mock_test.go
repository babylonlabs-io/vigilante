package reporter_test

import (
	"github.com/btcsuite/btcd/chaincfg/chainhash"
	"github.com/btcsuite/btcd/wire"
	"github.com/lightningnetwork/lnd/chainntnfs"
)

// mockChainNotifier is a no-op chainntnfs.ChainNotifier for reporter tests.
// lnd's lntest/mock imports lnd/invoices, which does not compile against
// lnd/sqldb v1.0.14.
type mockChainNotifier struct {
	SpendChan chan *chainntnfs.SpendDetail
	EpochChan chan *chainntnfs.BlockEpoch
	ConfChan  chan *chainntnfs.TxConfirmation
}

var _ chainntnfs.ChainNotifier = (*mockChainNotifier)(nil)

func (c *mockChainNotifier) RegisterConfirmationsNtfn(_ *chainhash.Hash,
	_ []byte, _, _ uint32,
	_ ...chainntnfs.NotifierOption) (*chainntnfs.ConfirmationEvent, error) {
	return &chainntnfs.ConfirmationEvent{Confirmed: c.ConfChan, Cancel: func() {}}, nil
}

func (c *mockChainNotifier) RegisterSpendNtfn(_ *wire.OutPoint,
	_ []byte, _ uint32) (*chainntnfs.SpendEvent, error) {
	return &chainntnfs.SpendEvent{Spend: c.SpendChan, Cancel: func() {}}, nil
}

func (c *mockChainNotifier) RegisterBlockEpochNtfn(_ *chainntnfs.BlockEpoch) (
	*chainntnfs.BlockEpochEvent, error) {
	return &chainntnfs.BlockEpochEvent{Epochs: c.EpochChan, Cancel: func() {}}, nil
}

func (c *mockChainNotifier) Start() error { return nil }

func (c *mockChainNotifier) Started() bool { return true }

func (c *mockChainNotifier) Stop() error { return nil }
