package main

import (
	"fmt"
	"time"
)

func main() {
	fmt.Println("=== Enhanced Blockchain Implementation ===")
	fmt.Println("Features: Transactions, Merkle Tree, Wallet & Signing, Balance System")
	fmt.Println("          Mempool, Full Signature Verification, Proof of Stake")
	fmt.Println("          Delegated Proof of Stake, Transaction Fees, Block Rewards")
	fmt.Println("          Network/P2P, Smart Contracts, Web3 Integration, PBFT Consensus")
	fmt.Println("          Raft Consensus, Layer 2 Payment Channels, Cross-chain Bridges")
	fmt.Println("          DAO & Governance, Oracle Integration, Account Abstraction")
	fmt.Println("          Decentralized Identity (DID), Decentralized Storage")
	fmt.Println("          Virtual Machine (Turing Complete), Layer 2 Rollups & Plasma")
	fmt.Println("          Sharding")
	fmt.Println()

	// Create wallets
	fmt.Println("1. Creating wallets...")
	aliceWallet, err := NewWallet()
	if err != nil {
		fmt.Printf("Error creating Alice's wallet: %v\n", err)
		return
	}
	fmt.Printf("   Alice's wallet: %s\n", aliceWallet.Address)

	bobWallet, err := NewWallet()
	if err != nil {
		fmt.Printf("Error creating Bob's wallet: %v\n", err)
		return
	}
	fmt.Printf("   Bob's wallet: %s\n", bobWallet.Address)

	charlieWallet, err := NewWallet()
	if err != nil {
		fmt.Printf("Error creating Charlie's wallet: %v\n", err)
		return
	}
	fmt.Printf("   Charlie's wallet: %s\n", charlieWallet.Address)
	time.Sleep(1 * time.Second)

	// Create a new blockchain
	fmt.Println("\n2. Creating new blockchain...")
	bc := NewBlockchain()
	time.Sleep(1 * time.Second)

	// Give initial balances using coinbase transactions
	fmt.Println("\n3. Distributing initial balances (coinbase transactions)...")
	coinbase1 := bc.AddCoinbaseTransaction(aliceWallet.Address, 100.0)
	coinbase2 := bc.AddCoinbaseTransaction(bobWallet.Address, 50.0)
	coinbase3 := bc.AddCoinbaseTransaction(charlieWallet.Address, 30.0)

	if err := bc.AddBlock([]*Transaction{coinbase1, coinbase2, coinbase3}); err != nil {
		fmt.Printf("Error adding coinbase block: %v\n", err)
		return
	}

	fmt.Printf("   Alice received: 100.0 coins\n")
	fmt.Printf("   Bob received: 50.0 coins\n")
	fmt.Printf("   Charlie received: 30.0 coins\n")
	time.Sleep(1 * time.Second)

	// Display balances
	fmt.Println("\n4. Current balances:")
	fmt.Printf("   Alice: %.2f coins\n", bc.GetBalance(aliceWallet.Address))
	fmt.Printf("   Bob: %.2f coins\n", bc.GetBalance(bobWallet.Address))
	fmt.Printf("   Charlie: %.2f coins\n", bc.GetBalance(charlieWallet.Address))
	time.Sleep(1 * time.Second)

	// Create and sign transactions
	fmt.Println("\n5. Creating and signing transactions...")

	// Transaction 1: Alice sends 10 coins to Bob (with fee)
	tx1 := NewTransactionWithFee(aliceWallet.Address, bobWallet.Address, 10.0, 0.5)
	if err := bc.ValidateTransaction(tx1); err != nil {
		fmt.Printf("Error: Transaction 1 is invalid: %v\n", err)
		return
	}
	if err := aliceWallet.SignTransaction(tx1); err != nil {
		fmt.Printf("Error signing transaction 1: %v\n", err)
		return
	}
	fmt.Printf("   Transaction 1: %s\n", tx1.String())

	// Transaction 2: Bob sends 5 coins to Charlie (with fee)
	tx2 := NewTransactionWithFee(bobWallet.Address, charlieWallet.Address, 5.0, 0.3)
	if err := bc.ValidateTransaction(tx2); err != nil {
		fmt.Printf("Error: Transaction 2 is invalid: %v\n", err)
		return
	}
	if err := bobWallet.SignTransaction(tx2); err != nil {
		fmt.Printf("Error signing transaction 2: %v\n", err)
		return
	}
	fmt.Printf("   Transaction 2: %s\n", tx2.String())

	// Transaction 3: Charlie sends 3 coins to Alice (no fee)
	tx3 := NewTransaction(charlieWallet.Address, aliceWallet.Address, 3.0)
	if err := bc.ValidateTransaction(tx3); err != nil {
		fmt.Printf("Error: Transaction 3 is invalid: %v\n", err)
		return
	}
	if err := charlieWallet.SignTransaction(tx3); err != nil {
		fmt.Printf("Error signing transaction 3: %v\n", err)
		return
	}
	fmt.Printf("   Transaction 3: %s\n", tx3.String())
	time.Sleep(1 * time.Second)

	// Add blocks with transactions and miner rewards
	fmt.Println("\n6. Adding blocks to the blockchain with miner rewards...")

	// Create a miner wallet
	minerWallet, err := NewWallet()
	if err != nil {
		fmt.Printf("Error creating miner wallet: %v\n", err)
		return
	}
	fmt.Printf("   Miner wallet: %s\n", minerWallet.Address)

	// Create Dave wallet for bridge demo
	daveWallet, err := NewWallet()
	if err != nil {
		fmt.Printf("Error creating Dave wallet: %v\n", err)
		return
	}
	fmt.Printf("   Dave wallet: %s\n", daveWallet.Address)

	if err := bc.AddBlockWithReward([]*Transaction{tx1}, minerWallet.Address); err != nil {
		fmt.Printf("Error adding block: %v\n", err)
		return
	}
	time.Sleep(1 * time.Second)

	if err := bc.AddBlockWithReward([]*Transaction{tx2}, minerWallet.Address); err != nil {
		fmt.Printf("Error adding block: %v\n", err)
		return
	}
	time.Sleep(1 * time.Second)

	if err := bc.AddBlockWithReward([]*Transaction{tx3}, minerWallet.Address); err != nil {
		fmt.Printf("Error adding block: %v\n", err)
		return
	}
	time.Sleep(1 * time.Second)

	// Display balances after transactions
	fmt.Println("\n7. Balances after transactions (including fees):")
	fmt.Printf("   Alice: %.2f coins\n", bc.GetBalance(aliceWallet.Address))
	fmt.Printf("   Bob: %.2f coins\n", bc.GetBalance(bobWallet.Address))
	fmt.Printf("   Charlie: %.2f coins\n", bc.GetBalance(charlieWallet.Address))
	fmt.Printf("   Miner: %.2f coins (from rewards)\n", bc.GetMinerRewards(minerWallet.Address))
	time.Sleep(1 * time.Second)

	// Display the blockchain
	fmt.Println("\n8. Displaying the blockchain:")
	fmt.Println("==========================================")
	bc.Print()

	// Validate the blockchain (normal case - no tampering)
	fmt.Println("\n9. Validating the blockchain (normal case - no tampering)...")
	fmt.Println("   Expected: IsValid() should return TRUE (blockchain is valid)")
	if bc.IsValid() {
		fmt.Println("   GOOD: Blockchain is valid! No issues detected.")
	} else {
		fmt.Println("   PROBLEM: Blockchain is invalid! Something is wrong.")
	}

	// Test insufficient balance
	fmt.Println("\n10. Testing insufficient balance scenario...")
	invalidTx := NewTransaction(aliceWallet.Address, bobWallet.Address, 1000.0)
	if err := bc.ValidateTransaction(invalidTx); err != nil {
		fmt.Printf("   Transaction rejected: %v\n", err)
	} else {
		fmt.Println("   ERROR: Transaction should have been rejected!")
	}

	// Test tampering detection - Scenario 1: Modify transaction without recalculating Merkle root
	fmt.Println("\n11. Testing tampering detection...")

	// Use block 2 (first transaction block after coinbase)
	// Block 0: Genesis, Block 1: Coinbase, Block 2: tx1, Block 3: tx2, Block 4: tx3
	tamperBlockIndex := 2
	if len(bc.Blocks) <= tamperBlockIndex || len(bc.Blocks[tamperBlockIndex].Transactions) == 0 {
		fmt.Println("   ERROR: Cannot find block for tampering test")
		return
	}

	// Save original transaction and hash for restoration
	originalTx := bc.Blocks[tamperBlockIndex].Transactions[0]
	originalMerkleRoot := bc.Blocks[tamperBlockIndex].MerkleRoot
	originalHash := bc.Blocks[tamperBlockIndex].Hash

	fmt.Println("\n   Scenario 1: Hacker modifies transaction WITHOUT recalculating Merkle root")
	fmt.Printf("   Modifying transaction in Block #%d...\n", tamperBlockIndex)
	tamperedTx := NewTransaction(originalTx.From, originalTx.To, 1000.0) // Change amount
	bc.Blocks[tamperBlockIndex].Transactions[0] = tamperedTx
	// Note: Merkle root and hash are NOT recalculated

	fmt.Println("\n   Validating blockchain after tampering...")
	fmt.Println("   Context: Testing if system can DETECT tampering")
	fmt.Println("   Expected: IsValid() should return FALSE (to indicate tampering was detected)")
	if bc.IsValid() {
		fmt.Println("   PROBLEM: Tampering was NOT detected! This is a security breach!")
		fmt.Println("   The blockchain thinks it's valid even though data was tampered.")
	} else {
		fmt.Println("   GOOD: Tampering was successfully detected!")
		fmt.Println("   The security system worked correctly - it detected the tampering.")
		fmt.Println("   Reason: Merkle root mismatch - stored root doesn't match calculated root")
	}

	// Restore the blockchain for scenario 2
	fmt.Println("\n   Restoring blockchain...")
	bc.Blocks[tamperBlockIndex].Transactions[0] = originalTx
	bc.Blocks[tamperBlockIndex].MerkleRoot = originalMerkleRoot
	bc.Blocks[tamperBlockIndex].Hash = originalHash

	// Test tampering detection - Scenario 2: Modify transaction AND recalculate Merkle root
	fmt.Println("\n   Scenario 2: Hacker modifies transaction AND recalculates Merkle root")
	fmt.Printf("   Modifying transaction in Block #%d...\n", tamperBlockIndex)
	bc.Blocks[tamperBlockIndex].Transactions[0] = tamperedTx
	fmt.Println("   Recalculating Merkle root and hash (without mining)...")
	merkleTree := NewMerkleTree(bc.Blocks[tamperBlockIndex].Transactions)
	bc.Blocks[tamperBlockIndex].MerkleRoot = merkleTree.GetRootHash()
	bc.Blocks[tamperBlockIndex].Hash = bc.Blocks[tamperBlockIndex].CalculateHash()

	fmt.Println("\n   Validating blockchain after tampering...")
	fmt.Println("   Context: Testing if system can DETECT tampering")
	fmt.Println("   Expected: IsValid() should return FALSE (to indicate tampering was detected)")
	if bc.IsValid() {
		fmt.Println("   PROBLEM: Tampering was NOT detected! This is a security breach!")
		fmt.Println("   The blockchain thinks it's valid even though data was tampered.")
	} else {
		fmt.Println("   GOOD: Tampering was successfully detected!")
		fmt.Println("   The security system worked correctly - it detected the tampering.")
		fmt.Println("   Reason: Proof of work invalid - hash doesn't meet difficulty requirement")
	}

	// Demo: Mempool functionality
	fmt.Println("\n12. Demonstrating Mempool functionality...")

	// Create new transactions and add to mempool
	fmt.Println("\n   Creating new transactions and adding to mempool...")
	tx4 := NewTransaction(aliceWallet.Address, bobWallet.Address, 5.0)
	if err := aliceWallet.SignTransaction(tx4); err != nil {
		fmt.Printf("Error signing transaction 4: %v\n", err)
		return
	}
	if err := bc.AddTransactionToMempool(tx4); err != nil {
		fmt.Printf("Error adding to mempool: %v\n", err)
	} else {
		fmt.Printf("   Transaction 4 added to mempool: %s\n", tx4.String())
	}

	tx5 := NewTransaction(bobWallet.Address, charlieWallet.Address, 3.0)
	if err := bobWallet.SignTransaction(tx5); err != nil {
		fmt.Printf("Error signing transaction 5: %v\n", err)
		return
	}
	if err := bc.AddTransactionToMempool(tx5); err != nil {
		fmt.Printf("Error adding to mempool: %v\n", err)
	} else {
		fmt.Printf("   Transaction 5 added to mempool: %s\n", tx5.String())
	}

	fmt.Printf("\n   Mempool size: %d transactions\n", bc.Mempool.Size())

	// Create block from mempool
	fmt.Println("\n   Creating block from mempool transactions...")
	if err := bc.AddBlockFromMempool(10); err != nil {
		fmt.Printf("Error creating block from mempool: %v\n", err)
	} else {
		fmt.Printf("   Mempool size after block creation: %d transactions\n", bc.Mempool.Size())
	}

	// Demo: Full Signature Verification
	fmt.Println("\n13. Demonstrating Full Signature Verification...")
	fmt.Println("   All transactions in blockchain are now verified using stored public keys")
	fmt.Println("   Signature verification is performed automatically during validation")

	// Demo: Proof of Stake
	fmt.Println("\n14. Demonstrating Proof of Stake consensus...")
	stakeholders := bc.CalculateStakeFromBlockchain()
	fmt.Println("   Current stakeholders and their stakes:")
	for address, stake := range stakeholders {
		fmt.Printf("   - %s: %.2f coins\n", address[:16]+"...", stake)
	}

	// Select validator
	lastBlock := bc.Blocks[len(bc.Blocks)-1]
	pos := NewProofOfStake(lastBlock, stakeholders)
	validator := pos.SelectValidator()
	if validator != "" {
		fmt.Printf("\n   Selected validator: %s\n", validator[:16]+"...")
		fmt.Println("   (In PoS, validator is selected based on stake weight)")
		fmt.Println("   Note: PoS block creation requires validator to be selected")
	}

	// Demo: Transaction Fees and Block Rewards Summary
	fmt.Println("\n15. Transaction Fees and Block Rewards Summary...")
	fmt.Println("   Transaction fees are deducted from sender's balance")
	fmt.Println("   Block rewards are given to miners for creating blocks")
	if len(bc.Blocks) > 1 {
		// Find miner from block rewards
		for _, block := range bc.Blocks {
			for _, tx := range block.Transactions {
				if tx.From == "" && tx.To != "Genesis" {
					rewards := bc.GetMinerRewards(tx.To)
					if rewards > 0 {
						fmt.Printf("   Miner %s total rewards: %.2f coins\n", tx.To[:16]+"...", rewards)
						fmt.Println("   (Block rewards + transaction fees)")
						break
					}
				}
			}
		}
	}

	// Demo: Delegated Proof of Stake
	fmt.Println("\n16. Demonstrating Delegated Proof of Stake (DPoS)...")
	topDelegates := bc.GetTopDelegates(5)
	fmt.Println("   Top 5 delegates by votes:")
	for i, delegate := range topDelegates {
		fmt.Printf("   %d. %s - Votes: %.2f, Stake: %.2f\n",
			i+1, delegate.Address[:16]+"...", delegate.Votes, delegate.Stake)
	}

	// Select validator using DPoS
	if len(topDelegates) > 0 {
		lastBlock := bc.Blocks[len(bc.Blocks)-1]
		stakeholders := bc.CalculateStakeFromBlockchain()
		dpos := NewDelegatedProofOfStake(lastBlock, stakeholders)

		// Initialize votes from stakes
		for address, stake := range stakeholders {
			if stake > 0 {
				dpos.Vote(address, address, stake)
			}
		}

		validator := dpos.SelectValidator()
		if validator != "" {
			fmt.Printf("\n   Selected validator (round-robin): %s\n", validator[:16]+"...")
			fmt.Println("   (In DPoS, validators are selected in round-robin from top delegates)")
		}
	}

	// Demo: Network/P2P
	fmt.Println("\n17. Demonstrating Network/P2P functionality...")

	// Create nodes
	fmt.Println("\n   Creating network nodes...")
	node1 := NewNode("localhost", 3001)
	node2 := NewNode("localhost", 3002)
	node3 := NewNode("localhost", 3003)

	fmt.Printf("   Node 1: %s\n", node1.GetAddress())
	fmt.Printf("   Node 2: %s\n", node2.GetAddress())
	fmt.Printf("   Node 3: %s\n", node3.GetAddress())

	// Add peers
	fmt.Println("\n   Setting up peer connections...")
	node1.AddPeer(node2.GetAddress())
	node1.AddPeer(node3.GetAddress())
	node2.AddPeer(node1.GetAddress())
	node2.AddPeer(node3.GetAddress())
	node3.AddPeer(node1.GetAddress())
	node3.AddPeer(node2.GetAddress())

	fmt.Printf("   Node 1 peers: %d\n", len(node1.Peers))
	fmt.Printf("   Node 2 peers: %d\n", len(node2.Peers))
	fmt.Printf("   Node 3 peers: %d\n", len(node3.Peers))

	fmt.Println("\n   Note: In a real P2P network, nodes would:")
	fmt.Println("   - Start servers to accept connections")
	fmt.Println("   - Broadcast new blocks and transactions")
	fmt.Println("   - Synchronize blockchain with peers")
	fmt.Println("   - Handle network consensus")
	fmt.Println("   (Full network demo requires running multiple processes)")

	// Demo: Smart Contracts
	fmt.Println("\n18. Demonstrating Smart Contracts...")

	// Deploy a simple storage contract
	fmt.Println("\n   Deploying Simple Storage Contract...")
	simpleContract, err := bc.DeployContract(aliceWallet.Address, ContractTypeSimple, "simple_storage")
	if err != nil {
		fmt.Printf("Error deploying contract: %v\n", err)
	} else {
		fmt.Printf("   Contract deployed at: %s\n", simpleContract.GetAddress())
		fmt.Printf("   Deployer: %s\n", aliceWallet.Address[:16]+"...")

		// Call set function
		fmt.Println("\n   Calling set(key='name', value='Alice')...")
		tx1 := NewContractCallTransaction(aliceWallet.Address, simpleContract.GetAddress(), "set", []string{"name", "Alice"}, 0, 0.1)
		if err := aliceWallet.SignTransaction(tx1); err == nil {
			if err := bc.AddBlockWithReward([]*Transaction{tx1}, minerWallet.Address); err != nil {
				fmt.Printf("Error adding block: %v\n", err)
			}
		}

		// Call get function
		fmt.Println("\n   Calling get(key='name')...")
		result, err := bc.CallContract(simpleContract.GetAddress(), "get", []string{"name"}, aliceWallet.Address, 0)
		if err != nil {
			fmt.Printf("Error calling contract: %v\n", err)
		} else {
			fmt.Printf("   Result: %v\n", result)
		}
	}

	// Deploy a token contract
	fmt.Println("\n   Deploying Token Contract...")
	tokenContract, err := bc.DeployContract(bobWallet.Address, ContractTypeToken, "token_contract")
	if err != nil {
		fmt.Printf("Error deploying contract: %v\n", err)
	} else {
		fmt.Printf("   Contract deployed at: %s\n", tokenContract.GetAddress())

		// Mint tokens
		fmt.Println("\n   Minting 100 tokens to Bob...")
		tx2 := NewContractCallTransaction(bobWallet.Address, tokenContract.GetAddress(), "mint", []string{bobWallet.Address, "100"}, 0, 0.1)
		if err := bobWallet.SignTransaction(tx2); err == nil {
			if err := bc.AddBlockWithReward([]*Transaction{tx2}, minerWallet.Address); err != nil {
				fmt.Printf("Error adding block: %v\n", err)
			}
		}

		// Transfer tokens
		fmt.Println("\n   Transferring 20 tokens from Bob to Charlie...")
		tx3 := NewContractCallTransaction(bobWallet.Address, tokenContract.GetAddress(), "transfer", []string{charlieWallet.Address, "20"}, 0, 0.1)
		if err := bobWallet.SignTransaction(tx3); err == nil {
			if err := bc.AddBlockWithReward([]*Transaction{tx3}, minerWallet.Address); err != nil {
				fmt.Printf("Error adding block: %v\n", err)
			}
		}

		// Check balance
		fmt.Println("\n   Checking Charlie's token balance...")
		balance, err := bc.CallContract(tokenContract.GetAddress(), "balanceOf", []string{charlieWallet.Address}, charlieWallet.Address, 0)
		if err != nil {
			fmt.Printf("Error calling contract: %v\n", err)
		} else {
			fmt.Printf("   Charlie's balance: %.2f tokens\n", balance)
		}
	}

	// Deploy a voting contract
	fmt.Println("\n   Deploying Voting Contract...")
	votingContract, err := bc.DeployContract(charlieWallet.Address, ContractTypeVoting, "voting_contract")
	if err != nil {
		fmt.Printf("Error deploying contract: %v\n", err)
	} else {
		fmt.Printf("   Contract deployed at: %s\n", votingContract.GetAddress())

		// Add proposals
		fmt.Println("\n   Adding proposals...")
		tx4 := NewContractCallTransaction(charlieWallet.Address, votingContract.GetAddress(), "propose", []string{"Option A"}, 0, 0.1)
		if err := charlieWallet.SignTransaction(tx4); err == nil {
			if err := bc.AddBlockWithReward([]*Transaction{tx4}, minerWallet.Address); err != nil {
				fmt.Printf("Error adding block: %v\n", err)
			}
		}

		tx5 := NewContractCallTransaction(charlieWallet.Address, votingContract.GetAddress(), "propose", []string{"Option B"}, 0, 0.1)
		if err := charlieWallet.SignTransaction(tx5); err == nil {
			if err := bc.AddBlockWithReward([]*Transaction{tx5}, minerWallet.Address); err != nil {
				fmt.Printf("Error adding block: %v\n", err)
			}
		}

		// Vote
		fmt.Println("\n   Alice voting for Option A...")
		tx6 := NewContractCallTransaction(aliceWallet.Address, votingContract.GetAddress(), "vote", []string{"Option A"}, 0, 0.1)
		if err := aliceWallet.SignTransaction(tx6); err == nil {
			if err := bc.AddBlockWithReward([]*Transaction{tx6}, minerWallet.Address); err != nil {
				fmt.Printf("Error adding block: %v\n", err)
			}
		}

		// Get results
		fmt.Println("\n   Getting voting results...")
		results, err := bc.CallContract(votingContract.GetAddress(), "getResults", []string{}, charlieWallet.Address, 0)
		if err != nil {
			fmt.Printf("Error calling contract: %v\n", err)
		} else {
			fmt.Printf("   Voting results: %v\n", results)
		}
	}

	// Demo: Web3 Integration
	fmt.Println("\n19. Demonstrating Web3 Integration...")

	fmt.Println("\n   Starting Web3 JSON-RPC server...")
	web3Server := NewWeb3Server(bc, "localhost", 8545)
	if err := web3Server.Start(); err != nil {
		fmt.Printf("Error starting Web3 server: %v\n", err)
	} else {
		fmt.Println("   Web3 server started on http://localhost:8545")
		fmt.Println("\n   Available Web3 API endpoints:")
		fmt.Println("   - web3_clientVersion - Get client version")
		fmt.Println("   - eth_blockNumber - Get latest block number")
		fmt.Println("   - eth_getBalance - Get account balance")
		fmt.Println("   - eth_getBlockByNumber - Get block by number")
		fmt.Println("   - eth_getTransactionCount - Get transaction count")
		fmt.Println("   - eth_sendTransaction - Send new transaction")
		fmt.Println("   - eth_call - Execute contract call (read-only)")
		fmt.Println("   - eth_getCode - Get contract code")

		fmt.Println("\n   Example curl commands:")
		fmt.Println("   curl -X POST http://localhost:8545 \\")
		fmt.Println("     -H \"Content-Type: application/json\" \\")
		fmt.Println("     -d '{\"jsonrpc\":\"2.0\",\"method\":\"eth_blockNumber\",\"params\":[],\"id\":1}'")

		fmt.Println("\n   Note: Web3 server is running in background")
		fmt.Println("   You can test the endpoints using curl or Postman")

		// Give server time to start
		time.Sleep(1 * time.Second)
	}

	// Demo: PBFT Consensus
	fmt.Println("\n20. Demonstrating PBFT (Practical Byzantine Fault Tolerance) Consensus...")

	fmt.Println("\n   Setting up PBFT network...")
	// Create list of nodes (addresses)
	pbftNodes := []string{
		aliceWallet.Address,
		bobWallet.Address,
		charlieWallet.Address,
		minerWallet.Address,
	}

	fmt.Printf("   Total nodes: %d\n", len(pbftNodes))
	fmt.Printf("   Byzantine fault tolerance: Can tolerate %d faulty nodes\n", (len(pbftNodes)-1)/3)
	fmt.Printf("   Required votes (quorum): %d (2f+1)\n", 2*((len(pbftNodes)-1)/3)+1)

	// Create transactions for PBFT block
	fmt.Println("\n   Creating transactions for PBFT block...")
	pbftTx1 := NewTransaction(aliceWallet.Address, bobWallet.Address, 2.0)
	if err := aliceWallet.SignTransaction(pbftTx1); err != nil {
		fmt.Printf("Error signing transaction: %v\n", err)
	} else {
		fmt.Printf("   Transaction 1: Alice -> Bob (2.0 coins)\n")

		// Create block using PBFT consensus
		fmt.Println("\n   Creating block using PBFT consensus...")
		if err := bc.CreateBlockWithPBFT([]*Transaction{pbftTx1}, pbftNodes, aliceWallet.Address); err != nil {
			fmt.Printf("Error creating PBFT block: %v\n", err)
		}
	}

	fmt.Println("\n   PBFT Consensus Features:")
	fmt.Println("   Three-phase protocol (Pre-Prepare, Prepare, Commit)")
	fmt.Println("   Byzantine fault tolerance (tolerates malicious nodes)")
	fmt.Println("   Deterministic finality (no forks)")
	fmt.Println("   Quorum-based consensus (2f+1 votes required)")

	fmt.Println("\n=== Demo Complete ===")

	// Demo: Raft Consensus
	fmt.Println("\n21. Demonstrating Raft Consensus...")

	fmt.Println("\n   Setting up Raft network...")
	// Create list of nodes (addresses) for Raft cluster
	raftNodes := []string{
		aliceWallet.Address,
		bobWallet.Address,
		charlieWallet.Address,
		minerWallet.Address,
	}

	fmt.Printf("   Total nodes: %d\n", len(raftNodes))
	fmt.Printf("   Majority required: %d nodes\n", len(raftNodes)/2+1)
	fmt.Printf("   Fault tolerance: %d nodes can fail\n", (len(raftNodes)-1)/2)

	// Create transactions for Raft block
	fmt.Println("\n   Creating transactions for Raft block...")
	raftTx1 := NewTransaction(bobWallet.Address, charlieWallet.Address, 1.5)
	if err := bobWallet.SignTransaction(raftTx1); err != nil {
		fmt.Printf("Error signing transaction: %v\n", err)
	} else {
		fmt.Printf("   Transaction: Bob -> Charlie (1.5 coins)\n")

		raftTx2 := NewTransaction(charlieWallet.Address, aliceWallet.Address, 1.0)
		if err := charlieWallet.SignTransaction(raftTx2); err != nil {
			fmt.Printf("Error signing transaction: %v\n", err)
		} else {
			fmt.Printf("   Transaction: Charlie -> Alice (1.0 coins)\n")

			// Create block using Raft consensus
			fmt.Println("\n   Creating block using Raft consensus...")
			if err := bc.CreateBlockWithRaft([]*Transaction{raftTx1, raftTx2}, aliceWallet.Address, raftNodes); err != nil {
				fmt.Printf("Error creating Raft block: %v\n", err)
			}
		}
	}

	fmt.Println("\n   Raft Consensus Features:")
	fmt.Println("   Leader election (democratic leader selection)")
	fmt.Println("   Log replication (strong consistency)")
	fmt.Println("   Safety guarantees (at most one leader per term)")
	fmt.Println("   Heartbeat mechanism (leader maintains authority)")
	fmt.Println("   Fault tolerance (tolerates (N-1)/2 node failures)")
	fmt.Println("\n   Comparison with PBFT:")
	fmt.Println("   - Raft: Simpler to understand, leader-based")
	fmt.Println("   - PBFT: More complex, no fixed leader, BFT-resistant")
	fmt.Println("   - Raft: Crash fault tolerance (CFT)")
	fmt.Println("   - PBFT: Byzantine fault tolerance (BFT)")

	fmt.Println("\n=== Demo Complete ===")

	// Demo: Layer 2 Payment Channels
	fmt.Println("\n22. Demonstrating Layer 2 Payment Channels (State Channels)...")

	fmt.Println("\n   Setting up payment channel...")
	// Alice and Bob want to create a payment channel
	channel, err := bc.ChannelManager.CreateChannel(
		aliceWallet.Address,
		bobWallet.Address,
		20.0, // Alice deposits 20 coins
		10.0, // Bob deposits 10 coins
		24*time.Hour, // 24 hour timeout
	)
	if err != nil {
		fmt.Printf("Error creating channel: %v\n", err)
	} else {
		fmt.Printf("\n   ✓ Payment channel created successfully\n")
		fmt.Printf("   Channel ID: %s\n", channel.State.ChannelID[:16]+"...")
		time.Sleep(1 * time.Second)

		// Perform micropayments through the channel
		fmt.Println("\n   Processing micropayments through channel...")

		// Micropayment 1: Alice pays Bob 0.5 coins
		fmt.Println("\n   Transaction 1: Alice → Bob (0.5 coins)")
		newState1, err := channel.MicroPayment(aliceWallet.Address, 0.5)
		if err != nil {
			fmt.Printf("Error: %v\n", err)
		} else {
			// Sign the new state
			sig1, _ := channel.SignState(newState1, aliceWallet.Address)
			sig2, _ := channel.SignState(newState1, bobWallet.Address)

			// Commit the signed state
			signedState := &ChannelSignature{
				State:      newState1,
				Signature1: sig1,
				Signature2: sig2,
			}
			channel.CommitState(signedState)
		}
		time.Sleep(500 * time.Millisecond)

		// Micropayment 2: Bob pays Alice 0.3 coins
		fmt.Println("\n   Transaction 2: Bob → Alice (0.3 coins)")
		newState2, err := channel.MicroPayment(bobWallet.Address, 0.3)
		if err != nil {
			fmt.Printf("Error: %v\n", err)
		} else {
			sig1, _ := channel.SignState(newState2, aliceWallet.Address)
			sig2, _ := channel.SignState(newState2, bobWallet.Address)

			signedState := &ChannelSignature{
				State:      newState2,
				Signature1: sig1,
				Signature2: sig2,
			}
			channel.CommitState(signedState)
		}
		time.Sleep(500 * time.Millisecond)

		// Micropayment 3: Alice pays Bob 1.2 coins
		fmt.Println("\n   Transaction 3: Alice → Bob (1.2 coins)")
		newState3, err := channel.MicroPayment(aliceWallet.Address, 1.2)
		if err != nil {
			fmt.Printf("Error: %v\n", err)
		} else {
			sig1, _ := channel.SignState(newState3, aliceWallet.Address)
			sig2, _ := channel.SignState(newState3, bobWallet.Address)

			signedState := &ChannelSignature{
				State:      newState3,
				Signature1: sig1,
				Signature2: sig2,
			}
			channel.CommitState(signedState)
		}
		time.Sleep(500 * time.Millisecond)

		// Perform more rapid micropayments (simulating high-frequency transactions)
		fmt.Println("\n   Processing rapid micropayments...")
		for i := 0; i < 5; i++ {
			amount := 0.1
			var sender string
			if i%2 == 0 {
				sender = aliceWallet.Address
			} else {
				sender = bobWallet.Address
			}

			newState, err := channel.MicroPayment(sender, amount)
			if err == nil {
				sig1, _ := channel.SignState(newState, aliceWallet.Address)
				sig2, _ := channel.SignState(newState, bobWallet.Address)

				signedState := &ChannelSignature{
					State:      newState,
					Signature1: sig1,
					Signature2: sig2,
				}
				channel.CommitState(signedState)
			}
		}
		time.Sleep(500 * time.Millisecond)

		// Display channel status
		fmt.Println("\n   Final Channel Status:")
		fmt.Printf("   %s\n", channel.GetStatus())

		// Close the channel
		fmt.Println("\n   Closing payment channel...")
		finalSig := &ChannelSignature{
			State:      channel.State,
			Signature1: "final_signature_1",
			Signature2: "final_signature_2",
		}
		if err := channel.CloseChannel(finalSig); err != nil {
			fmt.Printf("Error closing channel: %v\n", err)
		}

		// Display channel statistics
		fmt.Println("\n   Channel Manager Statistics:")
		stats := bc.ChannelManager.GetChannelStatistics()
		fmt.Printf("   Total Channels: %d\n", stats["total_channels"])
		fmt.Printf("   Open Channels: %d\n", stats["open_channels"])
		fmt.Printf("   Closed Channels: %d\n", stats["closed_channels"])
		fmt.Printf("   Total Off-Chain Transactions: %d\n", stats["total_transactions"])
		fmt.Printf("   Total Volume: %.2f coins\n", stats["total_volume"])

		fmt.Println("\n   Layer 2 Payment Channel Benefits:")
		fmt.Println("   ✓ Instant transactions (no block confirmation wait)")
		fmt.Println("   ✓ Near-zero transaction fees")
		fmt.Println("   ✓ High throughput (100+ TPS in channel)")
		fmt.Println("   ✓ Privacy (transactions not on blockchain)")
		fmt.Println("   ✓ Final security (settlement on blockchain)")

		fmt.Println("\n   Comparison with On-Chain Transactions:")
		fmt.Println("   - On-Chain: ~10s/block, requires mining, fees")
		fmt.Println("   - Payment Channel: Instant, no mining, minimal fees")
		fmt.Println("   - 8 transactions processed off-chain instantly")
		fmt.Println("   - Only 2 on-chain transactions: open + close")
		fmt.Println("   - Gas savings: ~75% (8 vs ~32 on-chain transactions)")
	}

	// Demo: Cross-Chain Bridges
	fmt.Println("\n23. Demonstrating Cross-Chain Bridges...")

	fmt.Println("\n   Setting up cross-chain bridge...")
	// Create two separate blockchains (simulating Mainnet and Sidechain)
	mainnet := NewBlockchain()
	sidechain := NewBlockchain()

	// Give Alice coins on mainnet
	fmt.Println("\n   Funding Alice on Mainnet...")
	coinbase := mainnet.AddCoinbaseTransaction(aliceWallet.Address, 100.0)
	mainnet.AddBlock([]*Transaction{coinbase})
	fmt.Printf("   Alice's Mainnet balance: %.2f\n", mainnet.GetBalance(aliceWallet.Address))
	time.Sleep(500 * time.Millisecond)

	// Create bridge between Mainnet and Sidechain
	bridge := NewBridge(
		"eth-bsc-bridge",
		mainnet,
		sidechain,
		"Mainnet",
		"Sidechain",
		3, // Require 3 validator signatures
	)

	// Add validators to the bridge
	fmt.Println("\n   Adding bridge validators...")
	bridge.AddValidator("validator1", bobWallet.Address, 1000.0, 1)
	bridge.AddValidator("validator2", charlieWallet.Address, 1000.0, 1)
	bridge.AddValidator("validator3", minerWallet.Address, 1000.0, 1)
	bridge.AddValidator("validator4", daveWallet.Address, 500.0, 1)
	time.Sleep(500 * time.Millisecond)

	// Lock funds on Mainnet
	fmt.Println("\n   Transferring funds from Mainnet to Sidechain...")
	bridgeTx, err := bridge.LockFunds(
		aliceWallet.Address,
		aliceWallet.Address,
		50.0,  // Amount
		"ETH", // Token
	)
	if err != nil {
		fmt.Printf("Error locking funds: %v\n", err)
	} else {
		time.Sleep(1 * time.Second)

		// Validators approve the transaction
		fmt.Println("\n   Bridge validators approving transaction...")

		// Simulate validator approvals
		validators := []struct {
			id string
			sig string
		}{
			{"validator1", "sig_1_" + bridgeTx.TxID[:8]},
			{"validator2", "sig_2_" + bridgeTx.TxID[:8]},
			{"validator3", "sig_3_" + bridgeTx.TxID[:8]},
		}

		for _, v := range validators {
			time.Sleep(300 * time.Millisecond)
			bridge.ApproveTransaction(bridgeTx.TxID, v.id, v.sig)
		}

		time.Sleep(500 * time.Millisecond)

		// Unlock funds on Sidechain
		fmt.Println("\n   Unlocking funds on Sidechain...")
		if err := bridge.UnlockFunds(bridgeTx); err != nil {
			fmt.Printf("Error unlocking funds: %v\n", err)
		} else {
			fmt.Printf("\n   ✓ Transfer complete!\n")
			fmt.Printf("   Alice's Mainnet balance: %.2f ETH (locked)\n", mainnet.GetBalance(aliceWallet.Address))
			fmt.Printf("   Alice's Sidechain balance: %.2f ETH\n", sidechain.GetBalance(aliceWallet.Address))
		}

		time.Sleep(1 * time.Second)

		// Demonstrate reverse transfer (Sidechain -> Mainnet)
		fmt.Println("\n   Performing reverse transfer (Sidechain -> Mainnet)...")

		reverseTx, err := bridge.ReverseTransfer(
			aliceWallet.Address,
			aliceWallet.Address,
			20.0,
			"ETH",
		)
		if err != nil {
			fmt.Printf("Error creating reverse transfer: %v\n", err)
		} else {
			time.Sleep(500 * time.Millisecond)

			// Validators approve reverse transaction
			fmt.Println("\n   Validators approving reverse transfer...")
			for _, v := range validators {
				time.Sleep(200 * time.Millisecond)
				bridge.ApproveTransaction(reverseTx.TxID, v.id, v.sig+"_rev")
			}

			time.Sleep(300 * time.Millisecond)

			// Unlock on Mainnet
			updatedTx, _ := bridge.GetTransaction(reverseTx.TxID)
			if updatedTx.Status == BridgeStatusApproved {
				if err := bridge.UnlockFunds(updatedTx); err != nil {
					fmt.Printf("Error unlocking reverse transfer: %v\n", err)
				} else {
					fmt.Printf("\n   ✓ Reverse transfer complete!\n")
					fmt.Printf("   Alice's Mainnet balance: %.2f ETH\n", mainnet.GetBalance(aliceWallet.Address))
					fmt.Printf("   Alice's Sidechain balance: %.2f ETH\n", sidechain.GetBalance(aliceWallet.Address))
				}
			}
		}

		time.Sleep(500 * time.Millisecond)

		// Display bridge statistics
		fmt.Println("\n   Bridge Statistics:")
		stats := bridge.GetBridgeStatistics()
		fmt.Printf("   Bridge ID: %s\n", stats["bridge_id"])
		fmt.Printf("   Chain Pair: %s ↔ %s\n", stats["chain_a"], stats["chain_b"])
		fmt.Printf("   Validators: %d\n", stats["validators"])
		fmt.Printf("   Required Signatures: %d\n", stats["required_sigs"])
		fmt.Printf("   Pending Transactions: %d\n", stats["pending_txs"])
		fmt.Printf("   Completed Transactions: %d\n", stats["completed_txs"])
		fmt.Printf("   Total Volume: %.2f ETH\n", stats["total_volume"])
		fmt.Printf("   Bridge Fee: %.1f%%\n", stats["fee"].(float64)*100)

		fmt.Println("\n   Cross-Chain Bridge Benefits:")
		fmt.Println("   ✓ Interoperability between different blockchains")
		fmt.Println("   ✓ Asset transfer across chains (two-way peg)")
		fmt.Println("   ✓ Validator-based security (multi-sig)")
		fmt.Println("   ✓ Decentralized trust model")
		fmt.Println("   ✓ Event-driven architecture")

		fmt.Println("\n   Bridge Mechanics:")
		fmt.Println("   1. Lock: Funds locked on source chain")
		fmt.Println("   2. Approve: Validators verify and approve")
		fmt.Println("   3. Unlock: Funds minted/released on destination chain")
		fmt.Println("   4. Reverse: Same process in opposite direction")
	}

	// Demo: DAO & Governance
	fmt.Println("\n24. Demonstrating DAO & Governance Module...")

	{
		// Create DAO with custom configuration
		daoConfig := &DAOConfig{
			VotingPeriod:     10,  // 10 blocks voting period
			QuorumPercentage: 0.5, // 50% quorum required
			ExecutionDelay:   3,   // 3 blocks delay after passing
			MinProposalStake: 5.0, // Minimum 5.0 voting power to propose
		}
		dao := NewDAO("LearnChain DAO", daoConfig)

		fmt.Printf("\n   DAO Created: %s\n", dao.Name)
		fmt.Printf("   Voting Period: %d blocks\n", daoConfig.VotingPeriod)
		fmt.Printf("   Quorum: %.0f%%\n", daoConfig.QuorumPercentage*100)
		fmt.Printf("   Execution Delay: %d blocks\n", daoConfig.ExecutionDelay)
		time.Sleep(500 * time.Millisecond)

		// Add members with voting power
		fmt.Println("\n   Adding DAO members...")
		dao.AddMember(aliceWallet.Address, 40.0)
		dao.AddMember(bobWallet.Address, 30.0)
		dao.AddMember(charlieWallet.Address, 20.0)
		dao.AddMember(minerWallet.Address, 10.0)

		fmt.Printf("   Alice:   voting power = 40.0 (40%%)\n")
		fmt.Printf("   Bob:     voting power = 30.0 (30%%)\n")
		fmt.Printf("   Charlie: voting power = 20.0 (20%%)\n")
		fmt.Printf("   Miner:   voting power = 10.0 (10%%)\n")
		fmt.Printf("   Total voting power: %.0f\n", dao.GetTotalVotingPower())
		time.Sleep(500 * time.Millisecond)

		// Deposit to treasury
		fmt.Println("\n   Funding DAO treasury...")
		dao.DepositToTreasury(1000.0, aliceWallet.Address)
		fmt.Printf("   Treasury balance: %.2f coins\n", dao.GetTreasury())
		time.Sleep(500 * time.Millisecond)

		// Proposal 1: Treasury Transfer
		fmt.Println("\n   --- Proposal 1: Treasury Transfer ---")
		currentBlock := int64(len(bc.Blocks))
		proposal1, err := dao.CreateProposal(
			aliceWallet.Address,
			"Fund Development Team",
			"Transfer 200 coins from treasury to fund the dev team for Q2",
			ProposalTransfer,
			map[string]string{
				"recipient": daveWallet.Address,
				"amount":    "200",
			},
			currentBlock,
		)
		if err != nil {
			fmt.Printf("   Error creating proposal: %v\n", err)
		} else {
			fmt.Printf("   Created: %s\n", proposal1.String())

			// Voting
			fmt.Println("\n   Voting on Proposal 1...")
			dao.Vote(aliceWallet.Address, proposal1.ID, VoteFor, currentBlock+1)
			fmt.Printf("   Alice voted: FOR (power: 40.0)\n")
			dao.Vote(bobWallet.Address, proposal1.ID, VoteFor, currentBlock+2)
			fmt.Printf("   Bob voted: FOR (power: 30.0)\n")
			dao.Vote(charlieWallet.Address, proposal1.ID, VoteAgainst, currentBlock+3)
			fmt.Printf("   Charlie voted: AGAINST (power: 20.0)\n")
			dao.Vote(minerWallet.Address, proposal1.ID, VoteFor, currentBlock+4)
			fmt.Printf("   Miner voted: FOR (power: 10.0)\n")

			fmt.Printf("\n   Votes: For=%.0f, Against=%.0f\n", proposal1.VotesFor, proposal1.VotesAgainst)
			time.Sleep(500 * time.Millisecond)

			// Tally votes (simulate voting period ended)
			fmt.Println("\n   Tallying votes...")
			tallyBlock := currentBlock + daoConfig.VotingPeriod + 1
			result, err := dao.TallyVotes(proposal1.ID, tallyBlock)
			if err != nil {
				fmt.Printf("   Error tallying: %v\n", err)
			} else {
				fmt.Printf("   Result: %s\n", result.Status)
			}

			// Execute proposal (after execution delay)
			fmt.Println("\n   Executing proposal (after delay)...")
			executeBlock := proposal1.ExecuteAfter + 1
			execResult, err := dao.ExecuteProposal(proposal1.ID, executeBlock)
			if err != nil {
				fmt.Printf("   Error executing: %v\n", err)
			} else {
				fmt.Printf("   Executed: %s\n", execResult)
				fmt.Printf("   Treasury after transfer: %.2f coins\n", dao.GetTreasury())
			}
		}
		time.Sleep(500 * time.Millisecond)

		// Proposal 2: Parameter Change (rejected)
		fmt.Println("\n   --- Proposal 2: Parameter Change (will be rejected) ---")
		currentBlock += 20
		proposal2, err := dao.CreateProposal(
			bobWallet.Address,
			"Reduce Quorum to 30%",
			"Reduce the quorum requirement from 50% to 30%",
			ProposalParameterChange,
			map[string]string{
				"parameter": "quorum_percentage",
				"value":     "0.3",
			},
			currentBlock,
		)
		if err != nil {
			fmt.Printf("   Error creating proposal: %v\n", err)
		} else {
			fmt.Printf("   Created: %s\n", proposal2.String())

			// Voting - this will be rejected
			dao.Vote(aliceWallet.Address, proposal2.ID, VoteAgainst, currentBlock+1)
			fmt.Printf("   Alice voted: AGAINST (power: 40.0)\n")
			dao.Vote(bobWallet.Address, proposal2.ID, VoteFor, currentBlock+2)
			fmt.Printf("   Bob voted: FOR (power: 30.0)\n")
			dao.Vote(charlieWallet.Address, proposal2.ID, VoteAgainst, currentBlock+3)
			fmt.Printf("   Charlie voted: AGAINST (power: 20.0)\n")

			fmt.Printf("\n   Votes: For=%.0f, Against=%.0f\n", proposal2.VotesFor, proposal2.VotesAgainst)

			tallyBlock := currentBlock + daoConfig.VotingPeriod + 1
			result, _ := dao.TallyVotes(proposal2.ID, tallyBlock)
			fmt.Printf("   Result: %s (majority voted against)\n", result.Status)
		}
		time.Sleep(500 * time.Millisecond)

		// Proposal 3: Add New Member
		fmt.Println("\n   --- Proposal 3: Add New Member ---")
		currentBlock += 20
		proposal3, err := dao.CreateProposal(
			aliceWallet.Address,
			"Add Dave to DAO",
			"Add Dave as a new DAO member with 15 voting power",
			ProposalMemberAdd,
			map[string]string{
				"address":      daveWallet.Address,
				"voting_power": "15",
			},
			currentBlock,
		)
		if err != nil {
			fmt.Printf("   Error creating proposal: %v\n", err)
		} else {
			fmt.Printf("   Created: %s\n", proposal3.String())

			dao.Vote(aliceWallet.Address, proposal3.ID, VoteFor, currentBlock+1)
			dao.Vote(bobWallet.Address, proposal3.ID, VoteFor, currentBlock+2)
			dao.Vote(charlieWallet.Address, proposal3.ID, VoteFor, currentBlock+3)
			fmt.Printf("   Alice, Bob, Charlie all voted FOR\n")

			tallyBlock := currentBlock + daoConfig.VotingPeriod + 1
			dao.TallyVotes(proposal3.ID, tallyBlock)
			executeBlock := proposal3.ExecuteAfter + 1
			execResult, err := dao.ExecuteProposal(proposal3.ID, executeBlock)
			if err != nil {
				fmt.Printf("   Error executing: %v\n", err)
			} else {
				fmt.Printf("   Executed: %s\n", execResult)
				fmt.Printf("   New total voting power: %.0f\n", dao.GetTotalVotingPower())
			}
		}
		time.Sleep(500 * time.Millisecond)

		// Display DAO Statistics
		fmt.Println("\n   DAO Statistics:")
		stats := dao.GetDAOStatistics()
		fmt.Printf("   Name: %s\n", stats["name"])
		fmt.Printf("   Active Members: %d\n", stats["active_members"])
		fmt.Printf("   Total Voting Power: %.0f\n", stats["total_voting_power"])
		fmt.Printf("   Treasury: %.2f coins\n", stats["treasury"])
		fmt.Printf("   Total Proposals: %d\n", stats["total_proposals"])
		fmt.Printf("   Total Events: %d\n", stats["total_events"])

		fmt.Println("\n   All Proposals:")
		for _, p := range dao.GetAllProposals() {
			fmt.Printf("   - %s\n", p.String())
		}

		fmt.Println("\n   DAO & Governance Features:")
		fmt.Println("   + On-chain proposal creation and voting")
		fmt.Println("   + Weighted voting based on member power")
		fmt.Println("   + Quorum requirements for proposal validity")
		fmt.Println("   + Time-locked execution with delay period")
		fmt.Println("   + Treasury management via proposals")
		fmt.Println("   + Parameter change governance")
		fmt.Println("   + Member management (add/remove)")
		fmt.Println("   + Protocol upgrade proposals")
		fmt.Println("   + Event logging for transparency")
	}

	// Demo: Oracle Integration
	fmt.Println("\n25. Demonstrating Oracle Integration (Off-chain Data Feeds)...")

	{
		oracleConfig := &OracleConfig{
			MinNodes:          3,
			MaxDeviation:      0.1,
			RequestTimeout:    5 * time.Minute,
			MinStake:          100.0,
			RewardPerResponse: 1.0,
		}
		oracle := NewOracle(oracleConfig)

		fmt.Printf("\n   Oracle System Created\n")
		fmt.Printf("   Min Nodes: %d | Max Deviation: %.0f%% | Min Stake: %.0f\n",
			oracleConfig.MinNodes, oracleConfig.MaxDeviation*100, oracleConfig.MinStake)
		time.Sleep(500 * time.Millisecond)

		// Register oracle nodes
		fmt.Println("\n   Registering oracle nodes...")
		oracle.RegisterNode("node1", aliceWallet.Address, 500.0)
		oracle.RegisterNode("node2", bobWallet.Address, 300.0)
		oracle.RegisterNode("node3", charlieWallet.Address, 200.0)
		oracle.RegisterNode("node4", minerWallet.Address, 150.0)

		fmt.Printf("   Node 1 (Alice): stake=500 | Node 2 (Bob): stake=300\n")
		fmt.Printf("   Node 3 (Charlie): stake=200 | Node 4 (Miner): stake=150\n")
		time.Sleep(500 * time.Millisecond)

		// Request 1: ETH/USD Price Feed
		fmt.Println("\n   --- Request 1: ETH/USD Price Feed ---")
		req1, err := oracle.CreateRequest(aliceWallet.Address, FeedTypePrice, "ETH/USD", 3, "price_callback")
		if err != nil {
			fmt.Printf("   Error: %v\n", err)
		} else {
			fmt.Printf("   Request created: %s (feed: %s)\n", req1.ID, req1.FeedKey)

			oracle.SubmitResponse(req1.ID, "node1", 3245.50)
			oracle.SubmitResponse(req1.ID, "node2", 3248.00)
			oracle.SubmitResponse(req1.ID, "node3", 3242.75)
			oracle.SubmitResponse(req1.ID, "node4", 3246.80)

			updatedReq, _ := oracle.GetRequest(req1.ID)
			fmt.Printf("   Aggregated ETH/USD: $%.2f (status: %s, sources: %d)\n",
				updatedReq.AggregatedValue, updatedReq.Status, len(updatedReq.DataPoints))
		}
		time.Sleep(500 * time.Millisecond)

		// Request 2: BTC/USD with outlier
		fmt.Println("\n   --- Request 2: BTC/USD with Outlier Detection ---")
		req2, _ := oracle.CreateRequest(bobWallet.Address, FeedTypePrice, "BTC/USD", 3, "price_callback")
		oracle.SubmitResponse(req2.ID, "node1", 67500.00)
		oracle.SubmitResponse(req2.ID, "node2", 67480.00)
		oracle.SubmitResponse(req2.ID, "node3", 99999.00) // outlier
		oracle.SubmitResponse(req2.ID, "node4", 67520.00)

		updatedReq2, _ := oracle.GetRequest(req2.ID)
		fmt.Printf("   BTC/USD: $%.2f (outlier $99,999 filtered out)\n", updatedReq2.AggregatedValue)

		fmt.Println("\n   Node Accuracy After Outlier:")
		for _, nodeID := range []string{"node1", "node2", "node3", "node4"} {
			stats, _ := oracle.GetOracleNodeStatistics(nodeID)
			fmt.Printf("   %s: accuracy=%.2f, responses=%d\n", nodeID, stats["accuracy"], stats["responses"])
		}
		time.Sleep(500 * time.Millisecond)

		// Request 3: Weather
		fmt.Println("\n   --- Request 3: Weather Data Feed ---")
		req3, _ := oracle.CreateRequest(charlieWallet.Address, FeedTypeWeather, "temperature/tokyo", 3, "weather_cb")
		oracle.SubmitResponse(req3.ID, "node1", 22.5)
		oracle.SubmitResponse(req3.ID, "node2", 22.3)
		oracle.SubmitResponse(req3.ID, "node3", 22.7)
		updatedReq3, _ := oracle.GetRequest(req3.ID)
		fmt.Printf("   Tokyo Temperature: %.1f°C (from 3 sources)\n", updatedReq3.AggregatedValue)

		// Subscriptions
		oracle.SubscribeToFeed("ETH/USD", aliceWallet.Address)
		oracle.SubscribeToFeed("ETH/USD", bobWallet.Address)

		ethPrice, _ := oracle.GetFeedValue("ETH/USD")
		btcPrice, _ := oracle.GetFeedValue("BTC/USD")
		fmt.Printf("\n   Latest Feeds: ETH/USD=$%.2f | BTC/USD=$%.2f\n", ethPrice, btcPrice)

		// Statistics
		fmt.Println("\n   Oracle Statistics:")
		stats := oracle.GetOracleStatistics()
		fmt.Printf("   Active Nodes: %d | Total Stake: %.0f\n", stats["active_nodes"], stats["total_stake"])
		fmt.Printf("   Requests: %d | Feeds: %d | Events: %d\n",
			stats["total_requests"], stats["total_feeds"], stats["total_events"])

		fmt.Println("\n   Oracle Integration Features:")
		fmt.Println("   + Decentralized data feeds from multiple oracle nodes")
		fmt.Println("   + Outlier detection via median-based filtering")
		fmt.Println("   + Node accuracy tracking and reputation system")
		fmt.Println("   + Stake-based oracle node registration")
		fmt.Println("   + Feed subscription model for smart contracts")
		fmt.Println("   + Historical data feed storage")
	}

	// Demo: Account Abstraction
	fmt.Println("\n26. Demonstrating Account Abstraction (Smart Contract Wallets)...")

	{
		am := NewAccountManager()

		// Create smart accounts
		fmt.Println("\n   Creating smart accounts...")
		aliceAccount, _ := am.CreateSmartAccount(aliceWallet.Address, AccountTypeMultiSig, 2, 500.0)
		fmt.Printf("   Alice's Smart Wallet: %s\n", aliceAccount.Address[:20]+"...")
		fmt.Printf("   Type: %s | Required Sigs: %d | Daily Limit: %.0f\n",
			aliceAccount.AccountType, aliceAccount.RequiredSigs, aliceAccount.SpendingLimit)
		time.Sleep(500 * time.Millisecond)

		// Add signers and guardians
		am.AddSigner(aliceAccount.Address, bobWallet.Address, aliceWallet.Address)
		am.AddSigner(aliceAccount.Address, charlieWallet.Address, aliceWallet.Address)
		fmt.Printf("\n   Multi-sig signers: Alice, Bob, Charlie (2-of-3)\n")

		am.AddGuardian(aliceAccount.Address, bobWallet.Address, "Bob (friend)", aliceWallet.Address)
		am.AddGuardian(aliceAccount.Address, charlieWallet.Address, "Charlie (family)", aliceWallet.Address)
		am.AddGuardian(aliceAccount.Address, minerWallet.Address, "Miner (backup)", aliceWallet.Address)
		fmt.Printf("   Guardians: Bob, Charlie, Miner (majority for recovery)\n")
		time.Sleep(500 * time.Millisecond)

		// Multi-sig transaction
		fmt.Println("\n   --- Multi-Sig Transaction ---")
		msTx, _ := am.CreateMultiSigTx(aliceAccount.Address, daveWallet.Address, 100.0, aliceWallet.Address)
		fmt.Printf("   Created TX %s: 100.0 to Dave (1/%d sigs)\n", msTx.ID, msTx.Required)

		am.SignMultiSigTx(msTx.ID, bobWallet.Address)
		result, _ := am.ExecuteMultiSigTx(msTx.ID)
		fmt.Printf("   %s\n", result)
		time.Sleep(500 * time.Millisecond)

		// Gasless transaction
		fmt.Println("\n   --- Gasless Transaction (Paymaster) ---")
		paymaster, _ := am.RegisterPaymaster(minerWallet.Address, "DApp Sponsor", 1000.0)
		fmt.Printf("   Paymaster: balance=%.0f\n", paymaster.Balance)

		sponsorResult, _ := am.SponsorTransaction(minerWallet.Address, 0.5)
		fmt.Printf("   %s\n", sponsorResult)

		// Social Recovery
		fmt.Println("\n   --- Social Recovery ---")
		newOwnerWallet, _ := NewWallet()
		recovery, _ := am.InitiateRecovery(aliceAccount.Address, newOwnerWallet.Address, bobWallet.Address)
		fmt.Printf("   Recovery initiated by Bob (ID: %s, need %d approvals)\n", recovery.ID, recovery.RequiredSigs)

		am.ApproveRecovery(recovery.ID, charlieWallet.Address)
		fmt.Printf("   Charlie approved (%d/%d)\n", len(recovery.Approvals), recovery.RequiredSigs)

		execResult, _ := am.ExecuteRecovery(recovery.ID)
		fmt.Printf("   %s\n", execResult)
		time.Sleep(500 * time.Millisecond)

		// Spending limit
		fmt.Println("\n   --- Spending Limit ---")
		bobAccount, _ := am.CreateSmartAccount(bobWallet.Address, AccountTypeSmartWallet, 1, 200.0)
		tx1, _ := am.CreateMultiSigTx(bobAccount.Address, aliceWallet.Address, 150.0, bobWallet.Address)
		am.ExecuteMultiSigTx(tx1.ID)
		fmt.Printf("   Bob sent 150.0 (spent: 150/200 limit)\n")

		_, err = am.CreateMultiSigTx(bobAccount.Address, aliceWallet.Address, 100.0, bobWallet.Address)
		if err != nil {
			fmt.Printf("   Blocked: %v\n", err)
		}

		// Statistics
		fmt.Println("\n   Account Abstraction Statistics:")
		stats := am.GetAccountStatistics()
		fmt.Printf("   Accounts: %d | Multi-Sig TXs: %d | Recoveries: %d | Paymasters: %d\n",
			stats["total_accounts"], stats["total_multisig_txs"], stats["total_recoveries"], stats["total_paymasters"])

		fmt.Println("\n   Account Abstraction Features:")
		fmt.Println("   + Smart Contract Wallets (replacing EOA)")
		fmt.Println("   + Multi-signature transactions (M-of-N)")
		fmt.Println("   + Social recovery via guardians (no seed phrase)")
		fmt.Println("   + Gasless transactions (Paymaster sponsored)")
		fmt.Println("   + Daily spending limits")
		fmt.Println("   + Account locking/unlocking")
	}

	// Demo: Decentralized Identity (DID)
	fmt.Println("\n27. Demonstrating Decentralized Identity (DID) & Verifiable Credentials...")

	{
		registry := NewDIDRegistry()

		// Create DIDs
		fmt.Println("\n   Creating Decentralized Identities...")
		aliceDIDDoc, _ := registry.CreateDID(aliceWallet.Address, "alice_pub_key_hex")
		bobDIDDoc, _ := registry.CreateDID(bobWallet.Address, "bob_pub_key_hex")
		uniDIDDoc, _ := registry.CreateDID(charlieWallet.Address, "uni_pub_key_hex")

		fmt.Printf("   Alice: %s\n", aliceDIDDoc.ID)
		fmt.Printf("   Bob:   %s\n", bobDIDDoc.ID)
		fmt.Printf("   University: %s\n", uniDIDDoc.ID)

		registry.AddService(aliceDIDDoc.ID, aliceWallet.Address, "LinkedDomains", "https://alice.example.com")
		registry.AddService(uniDIDDoc.ID, charlieWallet.Address, "CredentialService", "https://uni.example.com/creds")
		registry.UpdateDID(aliceDIDDoc.ID, aliceWallet.Address, map[string]string{"name": "Alice", "role": "developer"})
		time.Sleep(500 * time.Millisecond)

		// Issue credentials
		fmt.Println("\n   --- Issuing Verifiable Credentials ---")
		degreeCred, _ := registry.IssueCredential(uniDIDDoc.ID, aliceDIDDoc.ID,
			[]string{"UniversityDegree"},
			map[string]interface{}{"degree": "BSc Computer Science", "gpa": "3.8", "year": "2024"}, 365)
		fmt.Printf("   Degree issued to Alice: %s (type: %v)\n", degreeCred.ID, degreeCred.Type)

		certCred, _ := registry.IssueCredential(uniDIDDoc.ID, bobDIDDoc.ID,
			[]string{"ProfessionalCertification"},
			map[string]interface{}{"certification": "Blockchain Developer", "level": "Advanced"}, 180)
		fmt.Printf("   Certification issued to Bob: %s\n", certCred.ID)
		time.Sleep(500 * time.Millisecond)

		// Verify credentials
		fmt.Println("\n   --- Verifying Credentials ---")
		valid, reason, _ := registry.VerifyCredential(degreeCred.ID)
		fmt.Printf("   Alice's degree: valid=%v (%s)\n", valid, reason)

		// Create and verify presentation
		fmt.Println("\n   --- Verifiable Presentation ---")
		presentation, _ := registry.CreatePresentation(aliceDIDDoc.ID, []string{degreeCred.ID})
		fmt.Printf("   Presentation %s: %d credential(s)\n", presentation.ID, len(presentation.Credentials))

		presValid, results, _ := registry.VerifyPresentation(presentation.ID)
		fmt.Printf("   Valid: %v\n", presValid)
		for _, r := range results {
			fmt.Printf("   - %s\n", r)
		}

		// Revoke credential
		fmt.Println("\n   --- Credential Revocation ---")
		registry.RevokeCredential(certCred.ID, uniDIDDoc.ID)
		valid, reason, _ = registry.VerifyCredential(certCred.ID)
		fmt.Printf("   Bob's cert after revocation: valid=%v (%s)\n", valid, reason)

		// Statistics
		fmt.Println("\n   DID Registry Statistics:")
		stats := registry.GetDIDStatistics()
		fmt.Printf("   DIDs: %d | Credentials: %d (active: %d, revoked: %d) | Presentations: %d\n",
			stats["active_dids"], stats["total_credentials"],
			stats["active_credentials"], stats["revoked_credentials"], stats["total_presentations"])

		fmt.Println("\n   DID & Verifiable Credentials Features:")
		fmt.Println("   + W3C-compatible DID Documents")
		fmt.Println("   + Verifiable Credentials with cryptographic proofs")
		fmt.Println("   + Verifiable Presentations for selective disclosure")
		fmt.Println("   + Credential revocation by issuer")
		fmt.Println("   + Service endpoint registration")
	}

	// Demo: Decentralized Storage
	fmt.Println("\n28. Demonstrating Decentralized Storage Protocol...")

	{
		storage := NewDecentralizedStorage(nil) // default config

		// Register storage nodes
		fmt.Println("\n   Registering storage nodes...")
		storage.RegisterStorageNode("store1", aliceWallet.Address, 1024*1024, 100.0) // 1MB
		storage.RegisterStorageNode("store2", bobWallet.Address, 1024*1024, 80.0)
		storage.RegisterStorageNode("store3", charlieWallet.Address, 512*1024, 60.0)  // 512KB
		fmt.Printf("   3 nodes registered (total: 2.5MB capacity)\n")
		time.Sleep(500 * time.Millisecond)

		// Store content
		fmt.Println("\n   --- Storing Content ---")
		obj1, _ := storage.StoreContent(
			[]byte(`{"name": "CryptoKitty #42", "image": "ipfs://Qm...", "rarity": "legendary"}`),
			ContentTypeJSON, aliceWallet.Address,
			map[string]string{"type": "nft_metadata", "collection": "CryptoKitties"},
		)
		fmt.Printf("   NFT Metadata: CID=%s (size: %d bytes, pins: %d)\n", obj1.CID[:20]+"...", obj1.Size, obj1.PinCount)

		obj2, _ := storage.StoreContent(
			[]byte("Smart contract source code: pragma solidity ^0.8.0; contract Token { ... }"),
			ContentTypeFile, bobWallet.Address,
			map[string]string{"type": "source_code", "language": "solidity"},
		)
		fmt.Printf("   Source Code:   CID=%s (size: %d bytes, pins: %d)\n", obj2.CID[:20]+"...", obj2.Size, obj2.PinCount)

		obj3, _ := storage.StoreContent(
			[]byte(`{"proposal": "DAO Upgrade v2", "description": "Upgrade governance to support quadratic voting"}`),
			ContentTypeJSON, charlieWallet.Address,
			map[string]string{"type": "governance", "dao": "LearnChain DAO"},
		)
		fmt.Printf("   DAO Document: CID=%s (size: %d bytes, pins: %d)\n", obj3.CID[:20]+"...", obj3.Size, obj3.PinCount)
		time.Sleep(500 * time.Millisecond)

		// Content-addressable deduplication
		fmt.Println("\n   --- Content Deduplication ---")
		dupObj, _ := storage.StoreContent(
			[]byte(`{"name": "CryptoKitty #42", "image": "ipfs://Qm...", "rarity": "legendary"}`),
			ContentTypeJSON, bobWallet.Address, nil,
		)
		fmt.Printf("   Duplicate stored: same CID=%s (deduplicated)\n", dupObj.CID[:20]+"...")

		// Retrieve content
		fmt.Println("\n   --- Retrieving Content ---")
		retrieved, _ := storage.RetrieveContent(obj1.CID)
		fmt.Printf("   Retrieved: %s\n", string(retrieved.Data[:50])+"...")

		// Pin/Unpin
		fmt.Println("\n   --- Pin Management ---")
		fmt.Printf("   Object pins before: %d\n", obj1.PinCount)
		storage.UnpinContent(obj1.CID, "store3")
		fmt.Printf("   Unpinned from store3, pins now: %d\n", obj1.PinCount)
		storage.PinContent(obj1.CID, "store3")
		fmt.Printf("   Re-pinned to store3, pins now: %d\n", obj1.PinCount)

		// Statistics
		fmt.Println("\n   Decentralized Storage Statistics:")
		stats := storage.GetStorageStatistics()
		fmt.Printf("   Objects: %d | Total Size: %d bytes\n", stats["total_objects"], stats["total_size"])
		fmt.Printf("   Active Nodes: %d | Capacity: %d bytes | Used: %d bytes\n",
			stats["active_nodes"], stats["total_capacity"], stats["total_used"])

		fmt.Println("\n   Decentralized Storage Features:")
		fmt.Println("   + Content-addressable storage (IPFS-like CID)")
		fmt.Println("   + Automatic content deduplication")
		fmt.Println("   + Multi-node replication with configurable replicas")
		fmt.Println("   + Pin/unpin content management")
		fmt.Println("   + Stake-based node registration")
		fmt.Println("   + Content metadata and type tracking")
	}

	// Demo: Virtual Machine
	fmt.Println("\n29. Demonstrating Virtual Machine (Turing Complete EVM-like)...")

	{
		// Program 1: Simple arithmetic (10 + 20) * 3
		fmt.Println("\n   --- Program 1: Arithmetic (10 + 20) * 3 ---")
		prog1, _ := CompileSimple(`
PUSH 10
PUSH 20
ADD
PUSH 3
MUL
RETURN
`)
		vm1 := NewVM(100000, aliceWallet.Address, 0)
		vm1.LoadProgram(prog1)
		fmt.Printf("   Bytecode:\n%s", DisassembleProgram(prog1))

		result1 := vm1.Execute()
		fmt.Printf("   Result: %d | Gas Used: %d | Success: %v\n",
			result1.ReturnValue, result1.GasUsed, result1.Success)
		time.Sleep(500 * time.Millisecond)

		// Program 2: Storage operations (counter)
		fmt.Println("\n   --- Program 2: Storage Counter ---")
		prog2, _ := CompileSimple(`
LOAD counter
PUSH 1
ADD
DUP
STORE counter
RETURN
`)
		vm2 := NewVM(100000, bobWallet.Address, 0)
		vm2.LoadStorage(map[string]int64{"counter": 41})
		vm2.LoadProgram(prog2)
		result2 := vm2.Execute()
		fmt.Printf("   Counter: 41 + 1 = %d | Gas: %d\n", result2.ReturnValue, result2.GasUsed)
		fmt.Printf("   Storage['counter'] = %d\n", vm2.GetStorage("counter"))
		time.Sleep(500 * time.Millisecond)

		// Program 3: Conditional logic (if a > b then a else b)
		fmt.Println("\n   --- Program 3: Conditional (max of 42, 17) ---")
		prog3, _ := CompileSimple(`
PUSH 42
PUSH 17
PUSH 42
PUSH 17
GT
PUSH 8
SWAP
JUMPI
POP
PUSH 17
RETURN
`)
		vm3 := NewVM(100000, charlieWallet.Address, 0)
		vm3.LoadProgram(prog3)
		result3 := vm3.Execute()
		fmt.Printf("   max(42, 17) = %d | Gas: %d\n", result3.ReturnValue, result3.GasUsed)
		time.Sleep(500 * time.Millisecond)

		// Program 4: Logging and environment
		fmt.Println("\n   --- Program 4: Environment & Logging ---")
		prog4, _ := CompileSimple(`
CALLVALUE
LOG
GAS
LOG
PUSH 100
RETURN
`)
		vm4 := NewVM(50000, aliceWallet.Address, 500)
		vm4.LoadProgram(prog4)
		result4 := vm4.Execute()
		fmt.Printf("   Logs: %v\n", result4.Logs)
		fmt.Printf("   Return: %d | Gas: %d\n", result4.ReturnValue, result4.GasUsed)

		// Program 5: Out of gas
		fmt.Println("\n   --- Program 5: Out of Gas ---")
		prog5, _ := CompileSimple(`
PUSH 1
STORE bigkey
PUSH 2
STORE bigkey2
`)
		vm5 := NewVM(25000, aliceWallet.Address, 0)
		vm5.LoadProgram(prog5)
		result5 := vm5.Execute()
		fmt.Printf("   Success: %v | Error: %s | Gas: %d/%d\n",
			result5.Success, result5.Error, result5.GasUsed, int64(25000))

		fmt.Println("\n   Virtual Machine Features:")
		fmt.Println("   + Stack-based architecture (EVM-like)")
		fmt.Println("   + 25+ opcodes: arithmetic, logic, comparison")
		fmt.Println("   + Persistent storage (STORE/LOAD)")
		fmt.Println("   + Volatile memory (MSTORE/MLOAD)")
		fmt.Println("   + Control flow (JUMP/JUMPI)")
		fmt.Println("   + Gas metering with configurable limits")
		fmt.Println("   + Simple assembler/compiler")
		fmt.Println("   + Program disassembly")
	}

	// Demo: Layer 2 Rollups & Plasma
	fmt.Println("\n30. Demonstrating Layer 2 Rollups & Plasma...")

	{
		// Optimistic Rollup
		fmt.Println("\n   --- Optimistic Rollup ---")
		rollup := NewRollup(RollupTypeOptimistic, minerWallet.Address, 3)
		fmt.Printf("   Rollup created: type=%s, sequencer=%s, batch_size=3\n",
			rollup.Type, truncateAddress(rollup.Sequencer))

		// Deposits (L1 -> L2)
		rollup.Deposit(aliceWallet.Address, 1000.0)
		rollup.Deposit(bobWallet.Address, 500.0)
		fmt.Printf("   Deposits: Alice=1000, Bob=500\n")
		time.Sleep(500 * time.Millisecond)

		// L2 Transactions
		fmt.Println("\n   Submitting L2 transactions...")
		rollup.SubmitL2Transaction(aliceWallet.Address, bobWallet.Address, 100.0, 0.01)
		rollup.SubmitL2Transaction(bobWallet.Address, aliceWallet.Address, 50.0, 0.01)
		rollup.SubmitL2Transaction(aliceWallet.Address, charlieWallet.Address, 200.0, 0.02)
		// Batch auto-created at 3 txs

		fmt.Printf("   L2 Balances: Alice=%.2f, Bob=%.2f, Charlie=%.2f\n",
			rollup.GetL2Balance(aliceWallet.Address),
			rollup.GetL2Balance(bobWallet.Address),
			rollup.GetL2Balance(charlieWallet.Address))

		// More transactions for second batch
		rollup.SubmitL2Transaction(charlieWallet.Address, aliceWallet.Address, 50.0, 0.01)
		rollup.SubmitL2Transaction(aliceWallet.Address, bobWallet.Address, 30.0, 0.01)
		rollup.ForceBatch()
		fmt.Printf("   Batches created: %d\n", len(rollup.Batches))
		time.Sleep(500 * time.Millisecond)

		// Finalize first batch
		rollup.FinalizeBatch("batch_0")
		fmt.Printf("   Batch 0 finalized\n")

		// Fraud proof on second batch
		fmt.Println("\n   --- Fraud Proof Challenge ---")
		fp, _ := rollup.SubmitFraudProof("batch_1", charlieWallet.Address, "invalid state transition at tx #2")
		fmt.Printf("   Fraud proof submitted: %s (batch_1 challenged)\n", fp.ID)

		rollup.ResolveFraudProof(fp.ID, false) // Invalid fraud proof
		fmt.Printf("   Fraud proof resolved: invalid (batch restored)\n")

		// Statistics
		stats := rollup.GetRollupStatistics()
		fmt.Printf("\n   Rollup Stats: batches=%d, l2_txs=%d, fraud_proofs=%d\n",
			stats["total_batches"], stats["total_l2_txs"], stats["fraud_proofs"])
		time.Sleep(500 * time.Millisecond)

		// Plasma Chain
		fmt.Println("\n   --- Plasma Chain ---")
		plasma := NewRollup(RollupTypePlasma, minerWallet.Address, 5)
		plasma.Deposit(aliceWallet.Address, 500.0)
		plasma.Deposit(bobWallet.Address, 300.0)

		plasma.SubmitL2Transaction(aliceWallet.Address, bobWallet.Address, 100.0, 0.01)
		plasma.SubmitL2Transaction(bobWallet.Address, aliceWallet.Address, 50.0, 0.01)
		plasmaBlock, _ := plasma.CreatePlasmaBlock(minerWallet.Address)
		fmt.Printf("   Plasma block #%d: %d transactions\n", plasmaBlock.BlockNumber, len(plasmaBlock.Transactions))

		// Exit request
		exit, _ := plasma.RequestExit(aliceWallet.Address, 100.0)
		fmt.Printf("   Exit requested: %s (100.0 coins, status: %s)\n", exit.ID, exit.Status)
		plasma.FinalizeExit(exit.ID)
		fmt.Printf("   Exit finalized\n")

		fmt.Println("\n   Layer 2 Rollups & Plasma Features:")
		fmt.Println("   + Optimistic Rollups with fraud proofs")
		fmt.Println("   + Automatic batch creation from pending txs")
		fmt.Println("   + State root tracking per batch")
		fmt.Println("   + Fraud proof submission and resolution")
		fmt.Println("   + Plasma child chain blocks")
		fmt.Println("   + Exit requests with challenge period")
		fmt.Println("   + L1 deposit to L2 bridging")
	}

	// Demo: Sharding
	fmt.Println("\n31. Demonstrating Sharding Implementation...")

	{
		beacon := NewBeaconChain(4, 3) // 4 shards, 3 validators per shard
		fmt.Printf("\n   Beacon Chain: %d shards, %d validators/shard\n", 4, 3)

		// Add validators
		beacon.AddValidator(aliceWallet.Address)
		beacon.AddValidator(bobWallet.Address)
		beacon.AddValidator(charlieWallet.Address)
		beacon.AddValidator(minerWallet.Address)
		beacon.AddValidator(daveWallet.Address)
		fmt.Printf("   Validators registered: 5\n")

		// Assign validators
		beacon.AssignValidators()
		fmt.Printf("   Validators assigned to shards (epoch %d)\n", beacon.Epoch)
		time.Sleep(500 * time.Millisecond)

		// Deposit to shards
		fmt.Println("\n   Depositing funds (auto-routed to shards by address)...")
		beacon.Deposit(aliceWallet.Address, 1000.0)
		beacon.Deposit(bobWallet.Address, 500.0)
		beacon.Deposit(charlieWallet.Address, 300.0)
		beacon.Deposit(daveWallet.Address, 200.0)

		aliceShard := beacon.GetShardForAddress(aliceWallet.Address)
		bobShard := beacon.GetShardForAddress(bobWallet.Address)
		fmt.Printf("   Alice -> Shard %d (1000.0) | Bob -> Shard %d (500.0)\n", aliceShard, bobShard)

		// Intra-shard and cross-shard transactions
		fmt.Println("\n   Submitting transactions (intra & cross-shard)...")
		tx1, _ := beacon.SubmitTransaction(aliceWallet.Address, bobWallet.Address, 100.0)
		if tx1 != nil {
			txType := "intra-shard"
			if tx1.CrossShard {
				txType = "cross-shard"
			}
			fmt.Printf("   TX1: Alice->Bob 100.0 (%s)\n", txType)
		}

		tx2, _ := beacon.SubmitTransaction(bobWallet.Address, charlieWallet.Address, 50.0)
		if tx2 != nil {
			txType := "intra-shard"
			if tx2.CrossShard {
				txType = "cross-shard"
			}
			fmt.Printf("   TX2: Bob->Charlie 50.0 (%s)\n", txType)
		}

		tx3, _ := beacon.SubmitTransaction(charlieWallet.Address, daveWallet.Address, 25.0)
		if tx3 != nil {
			txType := "intra-shard"
			if tx3.CrossShard {
				txType = "cross-shard"
			}
			fmt.Printf("   TX3: Charlie->Dave 25.0 (%s)\n", txType)
		}
		time.Sleep(500 * time.Millisecond)

		// Create shard blocks
		fmt.Println("\n   Creating shard blocks...")
		for i := 0; i < 4; i++ {
			block, err := beacon.CreateShardBlock(ShardID(i), aliceWallet.Address)
			if err == nil {
				fmt.Printf("   Shard %d: Block #%d (%d txs)\n", i, block.BlockNumber, len(block.Transactions))
			}
		}

		// Advance epoch
		beacon.AdvanceEpoch()
		fmt.Printf("\n   Advanced to epoch %d (validators reshuffled)\n", beacon.Epoch)

		// Balances
		fmt.Printf("\n   Balances: Alice=%.0f, Bob=%.0f, Charlie=%.0f, Dave=%.0f\n",
			beacon.GetShardBalance(aliceWallet.Address),
			beacon.GetShardBalance(bobWallet.Address),
			beacon.GetShardBalance(charlieWallet.Address),
			beacon.GetShardBalance(daveWallet.Address))

		// Statistics
		stats := beacon.GetShardingStatistics()
		fmt.Printf("\n   Sharding Stats: shards=%d, epoch=%d, cross_shard_txs=%d\n",
			stats["num_shards"], stats["epoch"], stats["cross_shard_txs"])

		fmt.Println("\n   Sharding Features:")
		fmt.Println("   + Beacon chain coordination")
		fmt.Println("   + Address-based shard assignment")
		fmt.Println("   + Epoch-based validator rotation")
		fmt.Println("   + Cross-shard transactions with receipts")
		fmt.Println("   + Per-shard block creation")
		fmt.Println("   + Parallel transaction processing")
	}

	fmt.Println("\n=== Demo Complete ===")
}
