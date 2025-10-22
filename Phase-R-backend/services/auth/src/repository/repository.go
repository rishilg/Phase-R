package repository

import (
	"database/sql"

	"github.com/Phase-R/Phase-R-backend/common/utils"
	"github.com/Phase-R/Phase-R-backend/services/auth/domain"
	"github.com/Phase-R/Phase-R-backend/services/auth/model"

	"gorm.io/gorm"
)

// AuthRepository defines the repository struct for authentication-related database operations.
// It holds references to both GORM DB client and raw SQL client,
// as well as the database name (if applicable).
type AuthRepository struct {
	DBClient  *gorm.DB // GORM client for ORM database operations
	SQLClient *sql.DB  // Raw SQL client (optional)
	DBName    string   // Database name (optional)
}

// NewAuthRepository initializes and returns a new AuthRepository instance.
// This function returns the interface type to facilitate mocking/testing.
func NewAuthRepository() AuthRepositortInterface {
	return &AuthRepository{}
}

// ExecInTx executes the provided function within a GORM transaction context.
// If the function returns an error, the transaction is rolled back,
// otherwise the transaction is committed.
func (r *AuthRepository) ExecInTx(fc func(tx *gorm.DB) error) error {
	return r.DBClient.Transaction(fc)
}

// CreateUser creates a new user record in the database.
// It accepts an optional transaction (tx) to allow transactional calls,
// otherwise uses the repository's DBClient.
// The domain.UserCreateRequest is copied into the model.User struct before persistence.
func (r *AuthRepository) CreateUser(tx *gorm.DB, userModel domain.UserCreateRequest) (model.User, error) {
	db := tx
	if db == nil {
		db = r.DBClient
	}
	var userDBModel model.User

	// Copy domain user data to DB model struct
	if err := utils.Copy(&userDBModel, &userModel, map[string]string{}); err != nil {
		return userDBModel, err
	}

	// Insert the user record into the database
	err := db.Create(&userDBModel).Error
	if err != nil {
		return userDBModel, err
	}

	return userDBModel, nil
}

// DeleteUser deletes a user record identified by userID.
// Supports optional transaction context; defaults to repository's DBClient.
func (r *AuthRepository) DeleteUser(tx *gorm.DB, userID string) error {
	db := tx
	if db == nil {
		db = r.DBClient
	}

	// Delete user by primary key ID
	if err := db.Where("id = ?", userID).Delete(&model.User{}).Error; err != nil {
		return err
	}

	return nil
}

// GetUserByEmail retrieves a user record by email.
// Supports optional transaction context; defaults to repository's DBClient.
// Returns a pointer to the User model or an error if not found.
func (r *AuthRepository) GetUserByEmail(tx *gorm.DB, email string) (*model.User, error) {
	db := tx
	if db == nil {
		db = r.DBClient
	}

	var user model.User
	if err := db.Where("email = ?", email).First(&user).Error; err != nil {
		return nil, err
	}

	return &user, nil
}

// GetUserByID retrieves a user record by userID.
// Supports optional transaction context; defaults to repository's DBClient.
// Returns a pointer to the User model or an error if not found.
func (r *AuthRepository) GetUserByID(tx *gorm.DB, userID string) (*model.User, error) {
	db := tx
	if db == nil {
		db = r.DBClient
	}

	var user model.User
	if err := db.Where("id = ?", userID).First(&user).Error; err != nil {
		return nil, err
	}

	return &user, nil
}

// UpdateUser updates a user record identified by userID with the provided fields in updates.
// Supports optional transaction context; defaults to repository's DBClient.
// Returns the updated User model or an error if update fails.
func (r *AuthRepository) UpdateUser(tx *gorm.DB, userID string, updates model.User) (*model.User, error) {
	db := tx
	if db == nil {
		db = r.DBClient
	}

	// Apply updates to the user record matching the given ID
	if err := db.Model(&model.User{}).
		Where("id = ?", userID).
		Updates(updates).Error; err != nil {
		return nil, err
	}

	// Retrieve the updated user record
	var updatedUser model.User
	if err := db.Where("id = ?", userID).First(&updatedUser).Error; err != nil {
		return nil, err
	}

	return &updatedUser, nil
}

// GetUsers retrieves a list of users matching the non-zero fields of the filter.
// Supports optional transaction context; defaults to repository's DBClient.
// Returns a slice of User models or an error.
func (r *AuthRepository) GetUsers(tx *gorm.DB, filter model.User) ([]model.User, error) {
	db := tx
	if db == nil {
		db = r.DBClient
	}

	var users []model.User
	if err := db.Where(&filter).Find(&users).Error; err != nil {
		return nil, err
	}

	return users, nil
}

// GetUsersByFilterAndPagination retrieves a list of users matching the filter
// with pagination support via limit and offset parameters.
// Supports optional transaction context; defaults to repository's DBClient.
func (r *AuthRepository) GetUsersByFilterAndPagination(tx *gorm.DB, filter model.User, limit, offset int) ([]model.User, error) {
	db := tx
	if db == nil {
		db = r.DBClient
	}

	var users []model.User
	if err := db.Where(&filter).
		Limit(limit).
		Offset(offset).
		Find(&users).Error; err != nil {
		return nil, err
	}

	return users, nil
}
