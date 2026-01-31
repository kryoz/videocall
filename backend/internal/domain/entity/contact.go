package entity

import (
	"time"
)

type Contact struct {
	UserID      string
	ContactID   string
	ContactName string
	CalledAt    time.Time
}

type ContactListRequest struct {
	UserID   string
	Page     int
	PageSize int
}

type ContactListResponse struct {
	Contacts []Contact
	Total    int
	Page     int
	PageSize int
}

type AddContactRequest struct {
	ContactUsername string `json:"contact_username"`
}

type RemoveContactRequest struct {
	ContactId string `json:"contact_id"`
}

type GetContactsRequest struct {
	Page     int `json:"page"`
	PageSize int `json:"page_size"`
}

type IsContactRequest struct {
	ContactUsername string `json:"contact_username"`
}
