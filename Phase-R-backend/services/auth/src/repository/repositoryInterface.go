package repository

import (
	"github.com/Phase-R/Phase-R-backend/services/auth/domain"
	"github.com/Phase-R/Phase-R-backend/services/auth/model"
	"gorm.io/gorm"
)

// AuthRepositortInterface defines methods for user authentication data operations,
// supporting optional transaction contexts.
type AuthRepositortInterface interface {
	ExecInTx(fc func(tx *gorm.DB) error) error
	CreateUser(tx *gorm.DB, dbModel domain.UserCreateRequest) (model.User, error)
	DeleteUser(tx *gorm.DB, userID string) error
	GetUserByEmail(tx *gorm.DB, email string) (*model.User, error)
	GetUserByID(tx *gorm.DB, userID string) (*model.User, error)
	UpdateUser(tx *gorm.DB, userID string, updates model.User) (*model.User, error)
	GetUsers(tx *gorm.DB, filter model.User) ([]model.User, error)
}
