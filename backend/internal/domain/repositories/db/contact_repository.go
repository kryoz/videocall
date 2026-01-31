package db

import (
	"database/sql"
	"fmt"

	"videocall/internal/domain/entity"
)

type ContactRepository struct {
	db *sql.DB
}

func NewContactRepository(db *sql.DB) *ContactRepository {
	return &ContactRepository{db: db}
}

func (r *ContactRepository) AddContact(userID, contactID string) error {
	query := `
		INSERT INTO contacts (user_id, contact_id, called_at, created_at) 
		VALUES (?, ?, NOW(), NOW()) 
		ON DUPLICATE KEY UPDATE called_at = NOW()
	`
	_, err := r.db.Exec(query, userID, contactID)
	return err
}

func (r *ContactRepository) RemoveContact(userID, contactID string) error {
	query := "DELETE FROM contacts WHERE user_id = ? AND contact_id = ?"
	_, err := r.db.Exec(query, userID, contactID)
	return err
}

func (r *ContactRepository) GetContacts(req *entity.ContactListRequest) (*entity.ContactListResponse, error) {
	// Get total count
	var total int
	countQuery := "SELECT COUNT(*) FROM contacts WHERE user_id = ?"
	err := r.db.QueryRow(countQuery, req.UserID).Scan(&total)
	if err != nil {
		return nil, fmt.Errorf("failed to get contacts count: %w", err)
	}

	offset := (req.Page - 1) * req.PageSize
	query := `
		SELECT user_id, contact_id, u.username AS contact_name, called_at 
		FROM contacts 
		JOIN users AS u ON contacts.contact_id = u.id
		WHERE user_id = ? 
		ORDER BY called_at DESC
		LIMIT ? OFFSET ?
	`

	rows, err := r.db.Query(query, req.UserID, req.PageSize, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to get contacts: %w", err)
	}
	defer rows.Close()

	var contacts []entity.Contact
	for rows.Next() {
		var contact entity.Contact
		err := rows.Scan(&contact.UserID, &contact.ContactID, &contact.ContactName, &contact.CalledAt)
		if err != nil {
			return nil, fmt.Errorf("failed to scan contact: %w", err)
		}
		contacts = append(contacts, contact)
	}

	return &entity.ContactListResponse{
		Contacts: contacts,
		Total:    total,
		Page:     req.Page,
		PageSize: req.PageSize,
	}, nil
}

func (r *ContactRepository) UpdateCalledAt(userID, contactID string) error {
	query := "UPDATE contacts SET called_at = NOW() WHERE user_id = ? AND contact_id = ?"
	_, err := r.db.Exec(query, userID, contactID)
	return err
}
