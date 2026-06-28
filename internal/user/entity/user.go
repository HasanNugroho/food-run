package entity

import "time"

// User is the domain entity
type User struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	Role      string    `json:"role"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// CreateUserInput is the usecase input DTO
type CreateUserInput struct {
	Name     string
	Email    string
	Password string
	Role     string
}

// UpdateUserInput is the usecase input DTO
type UpdateUserInput struct {
	ID   string
	Name string
}

// UserFilter is the query filter for listing
type UserFilter struct {
	Page  int
	Limit int
	Role  string
}
