package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"sort"
	"sync"
	"time"
)

// ProposalType represents the type of DAO proposal
type ProposalType string

const (
	ProposalTransfer        ProposalType = "transfer"
	ProposalParameterChange ProposalType = "parameter_change"
	ProposalMemberAdd       ProposalType = "member_add"
	ProposalMemberRemove    ProposalType = "member_remove"
	ProposalProtocolUpgrade ProposalType = "protocol_upgrade"
)

// ProposalStatus represents the status of a proposal
type ProposalStatus string

const (
	ProposalStatusPending  ProposalStatus = "pending"
	ProposalStatusActive   ProposalStatus = "active"
	ProposalStatusPassed   ProposalStatus = "passed"
	ProposalStatusRejected ProposalStatus = "rejected"
	ProposalStatusExecuted ProposalStatus = "executed"
	ProposalStatusExpired  ProposalStatus = "expired"
)

// VoteType represents a vote direction
type VoteType string

const (
	VoteFor     VoteType = "for"
	VoteAgainst VoteType = "against"
)

// DAOConfig holds governance parameters
type DAOConfig struct {
	VotingPeriod     int64   // Number of blocks for voting period
	QuorumPercentage float64 // Percentage of total voting power needed (0.0-1.0)
	ExecutionDelay   int64   // Blocks to wait after proposal passes before execution
	MinProposalStake float64 // Minimum voting power to create a proposal
}

// DAOMember represents a member of the DAO
type DAOMember struct {
	Address     string
	VotingPower float64
	JoinedAt    time.Time
	IsActive    bool
}

// Proposal represents a governance proposal
type Proposal struct {
	ID            string
	Title         string
	Description   string
	Proposer      string
	ProposalType  ProposalType
	VotesFor      float64
	VotesAgainst  float64
	Voters        map[string]VoteType
	Status        ProposalStatus
	CreatedAt     int64             // Block index when created
	VotingEndsAt  int64             // Block index when voting ends
	ExecuteAfter  int64             // Block index after which it can be executed
	ExecutionData map[string]string // Data needed for execution
}

// DAOEvent represents an event in the DAO
type DAOEvent struct {
	Type      string
	Timestamp time.Time
	Data      map[string]interface{}
}

// DAO represents a Decentralized Autonomous Organization
type DAO struct {
	Name      string
	Members   map[string]*DAOMember
	Proposals map[string]*Proposal
	Treasury  float64
	Config    *DAOConfig
	Events    []*DAOEvent
	mu        sync.RWMutex
}

// NewDAO creates a new DAO with the given name and configuration
func NewDAO(name string, config *DAOConfig) *DAO {
	if config == nil {
		config = &DAOConfig{
			VotingPeriod:     10,
			QuorumPercentage: 0.5,
			ExecutionDelay:   3,
			MinProposalStake: 1.0,
		}
	}

	dao := &DAO{
		Name:      name,
		Members:   make(map[string]*DAOMember),
		Proposals: make(map[string]*Proposal),
		Treasury:  0,
		Config:    config,
		Events:    make([]*DAOEvent, 0),
	}

	dao.emitEvent("dao_created", map[string]interface{}{
		"name":   name,
		"config": config,
	})

	return dao
}

// DefaultDAOConfig returns a sensible default DAO configuration
func DefaultDAOConfig() *DAOConfig {
	return &DAOConfig{
		VotingPeriod:     10,
		QuorumPercentage: 0.5,
		ExecutionDelay:   3,
		MinProposalStake: 1.0,
	}
}

// AddMember adds a new member to the DAO
func (dao *DAO) AddMember(address string, votingPower float64) error {
	dao.mu.Lock()
	defer dao.mu.Unlock()

	if address == "" {
		return fmt.Errorf("member address cannot be empty")
	}
	if votingPower <= 0 {
		return fmt.Errorf("voting power must be greater than zero")
	}
	if _, exists := dao.Members[address]; exists {
		return fmt.Errorf("member %s already exists", truncateAddress(address))
	}

	dao.Members[address] = &DAOMember{
		Address:     address,
		VotingPower: votingPower,
		JoinedAt:    time.Now(),
		IsActive:    true,
	}

	dao.emitEvent("member_added", map[string]interface{}{
		"address":      address,
		"voting_power": votingPower,
	})

	return nil
}

// RemoveMember removes a member from the DAO
func (dao *DAO) RemoveMember(address string) error {
	dao.mu.Lock()
	defer dao.mu.Unlock()

	member, exists := dao.Members[address]
	if !exists {
		return fmt.Errorf("member %s not found", truncateAddress(address))
	}

	member.IsActive = false

	dao.emitEvent("member_removed", map[string]interface{}{
		"address": address,
	})

	return nil
}

// GetMember returns a member by address
func (dao *DAO) GetMember(address string) (*DAOMember, error) {
	dao.mu.RLock()
	defer dao.mu.RUnlock()

	member, exists := dao.Members[address]
	if !exists {
		return nil, fmt.Errorf("member %s not found", truncateAddress(address))
	}
	return member, nil
}

// GetTotalVotingPower returns the total voting power of all active members
func (dao *DAO) GetTotalVotingPower() float64 {
	dao.mu.RLock()
	defer dao.mu.RUnlock()

	total := 0.0
	for _, member := range dao.Members {
		if member.IsActive {
			total += member.VotingPower
		}
	}
	return total
}

// DepositToTreasury adds funds to the DAO treasury
func (dao *DAO) DepositToTreasury(amount float64, depositor string) error {
	if amount <= 0 {
		return fmt.Errorf("deposit amount must be greater than zero")
	}

	dao.mu.Lock()
	dao.Treasury += amount
	dao.mu.Unlock()

	dao.emitEvent("treasury_deposit", map[string]interface{}{
		"amount":    amount,
		"depositor": depositor,
		"balance":   dao.Treasury,
	})

	return nil
}

// GetTreasury returns the current treasury balance
func (dao *DAO) GetTreasury() float64 {
	dao.mu.RLock()
	defer dao.mu.RUnlock()
	return dao.Treasury
}

// generateProposalID generates a unique proposal ID
func generateProposalID(proposer, title string) string {
	data := fmt.Sprintf("%s%s%d", proposer, title, time.Now().UnixNano())
	hash := sha256.Sum256([]byte(data))
	return hex.EncodeToString(hash[:])[:16]
}

// CreateProposal creates a new governance proposal
func (dao *DAO) CreateProposal(proposer, title, description string, proposalType ProposalType, executionData map[string]string, currentBlock int64) (*Proposal, error) {
	dao.mu.Lock()
	defer dao.mu.Unlock()

	// Validate proposer is an active member
	member, exists := dao.Members[proposer]
	if !exists || !member.IsActive {
		return nil, fmt.Errorf("proposer %s is not an active DAO member", truncateAddress(proposer))
	}

	// Check minimum stake requirement
	if member.VotingPower < dao.Config.MinProposalStake {
		return nil, fmt.Errorf("insufficient voting power: need %.2f, have %.2f", dao.Config.MinProposalStake, member.VotingPower)
	}

	// Validate proposal type specific data
	if err := validateProposalData(proposalType, executionData); err != nil {
		return nil, err
	}

	proposalID := generateProposalID(proposer, title)

	proposal := &Proposal{
		ID:            proposalID,
		Title:         title,
		Description:   description,
		Proposer:      proposer,
		ProposalType:  proposalType,
		VotesFor:      0,
		VotesAgainst:  0,
		Voters:        make(map[string]VoteType),
		Status:        ProposalStatusActive,
		CreatedAt:     currentBlock,
		VotingEndsAt:  currentBlock + dao.Config.VotingPeriod,
		ExecuteAfter:  currentBlock + dao.Config.VotingPeriod + dao.Config.ExecutionDelay,
		ExecutionData: executionData,
	}

	dao.Proposals[proposalID] = proposal

	dao.emitEventLocked("proposal_created", map[string]interface{}{
		"proposal_id": proposalID,
		"title":       title,
		"proposer":    proposer,
		"type":        proposalType,
	})

	return proposal, nil
}

// validateProposalData validates execution data for a proposal type
func validateProposalData(proposalType ProposalType, data map[string]string) error {
	switch proposalType {
	case ProposalTransfer:
		if data["recipient"] == "" {
			return fmt.Errorf("transfer proposal requires 'recipient' in execution data")
		}
		if data["amount"] == "" {
			return fmt.Errorf("transfer proposal requires 'amount' in execution data")
		}
	case ProposalParameterChange:
		if data["parameter"] == "" {
			return fmt.Errorf("parameter change proposal requires 'parameter' in execution data")
		}
		if data["value"] == "" {
			return fmt.Errorf("parameter change proposal requires 'value' in execution data")
		}
	case ProposalMemberAdd:
		if data["address"] == "" {
			return fmt.Errorf("member add proposal requires 'address' in execution data")
		}
		if data["voting_power"] == "" {
			return fmt.Errorf("member add proposal requires 'voting_power' in execution data")
		}
	case ProposalMemberRemove:
		if data["address"] == "" {
			return fmt.Errorf("member remove proposal requires 'address' in execution data")
		}
	case ProposalProtocolUpgrade:
		if data["description"] == "" {
			return fmt.Errorf("protocol upgrade proposal requires 'description' in execution data")
		}
	}
	return nil
}

// Vote casts a vote on a proposal
func (dao *DAO) Vote(voterAddress string, proposalID string, vote VoteType, currentBlock int64) error {
	dao.mu.Lock()
	defer dao.mu.Unlock()

	// Validate voter is an active member
	member, exists := dao.Members[voterAddress]
	if !exists || !member.IsActive {
		return fmt.Errorf("voter %s is not an active DAO member", truncateAddress(voterAddress))
	}

	// Get proposal
	proposal, exists := dao.Proposals[proposalID]
	if !exists {
		return fmt.Errorf("proposal %s not found", proposalID)
	}

	// Check proposal is still active
	if proposal.Status != ProposalStatusActive {
		return fmt.Errorf("proposal is not active (status: %s)", proposal.Status)
	}

	// Check voting period
	if currentBlock > proposal.VotingEndsAt {
		return fmt.Errorf("voting period has ended (ended at block %d, current block %d)", proposal.VotingEndsAt, currentBlock)
	}

	// Check if already voted
	if _, voted := proposal.Voters[voterAddress]; voted {
		return fmt.Errorf("member %s has already voted on this proposal", truncateAddress(voterAddress))
	}

	// Cast vote
	proposal.Voters[voterAddress] = vote
	if vote == VoteFor {
		proposal.VotesFor += member.VotingPower
	} else {
		proposal.VotesAgainst += member.VotingPower
	}

	dao.emitEventLocked("vote_cast", map[string]interface{}{
		"proposal_id": proposalID,
		"voter":       voterAddress,
		"vote":        vote,
		"power":       member.VotingPower,
	})

	return nil
}

// TallyVotes tallies the votes for a proposal and updates its status
func (dao *DAO) TallyVotes(proposalID string, currentBlock int64) (*Proposal, error) {
	dao.mu.Lock()
	defer dao.mu.Unlock()

	proposal, exists := dao.Proposals[proposalID]
	if !exists {
		return nil, fmt.Errorf("proposal %s not found", proposalID)
	}

	if proposal.Status != ProposalStatusActive {
		return proposal, nil
	}

	// Check if voting period has ended
	if currentBlock < proposal.VotingEndsAt {
		return nil, fmt.Errorf("voting period has not ended yet (ends at block %d, current block %d)", proposal.VotingEndsAt, currentBlock)
	}

	// Calculate total voting power
	totalVotingPower := 0.0
	for _, member := range dao.Members {
		if member.IsActive {
			totalVotingPower += member.VotingPower
		}
	}

	// Check quorum
	totalVotes := proposal.VotesFor + proposal.VotesAgainst
	quorumNeeded := totalVotingPower * dao.Config.QuorumPercentage
	if totalVotes < quorumNeeded {
		proposal.Status = ProposalStatusExpired
		dao.emitEventLocked("proposal_expired", map[string]interface{}{
			"proposal_id":  proposalID,
			"total_votes":  totalVotes,
			"quorum_needed": quorumNeeded,
		})
		return proposal, nil
	}

	// Determine result
	if proposal.VotesFor > proposal.VotesAgainst {
		proposal.Status = ProposalStatusPassed
		dao.emitEventLocked("proposal_passed", map[string]interface{}{
			"proposal_id": proposalID,
			"votes_for":   proposal.VotesFor,
			"votes_against": proposal.VotesAgainst,
		})
	} else {
		proposal.Status = ProposalStatusRejected
		dao.emitEventLocked("proposal_rejected", map[string]interface{}{
			"proposal_id": proposalID,
			"votes_for":   proposal.VotesFor,
			"votes_against": proposal.VotesAgainst,
		})
	}

	return proposal, nil
}

// ExecuteProposal executes a passed proposal
func (dao *DAO) ExecuteProposal(proposalID string, currentBlock int64) (string, error) {
	dao.mu.Lock()
	defer dao.mu.Unlock()

	proposal, exists := dao.Proposals[proposalID]
	if !exists {
		return "", fmt.Errorf("proposal %s not found", proposalID)
	}

	if proposal.Status != ProposalStatusPassed {
		return "", fmt.Errorf("proposal has not passed (status: %s)", proposal.Status)
	}

	// Check execution delay
	if currentBlock < proposal.ExecuteAfter {
		return "", fmt.Errorf("execution delay not met (can execute after block %d, current block %d)", proposal.ExecuteAfter, currentBlock)
	}

	// Execute based on proposal type
	result, err := dao.executeProposalAction(proposal)
	if err != nil {
		return "", fmt.Errorf("proposal execution failed: %v", err)
	}

	proposal.Status = ProposalStatusExecuted

	dao.emitEventLocked("proposal_executed", map[string]interface{}{
		"proposal_id": proposalID,
		"type":        proposal.ProposalType,
		"result":      result,
	})

	return result, nil
}

// executeProposalAction performs the actual proposal execution
func (dao *DAO) executeProposalAction(proposal *Proposal) (string, error) {
	switch proposal.ProposalType {
	case ProposalTransfer:
		return dao.executeTransferProposal(proposal)
	case ProposalParameterChange:
		return dao.executeParameterChangeProposal(proposal)
	case ProposalMemberAdd:
		return dao.executeMemberAddProposal(proposal)
	case ProposalMemberRemove:
		return dao.executeMemberRemoveProposal(proposal)
	case ProposalProtocolUpgrade:
		return dao.executeProtocolUpgradeProposal(proposal)
	default:
		return "", fmt.Errorf("unknown proposal type: %s", proposal.ProposalType)
	}
}

// executeTransferProposal executes a treasury transfer proposal
func (dao *DAO) executeTransferProposal(proposal *Proposal) (string, error) {
	amount, err := parseAmount(proposal.ExecutionData["amount"])
	if err != nil {
		return "", err
	}

	recipient := proposal.ExecutionData["recipient"]
	if dao.Treasury < amount {
		return "", fmt.Errorf("insufficient treasury balance: have %.2f, need %.2f", dao.Treasury, amount)
	}

	dao.Treasury -= amount

	return fmt.Sprintf("Transferred %.2f from treasury to %s (remaining: %.2f)",
		amount, truncateAddress(recipient), dao.Treasury), nil
}

// executeParameterChangeProposal executes a governance parameter change
func (dao *DAO) executeParameterChangeProposal(proposal *Proposal) (string, error) {
	parameter := proposal.ExecutionData["parameter"]
	value := proposal.ExecutionData["value"]

	switch parameter {
	case "voting_period":
		period, err := parseAmount(value)
		if err != nil {
			return "", err
		}
		dao.Config.VotingPeriod = int64(period)
		return fmt.Sprintf("Voting period changed to %d blocks", int64(period)), nil
	case "quorum_percentage":
		quorum, err := parseAmount(value)
		if err != nil {
			return "", err
		}
		if quorum < 0 || quorum > 1 {
			return "", fmt.Errorf("quorum percentage must be between 0 and 1")
		}
		dao.Config.QuorumPercentage = quorum
		return fmt.Sprintf("Quorum percentage changed to %.2f", quorum), nil
	case "execution_delay":
		delay, err := parseAmount(value)
		if err != nil {
			return "", err
		}
		dao.Config.ExecutionDelay = int64(delay)
		return fmt.Sprintf("Execution delay changed to %d blocks", int64(delay)), nil
	case "min_proposal_stake":
		stake, err := parseAmount(value)
		if err != nil {
			return "", err
		}
		dao.Config.MinProposalStake = stake
		return fmt.Sprintf("Minimum proposal stake changed to %.2f", stake), nil
	default:
		return "", fmt.Errorf("unknown parameter: %s", parameter)
	}
}

// executeMemberAddProposal executes a member addition proposal
func (dao *DAO) executeMemberAddProposal(proposal *Proposal) (string, error) {
	address := proposal.ExecutionData["address"]
	votingPower, err := parseAmount(proposal.ExecutionData["voting_power"])
	if err != nil {
		return "", err
	}

	if _, exists := dao.Members[address]; exists {
		// Reactivate existing member
		dao.Members[address].IsActive = true
		dao.Members[address].VotingPower = votingPower
		return fmt.Sprintf("Member %s reactivated with voting power %.2f",
			truncateAddress(address), votingPower), nil
	}

	dao.Members[address] = &DAOMember{
		Address:     address,
		VotingPower: votingPower,
		JoinedAt:    time.Now(),
		IsActive:    true,
	}

	return fmt.Sprintf("Member %s added with voting power %.2f",
		truncateAddress(address), votingPower), nil
}

// executeMemberRemoveProposal executes a member removal proposal
func (dao *DAO) executeMemberRemoveProposal(proposal *Proposal) (string, error) {
	address := proposal.ExecutionData["address"]
	member, exists := dao.Members[address]
	if !exists {
		return "", fmt.Errorf("member %s not found", truncateAddress(address))
	}

	member.IsActive = false
	return fmt.Sprintf("Member %s removed from DAO", truncateAddress(address)), nil
}

// executeProtocolUpgradeProposal executes a protocol upgrade proposal
func (dao *DAO) executeProtocolUpgradeProposal(proposal *Proposal) (string, error) {
	description := proposal.ExecutionData["description"]
	return fmt.Sprintf("Protocol upgrade approved: %s", description), nil
}

// GetProposal returns a proposal by ID
func (dao *DAO) GetProposal(proposalID string) (*Proposal, error) {
	dao.mu.RLock()
	defer dao.mu.RUnlock()

	proposal, exists := dao.Proposals[proposalID]
	if !exists {
		return nil, fmt.Errorf("proposal %s not found", proposalID)
	}
	return proposal, nil
}

// GetAllProposals returns all proposals sorted by creation block
func (dao *DAO) GetAllProposals() []*Proposal {
	dao.mu.RLock()
	defer dao.mu.RUnlock()

	proposals := make([]*Proposal, 0, len(dao.Proposals))
	for _, p := range dao.Proposals {
		proposals = append(proposals, p)
	}

	sort.Slice(proposals, func(i, j int) bool {
		return proposals[i].CreatedAt < proposals[j].CreatedAt
	})

	return proposals
}

// GetProposalsByStatus returns proposals filtered by status
func (dao *DAO) GetProposalsByStatus(status ProposalStatus) []*Proposal {
	dao.mu.RLock()
	defer dao.mu.RUnlock()

	proposals := make([]*Proposal, 0)
	for _, p := range dao.Proposals {
		if p.Status == status {
			proposals = append(proposals, p)
		}
	}

	return proposals
}

// GetActiveMembers returns all active members
func (dao *DAO) GetActiveMembers() []*DAOMember {
	dao.mu.RLock()
	defer dao.mu.RUnlock()

	members := make([]*DAOMember, 0)
	for _, m := range dao.Members {
		if m.IsActive {
			members = append(members, m)
		}
	}

	sort.Slice(members, func(i, j int) bool {
		return members[i].VotingPower > members[j].VotingPower
	})

	return members
}

// GetDAOStatistics returns statistics about the DAO
func (dao *DAO) GetDAOStatistics() map[string]interface{} {
	dao.mu.RLock()
	defer dao.mu.RUnlock()

	activeMembers := 0
	totalVotingPower := 0.0
	for _, m := range dao.Members {
		if m.IsActive {
			activeMembers++
			totalVotingPower += m.VotingPower
		}
	}

	proposalsByStatus := make(map[string]int)
	for _, p := range dao.Proposals {
		proposalsByStatus[string(p.Status)]++
	}

	return map[string]interface{}{
		"name":                dao.Name,
		"active_members":     activeMembers,
		"total_members":      len(dao.Members),
		"total_voting_power": totalVotingPower,
		"treasury":           dao.Treasury,
		"total_proposals":    len(dao.Proposals),
		"proposals_by_status": proposalsByStatus,
		"voting_period":      dao.Config.VotingPeriod,
		"quorum_percentage":  dao.Config.QuorumPercentage,
		"execution_delay":    dao.Config.ExecutionDelay,
		"total_events":       len(dao.Events),
	}
}

// emitEvent records a DAO event (caller must NOT hold the lock)
func (dao *DAO) emitEvent(eventType string, data map[string]interface{}) {
	dao.mu.Lock()
	defer dao.mu.Unlock()
	dao.Events = append(dao.Events, &DAOEvent{
		Type:      eventType,
		Timestamp: time.Now(),
		Data:      data,
	})
}

// emitEventLocked records a DAO event (caller must already hold the lock)
func (dao *DAO) emitEventLocked(eventType string, data map[string]interface{}) {
	dao.Events = append(dao.Events, &DAOEvent{
		Type:      eventType,
		Timestamp: time.Now(),
		Data:      data,
	})
}

// GetEvents returns all DAO events
func (dao *DAO) GetEvents() []*DAOEvent {
	dao.mu.RLock()
	defer dao.mu.RUnlock()

	events := make([]*DAOEvent, len(dao.Events))
	copy(events, dao.Events)
	return events
}

// String returns a string representation of a proposal
func (p *Proposal) String() string {
	return fmt.Sprintf("Proposal[%s] '%s' (Type: %s, Status: %s, For: %.2f, Against: %.2f, Voters: %d)",
		p.ID, p.Title, p.ProposalType, p.Status, p.VotesFor, p.VotesAgainst, len(p.Voters))
}
