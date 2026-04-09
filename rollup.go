package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"sync"
	"time"
)

// RollupType represents the type of rollup
type RollupType string

const (
	RollupTypeOptimistic RollupType = "optimistic"
	RollupTypePlasma     RollupType = "plasma"
)

// RollupBatchStatus represents the status of a rollup batch
type RollupBatchStatus string

const (
	BatchPending   RollupBatchStatus = "pending"
	BatchSubmitted RollupBatchStatus = "submitted"
	BatchFinalized RollupBatchStatus = "finalized"
	BatchChallenged RollupBatchStatus = "challenged"
	BatchReverted  RollupBatchStatus = "reverted"
)

// L2Transaction represents a Layer 2 transaction
type L2Transaction struct {
	ID        string
	From      string
	To        string
	Amount    float64
	Fee       float64
	Timestamp time.Time
	Nonce     int64
}

// RollupBatch represents a batch of L2 transactions
type RollupBatch struct {
	ID           string
	BatchNumber  int64
	Transactions []*L2Transaction
	StateRoot    string // Merkle root of L2 state after batch
	PrevStateRoot string
	Status       RollupBatchStatus
	Sequencer    string
	SubmittedAt  time.Time
	FinalizedAt  time.Time
	ChallengePeriod time.Duration
}

// FraudProof represents a fraud proof for optimistic rollups
type FraudProof struct {
	ID             string
	BatchID        string
	Challenger     string
	Evidence       string
	Valid          bool
	SubmittedAt    time.Time
	ResolvedAt     time.Time
}

// PlasmaBlock represents a Plasma child chain block
type PlasmaBlock struct {
	BlockNumber  int64
	Transactions []*L2Transaction
	MerkleRoot   string
	Operator     string
	Timestamp    time.Time
}

// ExitRequest represents a Plasma exit request
type ExitRequest struct {
	ID          string
	User        string
	Amount      float64
	BlockNumber int64
	Status      string // "pending", "challenged", "finalized"
	CreatedAt   time.Time
	FinalizeAt  time.Time
}

// RollupEvent represents a rollup system event
type RollupEvent struct {
	Type      string
	Timestamp time.Time
	Data      map[string]interface{}
}

// Rollup represents a Layer 2 rollup system
type Rollup struct {
	Type           RollupType
	Sequencer      string
	L2State        map[string]float64 // Address -> Balance
	Batches        []*RollupBatch
	FraudProofs    []*FraudProof
	PlasmaBlocks   []*PlasmaBlock
	ExitRequests   []*ExitRequest
	PendingTxs     []*L2Transaction
	StateRoot      string
	BatchSize      int
	ChallengePeriod time.Duration
	Events         []*RollupEvent
	NextBatch      int64
	L2TxCount      int64
	mu             sync.RWMutex
}

// NewRollup creates a new rollup system
func NewRollup(rollupType RollupType, sequencer string, batchSize int) *Rollup {
	return &Rollup{
		Type:            rollupType,
		Sequencer:       sequencer,
		L2State:         make(map[string]float64),
		Batches:         make([]*RollupBatch, 0),
		FraudProofs:     make([]*FraudProof, 0),
		PlasmaBlocks:    make([]*PlasmaBlock, 0),
		ExitRequests:    make([]*ExitRequest, 0),
		PendingTxs:      make([]*L2Transaction, 0),
		StateRoot:       "0x0000000000000000000000000000000000000000",
		BatchSize:       batchSize,
		ChallengePeriod: 7 * 24 * time.Hour, // 7 days
		Events:          make([]*RollupEvent, 0),
		NextBatch:       0,
	}
}

// Deposit moves funds from L1 to L2
func (r *Rollup) Deposit(address string, amount float64) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if amount <= 0 {
		return fmt.Errorf("deposit amount must be positive")
	}

	r.L2State[address] += amount

	r.emitEventLocked("deposit", map[string]interface{}{
		"address": address, "amount": amount, "l2_balance": r.L2State[address],
	})
	return nil
}

// SubmitL2Transaction submits a transaction on L2
func (r *Rollup) SubmitL2Transaction(from, to string, amount, fee float64) (*L2Transaction, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.L2State[from] < amount+fee {
		return nil, fmt.Errorf("insufficient L2 balance: have %.2f, need %.2f", r.L2State[from], amount+fee)
	}

	r.L2TxCount++
	txData := fmt.Sprintf("l2tx_%s_%s_%.8f_%d", from, to, amount, time.Now().UnixNano())
	txHash := sha256.Sum256([]byte(txData))

	tx := &L2Transaction{
		ID:        hex.EncodeToString(txHash[:])[:16],
		From:      from,
		To:        to,
		Amount:    amount,
		Fee:       fee,
		Timestamp: time.Now(),
		Nonce:     r.L2TxCount,
	}

	// Apply state transition
	r.L2State[from] -= amount + fee
	r.L2State[to] += amount
	// Fees go to sequencer
	r.L2State[r.Sequencer] += fee

	r.PendingTxs = append(r.PendingTxs, tx)

	// Auto-batch when enough transactions
	if len(r.PendingTxs) >= r.BatchSize {
		r.createBatchLocked()
	}

	r.emitEventLocked("l2_transaction", map[string]interface{}{
		"tx_id": tx.ID, "from": from, "to": to, "amount": amount,
	})
	return tx, nil
}

// createBatchLocked creates a batch from pending transactions (caller must hold lock)
func (r *Rollup) createBatchLocked() *RollupBatch {
	if len(r.PendingTxs) == 0 {
		return nil
	}

	prevStateRoot := r.StateRoot

	// Calculate new state root
	stateData := fmt.Sprintf("%s_%d_%d", prevStateRoot, r.NextBatch, time.Now().UnixNano())
	stateHash := sha256.Sum256([]byte(stateData))
	newStateRoot := hex.EncodeToString(stateHash[:])

	batch := &RollupBatch{
		ID:              fmt.Sprintf("batch_%d", r.NextBatch),
		BatchNumber:     r.NextBatch,
		Transactions:    make([]*L2Transaction, len(r.PendingTxs)),
		StateRoot:       newStateRoot,
		PrevStateRoot:   prevStateRoot,
		Status:          BatchSubmitted,
		Sequencer:       r.Sequencer,
		SubmittedAt:     time.Now(),
		ChallengePeriod: r.ChallengePeriod,
	}
	copy(batch.Transactions, r.PendingTxs)

	r.Batches = append(r.Batches, batch)
	r.StateRoot = newStateRoot
	r.PendingTxs = make([]*L2Transaction, 0)
	r.NextBatch++

	r.emitEventLocked("batch_submitted", map[string]interface{}{
		"batch_id":    batch.ID,
		"batch_num":   batch.BatchNumber,
		"tx_count":    len(batch.Transactions),
		"state_root":  newStateRoot[:16] + "...",
	})

	return batch
}

// ForceBatch forces creation of a batch from pending transactions
func (r *Rollup) ForceBatch() (*RollupBatch, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if len(r.PendingTxs) == 0 {
		return nil, fmt.Errorf("no pending transactions")
	}

	batch := r.createBatchLocked()
	return batch, nil
}

// FinalizeBatch finalizes a batch (after challenge period)
func (r *Rollup) FinalizeBatch(batchID string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	for _, batch := range r.Batches {
		if batch.ID == batchID {
			if batch.Status != BatchSubmitted {
				return fmt.Errorf("batch %s is not in submitted state", batchID)
			}
			batch.Status = BatchFinalized
			batch.FinalizedAt = time.Now()

			r.emitEventLocked("batch_finalized", map[string]interface{}{
				"batch_id": batchID, "batch_num": batch.BatchNumber,
			})
			return nil
		}
	}
	return fmt.Errorf("batch %s not found", batchID)
}

// SubmitFraudProof submits a fraud proof against a batch
func (r *Rollup) SubmitFraudProof(batchID, challenger, evidence string) (*FraudProof, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.Type != RollupTypeOptimistic {
		return nil, fmt.Errorf("fraud proofs only apply to optimistic rollups")
	}

	var targetBatch *RollupBatch
	for _, batch := range r.Batches {
		if batch.ID == batchID {
			targetBatch = batch
			break
		}
	}
	if targetBatch == nil {
		return nil, fmt.Errorf("batch %s not found", batchID)
	}
	if targetBatch.Status != BatchSubmitted {
		return nil, fmt.Errorf("batch %s cannot be challenged (status: %s)", batchID, targetBatch.Status)
	}

	fpData := fmt.Sprintf("fp_%s_%s_%d", batchID, challenger, time.Now().UnixNano())
	fpHash := sha256.Sum256([]byte(fpData))

	fp := &FraudProof{
		ID:          hex.EncodeToString(fpHash[:])[:16],
		BatchID:     batchID,
		Challenger:  challenger,
		Evidence:    evidence,
		Valid:       false,
		SubmittedAt: time.Now(),
	}

	r.FraudProofs = append(r.FraudProofs, fp)
	targetBatch.Status = BatchChallenged

	r.emitEventLocked("fraud_proof_submitted", map[string]interface{}{
		"proof_id": fp.ID, "batch_id": batchID, "challenger": challenger,
	})
	return fp, nil
}

// ResolveFraudProof resolves a fraud proof
func (r *Rollup) ResolveFraudProof(proofID string, valid bool) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	for _, fp := range r.FraudProofs {
		if fp.ID == proofID {
			fp.Valid = valid
			fp.ResolvedAt = time.Now()

			if valid {
				// Revert the batch
				for _, batch := range r.Batches {
					if batch.ID == fp.BatchID {
						batch.Status = BatchReverted
						break
					}
				}
				r.emitEventLocked("batch_reverted", map[string]interface{}{
					"batch_id": fp.BatchID, "proof_id": proofID,
				})
			} else {
				for _, batch := range r.Batches {
					if batch.ID == fp.BatchID {
						batch.Status = BatchSubmitted
						break
					}
				}
			}
			return nil
		}
	}
	return fmt.Errorf("fraud proof %s not found", proofID)
}

// CreatePlasmaBlock creates a Plasma child chain block
func (r *Rollup) CreatePlasmaBlock(operator string) (*PlasmaBlock, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.Type != RollupTypePlasma {
		return nil, fmt.Errorf("plasma blocks only for plasma chains")
	}
	if len(r.PendingTxs) == 0 {
		return nil, fmt.Errorf("no pending transactions")
	}

	blockData := fmt.Sprintf("plasma_%d_%d", len(r.PlasmaBlocks), time.Now().UnixNano())
	blockHash := sha256.Sum256([]byte(blockData))

	block := &PlasmaBlock{
		BlockNumber:  int64(len(r.PlasmaBlocks)),
		Transactions: make([]*L2Transaction, len(r.PendingTxs)),
		MerkleRoot:   hex.EncodeToString(blockHash[:]),
		Operator:     operator,
		Timestamp:    time.Now(),
	}
	copy(block.Transactions, r.PendingTxs)

	r.PlasmaBlocks = append(r.PlasmaBlocks, block)
	r.PendingTxs = make([]*L2Transaction, 0)

	r.emitEventLocked("plasma_block", map[string]interface{}{
		"block_num": block.BlockNumber, "tx_count": len(block.Transactions),
	})
	return block, nil
}

// RequestExit requests an exit from Plasma child chain to main chain
func (r *Rollup) RequestExit(user string, amount float64) (*ExitRequest, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.L2State[user] < amount {
		return nil, fmt.Errorf("insufficient L2 balance for exit")
	}

	r.L2State[user] -= amount

	exitData := fmt.Sprintf("exit_%s_%.8f_%d", user, amount, time.Now().UnixNano())
	exitHash := sha256.Sum256([]byte(exitData))

	exit := &ExitRequest{
		ID:          hex.EncodeToString(exitHash[:])[:16],
		User:        user,
		Amount:      amount,
		BlockNumber: int64(len(r.PlasmaBlocks) - 1),
		Status:      "pending",
		CreatedAt:   time.Now(),
		FinalizeAt:  time.Now().Add(r.ChallengePeriod),
	}

	r.ExitRequests = append(r.ExitRequests, exit)

	r.emitEventLocked("exit_requested", map[string]interface{}{
		"exit_id": exit.ID, "user": user, "amount": amount,
	})
	return exit, nil
}

// FinalizeExit finalizes a pending exit
func (r *Rollup) FinalizeExit(exitID string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	for _, exit := range r.ExitRequests {
		if exit.ID == exitID {
			if exit.Status != "pending" {
				return fmt.Errorf("exit %s is not pending", exitID)
			}
			exit.Status = "finalized"
			r.emitEventLocked("exit_finalized", map[string]interface{}{
				"exit_id": exitID, "user": exit.User, "amount": exit.Amount,
			})
			return nil
		}
	}
	return fmt.Errorf("exit %s not found", exitID)
}

// GetL2Balance returns the L2 balance for an address
func (r *Rollup) GetL2Balance(address string) float64 {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.L2State[address]
}

// GetRollupStatistics returns rollup system statistics
func (r *Rollup) GetRollupStatistics() map[string]interface{} {
	r.mu.RLock()
	defer r.mu.RUnlock()

	totalL2Balance := 0.0
	for _, bal := range r.L2State {
		totalL2Balance += bal
	}

	batchesByStatus := make(map[string]int)
	for _, batch := range r.Batches {
		batchesByStatus[string(batch.Status)]++
	}

	totalL2Txs := int64(0)
	for _, batch := range r.Batches {
		totalL2Txs += int64(len(batch.Transactions))
	}
	totalL2Txs += int64(len(r.PendingTxs))

	return map[string]interface{}{
		"type":              r.Type,
		"total_batches":     len(r.Batches),
		"batches_by_status": batchesByStatus,
		"pending_txs":       len(r.PendingTxs),
		"total_l2_txs":      totalL2Txs,
		"total_l2_balance":  totalL2Balance,
		"fraud_proofs":      len(r.FraudProofs),
		"plasma_blocks":     len(r.PlasmaBlocks),
		"exit_requests":     len(r.ExitRequests),
		"state_root":        r.StateRoot[:16] + "...",
		"total_events":      len(r.Events),
	}
}

// emitEventLocked records a rollup event (caller must hold lock)
func (r *Rollup) emitEventLocked(eventType string, data map[string]interface{}) {
	r.Events = append(r.Events, &RollupEvent{
		Type:      eventType,
		Timestamp: time.Now(),
		Data:      data,
	})
}
