package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"math"
	"sort"
	"sync"
	"time"
)

// DataFeedType represents the type of data feed
type DataFeedType string

const (
	FeedTypePrice   DataFeedType = "price"
	FeedTypeWeather DataFeedType = "weather"
	FeedTypeRandom  DataFeedType = "random"
	FeedTypeCustom  DataFeedType = "custom"
)

// OracleRequestStatus represents the status of an oracle request
type OracleRequestStatus string

const (
	OracleRequestPending   OracleRequestStatus = "pending"
	OracleRequestFulfilled OracleRequestStatus = "fulfilled"
	OracleRequestFailed    OracleRequestStatus = "failed"
	OracleRequestExpired   OracleRequestStatus = "expired"
)

// OracleNode represents a data provider node
type OracleNode struct {
	ID        string
	Address   string
	Stake     float64
	IsActive  bool
	Accuracy  float64 // Historical accuracy score (0.0-1.0)
	Responses int     // Total responses submitted
}

// DataPoint represents a single data submission from an oracle node
type DataPoint struct {
	NodeID    string
	Value     float64
	Timestamp time.Time
	Signature string
}

// OracleRequest represents a request for off-chain data
type OracleRequest struct {
	ID              string
	Requester       string
	FeedType        DataFeedType
	FeedKey         string // e.g., "ETH/USD", "temperature/tokyo"
	Status          OracleRequestStatus
	DataPoints      []*DataPoint
	AggregatedValue float64
	MinResponses    int
	CreatedAt       time.Time
	ExpiresAt       time.Time
	CallbackData    string // Contract address or callback info
}

// DataFeed represents a continuous data feed
type DataFeed struct {
	Key         string
	FeedType    DataFeedType
	Description string
	LatestValue float64
	UpdatedAt   time.Time
	History     []*DataFeedEntry
	Subscribers []string // Addresses subscribed to this feed
}

// DataFeedEntry represents a historical data entry
type DataFeedEntry struct {
	Value     float64
	Timestamp time.Time
	Sources   int // Number of oracle nodes that contributed
}

// OracleEvent represents an oracle system event
type OracleEvent struct {
	Type      string
	Timestamp time.Time
	Data      map[string]interface{}
}

// Oracle represents the oracle system
type Oracle struct {
	Nodes    map[string]*OracleNode
	Requests map[string]*OracleRequest
	Feeds    map[string]*DataFeed
	Events   []*OracleEvent
	Config   *OracleConfig
	mu       sync.RWMutex
}

// OracleConfig holds oracle system configuration
type OracleConfig struct {
	MinNodes          int           // Minimum oracle nodes required for aggregation
	MaxDeviation      float64       // Maximum allowed deviation from median (percentage)
	RequestTimeout    time.Duration // How long a request stays active
	MinStake          float64       // Minimum stake to be an oracle node
	RewardPerResponse float64       // Reward per valid response
}

// NewOracle creates a new oracle system
func NewOracle(config *OracleConfig) *Oracle {
	if config == nil {
		config = DefaultOracleConfig()
	}

	oracle := &Oracle{
		Nodes:    make(map[string]*OracleNode),
		Requests: make(map[string]*OracleRequest),
		Feeds:    make(map[string]*DataFeed),
		Events:   make([]*OracleEvent, 0),
		Config:   config,
	}

	oracle.emitEvent("oracle_created", map[string]interface{}{
		"min_nodes":     config.MinNodes,
		"max_deviation": config.MaxDeviation,
	})

	return oracle
}

// DefaultOracleConfig returns sensible default configuration
func DefaultOracleConfig() *OracleConfig {
	return &OracleConfig{
		MinNodes:          3,
		MaxDeviation:      0.1, // 10% max deviation from median
		RequestTimeout:    5 * time.Minute,
		MinStake:          100.0,
		RewardPerResponse: 1.0,
	}
}

// RegisterNode registers a new oracle node
func (o *Oracle) RegisterNode(id, address string, stake float64) error {
	o.mu.Lock()
	defer o.mu.Unlock()

	if id == "" || address == "" {
		return fmt.Errorf("node ID and address cannot be empty")
	}
	if stake < o.Config.MinStake {
		return fmt.Errorf("insufficient stake: need %.2f, have %.2f", o.Config.MinStake, stake)
	}
	if _, exists := o.Nodes[id]; exists {
		return fmt.Errorf("node %s already registered", id)
	}

	o.Nodes[id] = &OracleNode{
		ID:       id,
		Address:  address,
		Stake:    stake,
		IsActive: true,
		Accuracy: 1.0,
	}

	o.emitEventLocked("node_registered", map[string]interface{}{
		"node_id": id,
		"address": address,
		"stake":   stake,
	})

	return nil
}

// DeactivateNode deactivates an oracle node
func (o *Oracle) DeactivateNode(nodeID string) error {
	o.mu.Lock()
	defer o.mu.Unlock()

	node, exists := o.Nodes[nodeID]
	if !exists {
		return fmt.Errorf("node %s not found", nodeID)
	}

	node.IsActive = false
	return nil
}

// getActiveNodes returns active nodes (caller must hold lock)
func (o *Oracle) getActiveNodes() []*OracleNode {
	nodes := make([]*OracleNode, 0)
	for _, node := range o.Nodes {
		if node.IsActive {
			nodes = append(nodes, node)
		}
	}
	return nodes
}

// generateOracleRequestID generates a unique request ID
func generateOracleRequestID(requester, feedKey string) string {
	data := fmt.Sprintf("%s%s%d", requester, feedKey, time.Now().UnixNano())
	hash := sha256.Sum256([]byte(data))
	return hex.EncodeToString(hash[:])[:16]
}

// CreateRequest creates a new data request
func (o *Oracle) CreateRequest(requester string, feedType DataFeedType, feedKey string, minResponses int, callbackData string) (*OracleRequest, error) {
	o.mu.Lock()
	defer o.mu.Unlock()

	activeNodes := o.getActiveNodes()
	if len(activeNodes) < o.Config.MinNodes {
		return nil, fmt.Errorf("not enough active oracle nodes: need %d, have %d", o.Config.MinNodes, len(activeNodes))
	}

	if minResponses < o.Config.MinNodes {
		minResponses = o.Config.MinNodes
	}

	requestID := generateOracleRequestID(requester, feedKey)
	now := time.Now()

	request := &OracleRequest{
		ID:           requestID,
		Requester:    requester,
		FeedType:     feedType,
		FeedKey:      feedKey,
		Status:       OracleRequestPending,
		DataPoints:   make([]*DataPoint, 0),
		MinResponses: minResponses,
		CreatedAt:    now,
		ExpiresAt:    now.Add(o.Config.RequestTimeout),
		CallbackData: callbackData,
	}

	o.Requests[requestID] = request

	o.emitEventLocked("request_created", map[string]interface{}{
		"request_id":    requestID,
		"requester":     requester,
		"feed_type":     feedType,
		"feed_key":      feedKey,
		"min_responses": minResponses,
	})

	return request, nil
}

// SubmitResponse submits a data response from an oracle node
func (o *Oracle) SubmitResponse(requestID, nodeID string, value float64) error {
	o.mu.Lock()
	defer o.mu.Unlock()

	// Validate node
	node, exists := o.Nodes[nodeID]
	if !exists || !node.IsActive {
		return fmt.Errorf("node %s is not active", nodeID)
	}

	// Validate request
	request, exists := o.Requests[requestID]
	if !exists {
		return fmt.Errorf("request %s not found", requestID)
	}

	if request.Status != OracleRequestPending {
		return fmt.Errorf("request %s is not pending (status: %s)", requestID, request.Status)
	}

	// Check if node already submitted
	for _, dp := range request.DataPoints {
		if dp.NodeID == nodeID {
			return fmt.Errorf("node %s already submitted a response for request %s", nodeID, requestID)
		}
	}

	// Create signature (simplified)
	sigData := fmt.Sprintf("%s%s%.8f", requestID, nodeID, value)
	sigHash := sha256.Sum256([]byte(sigData))
	signature := hex.EncodeToString(sigHash[:])[:32]

	dataPoint := &DataPoint{
		NodeID:    nodeID,
		Value:     value,
		Timestamp: time.Now(),
		Signature: signature,
	}

	request.DataPoints = append(request.DataPoints, dataPoint)
	node.Responses++

	o.emitEventLocked("response_submitted", map[string]interface{}{
		"request_id": requestID,
		"node_id":    nodeID,
		"value":      value,
		"total":      len(request.DataPoints),
	})

	// Auto-aggregate if enough responses
	if len(request.DataPoints) >= request.MinResponses {
		o.aggregateResponsesLocked(request)
	}

	return nil
}

// aggregateResponsesLocked aggregates data points (caller must hold lock)
func (o *Oracle) aggregateResponsesLocked(request *OracleRequest) {
	if len(request.DataPoints) == 0 {
		request.Status = OracleRequestFailed
		return
	}

	// Extract values
	values := make([]float64, len(request.DataPoints))
	for i, dp := range request.DataPoints {
		values[i] = dp.Value
	}

	// Calculate median
	median := calculateMedian(values)

	// Filter outliers (values deviating more than MaxDeviation from median)
	validValues := make([]float64, 0)
	validNodes := make([]string, 0)
	invalidNodes := make([]string, 0)

	for _, dp := range request.DataPoints {
		if median == 0 {
			validValues = append(validValues, dp.Value)
			validNodes = append(validNodes, dp.NodeID)
			continue
		}
		deviation := math.Abs(dp.Value-median) / math.Abs(median)
		if deviation <= o.Config.MaxDeviation {
			validValues = append(validValues, dp.Value)
			validNodes = append(validNodes, dp.NodeID)
		} else {
			invalidNodes = append(invalidNodes, dp.NodeID)
		}
	}

	if len(validValues) == 0 {
		request.Status = OracleRequestFailed
		return
	}

	// Calculate weighted average of valid values
	aggregated := calculateMean(validValues)
	request.AggregatedValue = aggregated
	request.Status = OracleRequestFulfilled

	// Update node accuracy
	for _, nodeID := range validNodes {
		if node, exists := o.Nodes[nodeID]; exists {
			node.Accuracy = math.Min(1.0, node.Accuracy+0.01)
		}
	}
	for _, nodeID := range invalidNodes {
		if node, exists := o.Nodes[nodeID]; exists {
			node.Accuracy = math.Max(0.0, node.Accuracy-0.05)
		}
	}

	// Update data feed
	o.updateFeedLocked(request.FeedKey, request.FeedType, aggregated, len(validValues))

	o.emitEventLocked("request_fulfilled", map[string]interface{}{
		"request_id":       request.ID,
		"aggregated_value": aggregated,
		"valid_sources":    len(validValues),
		"invalid_sources":  len(invalidNodes),
	})
}

// updateFeedLocked updates a data feed (caller must hold lock)
func (o *Oracle) updateFeedLocked(feedKey string, feedType DataFeedType, value float64, sources int) {
	feed, exists := o.Feeds[feedKey]
	if !exists {
		feed = &DataFeed{
			Key:         feedKey,
			FeedType:    feedType,
			Description: fmt.Sprintf("%s data feed for %s", feedType, feedKey),
			History:     make([]*DataFeedEntry, 0),
			Subscribers: make([]string, 0),
		}
		o.Feeds[feedKey] = feed
	}

	now := time.Now()
	feed.LatestValue = value
	feed.UpdatedAt = now
	feed.History = append(feed.History, &DataFeedEntry{
		Value:     value,
		Timestamp: now,
		Sources:   sources,
	})

	// Keep last 100 entries
	if len(feed.History) > 100 {
		feed.History = feed.History[len(feed.History)-100:]
	}
}

// SubscribeToFeed subscribes an address to a data feed
func (o *Oracle) SubscribeToFeed(feedKey, subscriber string) error {
	o.mu.Lock()
	defer o.mu.Unlock()

	feed, exists := o.Feeds[feedKey]
	if !exists {
		feed = &DataFeed{
			Key:         feedKey,
			Description: fmt.Sprintf("Data feed for %s", feedKey),
			History:     make([]*DataFeedEntry, 0),
			Subscribers: make([]string, 0),
		}
		o.Feeds[feedKey] = feed
	}

	for _, sub := range feed.Subscribers {
		if sub == subscriber {
			return fmt.Errorf("address %s already subscribed to %s", truncateAddress(subscriber), feedKey)
		}
	}

	feed.Subscribers = append(feed.Subscribers, subscriber)

	o.emitEventLocked("feed_subscribed", map[string]interface{}{
		"feed_key":   feedKey,
		"subscriber": subscriber,
	})

	return nil
}

// GetFeedValue returns the latest value for a data feed
func (o *Oracle) GetFeedValue(feedKey string) (float64, error) {
	o.mu.RLock()
	defer o.mu.RUnlock()

	feed, exists := o.Feeds[feedKey]
	if !exists {
		return 0, fmt.Errorf("feed %s not found", feedKey)
	}

	if feed.UpdatedAt.IsZero() {
		return 0, fmt.Errorf("feed %s has no data yet", feedKey)
	}

	return feed.LatestValue, nil
}

// GetFeedHistory returns historical data for a feed
func (o *Oracle) GetFeedHistory(feedKey string, limit int) ([]*DataFeedEntry, error) {
	o.mu.RLock()
	defer o.mu.RUnlock()

	feed, exists := o.Feeds[feedKey]
	if !exists {
		return nil, fmt.Errorf("feed %s not found", feedKey)
	}

	if limit <= 0 || limit > len(feed.History) {
		limit = len(feed.History)
	}

	start := len(feed.History) - limit
	result := make([]*DataFeedEntry, limit)
	copy(result, feed.History[start:])
	return result, nil
}

// GetRequest returns a request by ID
func (o *Oracle) GetRequest(requestID string) (*OracleRequest, error) {
	o.mu.RLock()
	defer o.mu.RUnlock()

	request, exists := o.Requests[requestID]
	if !exists {
		return nil, fmt.Errorf("request %s not found", requestID)
	}
	return request, nil
}

// GetNodeStatistics returns statistics for an oracle node
func (o *Oracle) GetOracleNodeStatistics(nodeID string) (map[string]interface{}, error) {
	o.mu.RLock()
	defer o.mu.RUnlock()

	node, exists := o.Nodes[nodeID]
	if !exists {
		return nil, fmt.Errorf("node %s not found", nodeID)
	}

	return map[string]interface{}{
		"id":        node.ID,
		"address":   node.Address,
		"stake":     node.Stake,
		"is_active": node.IsActive,
		"accuracy":  node.Accuracy,
		"responses": node.Responses,
	}, nil
}

// GetOracleStatistics returns overall oracle system statistics
func (o *Oracle) GetOracleStatistics() map[string]interface{} {
	o.mu.RLock()
	defer o.mu.RUnlock()

	activeNodes := 0
	totalStake := 0.0
	for _, node := range o.Nodes {
		if node.IsActive {
			activeNodes++
			totalStake += node.Stake
		}
	}

	requestsByStatus := make(map[string]int)
	for _, req := range o.Requests {
		requestsByStatus[string(req.Status)]++
	}

	return map[string]interface{}{
		"total_nodes":        len(o.Nodes),
		"active_nodes":       activeNodes,
		"total_stake":        totalStake,
		"total_requests":     len(o.Requests),
		"requests_by_status": requestsByStatus,
		"total_feeds":        len(o.Feeds),
		"total_events":       len(o.Events),
	}
}

// Helper: calculate median
func calculateMedian(values []float64) float64 {
	if len(values) == 0 {
		return 0
	}

	sorted := make([]float64, len(values))
	copy(sorted, values)
	sort.Float64s(sorted)

	n := len(sorted)
	if n%2 == 0 {
		return (sorted[n/2-1] + sorted[n/2]) / 2
	}
	return sorted[n/2]
}

// Helper: calculate mean
func calculateMean(values []float64) float64 {
	if len(values) == 0 {
		return 0
	}

	sum := 0.0
	for _, v := range values {
		sum += v
	}
	return sum / float64(len(values))
}

// emitEvent records an oracle event (caller must NOT hold the lock)
func (o *Oracle) emitEvent(eventType string, data map[string]interface{}) {
	o.mu.Lock()
	defer o.mu.Unlock()
	o.Events = append(o.Events, &OracleEvent{
		Type:      eventType,
		Timestamp: time.Now(),
		Data:      data,
	})
}

// emitEventLocked records an oracle event (caller must already hold the lock)
func (o *Oracle) emitEventLocked(eventType string, data map[string]interface{}) {
	o.Events = append(o.Events, &OracleEvent{
		Type:      eventType,
		Timestamp: time.Now(),
		Data:      data,
	})
}

// GetEvents returns all oracle events
func (o *Oracle) GetEvents() []*OracleEvent {
	o.mu.RLock()
	defer o.mu.RUnlock()

	events := make([]*OracleEvent, len(o.Events))
	copy(events, o.Events)
	return events
}
