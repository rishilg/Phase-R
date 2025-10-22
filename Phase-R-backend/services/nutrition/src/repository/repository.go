package repository

import (
	"gorm.io/gorm"
)

// Repository for database operations
type Repository struct {
	dbClient *gorm.DB
	dbName   string
}

// NewRepository creates and injects dbClient and dbName into Repository object
func NewRepository(dbClient *gorm.DB, dbName string) Interface {
	return &Repository{dbClient, dbName}
}

// NutritionServiceHelloWorld jhjkh
func (dbRepo *Repository) NutritionServiceHelloWorld() {

}
