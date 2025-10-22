package model

import (
	"errors"
	"fmt"
	"time"

	"github.com/Phase-R/Phase-R-backend/common/utils"
	"github.com/Phase-R/Phase-R-backend/services/auth/common"
	"github.com/Phase-R/Phase-R-backend/services/auth/domain"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// User represents the user database model mapped to the "users" table.
// It contains essential user information including ID, username, email,
// password (hashed), federated user status, login status, and timestamps.
type User struct {
	ID            string    `json:"id" gorm:"primaryKey;type:varchar(255)"`
	Username      string    `json:"username" gorm:"not null"` // optional, can be null in some use cases
	Email         string    `json:"email" gorm:"unique;not null"`
	Password      string    `json:"-" gorm:"not null"`              // stored as a hashed value; excluded from JSON responses
	FederatedUser bool      `json:"federated_user" gorm:"not null"` // true if user is authenticated via federated identity provider
	IsLogged      bool      `json:"is_logged" gorm:"not null"`      // indicates whether user is currently logged in
	CreatedAt     time.Time `json:"created_at"`                     // timestamp of record creation
	UpdatedAt     time.Time `json:"updated_at"`                     // timestamp of last update
}

// TableName specifies the database table name for the User model.
func (User) TableName() string {
	return "users"
}

// BeforeCreate is a GORM hook that is called before a new User record is inserted.
// It generates a unique UUID for the user ID, ensuring no collisions in the database,
// and hashes the user's password if the user is not a federated user.
func (u *User) BeforeCreate(tx *gorm.DB) (err error) {
	// Generate a unique UUID and verify its uniqueness in the database
	for {
		newUUID := uuid.NewString()
		var count int64
		err := tx.Model(&User{}).Where("id = ?", newUUID).Count(&count).Error
		if err != nil {
			return err
		}
		if count == 0 {
			u.ID = newUUID
			break
		}
	}

	// Hash the password if the user is not a federated user
	if !u.FederatedUser {
		u.Password, err = common.HashPassword(u.Password)
		if err != nil {
			return err
		}
	}
	return nil
}

// ConvertUserDBToDomain converts a User model instance from the database
// into the domain.UserCreateResponse representation.
// Returns an error if the input is nil or if the copy operation fails.
func ConvertUserDBToDomain(dbUser *User) (*domain.UserCreateResponse, error) {
	if dbUser == nil {
		return nil, errors.New("input is nil")
	}

	var domainUser domain.UserCreateResponse

	// Copy fields from the DB user to the domain response struct
	err := utils.Copy(&domainUser, dbUser, map[string]string{})
	if err != nil {
		return nil, fmt.Errorf("failed to copy dbUser to domainUser: %w", err)
	}
	return &domainUser, nil
}

// ConvertUserDomainToDB converts a domain.UserCreateRequest instance
// into the User model for database insertion or update.
// Returns an error if the input is nil or if the copy operation fails.
func ConvertUserDomainToDB(dbUser *domain.UserCreateRequest) (*User, error) {
	if dbUser == nil {
		return nil, errors.New("input is nil")
	}

	var modelUser User

	// Copy fields from the domain request to the DB user struct
	err := utils.Copy(&modelUser, dbUser, map[string]string{})
	if err != nil {
		return nil, fmt.Errorf("failed to copy domainUser to dbUser: %w", err)
	}
	return &modelUser, nil
}
