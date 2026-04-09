package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"sync"
	"time"
)

// ShardID represents a shard identifier
type ShardID int

// ShardTransaction represents a transaction assigned to a shard
type ShardTransaction struct {
	ID       string
	From     string
	To       string
	Amount   float64
	ShardID  ShardID
	CrossShard bool
}

// Shard represents an individual shard (mini-blockchain)
type Shard struct {
	ID          ShardID
	Validators  []string
	State       map[string]float64 // Address -> Balance within shard
	Blocks      []*ShardBlock
	PendingTxs  []*ShardTransaction
	TxCount     int64
	mu          sync.RWMutex
}

// ShardBlock represents a block within a shard
type ShardBlock struct {
	ShardID      ShardID
	BlockNumber  int64
	Transactions []*ShardTransaction
	StateRoot    string
	Timestamp    time.Time
	Validator    string
}

// CrossShardReceipt represents a receipt for cross-shard communication
type CrossShardReceipt struct {
	ID           string
	FromShard    ShardID
	ToShard      ShardID
	Transaction  *ShardTransaction
	Status       string // "pending", "confirmed", "failed"
	CreatedAt    time.Time
}

// BeaconChain represents the coordination chain for sharding
type BeaconChain struct {
	Shards              map[ShardID]*Shard
	NumShards           int
	ValidatorPool       []string
	CrossShardReceipts  []*CrossShardReceipt
	Epoch               int64
	ValidatorsPerShard  int
	Events              []*ShardEvent
	mu                  sync.RWMutex
}

// ShardEvent represents a sharding system event
type ShardEvent struct {
	Type      string
	Timestamp time.Time
	Data      map[string]interface{}
}

// NewBeaconChain creates a new beacon chain with sharding
func NewBeaconChain(numShards, validatorsPerShard int) *BeaconChain {
	bc := &BeaconChain{
		Shards:             make(map[ShardID]*Shard),
		NumShards:          numShards,
		ValidatorPool:      make([]string, 0),
		CrossShardReceipts: make([]*CrossShardReceipt, 0),
		Epoch:              0,
		ValidatorsPerShard: validatorsPerShard,
		Events:             make([]*ShardEvent, 0),
	}

	// Initialize shards
	for i := 0; i < numShards; i++ {
		bc.Shards[ShardID(i)] = &Shard{
			ID:         ShardID(i),
			Validators: make([]string, 0),
			State:      make(map[string]float64),
			Blocks:     make([]*ShardBlock, 0),
			PendingTxs: make([]*ShardTransaction, 0),
		}
	}

	bc.emitEventLocked("beacon_created", map[string]interface{}{
		"num_shards": numShards, "validators_per_shard": validatorsPerShard,
	})

	return bc
}

// AddValidator adds a validator to the pool
func (bc *BeaconChain) AddValidator(address string) {
	bc.mu.Lock()
	defer bc.mu.Unlock()

	bc.ValidatorPool = append(bc.ValidatorPool, address)
}

// AssignValidators assigns validators to shards based on epoch
func (bc *BeaconChain) AssignValidators() {
	bc.mu.Lock()
	defer bc.mu.Unlock()

	if len(bc.ValidatorPool) == 0 {
		return
	}

	// Clear existing assignments
	for _, shard := range bc.Shards {
		shard.Validators = make([]string, 0)
	}

	// Deterministic assignment based on epoch hash
	for i, validator := range bc.ValidatorPool {
		seedData := fmt.Sprintf("%s_%d_%d", validator, bc.Epoch, i)
		seedHash := sha256.Sum256([]byte(seedData))
		shardIdx := ShardID(int(seedHash[0]) % bc.NumShards)
		bc.Shards[shardIdx].Validators = append(bc.Shards[shardIdx].Validators, validator)
	}

	bc.emitEventLocked("validators_assigned", map[string]interface{}{
		"epoch": bc.Epoch, "total_validators": len(bc.ValidatorPool),
	})
}

// GetShardForAddress determines which shard an address belongs to
func (bc *BeaconChain) GetShardForAddress(address string) ShardID {
	hash := sha256.Sum256([]byte(address))
	return ShardID(int(hash[0]) % bc.NumShards)
}

// Deposit adds balance to an address in the appropriate shard
func (bc *BeaconChain) Deposit(address string, amount float64) {
	bc.mu.Lock()
	defer bc.mu.Unlock()

	shardID := bc.GetShardForAddress(address)
	shard := bc.Shards[shardID]

	shard.mu.Lock()
	shard.State[address] += amount
	shard.mu.Unlock()

	bc.emitEventLocked("deposit", map[string]interface{}{
		"address": address, "amount": amount, "shard": shardID,
	})
}

// SubmitTransaction submits a transaction to the appropriate shard
func (bc *BeaconChain) SubmitTransaction(from, to string, amount float64) (*ShardTransaction, error) {
	bc.mu.Lock()
	defer bc.mu.Unlock()

	fromShard := bc.GetShardForAddress(from)
	toShard := bc.GetShardForAddress(to)
	crossShard := fromShard != toShard

	// Check balance in source shard
	shard := bc.Shards[fromShard]
	shard.mu.Lock()
	if shard.State[from] < amount {
		shard.mu.Unlock()
		return nil, fmt.Errorf("insufficient balance in shard %d: have %.2f, need %.2f",
			fromShard, shard.State[from], amount)
	}
	shard.TxCount++
	shard.mu.Unlock()

	txData := fmt.Sprintf("stx_%s_%s_%.8f_%d", from, to, amount, time.Now().UnixNano())
	txHash := sha256.Sum256([]byte(txData))

	tx := &ShardTransaction{
		ID:         hex.EncodeToString(txHash[:])[:16],
		From:       from,
		To:         to,
		Amount:     amount,
		ShardID:    fromShard,
		CrossShard: crossShard,
	}

	// Apply to source shard
	shard.mu.Lock()
	shard.State[from] -= amount
	shard.PendingTxs = append(shard.PendingTxs, tx)
	shard.mu.Unlock()

	if crossShard {
		// Create cross-shard receipt
		receiptData := fmt.Sprintf("csr_%s_%d", tx.ID, time.Now().UnixNano())
		receiptHash := sha256.Sum256([]byte(receiptData))

		receipt := &CrossShardReceipt{
			ID:          hex.EncodeToString(receiptHash[:])[:16],
			FromShard:   fromShard,
			ToShard:     toShard,
			Transaction: tx,
			Status:      "pending",
			CreatedAt:   time.Now(),
		}
		bc.CrossShardReceipts = append(bc.CrossShardReceipts, receipt)

		// Apply to destination shard
		destShard := bc.Shards[toShard]
		destShard.mu.Lock()
		destShard.State[to] += amount
		destShard.mu.Unlock()

		receipt.Status = "confirmed"

		bc.emitEventLocked("cross_shard_tx", map[string]interface{}{
			"tx_id": tx.ID, "from_shard": fromShard, "to_shard": toShard,
			"amount": amount, "receipt": receipt.ID,
		})
	} else {
		// Same-shard transfer
		shard.mu.Lock()
		shard.State[to] += amount
		shard.mu.Unlock()

		bc.emitEventLocked("intra_shard_tx", map[string]interface{}{
			"tx_id": tx.ID, "shard": fromShard, "amount": amount,
		})
	}

	return tx, nil
}

// CreateShardBlock creates a block in a specific shard
func (bc *BeaconChain) CreateShardBlock(shardID ShardID, validator string) (*ShardBlock, error) {
	bc.mu.Lock()
	defer bc.mu.Unlock()

	shard, exists := bc.Shards[shardID]
	if !exists {
		return nil, fmt.Errorf("shard %d not found", shardID)
	}

	shard.mu.Lock()
	defer shard.mu.Unlock()

	if len(shard.PendingTxs) == 0 {
		return nil, fmt.Errorf("no pending transactions in shard %d", shardID)
	}

	stateData := fmt.Sprintf("shard_%d_block_%d_%d", shardID, len(shard.Blocks), time.Now().UnixNano())
	stateHash := sha256.Sum256([]byte(stateData))

	block := &ShardBlock{
		ShardID:      shardID,
		BlockNumber:  int64(len(shard.Blocks)),
		Transactions: make([]*ShardTransaction, len(shard.PendingTxs)),
		StateRoot:    hex.EncodeToString(stateHash[:])[:32],
		Timestamp:    time.Now(),
		Validator:    validator,
	}
	copy(block.Transactions, shard.PendingTxs)

	shard.Blocks = append(shard.Blocks, block)
	shard.PendingTxs = make([]*ShardTransaction, 0)

	bc.emitEventLocked("shard_block_created", map[string]interface{}{
		"shard": shardID, "block_num": block.BlockNumber,
		"tx_count": len(block.Transactions), "validator": validator,
	})

	return block, nil
}

// AdvanceEpoch advances to the next epoch and reassigns validators
func (bc *BeaconChain) AdvanceEpoch() {
	bc.mu.Lock()
	bc.Epoch++
	bc.mu.Unlock()

	bc.AssignValidators()
}

// GetShardBalance returns balance for an address
func (bc *BeaconChain) GetShardBalance(address string) float64 {
	shardID := bc.GetShardForAddress(address)
	shard := bc.Shards[shardID]
	shard.mu.RLock()
	defer shard.mu.RUnlock()
	return shard.State[address]
}

// GetShardingStatistics returns sharding system statistics
func (bc *BeaconChain) GetShardingStatistics() map[string]interface{} {
	bc.mu.RLock()
	defer bc.mu.RUnlock()

	shardStats := make(map[int]map[string]interface{})
	totalTxs := int64(0)
	totalBlocks := 0

	for id, shard := range bc.Shards {
		shard.mu.RLock()
		blockCount := len(shard.Blocks)
		txCount := shard.TxCount
		validatorCount := len(shard.Validators)
		accounts := len(shard.State)
		shard.mu.RUnlock()

		shardStats[int(id)] = map[string]interface{}{
			"blocks":     blockCount,
			"tx_count":   txCount,
			"validators": validatorCount,
			"accounts":   accounts,
		}
		totalTxs += txCount
		totalBlocks += blockCount
	}

	crossShardTxs := 0
	for _, receipt := range bc.CrossShardReceipts {
		if receipt.Status == "confirmed" {
			crossShardTxs++
		}
	}

	return map[string]interface{}{
		"num_shards":       bc.NumShards,
		"epoch":            bc.Epoch,
		"total_validators": len(bc.ValidatorPool),
		"total_txs":        totalTxs,
		"total_blocks":     totalBlocks,
		"cross_shard_txs":  crossShardTxs,
		"shard_stats":      shardStats,
		"total_events":     len(bc.Events),
	}
}

// emitEventLocked records a sharding event (caller must hold lock)
func (bc *BeaconChain) emitEventLocked(eventType string, data map[string]interface{}) {
	bc.Events = append(bc.Events, &ShardEvent{
		Type:      eventType,
		Timestamp: time.Now(),
		Data:      data,
	})
}
