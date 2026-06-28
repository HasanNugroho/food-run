package entity

import "time"

type Role struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Permissions []string  `json:"permissions"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type CreateRoleInput struct {
	Name        string
	Permissions []string
}

type UpdateRoleInput struct {
	ID          string
	Name        string
	Permissions []string
}
