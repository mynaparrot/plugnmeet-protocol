package connections

import (
	"regexp"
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
		{name: "sqlite", info: &DatabaseInfo{DriverName: DriverNameSQLite}, want: DriverNameSQLite},
		{name: "sqlite with spaces and case", info: &DatabaseInfo{DriverName: " SQLite "}, want: DriverNameSQLite},
		{name: "postgres", info: &DatabaseInfo{DriverName: DriverNamePostgres}, want: DriverNamePostgres},
		{name: "postgres with spaces and case", info: &DatabaseInfo{DriverName: " Postgres "}, want: DriverNamePostgres},
		{name: "postgresql alias", info: &DatabaseInfo{DriverName: "PostgreSQL"}, want: DriverNamePostgres},
		{name: "postgresql alias with spaces and case", info: &DatabaseInfo{DriverName: " postgresql "}, want: DriverNamePostgres},
		{name: "other lowercased", info: &DatabaseInfo{DriverName: "Oracle"}, want: "oracle"},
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

func TestBuildPostgresDSN(t *testing.T) {
	info := &DatabaseInfo{
		DriverName: DriverNamePostgres,
		Host:       "pg.local",
		Port:       5432,
		Username:   "root",
		Password:   "secret",
		DBName:     "plugnmeet",
	}

	got := BuildPostgresDSN(info, "", 3*time.Second)
	want := "host=pg.local port=5432 user=root password=secret dbname=plugnmeet sslmode=prefer connect_timeout=3 TimeZone=UTC"
	if got != want {
		t.Fatalf("BuildPostgresDSN() = %q, want %q", got, want)
	}

	// MySQL-only parameters must not leak into the PostgreSQL DSN.
	read := 5 * time.Second
	write := 7 * time.Second
	info.Charset = strPtr("utf8mb4")
	info.Loc = strPtr("Asia/Dhaka")
	info.ReadTimeout = &read
	info.WriteTimeout = &write

	got = BuildPostgresDSN(info, "require", 1500*time.Millisecond)
	want = "host=pg.local port=5432 user=root password=secret dbname=plugnmeet sslmode=require connect_timeout=2 TimeZone=Asia/Dhaka"
	if got != want {
		t.Fatalf("BuildPostgresDSN() = %q, want %q", got, want)
	}

	tt := []struct {
		name           string
		sslMode        string
		connectTimeout time.Duration
		wantSSLMode    string
		wantTimeout    string
	}{
		{name: "empty sslmode defaults to prefer", sslMode: "", connectTimeout: 3 * time.Second, wantSSLMode: "prefer", wantTimeout: "3"},
		{name: "whitespace sslmode defaults to prefer", sslMode: "  ", connectTimeout: 3 * time.Second, wantSSLMode: "prefer", wantTimeout: "3"},
		{name: "sslmode case and spaces", sslMode: " Verify-Full ", connectTimeout: 3 * time.Second, wantSSLMode: "verify-full", wantTimeout: "3"},
		{name: "sslmode require", sslMode: "require", connectTimeout: 3 * time.Second, wantSSLMode: "require", wantTimeout: "3"},
		{name: "sslmode verify-ca", sslMode: "verify-ca", connectTimeout: 3 * time.Second, wantSSLMode: "verify-ca", wantTimeout: "3"},
		{name: "sslmode allow", sslMode: "allow", connectTimeout: 3 * time.Second, wantSSLMode: "allow", wantTimeout: "3"},
		{name: "sslmode prefer", sslMode: "prefer", connectTimeout: 3 * time.Second, wantSSLMode: "prefer", wantTimeout: "3"},
		{name: "sslmode disable", sslMode: "disable", connectTimeout: 3 * time.Second, wantSSLMode: "disable", wantTimeout: "3"},
		{name: "zero timeout is 1 second", sslMode: "", connectTimeout: 0, wantSSLMode: "prefer", wantTimeout: "1"},
		{name: "negative timeout is 1 second", sslMode: "", connectTimeout: -time.Second, wantSSLMode: "prefer", wantTimeout: "1"},
		{name: "sub-second timeout rounds up", sslMode: "", connectTimeout: 10 * time.Millisecond, wantSSLMode: "prefer", wantTimeout: "1"},
		{name: "fractional timeout rounds up", sslMode: "", connectTimeout: 2*time.Second + time.Millisecond, wantSSLMode: "prefer", wantTimeout: "3"},
	}
	for _, tc := range tt {
		t.Run(tc.name, func(t *testing.T) {
			base := &DatabaseInfo{Host: "pg.local", Port: 5432, Username: "root", Password: "secret", DBName: "plugnmeet"}
			got := BuildPostgresDSN(base, tc.sslMode, tc.connectTimeout)
			want := "host=pg.local port=5432 user=root password=secret dbname=plugnmeet sslmode=" + tc.wantSSLMode + " connect_timeout=" + tc.wantTimeout + " TimeZone=UTC"
			if got != want {
				t.Fatalf("BuildPostgresDSN() = %q, want %q", got, want)
			}
		})
	}
}

func TestBuildPostgresDSNEscaping(t *testing.T) {
	info := &DatabaseInfo{
		Host:     "pg.local",
		Port:     5432,
		Username: `o'neil`,
		Password: `p@ss\word's`,
		DBName:   `plug nmeet`,
		Loc:      strPtr(`Europe/Moscow`),
	}

	got := BuildPostgresDSN(info, "disable", 3*time.Second)
	want := `host=pg.local port=5432 user='o\'neil' password='p@ss\\word\'s' dbname='plug nmeet' sslmode=disable connect_timeout=3 TimeZone=Europe/Moscow`
	if got != want {
		t.Fatalf("BuildPostgresDSN() = %q, want %q", got, want)
	}
}

func TestBuildPostgresReplicaDSN(t *testing.T) {
	info := &DatabaseInfo{
		Host:     "pg.local",
		Port:     5432,
		Username: "root",
		Password: "secret",
		DBName:   "plugnmeet",
		SSLMode:  strPtr("require"),
		Loc:      strPtr("Asia/Dhaka"),
	}

	// Replica only sets host: username, password, port and ssl_mode are inherited.
	replica := ReplicaDBInfo{Host: "replica.local"}
	got := BuildPostgresReplicaDSN(info, replica, "require", 3*time.Second)
	want := "host=replica.local port=5432 user=root password=secret dbname=plugnmeet sslmode=require connect_timeout=3 TimeZone=Asia/Dhaka"
	if got != want {
		t.Fatalf("BuildPostgresReplicaDSN() = %q, want %q", got, want)
	}

	// Per-replica overrides win.
	replica = ReplicaDBInfo{
		Host:     "replica.local",
		Port:     5433,
		Username: "reader",
		Password: "rsecret",
		SSLMode:  strPtr("verify-full"),
	}
	got = BuildPostgresReplicaDSN(info, replica, "require", 1500*time.Millisecond)
	want = "host=replica.local port=5433 user=reader password=rsecret dbname=plugnmeet sslmode=verify-full connect_timeout=2 TimeZone=Asia/Dhaka"
	if got != want {
		t.Fatalf("BuildPostgresReplicaDSN() = %q, want %q", got, want)
	}

	// An empty replica ssl_mode inherits the primary sslmode argument.
	replica = ReplicaDBInfo{Host: "replica.local", SSLMode: strPtr("  ")}
	got = BuildPostgresReplicaDSN(info, replica, "verify-ca", 3*time.Second)
	want = "host=replica.local port=5432 user=root password=secret dbname=plugnmeet sslmode=verify-ca connect_timeout=3 TimeZone=Asia/Dhaka"
	if got != want {
		t.Fatalf("BuildPostgresReplicaDSN() = %q, want %q", got, want)
	}
}

func TestBuildPostgresDSNTimeZoneUnquotedForGorm(t *testing.T) {
	// gorm.io/driver/postgres extracts TimeZone from the raw DSN with
	// regexp `(time_zone|TimeZone|timezone)=(.*?)($|&| )` and passes the
	// captured text straight into pgx.RuntimeParams, so it must not be quoted.
	info := &DatabaseInfo{
		Host: "pg.local", Port: 5432, Username: "root", Password: "secret",
		DBName: "plugnmeet", Loc: strPtr("Europe/Moscow"),
	}
	got := BuildPostgresDSN(info, "disable", 3*time.Second)
	re := regexp.MustCompile(`(time_zone|TimeZone|timezone)=(.*?)($|&| )`)
	m := re.FindStringSubmatch(got)
	if len(m) < 3 || m[2] != "Europe/Moscow" {
		t.Fatalf("gorm TimeZone regexp captured %q from %q", m, got)
	}
}

func TestBuildPostgresDSNConnectTimeout(t *testing.T) {
	tt := []struct {
		in   time.Duration
		want int64
	}{
		{in: -time.Second, want: 1},
		{in: 0, want: 1},
		{in: time.Nanosecond, want: 1},
		{in: 999 * time.Millisecond, want: 1},
		{in: time.Second, want: 1},
		{in: time.Second + time.Nanosecond, want: 2},
		{in: 1500 * time.Millisecond, want: 2},
		{in: 3 * time.Second, want: 3},
		{in: time.Duration(1<<63 - 1), want: int64((1<<63-1)/int64(time.Second)) + 1},
	}
	for _, tc := range tt {
		if got := postgresConnectTimeoutSeconds(tc.in); got != tc.want {
			t.Fatalf("postgresConnectTimeoutSeconds(%s) = %d, want %d", tc.in, got, tc.want)
		}
	}
}

func durPtr(d time.Duration) *time.Duration { return &d }
