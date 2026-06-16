package models

import "time"

// CreateUserRequest represents the request body for creating a user.
type CreateUserRequest struct {
	Name string `json:"name" validate:"required,min=1,max=255"`
	Dob  string `json:"dob"  validate:"required,datetime=2006-01-02"`
}

// UpdateUserRequest represents the request body for updating a user.
type UpdateUserRequest struct {
	Name string `json:"name" validate:"required,min=1,max=255"`
	Dob  string `json:"dob"  validate:"required,datetime=2006-01-02"`
}

// UserResponse represents the API response for a user.
type UserResponse struct {
	ID   int32  `json:"id"`
	Name string `json:"name"`
	Dob  string `json:"dob"`
	Age  *int   `json:"age,omitempty"`
}

// CalculateAge computes the age in years based on the given date of birth.
func CalculateAge(dob time.Time) int {
	return CalculateAgeAt(dob, time.Now())
}

// CalculateAgeAt computes the age in years at a specific reference time.
// This is separated from CalculateAge for testability.
func CalculateAgeAt(dob, now time.Time) int {
	years := now.Year() - dob.Year()

	// If the birthday hasn't occurred yet this year, subtract one.
	if now.Month() < dob.Month() ||
		(now.Month() == dob.Month() && now.Day() < dob.Day()) {
		years--
	}

	return years
}
