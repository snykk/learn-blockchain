package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"sync"
	"time"
)

// DIDMethod represents the DID method
type DIDMethod string

const (
	DIDMethodLearnChain DIDMethod = "learnchain"
)

// CredentialStatus represents the status of a verifiable credential
type CredentialStatus string

const (
	CredentialActive  CredentialStatus = "active"
	CredentialRevoked CredentialStatus = "revoked"
	CredentialExpired CredentialStatus = "expired"
)

// DIDDocument represents a W3C DID Document
type DIDDocument struct {
	ID                 string
	Controller         string
	VerificationMethod []*VerificationMethodDID
	Authentication     []string
	Service            []*ServiceEndpoint
	Created            time.Time
	Updated            time.Time
	Active             bool
	Metadata           map[string]string
}

// VerificationMethodDID represents a public key for verification
type VerificationMethodDID struct {
	ID         string
	Type       string
	Controller string
	PublicKey  string
}

// ServiceEndpoint represents a service associated with the DID
type ServiceEndpoint struct {
	ID              string
	Type            string
	ServiceEndpoint string
}

// VerifiableCredential represents a W3C Verifiable Credential
type VerifiableCredential struct {
	ID             string
	Type           []string
	Issuer         string
	Subject        string
	IssuanceDate   time.Time
	ExpirationDate time.Time
	Claims         map[string]interface{}
	Proof          *CredentialProof
	Status         CredentialStatus
}

// CredentialProof represents the proof of a verifiable credential
type CredentialProof struct {
	Type               string
	Created            time.Time
	VerificationMethod string
	ProofValue         string
}

// VerifiablePresentation represents a collection of credentials presented by a holder
type VerifiablePresentation struct {
	ID          string
	Holder      string
	Credentials []*VerifiableCredential
	Proof       *CredentialProof
	CreatedAt   time.Time
}

// DIDEvent represents a DID system event
type DIDEvent struct {
	Type      string
	Timestamp time.Time
	Data      map[string]interface{}
}

// DIDRegistry manages DIDs and Verifiable Credentials
type DIDRegistry struct {
	DIDs          map[string]*DIDDocument
	Credentials   map[string]*VerifiableCredential
	Presentations map[string]*VerifiablePresentation
	Revocations   map[string]bool
	Events        []*DIDEvent
	mu            sync.RWMutex
}

// NewDIDRegistry creates a new DID registry
func NewDIDRegistry() *DIDRegistry {
	return &DIDRegistry{
		DIDs:          make(map[string]*DIDDocument),
		Credentials:   make(map[string]*VerifiableCredential),
		Presentations: make(map[string]*VerifiablePresentation),
		Revocations:   make(map[string]bool),
		Events:        make([]*DIDEvent, 0),
	}
}

// generateDID generates a DID from an address
func generateDID(address string) string {
	hash := sha256.Sum256([]byte(address))
	return fmt.Sprintf("did:%s:%s", DIDMethodLearnChain, hex.EncodeToString(hash[:])[:20])
}

// generateCredentialID generates a unique credential ID
func generateCredentialID(issuer, subject string) string {
	data := fmt.Sprintf("vc_%s_%s_%d", issuer, subject, time.Now().UnixNano())
	hash := sha256.Sum256([]byte(data))
	return hex.EncodeToString(hash[:])[:16]
}

// CreateDID creates a new DID Document
func (r *DIDRegistry) CreateDID(controller, publicKey string) (*DIDDocument, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if controller == "" {
		return nil, fmt.Errorf("controller address cannot be empty")
	}

	did := generateDID(controller)
	if _, exists := r.DIDs[did]; exists {
		return nil, fmt.Errorf("DID %s already exists", did)
	}

	now := time.Now()
	verMethod := &VerificationMethodDID{
		ID:         did + "#key-1",
		Type:       "EcdsaSecp256k1VerificationKey2019",
		Controller: did,
		PublicKey:  publicKey,
	}

	doc := &DIDDocument{
		ID:                 did,
		Controller:         controller,
		VerificationMethod: []*VerificationMethodDID{verMethod},
		Authentication:     []string{did + "#key-1"},
		Service:            make([]*ServiceEndpoint, 0),
		Created:            now,
		Updated:            now,
		Active:             true,
		Metadata:           make(map[string]string),
	}

	r.DIDs[did] = doc
	r.emitEventLocked("did_created", map[string]interface{}{"did": did, "controller": controller})
	return doc, nil
}

// ResolveDID resolves a DID to its document
func (r *DIDRegistry) ResolveDID(did string) (*DIDDocument, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	doc, exists := r.DIDs[did]
	if !exists {
		return nil, fmt.Errorf("DID %s not found", did)
	}
	return doc, nil
}

// UpdateDID updates a DID document metadata
func (r *DIDRegistry) UpdateDID(did, caller string, metadata map[string]string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	doc, exists := r.DIDs[did]
	if !exists {
		return fmt.Errorf("DID %s not found", did)
	}
	if doc.Controller != caller {
		return fmt.Errorf("only the controller can update this DID")
	}

	for k, v := range metadata {
		doc.Metadata[k] = v
	}
	doc.Updated = time.Now()
	return nil
}

// DeactivateDID deactivates a DID
func (r *DIDRegistry) DeactivateDID(did, caller string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	doc, exists := r.DIDs[did]
	if !exists {
		return fmt.Errorf("DID %s not found", did)
	}
	if doc.Controller != caller {
		return fmt.Errorf("only the controller can deactivate this DID")
	}
	doc.Active = false
	doc.Updated = time.Now()
	return nil
}

// AddService adds a service endpoint to a DID document
func (r *DIDRegistry) AddService(did, caller, serviceType, endpoint string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	doc, exists := r.DIDs[did]
	if !exists {
		return fmt.Errorf("DID %s not found", did)
	}
	if doc.Controller != caller {
		return fmt.Errorf("only the controller can add services")
	}

	serviceID := fmt.Sprintf("%s#service-%d", did, len(doc.Service)+1)
	doc.Service = append(doc.Service, &ServiceEndpoint{
		ID: serviceID, Type: serviceType, ServiceEndpoint: endpoint,
	})
	doc.Updated = time.Now()
	return nil
}

// IssueCredential issues a verifiable credential
func (r *DIDRegistry) IssueCredential(issuerDID, subjectDID string, credType []string, claims map[string]interface{}, validDays int) (*VerifiableCredential, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	issuerDoc, exists := r.DIDs[issuerDID]
	if !exists || !issuerDoc.Active {
		return nil, fmt.Errorf("issuer DID %s not found or inactive", issuerDID)
	}
	if _, exists := r.DIDs[subjectDID]; !exists {
		return nil, fmt.Errorf("subject DID %s not found", subjectDID)
	}

	now := time.Now()
	credID := generateCredentialID(issuerDID, subjectDID)

	proofData := fmt.Sprintf("%s%s%s%d", credID, issuerDID, subjectDID, now.UnixNano())
	proofHash := sha256.Sum256([]byte(proofData))

	credential := &VerifiableCredential{
		ID:             credID,
		Type:           append([]string{"VerifiableCredential"}, credType...),
		Issuer:         issuerDID,
		Subject:        subjectDID,
		IssuanceDate:   now,
		ExpirationDate: now.AddDate(0, 0, validDays),
		Claims:         claims,
		Proof: &CredentialProof{
			Type:               "EcdsaSecp256k1Signature2019",
			Created:            now,
			VerificationMethod: issuerDID + "#key-1",
			ProofValue:         hex.EncodeToString(proofHash[:])[:64],
		},
		Status: CredentialActive,
	}

	r.Credentials[credID] = credential
	r.emitEventLocked("credential_issued", map[string]interface{}{
		"credential_id": credID, "issuer": issuerDID, "subject": subjectDID, "type": credType,
	})
	return credential, nil
}

// VerifyCredential verifies a verifiable credential
func (r *DIDRegistry) VerifyCredential(credentialID string) (bool, string, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	cred, exists := r.Credentials[credentialID]
	if !exists {
		return false, "credential not found", nil
	}
	if r.Revocations[credentialID] {
		return false, "credential has been revoked", nil
	}
	if time.Now().After(cred.ExpirationDate) {
		return false, "credential has expired", nil
	}

	issuerDoc, exists := r.DIDs[cred.Issuer]
	if !exists || !issuerDoc.Active {
		return false, "issuer DID is inactive", nil
	}
	if cred.Proof == nil || cred.Proof.ProofValue == "" {
		return false, "credential has no proof", nil
	}

	return true, "credential is valid", nil
}

// RevokeCredential revokes a verifiable credential
func (r *DIDRegistry) RevokeCredential(credentialID, revokerDID string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	cred, exists := r.Credentials[credentialID]
	if !exists {
		return fmt.Errorf("credential %s not found", credentialID)
	}
	if cred.Issuer != revokerDID {
		return fmt.Errorf("only the issuer can revoke this credential")
	}

	r.Revocations[credentialID] = true
	cred.Status = CredentialRevoked
	r.emitEventLocked("credential_revoked", map[string]interface{}{
		"credential_id": credentialID, "revoker": revokerDID,
	})
	return nil
}

// CreatePresentation creates a verifiable presentation
func (r *DIDRegistry) CreatePresentation(holderDID string, credentialIDs []string) (*VerifiablePresentation, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	holderDoc, exists := r.DIDs[holderDID]
	if !exists || !holderDoc.Active {
		return nil, fmt.Errorf("holder DID %s not found or inactive", holderDID)
	}

	credentials := make([]*VerifiableCredential, 0)
	for _, credID := range credentialIDs {
		cred, exists := r.Credentials[credID]
		if !exists {
			return nil, fmt.Errorf("credential %s not found", credID)
		}
		if cred.Subject != holderDID {
			return nil, fmt.Errorf("credential %s does not belong to holder", credID)
		}
		credentials = append(credentials, cred)
	}

	now := time.Now()
	presData := fmt.Sprintf("vp_%s_%d", holderDID, now.UnixNano())
	presHash := sha256.Sum256([]byte(presData))
	presID := hex.EncodeToString(presHash[:])[:16]

	proofData := fmt.Sprintf("%s%s%d", presID, holderDID, now.UnixNano())
	proofHash := sha256.Sum256([]byte(proofData))

	presentation := &VerifiablePresentation{
		ID:          presID,
		Holder:      holderDID,
		Credentials: credentials,
		Proof: &CredentialProof{
			Type:               "EcdsaSecp256k1Signature2019",
			Created:            now,
			VerificationMethod: holderDID + "#key-1",
			ProofValue:         hex.EncodeToString(proofHash[:])[:64],
		},
		CreatedAt: now,
	}

	r.Presentations[presID] = presentation
	r.emitEventLocked("presentation_created", map[string]interface{}{
		"presentation_id": presID, "holder": holderDID, "credentials": len(credentials),
	})
	return presentation, nil
}

// VerifyPresentation verifies a verifiable presentation
func (r *DIDRegistry) VerifyPresentation(presentationID string) (bool, []string, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	pres, exists := r.Presentations[presentationID]
	if !exists {
		return false, nil, fmt.Errorf("presentation %s not found", presentationID)
	}

	results := make([]string, 0)
	allValid := true

	for _, cred := range pres.Credentials {
		if r.Revocations[cred.ID] {
			results = append(results, fmt.Sprintf("%s: REVOKED", cred.ID))
			allValid = false
		} else if time.Now().After(cred.ExpirationDate) {
			results = append(results, fmt.Sprintf("%s: EXPIRED", cred.ID))
			allValid = false
		} else {
			results = append(results, fmt.Sprintf("%s: VALID", cred.ID))
		}
	}

	return allValid, results, nil
}

// GetCredentialsBySubject returns all credentials for a subject DID
func (r *DIDRegistry) GetCredentialsBySubject(subjectDID string) []*VerifiableCredential {
	r.mu.RLock()
	defer r.mu.RUnlock()

	creds := make([]*VerifiableCredential, 0)
	for _, cred := range r.Credentials {
		if cred.Subject == subjectDID {
			creds = append(creds, cred)
		}
	}
	return creds
}

// GetDIDStatistics returns registry statistics
func (r *DIDRegistry) GetDIDStatistics() map[string]interface{} {
	r.mu.RLock()
	defer r.mu.RUnlock()

	activeDIDs := 0
	for _, doc := range r.DIDs {
		if doc.Active {
			activeDIDs++
		}
	}

	activeCredentials := 0
	revokedCredentials := 0
	for _, cred := range r.Credentials {
		if cred.Status == CredentialActive {
			activeCredentials++
		} else if cred.Status == CredentialRevoked {
			revokedCredentials++
		}
	}

	return map[string]interface{}{
		"total_dids":          len(r.DIDs),
		"active_dids":         activeDIDs,
		"total_credentials":   len(r.Credentials),
		"active_credentials":  activeCredentials,
		"revoked_credentials": revokedCredentials,
		"total_presentations": len(r.Presentations),
		"total_events":        len(r.Events),
	}
}

// emitEventLocked records a DID event (caller must hold lock)
func (r *DIDRegistry) emitEventLocked(eventType string, data map[string]interface{}) {
	r.Events = append(r.Events, &DIDEvent{
		Type:      eventType,
		Timestamp: time.Now(),
		Data:      data,
	})
}
