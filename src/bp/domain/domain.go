package domain

import "time"

// User represents a simple user entity for demonstration purposes
type User struct {
	ID          string
	Email       string
	Name        string
	CreatedAt   time.Time
	UpdatedAt   time.Time
	IsActive    bool
	Metadata    map[string]interface{}
}

// UserStatus represents the status of a user
type UserStatus int

const (
	UserStatusActive UserStatus = iota
	UserStatusInactive
	UserStatusPending
)

func (us UserStatus) String() string {
	switch us {
	case UserStatusActive:
		return "ACTIVE"
	case UserStatusInactive:
		return "INACTIVE"
	case UserStatusPending:
		return "PENDING"
	default:
		return "UNKNOWN"
	}
}
