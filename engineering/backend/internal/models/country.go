package models

import "time"

// CountryCodeSriLanka is the ISO 3166-1 alpha-2 code of Sri Lanka. A job whose
// country is any other code is a foreign job.
const CountryCodeSriLanka = "LK"

// Country is an ISO 3166-1 country. Code is the two-letter alpha-2 code.
type Country struct {
	ID        uint      `json:"id"         gorm:"primaryKey"`
	Code      string    `json:"code"       gorm:"size:2;not null;unique"`
	Name      string    `json:"name"       gorm:"size:100;not null"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (Country) TableName() string { return "country" }
