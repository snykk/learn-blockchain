package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"sync"
	"time"
)

// StorageNodeStatus represents the status of a storage node
type StorageNodeStatus string

const (
	StorageNodeActive   StorageNodeStatus = "active"
	StorageNodeInactive StorageNodeStatus = "inactive"
)

// ContentType represents the type of stored content
type ContentType string

const (
	ContentTypeFile     ContentType = "file"
	ContentTypeJSON     ContentType = "json"
	ContentTypeMetadata ContentType = "metadata"
)

// ContentObject represents a piece of content stored in the system
type ContentObject struct {
	CID         string
	ContentType ContentType
	Size        int64
	Data        []byte
	Uploader    string
	PinCount    int
	Pinners     []string
	CreatedAt   time.Time
	Metadata    map[string]string
}

// StorageNode represents a node providing storage capacity
type StorageNode struct {
	ID              string
	Address         string
	Status          StorageNodeStatus
	Capacity        int64
	Used            int64
	PinnedContent   []string
	Stake           float64
	ReputationScore float64
	JoinedAt        time.Time
}

// PinRequest represents a request to pin content
type PinRequest struct {
	CID         string
	Requester   string
	MinReplicas int
	CurrentPins int
	Status      string
	CreatedAt   time.Time
}

// StorageEvent represents a storage system event
type StorageEvent struct {
	Type      string
	Timestamp time.Time
	Data      map[string]interface{}
}

// DecentralizedStorage represents the IPFS-like storage system
type DecentralizedStorage struct {
	Objects     map[string]*ContentObject
	Nodes       map[string]*StorageNode
	PinRequests map[string]*PinRequest
	Events      []*StorageEvent
	Config      *StorageConfig
	mu          sync.RWMutex
}

// StorageConfig holds storage system configuration
type StorageConfig struct {
	DefaultReplicas int
	MaxContentSize  int64
	MinNodeStake    float64
	RewardPerPin    float64
}

// NewDecentralizedStorage creates a new storage system
func NewDecentralizedStorage(config *StorageConfig) *DecentralizedStorage {
	if config == nil {
		config = &StorageConfig{
			DefaultReplicas: 3,
			MaxContentSize:  10 * 1024 * 1024,
			MinNodeStake:    50.0,
			RewardPerPin:    0.1,
		}
	}

	return &DecentralizedStorage{
		Objects:     make(map[string]*ContentObject),
		Nodes:       make(map[string]*StorageNode),
		PinRequests: make(map[string]*PinRequest),
		Events:      make([]*StorageEvent, 0),
		Config:      config,
	}
}

// calculateCID calculates the Content Identifier (hash) for data
func calculateCID(data []byte) string {
	hash := sha256.Sum256(data)
	return "Qm" + hex.EncodeToString(hash[:])[:44]
}

// RegisterStorageNode registers a new storage node
func (ds *DecentralizedStorage) RegisterStorageNode(id, address string, capacity int64, stake float64) error {
	ds.mu.Lock()
	defer ds.mu.Unlock()

	if stake < ds.Config.MinNodeStake {
		return fmt.Errorf("insufficient stake: need %.2f, have %.2f", ds.Config.MinNodeStake, stake)
	}
	if _, exists := ds.Nodes[id]; exists {
		return fmt.Errorf("node %s already registered", id)
	}

	ds.Nodes[id] = &StorageNode{
		ID:              id,
		Address:         address,
		Status:          StorageNodeActive,
		Capacity:        capacity,
		Used:            0,
		PinnedContent:   make([]string, 0),
		Stake:           stake,
		ReputationScore: 1.0,
		JoinedAt:        time.Now(),
	}

	ds.emitEventLocked("node_registered", map[string]interface{}{
		"node_id": id, "capacity": capacity, "stake": stake,
	})
	return nil
}

// StoreContent stores content in the decentralized storage
func (ds *DecentralizedStorage) StoreContent(data []byte, contentType ContentType, uploader string, metadata map[string]string) (*ContentObject, error) {
	ds.mu.Lock()
	defer ds.mu.Unlock()

	if int64(len(data)) > ds.Config.MaxContentSize {
		return nil, fmt.Errorf("content too large: %d bytes (max: %d)", len(data), ds.Config.MaxContentSize)
	}

	cid := calculateCID(data)

	// Content-addressable deduplication
	if existing, exists := ds.Objects[cid]; exists {
		return existing, nil
	}

	if metadata == nil {
		metadata = make(map[string]string)
	}

	obj := &ContentObject{
		CID:         cid,
		ContentType: contentType,
		Size:        int64(len(data)),
		Data:        data,
		Uploader:    uploader,
		PinCount:    0,
		Pinners:     make([]string, 0),
		CreatedAt:   time.Now(),
		Metadata:    metadata,
	}

	ds.Objects[cid] = obj
	ds.autoPinLocked(obj)

	ds.emitEventLocked("content_stored", map[string]interface{}{
		"cid": cid, "size": obj.Size, "type": contentType, "uploader": uploader,
	})
	return obj, nil
}

// autoPinLocked pins content to available nodes (caller must hold lock)
func (ds *DecentralizedStorage) autoPinLocked(obj *ContentObject) {
	pinned := 0
	for _, node := range ds.Nodes {
		if node.Status != StorageNodeActive || node.Used+obj.Size > node.Capacity {
			continue
		}
		if pinned >= ds.Config.DefaultReplicas {
			break
		}
		node.PinnedContent = append(node.PinnedContent, obj.CID)
		node.Used += obj.Size
		obj.Pinners = append(obj.Pinners, node.ID)
		obj.PinCount++
		pinned++
	}
}

// RetrieveContent retrieves content by CID
func (ds *DecentralizedStorage) RetrieveContent(cid string) (*ContentObject, error) {
	ds.mu.RLock()
	defer ds.mu.RUnlock()

	obj, exists := ds.Objects[cid]
	if !exists {
		return nil, fmt.Errorf("content %s not found", cid)
	}
	return obj, nil
}

// PinContent pins content to a specific node
func (ds *DecentralizedStorage) PinContent(cid, nodeID string) error {
	ds.mu.Lock()
	defer ds.mu.Unlock()

	obj, exists := ds.Objects[cid]
	if !exists {
		return fmt.Errorf("content %s not found", cid)
	}

	node, exists := ds.Nodes[nodeID]
	if !exists || node.Status != StorageNodeActive {
		return fmt.Errorf("node %s not available", nodeID)
	}

	for _, pinnerID := range obj.Pinners {
		if pinnerID == nodeID {
			return fmt.Errorf("content already pinned on node %s", nodeID)
		}
	}

	if node.Used+obj.Size > node.Capacity {
		return fmt.Errorf("node %s has insufficient capacity", nodeID)
	}

	node.PinnedContent = append(node.PinnedContent, cid)
	node.Used += obj.Size
	obj.Pinners = append(obj.Pinners, nodeID)
	obj.PinCount++

	ds.emitEventLocked("content_pinned", map[string]interface{}{"cid": cid, "node_id": nodeID})
	return nil
}

// UnpinContent unpins content from a specific node
func (ds *DecentralizedStorage) UnpinContent(cid, nodeID string) error {
	ds.mu.Lock()
	defer ds.mu.Unlock()

	obj, exists := ds.Objects[cid]
	if !exists {
		return fmt.Errorf("content %s not found", cid)
	}

	node, exists := ds.Nodes[nodeID]
	if !exists {
		return fmt.Errorf("node %s not found", nodeID)
	}

	found := false
	newPinners := make([]string, 0)
	for _, p := range obj.Pinners {
		if p == nodeID {
			found = true
		} else {
			newPinners = append(newPinners, p)
		}
	}
	if !found {
		return fmt.Errorf("content not pinned on node %s", nodeID)
	}
	obj.Pinners = newPinners
	obj.PinCount--

	newPinned := make([]string, 0)
	for _, c := range node.PinnedContent {
		if c != cid {
			newPinned = append(newPinned, c)
		}
	}
	node.PinnedContent = newPinned
	node.Used -= obj.Size

	return nil
}

// GetContentInfo returns content info by CID
func (ds *DecentralizedStorage) GetContentInfo(cid string) (map[string]interface{}, error) {
	ds.mu.RLock()
	defer ds.mu.RUnlock()

	obj, exists := ds.Objects[cid]
	if !exists {
		return nil, fmt.Errorf("content %s not found", cid)
	}

	return map[string]interface{}{
		"cid":       obj.CID,
		"type":      obj.ContentType,
		"size":      obj.Size,
		"uploader":  obj.Uploader,
		"pin_count": obj.PinCount,
		"pinners":   obj.Pinners,
		"metadata":  obj.Metadata,
	}, nil
}

// GetStorageStatistics returns overall storage statistics
func (ds *DecentralizedStorage) GetStorageStatistics() map[string]interface{} {
	ds.mu.RLock()
	defer ds.mu.RUnlock()

	activeNodes := 0
	totalCapacity := int64(0)
	totalUsed := int64(0)
	for _, node := range ds.Nodes {
		if node.Status == StorageNodeActive {
			activeNodes++
			totalCapacity += node.Capacity
			totalUsed += node.Used
		}
	}

	totalSize := int64(0)
	for _, obj := range ds.Objects {
		totalSize += obj.Size
	}

	return map[string]interface{}{
		"total_objects":   len(ds.Objects),
		"total_size":     totalSize,
		"active_nodes":   activeNodes,
		"total_capacity": totalCapacity,
		"total_used":     totalUsed,
		"total_events":   len(ds.Events),
	}
}

// emitEventLocked records a storage event (caller must hold lock)
func (ds *DecentralizedStorage) emitEventLocked(eventType string, data map[string]interface{}) {
	ds.Events = append(ds.Events, &StorageEvent{
		Type:      eventType,
		Timestamp: time.Now(),
		Data:      data,
	})
}
