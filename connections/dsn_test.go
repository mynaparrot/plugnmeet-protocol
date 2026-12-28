package connections

import (
	"testing"
	"time"
)

func strPtr(s string) *string { return &s }
func boolPtr(b bool) *bool    { return &b }

func TestDriver(t *testing.T) {
	tt := []struct {
		name string
		info *DatabaseInfo
		want string
	}{
		{name: "empty defaults to mysql", info: &DatabaseInfo{}, want: DriverNameMySQL},
		{name: "whitespace defaults to mysql", info: &DatabaseInfo{DriverName: "   "}, want: DriverNameMySQL},
		{name: "mysql", info: &DatabaseInfo{DriverName: "mysql"}, want: DriverNameMySQL},
		{name: "mysql with spaces and case", info: &DatabaseInfo{DriverName: " MySQL "}, want: DriverNameMySQL},
		{name: "sqlite", info: &DatabaseInfo{DriverName: "sqlite"}, want: DriverNameSQLite},
		{name: "sqlite with spaces and case", info: &DatabaseInfo{DriverName: " SQLite "}, want: DriverNameSQLite},
		{name: "other lowercased", info: &DatabaseInfo{DriverName: "PostgreSQL"}, want: "postgresql"},
	}
	for _, tc := range tt {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.info.Driver(); got != tc.want {
				t.Fatalf("Driver() = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestBuildMySQLDSN(t *testing.T) {
	info := &DatabaseInfo{
		DriverName: DriverNameMySQL,
		Host:       "mysql.local",
		Port:       3306,
		Username:   "root",
		Password:   "secret",
		DBName:     "plugnmeet",
	}

	got := BuildMySQLDSN(info, "utf8mb4", "UTC", 3*time.Second)
	want := "root:secret@tcp(mysql.local:3306)/plugnmeet?charset=utf8mb4&parseTime=True&loc=UTC&timeout=3s"
	if got != want {
		t.Fatalf("BuildMySQLDSN() = %q, want %q", got, want)
	}

	// Verify full optional parameters and byte-for-byte format.
	read := 5 * time.Second
	write := 7 * time.Second
	info.Charset = strPtr("utf8")
	info.Loc = strPtr("Asia/Dhaka")
	info.ReadTimeout = &read
	info.WriteTimeout = &write

	got = BuildMySQLDSN(info, "utf8", "Asia%2FDhaka", 3*time.Second)
	want = "root:secret@tcp(mysql.local:3306)/plugnmeet?charset=utf8&parseTime=True&loc=Asia%2FDhaka&timeout=3s&readTimeout=5s&writeTimeout=7s"
	if got != want {
		t.Fatalf("BuildMySQLDSN() = %q, want %q", got, want)
	}
}

func TestBuildMySQLReplicaDSN(t *testing.T) {
	info := &DatabaseInfo{
		Host: "mysql.local", Port: 3306, Username: "root", Password: "secret", DBName: "plugnmeet",
	}
	replica := ReplicaDBInfo{
		Host: "replica.local", Port: 3307, Username: "reader", Password: "rsecret",
	}

	got := BuildMySQLReplicaDSN(info, replica, "utf8mb4", "UTC", 3*time.Second)
	want := "reader:rsecret@tcp(replica.local:3307)/plugnmeet?charset=utf8mb4&parseTime=True&loc=UTC&timeout=3s"
	if got != want {
		t.Fatalf("BuildMySQLReplicaDSN() = %q, want %q", got, want)
	}
}

func TestBuildSQLiteDSN(t *testing.T) {
	const defaultParams = "_journal_mode=WAL&_busy_timeout=5000&_foreign_keys=on&_synchronous=NORMAL&_txlock=immediate"

	tt := []struct {
		name string
		info *DatabaseInfo
		want string
	}{
		{
			name: "default",
			info: &DatabaseInfo{DriverName: DriverNameSQLite, DBName: "/data/plugnmeet.db"},
			want: "/data/plugnmeet.db?" + defaultParams,
		},
		{
			name: "memory",
			info: &DatabaseInfo{DriverName: DriverNameSQLite, DBName: ":memory:"},
			want: ":memory:?" + defaultParams,
		},
		{
			name: "file URI without query",
			info: &DatabaseInfo{DriverName: DriverNameSQLite, DBName: "file:/data/plugnmeet.db"},
			want: "file:/data/plugnmeet.db?" + defaultParams,
		},
		{
			name: "file URI with query",
			info: &DatabaseInfo{DriverName: DriverNameSQLite, DBName: "file::memory:?cache=shared"},
			want: "file::memory:?cache=shared&" + defaultParams,
		},
		{
			name: "path with trailing question mark",
			info: &DatabaseInfo{DriverName: DriverNameSQLite, DBName: "file:test.db?"},
			want: "file:test.db?" + defaultParams,
		},
		{
			name: "overrides",
			info: &DatabaseInfo{
				DriverName: DriverNameSQLite,
				DBName:     "/data/plugnmeet.db",
				SQLite: &SQLiteSettings{
					JournalMode: strPtr("delete"),
					BusyTimeout: durPtr(10 * time.Second),
					ForeignKeys: boolPtr(false),
					Synchronous: strPtr("full"),
					TxLock:      strPtr("EXCLUSIVE"),
				},
			},
			want: "/data/plugnmeet.db?_journal_mode=DELETE&_busy_timeout=10000&_foreign_keys=off&_synchronous=FULL&_txlock=exclusive",
		},
		{
			name: "overrides with existing query",
			info: &DatabaseInfo{
				DriverName: DriverNameSQLite,
				DBName:     "file:test.db?mode=rwc",
				SQLite: &SQLiteSettings{
					JournalMode: strPtr("PERSIST"),
					BusyTimeout: durPtr(1500 * time.Millisecond),
					ForeignKeys: boolPtr(true),
					Synchronous: strPtr("EXTRA"),
					TxLock:      strPtr("deferred"),
				},
			},
			want: "file:test.db?mode=rwc&_journal_mode=PERSIST&_busy_timeout=1500&_foreign_keys=on&_synchronous=EXTRA&_txlock=deferred",
		},
		{
			name: "zero busy timeout falls back to default",
			info: &DatabaseInfo{
				DriverName: DriverNameSQLite,
				DBName:     "/data/plugnmeet.db",
				SQLite:     &SQLiteSettings{BusyTimeout: durPtr(0)},
			},
			want: "/data/plugnmeet.db?" + defaultParams,
		},
		{
			name: "empty settings fall back to defaults",
			info: &DatabaseInfo{
				DriverName: DriverNameSQLite,
				DBName:     "/data/plugnmeet.db",
				SQLite: &SQLiteSettings{
					JournalMode: strPtr("  "),
					Synchronous: strPtr(""),
					TxLock:      strPtr(" "),
				},
			},
			want: "/data/plugnmeet.db?" + defaultParams,
		},
	}
	for _, tc := range tt {
		t.Run(tc.name, func(t *testing.T) {
			if got := BuildSQLiteDSN(tc.info); got != tc.want {
				t.Fatalf("BuildSQLiteDSN() = %q, want %q", got, tc.want)
			}
		})
	}
}

func durPtr(d time.Duration) *time.Duration { return &d }
