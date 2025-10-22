package database

import (
	"database/sql"
	"fmt"
	"time"

	"github.com/Phase-R/Phase-R-backend/common/migrate"
	"github.com/go-chassis/go-archaius"
	"github.com/go-chassis/openlog"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"gorm.io/gorm/schema"
)

// Database holds the GORM instance and raw SQL client for database operations.
type Database struct {
	Name      string   // Database name
	Instance  *gorm.DB // GORM DB instance
	SQLClient *sql.DB  // Low-level SQL client
}

var instance *Database // Singleton database instance

// GetDatabase returns the initialized Database instance.
func GetDatabase() *Database {
	return instance
}

// Connect initializes a connection to the MariaDB database using Archaius config values.
// It sets connection pooling options and assigns the initialized instance to the singleton.
func Connect() error {
	// Read DB config from Archaius
	host := archaius.GetString("database.mariadb.host", "")
	port := archaius.GetString("database.mariadb.port", "3306")
	user := archaius.GetString("database.mariadb.user", "")
	password := archaius.GetString("database.mariadb.password", "")
	dbname := archaius.GetString("database.mariadb.dbname", "")

	// Check required parameters
	if host != "" && port != "" && user != "" && password != "" && dbname != "" {
		// Format DSN (Data Source Name)
		url := fmt.Sprintf("%s:%s@(%s:%s)/%s?charset=utf8&parseTime=True&loc=Local", user, password, host, port, dbname)
		openlog.Info(fmt.Sprintf("Mysql Connection String: %s", url))

		// Open DB connection using GORM
		client, err := gorm.Open(mysql.Open(url), &gorm.Config{
			SkipDefaultTransaction:   true,
			NamingStrategy:           schema.NamingStrategy{SingularTable: true},
			Logger:                   logger.Default.LogMode(logger.Info),
			DisableNestedTransaction: true,
		})
		if err != nil {
			return err
		}

		sqlDb, err := client.DB()
		if err != nil {
			return err
		}

		// Assign DB details to instance
		instance.Name = dbname
		instance.Instance = client
		instance.SQLClient = sqlDb

		// Connection pool configuration
		sqlDb.SetMaxIdleConns(archaius.GetInt("database.mariadb.connection_pool.max_idle_connections", 10))
		sqlDb.SetMaxOpenConns(archaius.GetInt("database.mariadb.connection_pool.max_open_connections", 40))
		sqlDb.SetConnMaxIdleTime(time.Second * time.Duration(archaius.GetInt("database.mariadb.connection_pool.max_idle_time", 60)))
		sqlDb.SetConnMaxLifetime(time.Second * time.Duration(archaius.GetInt("database.mariadb.connection_pool.max_lifetime", 1800)))
	} else {
		return fmt.Errorf("failed to connect database: required config missing")
	}

	return nil
}

// init initializes the singleton Database instance (empty, before connection).
func init() {
	instance = &Database{}
}

// Migrate runs the database migration for the given serviceName and command (e.g., "up", "down").
// It uses a configurable limit on number of migrations per run.
func Migrate(serviceName, cmd string) error {
	return migrate.Migrate(serviceName, cmd, archaius.GetInt("database.mariadb.migrate_limit", -1))
}

// MigrateSattusCheck performs a startup check to verify that the database is properly migrated.
func MigrateSattusCheck(serviceName string) error {
	return migrate.StartupCheck(instance.SQLClient, serviceName)
}

// Close closes the SQL database connection when shutting down the service.
func Close() error {
	return instance.SQLClient.Close()
}
