package connections

import (
	"context"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	log "github.com/sirupsen/logrus"
)

type postgresTestModel struct {
	ID      uint   `gorm:"primaryKey"`
	Name    string `gorm:"uniqueIndex"`
	RoomSID string
}

func (postgresTestModel) TableName() string { return "connection_pg_test_models" }

func TestNewDatabaseConnectionPostgresRejectsFailover(t *testing.T) {
	ctx := context.Background()
	timeout := 300 * time.Millisecond

	tt := []struct {
		name    string
		info    *DatabaseInfo
		wantErr string
	}{
		{
			name: "failover hosts",
			info: &DatabaseInfo{
				DriverName:     DriverNamePostgres,
				Host:           "127.0.0.1",
				Port:           1,
				Username:       "postgres",
				DBName:         "plugnmeet",
				ConnectTimeout: &timeout,
				Failover:       &FailoverSettings{Hosts: []ReplicaDBInfo{{Host: "db2.local", Port: 5432}}},
			},
			wantErr: "database_info.failover: not supported with postgres driver; use Patroni/HAProxy or Pgpool-II",
		},
		{
			name: "galera_check",
			info: &DatabaseInfo{
				DriverName:     DriverNamePostgres,
				Host:           "127.0.0.1",
				Port:           1,
				Username:       "postgres",
				DBName:         "plugnmeet",
				ConnectTimeout: &timeout,
				Failover:       &FailoverSettings{GaleraCheck: boolPtr(true)},
			},
			wantErr: "database_info.failover: not supported with postgres driver; use Patroni/HAProxy or Pgpool-II",
		},
		{
			name: "empty db",
			info: &DatabaseInfo{
				DriverName:     DriverNamePostgres,
				Host:           "127.0.0.1",
				Port:           1,
				Username:       "postgres",
				ConnectTimeout: &timeout,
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

func TestNewDatabaseConnectionPostgresUnreachable(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	timeout := 500 * time.Millisecond
	info := &DatabaseInfo{
		DriverName:     DriverNamePostgres,
		Host:           "127.0.0.1",
		Port:           1,
		Username:       "postgres",
		DBName:         "plugnmeet",
		ConnectTimeout: &timeout,
	}

	if _, err := NewDatabaseConnection(ctx, info, log.StandardLogger()); err == nil {
		t.Fatal("expected an error for an unreachable PostgreSQL database")
	}
}

// TestNewDatabaseConnectionPostgresIntegration connects to a real PostgreSQL
// server described by PNM_TEST_PG_DSN (libpq keyword/value format, for example
// "host=localhost port=5432 user=postgres password=secret dbname=plugnmeet
// sslmode=disable"). It is skipped when the variable is not set.
func TestNewDatabaseConnectionPostgresIntegration(t *testing.T) {
	raw := strings.TrimSpace(os.Getenv("PNM_TEST_PG_DSN"))
	if raw == "" {
		t.Skip("PNM_TEST_PG_DSN is not set")
	}

	params := parseTestPostgresDSN(t, raw)
	info := &DatabaseInfo{
		DriverName: DriverNamePostgres,
		Host:       params["host"],
		Username:   params["user"],
		Password:   params["password"],
		DBName:     params["dbname"],
	}
	if port, err := strconv.Atoi(params["port"]); err == nil {
		info.Port = int32(port)
	}
	if sslMode, ok := params["sslmode"]; ok {
		info.SSLMode = &sslMode
	}
	if loc, ok := params["TimeZone"]; ok && loc != "" {
		info.Loc = &loc
	}

	if err := ValidateDatabaseInfo(info); err != nil {
		t.Fatalf("ValidateDatabaseInfo() error = %v", err)
	}

	ctx := context.Background()
	db, err := NewDatabaseConnection(ctx, info, log.StandardLogger())
	if err != nil {
		t.Fatalf("NewDatabaseConnection() error = %v", err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatalf("db.DB() error = %v", err)
	}
	defer sqlDB.Close()

	var version string
	if err := sqlDB.QueryRowContext(ctx, "SELECT VERSION()").Scan(&version); err != nil {
		t.Fatalf("SELECT VERSION() error = %v", err)
	}
	if version == "" {
		t.Fatal("expected non-empty PostgreSQL version")
	}

	if err := db.AutoMigrate(&postgresTestModel{}); err != nil {
		t.Fatalf("AutoMigrate() error = %v", err)
	}
	if err := db.AutoMigrate(&postgresTestModel{}); err != nil {
		t.Fatalf("second AutoMigrate() error = %v", err)
	}
	defer db.Migrator().DropTable(&postgresTestModel{})

	// Use a unique name so repeated runs against a persistent database pass.
	name := "pg-room-" + strconv.FormatInt(time.Now().UnixNano(), 10)
	row := postgresTestModel{Name: name, RoomSID: "room-sid-1"}
	if err := db.Create(&row).Error; err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if row.ID == 0 {
		t.Fatal("expected generated primary key")
	}

	var got postgresTestModel
	if err := db.First(&got, row.ID).Error; err != nil {
		t.Fatalf("First() error = %v", err)
	}
	if got.Name != row.Name || got.RoomSID != row.RoomSID {
		t.Fatalf("unexpected row %+v", got)
	}

	dup := postgresTestModel{Name: name, RoomSID: "room-sid-2"}
	if err := db.Create(&dup).Error; err == nil {
		t.Fatal("expected unique constraint error for duplicate name")
	}
}

// parseTestPostgresDSN parses a libpq keyword/value connection string into a
// map. Only the subset used in tests is supported: key=value where value may
// be single quoted with backslash escapes.
func parseTestPostgresDSN(t *testing.T, raw string) map[string]string {
	t.Helper()
	out := make(map[string]string)
	i := 0
	for i < len(raw) {
		for i < len(raw) && (raw[i] == ' ' || raw[i] == '\t' || raw[i] == '\n') {
			i++
		}
		if i >= len(raw) {
			break
		}
		keyStart := i
		for i < len(raw) && raw[i] != '=' && raw[i] != ' ' {
			i++
		}
		if i >= len(raw) || raw[i] != '=' {
			t.Fatalf("invalid PNM_TEST_PG_DSN near %q", raw[keyStart:])
		}
		key := raw[keyStart:i]
		i++
		var value strings.Builder
		if i < len(raw) && raw[i] == '\'' {
			i++
			for i < len(raw) && raw[i] != '\'' {
				if raw[i] == '\\' && i+1 < len(raw) {
					i++
				}
				value.WriteByte(raw[i])
				i++
			}
			if i >= len(raw) {
				t.Fatalf("unterminated quote in PNM_TEST_PG_DSN for %q", key)
			}
			i++ // closing quote
		} else {
			for i < len(raw) && raw[i] != ' ' && raw[i] != '\t' && raw[i] != '\n' {
				value.WriteByte(raw[i])
				i++
			}
		}
		out[key] = value.String()
	}
	return out
}
