package connections

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	log "github.com/sirupsen/logrus"
)

type sqliteTestModel struct {
	ID      uint   `gorm:"primaryKey"`
	Name    string `gorm:"uniqueIndex"`
	RoomSID string
}

func (sqliteTestModel) TableName() string { return "connection_test_models" }

func TestNewDatabaseConnectionSQLite(t *testing.T) {
	ctx := context.Background()
	dbPath := filepath.Join(t.TempDir(), "plugnmeet.db")

	info := &DatabaseInfo{
		DriverName: DriverNameSQLite,
		DBName:     dbPath,
	}
	if err := ValidateDatabaseInfo(info); err != nil {
		t.Fatalf("expected valid sqlite config, got %v", err)
	}

	db, err := NewDatabaseConnection(ctx, info, log.StandardLogger())
	if err != nil {
		t.Fatalf("NewDatabaseConnection() error = %v", err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatalf("db.DB() error = %v", err)
	}
	defer sqlDB.Close()

	checkPragma := func(query, want string) {
		t.Helper()
		var got string
		if err := sqlDB.QueryRowContext(ctx, query).Scan(&got); err != nil {
			t.Fatalf("%s error = %v", query, err)
		}
		if got != want {
			t.Fatalf("%s = %q, want %q", query, got, want)
		}
	}

	checkPragma("PRAGMA journal_mode", "wal")
	checkPragma("PRAGMA foreign_keys", "1")
	checkPragma("PRAGMA busy_timeout", "5000")
	checkPragma("PRAGMA synchronous", "1")
	checkPragma("PRAGMA locking_mode", "normal")

	if got := sqlDB.Stats().MaxOpenConnections; got != 1 {
		t.Fatalf("MaxOpenConnections = %d, want 1", got)
	}

	var version string
	if err := sqlDB.QueryRowContext(ctx, "SELECT sqlite_version()").Scan(&version); err != nil {
		t.Fatalf("SELECT sqlite_version() error = %v", err)
	}
	if version == "" {
		t.Fatal("expected non-empty sqlite version")
	}

	if err := db.AutoMigrate(&sqliteTestModel{}); err != nil {
		t.Fatalf("AutoMigrate() error = %v", err)
	}
	// AutoMigrate must be idempotent.
	if err := db.AutoMigrate(&sqliteTestModel{}); err != nil {
		t.Fatalf("second AutoMigrate() error = %v", err)
	}

	row := sqliteTestModel{Name: "room-1.db", RoomSID: "room-sid-1"}
	if err := db.Create(&row).Error; err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if row.ID == 0 {
		t.Fatal("expected generated primary key")
	}

	var got sqliteTestModel
	if err := db.First(&got, row.ID).Error; err != nil {
		t.Fatalf("First() error = %v", err)
	}
	if got.Name != row.Name || got.RoomSID != row.RoomSID {
		t.Fatalf("unexpected row %+v", got)
	}

	// Unique index must be enforced.
	dup := sqliteTestModel{Name: "room-1.db", RoomSID: "room-sid-2"}
	if err := db.Create(&dup).Error; err == nil {
		t.Fatal("expected unique constraint error for duplicate name")
	}
}

func TestNewDatabaseConnectionSQLiteMaxOpenConnsOverride(t *testing.T) {
	ctx := context.Background()
	maxOpen := 4
	info := &DatabaseInfo{
		DriverName:   DriverNameSQLite,
		DBName:       filepath.Join(t.TempDir(), "plugnmeet.db"),
		MaxOpenConns: &maxOpen,
	}

	db, err := NewDatabaseConnection(ctx, info, log.StandardLogger())
	if err != nil {
		t.Fatalf("NewDatabaseConnection() error = %v", err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatalf("db.DB() error = %v", err)
	}
	defer sqlDB.Close()

	if got := sqlDB.Stats().MaxOpenConnections; got != maxOpen {
		t.Fatalf("MaxOpenConnections = %d, want %d", got, maxOpen)
	}
}

func TestNewDatabaseConnectionSQLiteMemory(t *testing.T) {
	ctx := context.Background()
	info := &DatabaseInfo{
		DriverName: DriverNameSQLite,
		DBName:     ":memory:",
	}

	db, err := NewDatabaseConnection(ctx, info, log.StandardLogger())
	if err != nil {
		t.Fatalf("NewDatabaseConnection() error = %v", err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatalf("db.DB() error = %v", err)
	}
	defer sqlDB.Close()

	if err := db.AutoMigrate(&sqliteTestModel{}); err != nil {
		t.Fatalf("AutoMigrate() error = %v", err)
	}
	row := sqliteTestModel{Name: "memory-room", RoomSID: "sid"}
	if err := db.Create(&row).Error; err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	var count int64
	if err := db.Model(&sqliteTestModel{}).Count(&count).Error; err != nil {
		t.Fatalf("Count() error = %v", err)
	}
	if count != 1 {
		t.Fatalf("count = %d, want 1", count)
	}
}

func TestNewDatabaseConnectionSQLiteCustomSettings(t *testing.T) {
	ctx := context.Background()
	info := &DatabaseInfo{
		DriverName: DriverNameSQLite,
		DBName:     filepath.Join(t.TempDir(), "custom.db"),
		SQLite: &SQLiteSettings{
			JournalMode: strPtr("DELETE"),
			BusyTimeout: durPtr(2500 * time.Millisecond),
			ForeignKeys: boolPtr(false),
			Synchronous: strPtr("FULL"),
			TxLock:      strPtr("exclusive"),
		},
	}

	db, err := NewDatabaseConnection(ctx, info, log.StandardLogger())
	if err != nil {
		t.Fatalf("NewDatabaseConnection() error = %v", err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatalf("db.DB() error = %v", err)
	}
	defer sqlDB.Close()

	check := func(query, want string) {
		t.Helper()
		var got string
		if err := sqlDB.QueryRowContext(ctx, query).Scan(&got); err != nil {
			t.Fatalf("%s error = %v", query, err)
		}
		if got != want {
			t.Fatalf("%s = %q, want %q", query, got, want)
		}
	}
	check("PRAGMA journal_mode", "delete")
	check("PRAGMA busy_timeout", "2500")
	check("PRAGMA foreign_keys", "0")
	check("PRAGMA synchronous", "2")
}

func TestNewDatabaseConnectionSQLiteRejectsReplicasAndFailover(t *testing.T) {
	ctx := context.Background()
	dbPath := filepath.Join(t.TempDir(), "reject.db")

	tt := []struct {
		name    string
		info    *DatabaseInfo
		wantErr string
	}{
		{
			name: "replicas",
			info: &DatabaseInfo{
				DriverName: DriverNameSQLite,
				DBName:     dbPath,
				Replicas:   []ReplicaDBInfo{{Host: "replica.local", Port: 3306}},
			},
			wantErr: "database_info.replicas: not supported with sqlite driver",
		},
		{
			name: "failover",
			info: &DatabaseInfo{
				DriverName: DriverNameSQLite,
				DBName:     dbPath,
				Failover:   &FailoverSettings{Hosts: []ReplicaDBInfo{{Host: "db2.local", Port: 3306}}},
			},
			wantErr: "database_info.failover: not supported with sqlite driver",
		},
		{
			name: "unsupported driver",
			info: &DatabaseInfo{
				DriverName: "oracle",
				DBName:     dbPath,
			},
			wantErr: `database_info.driver_name: unsupported driver "oracle", supported: mysql, postgres, sqlite`,
		},
		{
			name: "empty db",
			info: &DatabaseInfo{
				DriverName: DriverNameSQLite,
			},
			wantErr: "database_info.db: required",
		},
	}

	for _, tc := range tt {
		t.Run(tc.name, func(t *testing.T) {
			_, err := NewDatabaseConnection(ctx, tc.info, log.StandardLogger())
			if err == nil {
				t.Fatalf("expected error %q, got nil", tc.wantErr)
			}
			if err.Error() != tc.wantErr {
				t.Fatalf("error = %q, want %q", err.Error(), tc.wantErr)
			}
		})
	}
}

func TestNewDatabaseConnectionSQLiteInvalidPath(t *testing.T) {
	ctx := context.Background()
	info := &DatabaseInfo{
		DriverName: DriverNameSQLite,
		DBName:     filepath.Join(t.TempDir(), "missing-dir", "plugnmeet.db"),
	}
	_, err := NewDatabaseConnection(ctx, info, log.StandardLogger())
	if err == nil {
		t.Fatal("expected an error for a non-existent parent directory")
	}
}
