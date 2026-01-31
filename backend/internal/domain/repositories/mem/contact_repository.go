package mem

import (
	"sync"
	"time"

	"videocall/internal/domain/entity"
)

type ContactRepository struct {
	mu       sync.RWMutex
	contacts map[string]map[string]entity.Contact // userID -> contactID -> Contact
}

func NewContactRepository() *ContactRepository {
	return &ContactRepository{
		contacts: make(map[string]map[string]entity.Contact),
	}
}

func (r *ContactRepository) AddContact(userID, contactID string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.contacts[userID]; !exists {
		r.contacts[userID] = make(map[string]entity.Contact)
	}

	now := time.Now()
	r.contacts[userID][contactID] = entity.Contact{
		UserID:      userID,
		ContactID:   contactID,
		ContactName: contactID,
		CalledAt:    now,
	}

	return nil
}

func (r *ContactRepository) RemoveContact(userID, contactID string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if contactMap, exists := r.contacts[userID]; exists {
		delete(contactMap, contactID)
		if len(contactMap) == 0 {
			delete(r.contacts, userID)
		}
	}

	return nil
}

func (r *ContactRepository) GetContacts(req *entity.ContactListRequest) (*entity.ContactListResponse, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	contactMap, exists := r.contacts[req.UserID]
	if !exists {
		return &entity.ContactListResponse{
			Contacts: []entity.Contact{},
			Total:    0,
			Page:     req.Page,
			PageSize: req.PageSize,
		}, nil
	}

	// Convert to slice and sort by CalledAt descending
	var allContacts []entity.Contact
	for _, contact := range contactMap {
		allContacts = append(allContacts, contact)
	}

	// Simple bubble sort by CalledAt descending
	for i := 0; i < len(allContacts)-1; i++ {
		for j := 0; j < len(allContacts)-i-1; j++ {
			if allContacts[j].CalledAt.Before(allContacts[j+1].CalledAt) {
				allContacts[j], allContacts[j+1] = allContacts[j+1], allContacts[j]
			}
		}
	}

	// Apply pagination
	total := len(allContacts)
	offset := (req.Page - 1) * req.PageSize

	if offset >= total {
		return &entity.ContactListResponse{
			Contacts: []entity.Contact{},
			Total:    total,
			Page:     req.Page,
			PageSize: req.PageSize,
		}, nil
	}

	end := offset + req.PageSize
	if end > total {
		end = total
	}

	paginatedContacts := allContacts[offset:end]

	return &entity.ContactListResponse{
		Contacts: paginatedContacts,
		Total:    total,
		Page:     req.Page,
		PageSize: req.PageSize,
	}, nil
}

func (r *ContactRepository) UpdateCalledAt(userID, contactID string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if contactMap, exists := r.contacts[userID]; exists {
		if contact, exists := contactMap[contactID]; exists {
			contact.CalledAt = time.Now()
			contactMap[contactID] = contact
		}
	}

	return nil
}
