package usecase

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strings"

	"videocall/internal/domain/entity"
	"videocall/internal/domain/repositories"
)

const MaxPageSize = 10

func (s *ApiUseCases) HandleAddContact(w http.ResponseWriter, r *http.Request) {
	token, claims, err := s.validateAuthHeader(r)
	if err != nil || !token.Valid {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	var req entity.AddContactRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}

	if req.ContactUsername == "" {
		http.Error(w, "contact_username required", http.StatusBadRequest)
		return
	}

	contactUser, err := s.userRepository.GetUserByUsername(req.ContactUsername)
	if err != nil {
		if errors.Is(err, repositories.ErrUserNotFound) {
			http.Error(w, "contact user not found", http.StatusBadRequest)
			return
		}
		log.Printf("failed to validate contact user: %v", err)
		http.Error(w, "contact user not found", http.StatusBadRequest)
		return
	}

	err = s.contactRepository.AddContact(claims.UserID, contactUser.ID)
	if err != nil {
		log.Printf("failed to add contact: %v", err)
		http.Error(w, "failed to add contact", http.StatusBadRequest)
		return
	}

	log.Printf("✅ Contact added: %s -> %s", claims.Username, req.ContactUsername)

	s.writeJSON(w, map[string]string{
		"status": "contact added",
	})
}

func (s *ApiUseCases) HandleRemoveContact(w http.ResponseWriter, r *http.Request) {
	token, claims, err := s.validateAuthHeader(r)
	if err != nil || !token.Valid {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	parts := strings.Split(r.URL.Path, "/")
	if len(parts) < 4 {
		http.Error(w, "contact not specified", http.StatusBadRequest)
		return
	}
	contactID := parts[3]

	if err := s.contactRepository.RemoveContact(claims.UserID, contactID); err != nil {
		log.Printf("failed to remove contact: %v", err)
		http.Error(w, "failed to remove contact", http.StatusInternalServerError)
		return
	}

	log.Printf("✅ Contact removed: %s -> %s", claims.Username, contactID)

	s.writeJSON(w, map[string]string{
		"status": "contact removed",
	})
}

func (s *ApiUseCases) HandleGetContacts(w http.ResponseWriter, r *http.Request) {
	token, claims, err := s.validateAuthHeader(r)
	if err != nil || !token.Valid {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	page := 1
	pageSize := MaxPageSize

	if pageStr := r.URL.Query().Get("page"); pageStr != "" {
		fmt.Sscanf(pageStr, "%d", &page)
	}

	if pageSizeStr := r.URL.Query().Get("page_size"); pageSizeStr != "" {
		fmt.Sscanf(pageSizeStr, "%d", &pageSize)
	}

	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = MaxPageSize
	}

	if pageSize > MaxPageSize {
		pageSize = MaxPageSize
	}

	req := &entity.ContactListRequest{
		UserID:   claims.UserID,
		Page:     page,
		PageSize: pageSize,
	}

	contacts, err := s.contactRepository.GetContacts(req)
	if err != nil {
		log.Printf("Failed to get contacts: %v", err)
		http.Error(w, "failed to get contacts", http.StatusInternalServerError)
		return
	}

	s.writeJSON(w, map[string]interface{}{
		"contacts":  contacts.Contacts,
		"total":     contacts.Total,
		"page":      contacts.Page,
		"page_size": contacts.PageSize,
	})
}
