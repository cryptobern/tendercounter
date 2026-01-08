package main

import (
	"bytes"
	"context"
	"encoding/binary"
	"log"

	abcitypes "github.com/cometbft/cometbft/abci/types"
)

type CounterApplication struct {
	counter uint64
	// newCounter will keep track of the changed counter during execution of a
	// block, before it persisted by Commit().
	newCounter uint64
}

var _ abcitypes.Application = (*CounterApplication)(nil)

func NewCounterApplication() *CounterApplication {
	return &CounterApplication{}
}

func (app *CounterApplication) Info(_ context.Context, info *abcitypes.RequestInfo) (*abcitypes.ResponseInfo, error) {
	return &abcitypes.ResponseInfo{}, nil
}

func (app *CounterApplication) Query(_ context.Context, req *abcitypes.RequestQuery) (*abcitypes.ResponseQuery, error) {
	resp := abcitypes.ResponseQuery{Key: req.Data}
	resp.Log = "current_counter"
	resp.Value = make([]byte, 8)
	binary.LittleEndian.PutUint64(resp.Value, app.counter)
	return &resp, nil
}

func (app *CounterApplication) CheckTx(_ context.Context, check *abcitypes.RequestCheckTx) (*abcitypes.ResponseCheckTx, error) {
	// log.Printf("CheckTx: Got new transaction with payload %s", hex.EncodeToString(check.Tx))
	if len(check.Tx) < 9 {
		// log.Println("CheckTx: Transaction too short")
		return &abcitypes.ResponseCheckTx{Code: 1}, nil
	}

	if !bytes.Equal(check.Tx[0:9], []byte("increment")) {
		// log.Printf("CheckTx: First 9 bytes are != 'increment', got %s instead\n", hex.EncodeToString(check.Tx[0:9]))
		return &abcitypes.ResponseCheckTx{Code: 1}, nil
	}

	return &abcitypes.ResponseCheckTx{Code: 0}, nil
}

func (app *CounterApplication) InitChain(_ context.Context, chain *abcitypes.RequestInitChain) (*abcitypes.ResponseInitChain, error) {
	return &abcitypes.ResponseInitChain{}, nil
}

func (app *CounterApplication) PrepareProposal(_ context.Context, proposal *abcitypes.RequestPrepareProposal) (*abcitypes.ResponsePrepareProposal, error) {
	// We don't change anything.
	return &abcitypes.ResponsePrepareProposal{Txs: proposal.Txs}, nil
}

func (app *CounterApplication) ProcessProposal(_ context.Context, proposal *abcitypes.RequestProcessProposal) (*abcitypes.ResponseProcessProposal, error) {
	// We'll accept any (valid) transactions for proposal
	return &abcitypes.ResponseProcessProposal{Status: abcitypes.ResponseProcessProposal_ACCEPT}, nil
}

func (app *CounterApplication) FinalizeBlock(_ context.Context, req *abcitypes.RequestFinalizeBlock) (*abcitypes.ResponseFinalizeBlock, error) {
	var txs = make([]*abcitypes.ExecTxResult, len(req.Txs))

	app.newCounter = app.counter
	for i := range req.Txs {
		// We needn't check each TX's validity here, as all conditions are purely
		// syntactic, with no dependance on state.
		app.newCounter++

		// log.Printf("Finalize: Incrementing counter. Has value: %d\n", app.newCounter)

		txs[i] = &abcitypes.ExecTxResult{}
	}

	return &abcitypes.ResponseFinalizeBlock{
		TxResults: txs,
	}, nil
}

func (app *CounterApplication) Commit(_ context.Context, commit *abcitypes.RequestCommit) (*abcitypes.ResponseCommit, error) {
	app.counter = app.newCounter
	app.newCounter = 0

	log.Printf("Commit: Persisted value of counter. Is now %d\n", app.counter)

	return &abcitypes.ResponseCommit{}, nil
}

func (app *CounterApplication) ListSnapshots(_ context.Context, snapshots *abcitypes.RequestListSnapshots) (*abcitypes.ResponseListSnapshots, error) {
	return &abcitypes.ResponseListSnapshots{}, nil
}

func (app *CounterApplication) OfferSnapshot(_ context.Context, snapshot *abcitypes.RequestOfferSnapshot) (*abcitypes.ResponseOfferSnapshot, error) {
	return &abcitypes.ResponseOfferSnapshot{}, nil
}

func (app *CounterApplication) LoadSnapshotChunk(_ context.Context, chunk *abcitypes.RequestLoadSnapshotChunk) (*abcitypes.ResponseLoadSnapshotChunk, error) {
	return &abcitypes.ResponseLoadSnapshotChunk{}, nil
}

func (app *CounterApplication) ApplySnapshotChunk(_ context.Context, chunk *abcitypes.RequestApplySnapshotChunk) (*abcitypes.ResponseApplySnapshotChunk, error) {

	return &abcitypes.ResponseApplySnapshotChunk{Result: abcitypes.ResponseApplySnapshotChunk_ACCEPT}, nil
}

func (app CounterApplication) ExtendVote(_ context.Context, extend *abcitypes.RequestExtendVote) (*abcitypes.ResponseExtendVote, error) {
	return &abcitypes.ResponseExtendVote{}, nil
}

func (app *CounterApplication) VerifyVoteExtension(_ context.Context, verify *abcitypes.RequestVerifyVoteExtension) (*abcitypes.ResponseVerifyVoteExtension, error) {
	return &abcitypes.ResponseVerifyVoteExtension{}, nil
}
