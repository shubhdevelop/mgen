package types

import (
	"time"
)


// CreateUserRequest represents the CreateUserRequest type
type CreateUserRequest struct {
	Email string `json:"email" validate:"email,required"`
	Password string `json:"password" validate:"min=8,required"`
}

// UpdateUserRequest represents the UpdateUserRequest type
type UpdateUserRequest struct {
	Email string `json:"email" validate:"email"`
}

// UserResponse represents the UserResponse type
type UserResponse struct {
	BillingStatus string `json:"billing_status" `
	CreatedAt time.Time `json:"created_at" `
	Email string `json:"email" `
	Id string `json:"id" `
}


// Domain models for MongoDB


type User struct {
	ID        string    `bson:"_id,omitempty" json:"id"`
	CreatedAt time.Time `bson:"created_at" json:"created_at"`
	UpdatedAt time.Time `bson:"updated_at" json:"updated_at"`
	
	Email string `bson:"email" json:"email"`
	Password string `bson:"password" json:"password"`
}

