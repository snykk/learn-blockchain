package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"sync"
	"time"
)

// AccountType represents the type of account
type AccountType string

const (
	AccountTypeEOA         AccountType = "eoa"          // Externally Owned Account
	AccountTypeSmartWallet AccountType = "smart_wallet"  // Smart Contract Wallet
	AccountTypeMultiSig    AccountType = "multi_sig"     // Multi-Signature Wallet
)

// RecoveryStatus represents the status of a recovery request
type RecoveryStatus string

const (
	RecoveryPending   RecoveryStatus = "pending"
	RecoveryApproved  RecoveryStatus = "approved"
	RecoveryExecuted  RecoveryStatus = "executed"
	RecoveryCancelled RecoveryStatus = "cancelled"
)

// SmartAccount represents a smart contract wallet with advanced features
type SmartAccount struct {
	Address       string
	Owner         string
	AccountType   AccountType
	Guardians     map[string]*Guardian
	Signers       map[string]bool
	RequiredSigs  int
	SpendingLimit float64
	SpentToday    float64
	LastResetDay  time.Time
	IsLocked      bool
	Nonce         int64
	CreatedAt     time.Time
	mu            sync.RWMutex
}

// Guardian represents a social recovery guardian
type Guardian struct {
	Address  string
	Name     string
	AddedAt  time.Time
	IsActive bool
}

// RecoveryRequest represents a social recovery request
type RecoveryRequest struct {
	ID           string
	AccountAddr  string
	NewOwner     string
	Approvals    map[string]bool
	RequiredSigs int
	Status       RecoveryStatus
	CreatedAt    time.Time
	ExpiresAt    time.Time
}

// MultiSigTransaction represents a pending multi-sig transaction
type MultiSigTransaction struct {
	ID         string
	From       string
	To         string
	Amount     float64
	Signatures map[string]bool
	Required   int
	Executed   bool
	CreatedAt  time.Time
}

// Paymaster represents a gas sponsor for gasless transactions
type Paymaster struct {
	Address string
	Balance float64
	Sponsor string
	Active  bool
}

// AccountEvent represents an account abstraction event
type AccountEvent struct {
	Type      string
	Timestamp time.Time
	Data      map[string]interface{}
}

// AccountManager manages smart accounts
type AccountManager struct {
	Accounts    map[string]*SmartAccount
	Recoveries  map[string]*RecoveryRequest
	MultiSigTxs map[string]*MultiSigTransaction
	Paymasters  map[string]*Paymaster
	Events      []*AccountEvent
	mu          sync.RWMutex
}

// NewAccountManager creates a new account manager
func NewAccountManager() *AccountManager {
	return &AccountManager{
		Accounts:    make(map[string]*SmartAccount),
		Recoveries:  make(map[string]*RecoveryRequest),
		MultiSigTxs: make(map[string]*MultiSigTransaction),
		Paymasters:  make(map[string]*Paymaster),
		Events:      make([]*AccountEvent, 0),
	}
}

// generateAccountAddress generates a smart account address
func generateAccountAddress(owner string, nonce int64) string {
	data := fmt.Sprintf("sa_%s_%d_%d", owner, nonce, time.Now().UnixNano())
	hash := sha256.Sum256([]byte(data))
	return "0xSA" + hex.EncodeToString(hash[:])[:36]
}

// CreateSmartAccount creates a new smart contract wallet
func (am *AccountManager) CreateSmartAccount(owner string, accountType AccountType, requiredSigs int, spendingLimit float64) (*SmartAccount, error) {
	am.mu.Lock()
	defer am.mu.Unlock()

	if owner == "" {
		return nil, fmt.Errorf("owner address cannot be empty")
	}

	address := generateAccountAddress(owner, int64(len(am.Accounts)))

	if requiredSigs < 1 {
		requiredSigs = 1
	}

	account := &SmartAccount{
		Address:       address,
		Owner:         owner,
		AccountType:   accountType,
		Guardians:     make(map[string]*Guardian),
		Signers:       map[string]bool{owner: true},
		RequiredSigs:  requiredSigs,
		SpendingLimit: spendingLimit,
		SpentToday:    0,
		LastResetDay:  time.Now(),
		IsLocked:      false,
		Nonce:         0,
		CreatedAt:     time.Now(),
	}

	am.Accounts[address] = account

	am.emitEventLocked("account_created", map[string]interface{}{
		"address":        address,
		"owner":          owner,
		"type":           accountType,
		"required_sigs":  requiredSigs,
		"spending_limit": spendingLimit,
	})

	return account, nil
}

// AddGuardian adds a social recovery guardian to an account
func (am *AccountManager) AddGuardian(accountAddr, guardianAddr, guardianName, caller string) error {
	am.mu.Lock()
	defer am.mu.Unlock()

	account, exists := am.Accounts[accountAddr]
	if !exists {
		return fmt.Errorf("account %s not found", truncateAddress(accountAddr))
	}
	if caller != account.Owner {
		return fmt.Errorf("only owner can add guardians")
	}
	if _, exists := account.Guardians[guardianAddr]; exists {
		return fmt.Errorf("guardian %s already exists", truncateAddress(guardianAddr))
	}

	account.Guardians[guardianAddr] = &Guardian{
		Address:  guardianAddr,
		Name:     guardianName,
		AddedAt:  time.Now(),
		IsActive: true,
	}

	am.emitEventLocked("guardian_added", map[string]interface{}{
		"account": accountAddr, "guardian": guardianAddr, "name": guardianName,
	})
	return nil
}

// RemoveGuardian removes a guardian from an account
func (am *AccountManager) RemoveGuardian(accountAddr, guardianAddr, caller string) error {
	am.mu.Lock()
	defer am.mu.Unlock()

	account, exists := am.Accounts[accountAddr]
	if !exists {
		return fmt.Errorf("account %s not found", truncateAddress(accountAddr))
	}
	if caller != account.Owner {
		return fmt.Errorf("only owner can remove guardians")
	}

	guardian, exists := account.Guardians[guardianAddr]
	if !exists {
		return fmt.Errorf("guardian %s not found", truncateAddress(guardianAddr))
	}
	guardian.IsActive = false
	return nil
}

// AddSigner adds a signer to a multi-sig account
func (am *AccountManager) AddSigner(accountAddr, signerAddr, caller string) error {
	am.mu.Lock()
	defer am.mu.Unlock()

	account, exists := am.Accounts[accountAddr]
	if !exists {
		return fmt.Errorf("account %s not found", truncateAddress(accountAddr))
	}
	if caller != account.Owner {
		return fmt.Errorf("only owner can add signers")
	}

	account.Signers[signerAddr] = true
	am.emitEventLocked("signer_added", map[string]interface{}{
		"account": accountAddr, "signer": signerAddr,
	})
	return nil
}

// InitiateRecovery starts a social recovery process
func (am *AccountManager) InitiateRecovery(accountAddr, newOwner, initiator string) (*RecoveryRequest, error) {
	am.mu.Lock()
	defer am.mu.Unlock()

	account, exists := am.Accounts[accountAddr]
	if !exists {
		return nil, fmt.Errorf("account %s not found", truncateAddress(accountAddr))
	}

	guardian, isGuardian := account.Guardians[initiator]
	if !isGuardian || !guardian.IsActive {
		return nil, fmt.Errorf("initiator %s is not an active guardian", truncateAddress(initiator))
	}

	activeGuardians := 0
	for _, g := range account.Guardians {
		if g.IsActive {
			activeGuardians++
		}
	}
	requiredSigs := (activeGuardians / 2) + 1

	idData := fmt.Sprintf("recovery_%s_%s_%d", accountAddr, newOwner, time.Now().UnixNano())
	idHash := sha256.Sum256([]byte(idData))
	recoveryID := hex.EncodeToString(idHash[:])[:16]

	recovery := &RecoveryRequest{
		ID:           recoveryID,
		AccountAddr:  accountAddr,
		NewOwner:     newOwner,
		Approvals:    map[string]bool{initiator: true},
		RequiredSigs: requiredSigs,
		Status:       RecoveryPending,
		CreatedAt:    time.Now(),
		ExpiresAt:    time.Now().Add(24 * time.Hour),
	}

	am.Recoveries[recoveryID] = recovery
	am.emitEventLocked("recovery_initiated", map[string]interface{}{
		"recovery_id": recoveryID, "account": accountAddr,
		"new_owner": newOwner, "required_sigs": requiredSigs,
	})
	return recovery, nil
}

// ApproveRecovery approves a recovery request as a guardian
func (am *AccountManager) ApproveRecovery(recoveryID, guardianAddr string) error {
	am.mu.Lock()
	defer am.mu.Unlock()

	recovery, exists := am.Recoveries[recoveryID]
	if !exists {
		return fmt.Errorf("recovery request %s not found", recoveryID)
	}
	if recovery.Status != RecoveryPending {
		return fmt.Errorf("recovery is not pending (status: %s)", recovery.Status)
	}

	account := am.Accounts[recovery.AccountAddr]
	guardian, isGuardian := account.Guardians[guardianAddr]
	if !isGuardian || !guardian.IsActive {
		return fmt.Errorf("approver %s is not an active guardian", truncateAddress(guardianAddr))
	}

	recovery.Approvals[guardianAddr] = true
	if len(recovery.Approvals) >= recovery.RequiredSigs {
		recovery.Status = RecoveryApproved
	}

	am.emitEventLocked("recovery_approved", map[string]interface{}{
		"recovery_id": recoveryID, "guardian": guardianAddr,
		"approvals": len(recovery.Approvals), "required": recovery.RequiredSigs,
	})
	return nil
}

// ExecuteRecovery executes an approved recovery
func (am *AccountManager) ExecuteRecovery(recoveryID string) (string, error) {
	am.mu.Lock()
	defer am.mu.Unlock()

	recovery, exists := am.Recoveries[recoveryID]
	if !exists {
		return "", fmt.Errorf("recovery request %s not found", recoveryID)
	}
	if recovery.Status != RecoveryApproved {
		return "", fmt.Errorf("recovery is not approved (status: %s)", recovery.Status)
	}

	account := am.Accounts[recovery.AccountAddr]
	oldOwner := account.Owner
	account.Owner = recovery.NewOwner
	account.Signers[recovery.NewOwner] = true
	recovery.Status = RecoveryExecuted

	am.emitEventLocked("recovery_executed", map[string]interface{}{
		"recovery_id": recoveryID, "old_owner": oldOwner, "new_owner": recovery.NewOwner,
	})

	return fmt.Sprintf("Ownership transferred from %s to %s",
		truncateAddress(oldOwner), truncateAddress(recovery.NewOwner)), nil
}

// CreateMultiSigTx creates a multi-sig transaction
func (am *AccountManager) CreateMultiSigTx(accountAddr, to string, amount float64, initiator string) (*MultiSigTransaction, error) {
	am.mu.Lock()
	defer am.mu.Unlock()

	account, exists := am.Accounts[accountAddr]
	if !exists {
		return nil, fmt.Errorf("account %s not found", truncateAddress(accountAddr))
	}
	if !account.Signers[initiator] {
		return nil, fmt.Errorf("initiator %s is not a signer", truncateAddress(initiator))
	}
	if account.IsLocked {
		return nil, fmt.Errorf("account is locked")
	}

	account.resetDailySpending()
	if account.SpendingLimit > 0 && account.SpentToday+amount > account.SpendingLimit {
		return nil, fmt.Errorf("exceeds daily spending limit: limit=%.2f, spent=%.2f, requested=%.2f",
			account.SpendingLimit, account.SpentToday, amount)
	}

	idData := fmt.Sprintf("mstx_%s_%s_%.8f_%d", accountAddr, to, amount, time.Now().UnixNano())
	idHash := sha256.Sum256([]byte(idData))
	txID := hex.EncodeToString(idHash[:])[:16]

	msTx := &MultiSigTransaction{
		ID:         txID,
		From:       accountAddr,
		To:         to,
		Amount:     amount,
		Signatures: map[string]bool{initiator: true},
		Required:   account.RequiredSigs,
		Executed:   false,
		CreatedAt:  time.Now(),
	}

	am.MultiSigTxs[txID] = msTx
	am.emitEventLocked("multisig_tx_created", map[string]interface{}{
		"tx_id": txID, "from": accountAddr, "to": to, "amount": amount,
	})
	return msTx, nil
}

// SignMultiSigTx signs a multi-sig transaction
func (am *AccountManager) SignMultiSigTx(txID, signerAddr string) error {
	am.mu.Lock()
	defer am.mu.Unlock()

	msTx, exists := am.MultiSigTxs[txID]
	if !exists {
		return fmt.Errorf("transaction %s not found", txID)
	}
	if msTx.Executed {
		return fmt.Errorf("transaction already executed")
	}

	account := am.Accounts[msTx.From]
	if !account.Signers[signerAddr] {
		return fmt.Errorf("signer %s is not authorized", truncateAddress(signerAddr))
	}

	msTx.Signatures[signerAddr] = true
	am.emitEventLocked("multisig_tx_signed", map[string]interface{}{
		"tx_id": txID, "signer": signerAddr,
		"signatures": len(msTx.Signatures), "required": msTx.Required,
	})
	return nil
}

// ExecuteMultiSigTx executes a multi-sig transaction if enough signatures
func (am *AccountManager) ExecuteMultiSigTx(txID string) (string, error) {
	am.mu.Lock()
	defer am.mu.Unlock()

	msTx, exists := am.MultiSigTxs[txID]
	if !exists {
		return "", fmt.Errorf("transaction %s not found", txID)
	}
	if msTx.Executed {
		return "", fmt.Errorf("transaction already executed")
	}
	if len(msTx.Signatures) < msTx.Required {
		return "", fmt.Errorf("not enough signatures: have %d, need %d", len(msTx.Signatures), msTx.Required)
	}

	if account, exists := am.Accounts[msTx.From]; exists {
		account.resetDailySpending()
		account.SpentToday += msTx.Amount
		account.Nonce++
	}

	msTx.Executed = true
	am.emitEventLocked("multisig_tx_executed", map[string]interface{}{
		"tx_id": txID, "from": msTx.From, "to": msTx.To, "amount": msTx.Amount,
	})

	return fmt.Sprintf("Multi-sig tx executed: %.2f from %s to %s (%d/%d signatures)",
		msTx.Amount, truncateAddress(msTx.From), truncateAddress(msTx.To),
		len(msTx.Signatures), msTx.Required), nil
}

// RegisterPaymaster registers a gas sponsor
func (am *AccountManager) RegisterPaymaster(address, sponsor string, balance float64) (*Paymaster, error) {
	am.mu.Lock()
	defer am.mu.Unlock()

	if _, exists := am.Paymasters[address]; exists {
		return nil, fmt.Errorf("paymaster %s already exists", truncateAddress(address))
	}

	paymaster := &Paymaster{Address: address, Balance: balance, Sponsor: sponsor, Active: true}
	am.Paymasters[address] = paymaster

	am.emitEventLocked("paymaster_registered", map[string]interface{}{
		"address": address, "sponsor": sponsor, "balance": balance,
	})
	return paymaster, nil
}

// SponsorTransaction sponsors a transaction's gas fee
func (am *AccountManager) SponsorTransaction(paymasterAddr string, fee float64) (string, error) {
	am.mu.Lock()
	defer am.mu.Unlock()

	paymaster, exists := am.Paymasters[paymasterAddr]
	if !exists {
		return "", fmt.Errorf("paymaster %s not found", truncateAddress(paymasterAddr))
	}
	if !paymaster.Active {
		return "", fmt.Errorf("paymaster is inactive")
	}
	if paymaster.Balance < fee {
		return "", fmt.Errorf("paymaster has insufficient balance: %.2f < %.2f", paymaster.Balance, fee)
	}

	paymaster.Balance -= fee
	am.emitEventLocked("transaction_sponsored", map[string]interface{}{
		"paymaster": paymasterAddr, "fee": fee, "remaining_balance": paymaster.Balance,
	})

	return fmt.Sprintf("Transaction sponsored by paymaster (fee: %.2f, remaining: %.2f)",
		fee, paymaster.Balance), nil
}

// LockAccount locks a smart account
func (am *AccountManager) LockAccount(accountAddr, caller string) error {
	am.mu.Lock()
	defer am.mu.Unlock()

	account, exists := am.Accounts[accountAddr]
	if !exists {
		return fmt.Errorf("account %s not found", truncateAddress(accountAddr))
	}
	if caller != account.Owner {
		return fmt.Errorf("only owner can lock account")
	}
	account.IsLocked = true
	return nil
}

// UnlockAccount unlocks a smart account
func (am *AccountManager) UnlockAccount(accountAddr, caller string) error {
	am.mu.Lock()
	defer am.mu.Unlock()

	account, exists := am.Accounts[accountAddr]
	if !exists {
		return fmt.Errorf("account %s not found", truncateAddress(accountAddr))
	}
	if caller != account.Owner {
		return fmt.Errorf("only owner can unlock account")
	}
	account.IsLocked = false
	return nil
}

// GetAccountStatistics returns statistics for the account manager
func (am *AccountManager) GetAccountStatistics() map[string]interface{} {
	am.mu.RLock()
	defer am.mu.RUnlock()

	accountsByType := make(map[string]int)
	for _, acc := range am.Accounts {
		accountsByType[string(acc.AccountType)]++
	}

	pendingRecoveries := 0
	for _, r := range am.Recoveries {
		if r.Status == RecoveryPending || r.Status == RecoveryApproved {
			pendingRecoveries++
		}
	}

	pendingMultiSig := 0
	for _, tx := range am.MultiSigTxs {
		if !tx.Executed {
			pendingMultiSig++
		}
	}

	return map[string]interface{}{
		"total_accounts":     len(am.Accounts),
		"accounts_by_type":   accountsByType,
		"total_recoveries":   len(am.Recoveries),
		"pending_recoveries": pendingRecoveries,
		"total_multisig_txs": len(am.MultiSigTxs),
		"pending_multisig":   pendingMultiSig,
		"total_paymasters":   len(am.Paymasters),
		"total_events":       len(am.Events),
	}
}

// resetDailySpending resets spending if a new day has started
func (sa *SmartAccount) resetDailySpending() {
	now := time.Now()
	if now.Day() != sa.LastResetDay.Day() || now.Month() != sa.LastResetDay.Month() {
		sa.SpentToday = 0
		sa.LastResetDay = now
	}
}

// emitEventLocked records an event (caller must already hold the lock)
func (am *AccountManager) emitEventLocked(eventType string, data map[string]interface{}) {
	am.Events = append(am.Events, &AccountEvent{
		Type:      eventType,
		Timestamp: time.Now(),
		Data:      data,
	})
}
