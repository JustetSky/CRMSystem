package domain

import "time"

type Seller struct {
	ID               int64     `json:"id"`
	Name             string    `json:"name"`
	ContactInfo      string    `json:"contact_info"`
	RegistrationDate time.Time `json:"registration_date"`
}
