package migrate

import (
	"database/sql"
	"embed"
	"fmt"
	"math"
	"time"

	"github.com/go-chassis/go-archaius"
	"github.com/go-chassis/openlog"
	migrate "github.com/rubenv/sql-migrate"
)

const (
	// dbErrorDatabaseDoesNotExist represents the PostgreSQL error code
	// for "database does not exist".
	// dbErrorDatabaseDoesNotExist = pgerrcode.InvalidCatalogName

	// migrationTable is the name of the table tracking migration versions.
	migrationTable = "migration_info"

	// dialect specifies the database dialect used.
	dialect = "mysql"

	// defaultLimit is the default limit for queries; -1 indicates no limit.
	defaultLimit = -1

	// MigrateUp applies migrations.
	MigrateUp = "up"

	// MigrateDown rolls back migrations.
	MigrateDown = "down"

	// MigrateRedo rolls back and reapplies migrations.
	MigrateRedo = "redo"

	// MigrateStatus shows the migration status.
	MigrateStatus = "status"
)

// Embeds all SQL files from the sql/ directory for use in migration
//
//go:embed sql/**/*
var sqlMigrateFS embed.FS

// statusRow holds migration metadata for reporting
type statusRow struct {
	ID        string
	Migrated  bool
	Unknown   bool
	AppliedAt time.Time
}

// migrationService encapsulates all migration state and behavior
type migrationService struct {
	limit      int
	migrations *migrate.EmbedFileSystemMigrationSource
	db         *sql.DB
}

// StartupCheck compares embedded migration files with applied DB records to validate DB schema state.
//
// Logs:
//   - Pending migrations if DB is outdated
//   - Unapplied DB records if DB is newer than files
//   - Info log if DB is up-to-date
func StartupCheck(db *sql.DB, serviceName string) error {
	migrate.SetTable(migrationTable)
	migrate.SetIgnoreUnknown(true)

	source := &migrate.EmbedFileSystemMigrationSource{
		FileSystem: sqlMigrateFS,
		Root:       "sql/" + serviceName,
	}

	migrations, err := source.FindMigrations()
	if err != nil {
		openlog.Error(fmt.Sprintf("Failed to load migration files for service '%s': %v", serviceName, err))
		return fmt.Errorf("unable to load migration files: %w", err)
	}

	records, err := migrate.GetMigrationRecords(db, dialect)
	if err != nil {
		openlog.Error(fmt.Sprintf("Failed to fetch applied migration records for service '%s': %v", serviceName, err))
		return fmt.Errorf("unable to fetch migration records: %w", err)
	}

	pending := len(migrations) - len(records)
	switch {
	case pending > 0:
		openlog.Error(fmt.Sprintf("Database schema is outdated for service '%s': %d pending migration(s)", serviceName, pending))
	case pending < 0:
		openlog.Warn(fmt.Sprintf("Database schema is newer than migration files for service '%s': %d unapplied record(s)", serviceName, int(math.Abs(float64(pending)))))
	default:
		openlog.Info(fmt.Sprintf("Database schema is up-to-date for service '%s'", serviceName))
	}

	return nil
}

// Migrate performs a DB migration action (up, down, redo, status) based on the command provided.
//
// It also ensures:
//   - Database exists (creates it if not).
//   - User for the service exists with privileges.
//   - Migration source is correctly prepared.
func Migrate(serviceName string, cmd string, limit int) error {
	migrate.SetTable(migrationTable)
	migrate.SetIgnoreUnknown(true)

	ms := &migrationService{
		migrations: &migrate.EmbedFileSystemMigrationSource{
			FileSystem: sqlMigrateFS,
			Root:       "sql/" + serviceName,
		},
		limit: limit,
	}

	// Select the migration action
	var exec func() error
	switch cmd {
	case MigrateUp:
		exec = ms.up
	case MigrateDown:
		exec = ms.down
	case MigrateRedo:
		exec = ms.redo
	case MigrateStatus:
		exec = ms.status
	default:
		err := fmt.Errorf("unrecognized migrate subcommand: '%s'. Valid commands are: up, down, redo, status", cmd)
		openlog.Error(err.Error())
		return err
	}

	// Retrieve DB connection settings from config
	host := archaius.GetString("database.mariadb.host", "")
	port := archaius.GetString("database.mariadb.port", "3306")
	dbName := archaius.GetString("database.mariadb.dbname", "")

	// Connect to MySQL as root
	db, err := sql.Open(dialect, fmt.Sprintf("%s:%s@(%s:%s)/?charset=utf8&parseTime=True&loc=Local",
		"root", archaius.GetString("database.mariadb.root_password", "rootpassword"), host, port))
	if err != nil {
		return fmt.Errorf("failed to connect to target database '%s': %w", dbName, err)
	}

	// Ensure database exists
	if _, err := db.Exec(fmt.Sprintf("CREATE DATABASE IF NOT EXISTS %s", dbName)); err != nil {
		openlog.Error(fmt.Sprintf("failed to create database '%s': %v", dbName, err))
		return err
	}

	// Ensure user exists
	if _, err := db.Exec(fmt.Sprintf("CREATE USER IF NOT EXISTS '%s'@'%%' IDENTIFIED BY '%s'", serviceName, serviceName)); err != nil {
		openlog.Error(fmt.Sprintf("failed to create user '%s': %v", serviceName, err))
		return fmt.Errorf("create user failed: %w", err)
	}

	// Grant privileges to user
	if _, err := db.Exec(fmt.Sprintf("GRANT ALL PRIVILEGES ON `%s`.* TO '%s'@'%%'", dbName, serviceName)); err != nil {
		openlog.Error(fmt.Sprintf("failed to grant privileges to user '%s' on db '%s': %v", serviceName, dbName, err))
		return fmt.Errorf("grant privileges failed: %w", err)
	}

	// Apply privileges immediately
	if _, err := db.Exec("FLUSH PRIVILEGES"); err != nil {
		openlog.Warn(fmt.Sprintf("flush privileges failed: %v", err))
	}

	_ = db.Close()

	// Reconnect to the newly created or verified DB
	db, err = sql.Open(dialect, fmt.Sprintf("%s:%s@(%s:%s)/%s?charset=utf8&parseTime=True&loc=Local",
		"root", archaius.GetString("database.mariadb.root_password", "rootpassword"), host, port, dbName))
	if err != nil {
		return fmt.Errorf("failed to connect to target database '%s': %w", dbName, err)
	}
	defer func() { _ = db.Close() }()

	// Log DB version
	var dbVersion string
	if err := db.QueryRow("SELECT VERSION()").Scan(&dbVersion); err != nil {
		openlog.Error(fmt.Sprintf("failed to retrieve database version: %v", err))
		return err
	}
	openlog.Info(fmt.Sprintf("Connected to database '%s' (version: %s)", dbName, dbVersion))

	// Confirm DB is reachable
	if err := db.Ping(); err != nil {
		openlog.Error(fmt.Sprintf("failed to ping database '%s': %v", dbName, err))
		return err
	}

	// Assign DB to migrationService and execute command
	ms.db = db
	if err := exec(); err != nil {
		openlog.Error(fmt.Sprintf("migration command '%s' failed: %v", cmd, err))
		return err
	}

	openlog.Info(fmt.Sprintf("Migration command '%s' executed successfully for database '%s'", cmd, dbName))
	return nil
}

// up applies all (or limited) pending migrations.
func (ms *migrationService) up() error {
	if ms.limit < defaultLimit {
		ms.limit = 0
	}
	count, err := migrate.ExecMax(ms.db, dialect, ms.migrations, migrate.Up, ms.limit)
	if err != nil {
		return fmt.Errorf("failed to apply migrations: %w", err)
	}
	openlog.Info(fmt.Sprintf("Applied %d migration(s) successfully", count))
	return nil
}

// down rolls back the most recent migration(s).
func (ms *migrationService) down() error {
	if ms.limit < defaultLimit {
		ms.limit = 1
	}
	count, err := migrate.ExecMax(ms.db, dialect, ms.migrations, migrate.Down, ms.limit)
	if err != nil {
		return fmt.Errorf("failed to rollback migrations: %w", err)
	}
	openlog.Info(fmt.Sprintf("Rolled back %d migration(s) successfully", count))
	return nil
}

// redo rolls back and then re-applies the latest migration.
func (ms *migrationService) redo() error {
	if ms.limit > defaultLimit {
		openlog.Warn("Redo always applies 1 migration — the limit is ignored")
	}

	// Step 1: Roll back the last applied migration
	downCount, err := migrate.ExecMax(ms.db, dialect, ms.migrations, migrate.Down, 1)
	if err != nil {
		return fmt.Errorf("failed to rollback last migration: %w", err)
	}
	openlog.Info(fmt.Sprintf("Rolled back %d migration(s)", downCount))

	// Step 2: Re-apply the same migration
	upCount, err := migrate.ExecMax(ms.db, dialect, ms.migrations, migrate.Up, 1)
	if err != nil {
		return fmt.Errorf("failed to re-apply migration: %w", err)
	}
	openlog.Info(fmt.Sprintf("Re-applied %d migration(s)", upCount))
	return nil
}

// status logs applied and pending migrations and detects unknown ones in DB.
func (ms *migrationService) status() error {
	// Log a warning if a limit was set (though unused here)
	if ms.limit > defaultLimit {
		openlog.Warn("Limit is ignored when 'status' is invoked")
	}

	// Fetch all available migrations from the embedded source
	migrations, err := ms.migrations.FindMigrations()
	if err != nil {
		return fmt.Errorf("failed to find embedded migrations: %w", err)
	}

	// Fetch all applied migrations from the database
	records, err := migrate.GetMigrationRecords(ms.db, dialect)
	if err != nil {
		return fmt.Errorf("failed to fetch migration records: %w", err)
	}

	// Map for tracking migration status
	statusMap := make(map[string]*statusRow)
	for _, m := range migrations {
		statusMap[m.Id] = &statusRow{
			ID:       m.Id,
			Migrated: false,
		}
	}

	// Detect unknown (extra) migrations in DB
	var unknownMigrations []string
	for _, r := range records {
		if row, ok := statusMap[r.Id]; ok {
			row.Migrated = true
			row.AppliedAt = r.AppliedAt
		} else {
			unknownMigrations = append(unknownMigrations, r.Id)
		}
	}

	// Log known migration statuses
	for _, m := range migrations {
		row := statusMap[m.Id]
		if row.Migrated {
			openlog.Info(fmt.Sprintf("%s - applied at %s", row.ID, row.AppliedAt.Format(time.RFC822Z)))
		} else {
			openlog.Info(fmt.Sprintf("%s - pending", row.ID))
		}
	}

	// Log any unexpected migrations found in the DB
	for _, id := range unknownMigrations {
		openlog.Warn(fmt.Sprintf("%s - unknown migration found in database (possibly from a newer service version)", id))
	}

	return nil
}
