package connections

import (
	"testing"
	"time"
)

func TestValidateDatabaseInfo(t *testing.T) {
	tt := []struct {
		name    string
		info    *DatabaseInfo
		wantErr string
	}{
		{
			name: "valid",
			info: &DatabaseInfo{Host: "localhost", Port: 3306, DBName: "plugnmeet"},
		},
		{
			name:    "missing host",
			info:    &DatabaseInfo{Port: 3306, DBName: "plugnmeet"},
			wantErr: "database_info.host: required",
		},
		{
			name:    "blank host",
			info:    &DatabaseInfo{Host: "  ", Port: 3306, DBName: "plugnmeet"},
			wantErr: "database_info.host: required",
		},
		{
			name:    "missing port",
			info:    &DatabaseInfo{Host: "localhost", DBName: "plugnmeet"},
			wantErr: "database_info.port: port 0 must be between 1 and 65535",
		},
		{
			name:    "invalid port",
			info:    &DatabaseInfo{Host: "localhost", Port: 70000, DBName: "plugnmeet"},
			wantErr: "database_info.port: port 70000 must be between 1 and 65535",
		},
		{
			name:    "missing db",
			info:    &DatabaseInfo{Host: "localhost", Port: 3306},
			wantErr: "database_info.db: required",
		},
		{
			name: "valid replica with inherited port",
			info: &DatabaseInfo{
				Host: "localhost", Port: 3306, DBName: "plugnmeet",
				Replicas: []ReplicaDBInfo{{Host: "replica.local"}, {Host: "replica2.local", Port: 3307}},
			},
		},
		{
			name: "replica missing host",
			info: &DatabaseInfo{
				Host: "localhost", Port: 3306, DBName: "plugnmeet",
				Replicas: []ReplicaDBInfo{{Host: "replica.local"}, {Port: 3307}},
			},
			wantErr: "database_info.replicas[1].host: required",
		},
		{
			name: "replica invalid port",
			info: &DatabaseInfo{
				Host: "localhost", Port: 3306, DBName: "plugnmeet",
				Replicas: []ReplicaDBInfo{{Host: "replica.local", Port: -1}},
			},
			wantErr: "database_info.replicas[0].port: port -1 must be between 1 and 65535",
		},
		{
			name: "valid failover hosts",
			info: &DatabaseInfo{
				Host: "localhost", Port: 3306, DBName: "plugnmeet",
				Failover: &FailoverSettings{Hosts: []ReplicaDBInfo{{Host: "db2.local"}, {Host: "db3.local", Port: 3308}}},
			},
		},
		{
			name: "failover host missing host",
			info: &DatabaseInfo{
				Host: "localhost", Port: 3306, DBName: "plugnmeet",
				Failover: &FailoverSettings{Hosts: []ReplicaDBInfo{{Port: 3307}}},
			},
			wantErr: "database_info.failover.hosts[0].host: required",
		},
		{
			name: "failover host invalid port",
			info: &DatabaseInfo{
				Host: "localhost", Port: 3306, DBName: "plugnmeet",
				Failover: &FailoverSettings{Hosts: []ReplicaDBInfo{{Host: "db2.local", Port: 66000}}},
			},
			wantErr: "database_info.failover.hosts[0].port: port 66000 must be between 1 and 65535",
		},
	}

	for _, tc := range tt {
		t.Run(tc.name, func(t *testing.T) {
			err := ValidateDatabaseInfo(tc.info)
			assertErr(t, err, tc.wantErr)
			if err2 := tc.info.Validate(); (err2 == nil) != (err == nil) {
				t.Fatalf("Validate() and ValidateDatabaseInfo() disagree: %v vs %v", err2, err)
			}
		})
	}
}

func TestValidateDatabaseInfoDrivers(t *testing.T) {
	tt := []struct {
		name    string
		info    *DatabaseInfo
		wantErr string
	}{
		{
			name: "explicit mysql valid",
			info: &DatabaseInfo{DriverName: DriverNameMySQL, Host: "localhost", Port: 3306, DBName: "plugnmeet"},
		},
		{
			name:    "explicit mysql missing host",
			info:    &DatabaseInfo{DriverName: DriverNameMySQL, Port: 3306, DBName: "plugnmeet"},
			wantErr: "database_info.host: required",
		},
		{
			name:    "unsupported driver",
			info:    &DatabaseInfo{DriverName: "oracle", Host: "localhost", Port: 1521, DBName: "plugnmeet"},
			wantErr: `database_info.driver_name: unsupported driver "oracle", supported: mysql, postgres, sqlite`,
		},
		{
			name:    "unsupported driver with whitespace and case",
			info:    &DatabaseInfo{DriverName: " MariaDB ", DBName: "plugnmeet"},
			wantErr: `database_info.driver_name: unsupported driver " MariaDB ", supported: mysql, postgres, sqlite`,
		},
		{
			name: "postgres valid minimal",
			info: &DatabaseInfo{DriverName: DriverNamePostgres, Host: "pg.local", Port: 5432, DBName: "plugnmeet"},
		},
		{
			name: "postgresql alias valid",
			info: &DatabaseInfo{DriverName: "PostgreSQL", Host: "pg.local", Port: 5432, DBName: "plugnmeet"},
		},
		{
			name: "postgres valid with ssl_mode and replicas",
			info: &DatabaseInfo{
				DriverName: DriverNamePostgres,
				Host:       "pg.local",
				Port:       5432,
				DBName:     "plugnmeet",
				SSLMode:    strPtr("require"),
				Replicas: []ReplicaDBInfo{
					{Host: "replica.local"},
					{Host: "replica2.local", Port: 5433, Username: "reader", Password: "secret", SSLMode: strPtr("verify-full")},
				},
			},
		},
		{
			name:    "postgres missing host",
			info:    &DatabaseInfo{DriverName: DriverNamePostgres, Port: 5432, DBName: "plugnmeet"},
			wantErr: "database_info.host: required",
		},
		{
			name:    "postgres blank host",
			info:    &DatabaseInfo{DriverName: DriverNamePostgres, Host: "  ", Port: 5432, DBName: "plugnmeet"},
			wantErr: "database_info.host: required",
		},
		{
			name:    "postgres missing port",
			info:    &DatabaseInfo{DriverName: DriverNamePostgres, Host: "pg.local", DBName: "plugnmeet"},
			wantErr: "database_info.port: port 0 must be between 1 and 65535",
		},
		{
			name:    "postgres invalid port",
			info:    &DatabaseInfo{DriverName: DriverNamePostgres, Host: "pg.local", Port: 70000, DBName: "plugnmeet"},
			wantErr: "database_info.port: port 70000 must be between 1 and 65535",
		},
		{
			name:    "postgres missing db",
			info:    &DatabaseInfo{DriverName: DriverNamePostgres, Host: "pg.local", Port: 5432},
			wantErr: "database_info.db: required",
		},
		{
			name: "postgres invalid ssl_mode",
			info: &DatabaseInfo{
				DriverName: DriverNamePostgres, Host: "pg.local", Port: 5432, DBName: "plugnmeet",
				SSLMode: strPtr("bogus"),
			},
			wantErr: `database_info.ssl_mode: unsupported value "bogus"`,
		},
		{
			name: "postgres replica missing host",
			info: &DatabaseInfo{
				DriverName: DriverNamePostgres, Host: "pg.local", Port: 5432, DBName: "plugnmeet",
				Replicas: []ReplicaDBInfo{{Host: "replica.local"}, {Port: 5433}},
			},
			wantErr: "database_info.replicas[1].host: required",
		},
		{
			name: "postgres replica invalid port",
			info: &DatabaseInfo{
				DriverName: DriverNamePostgres, Host: "pg.local", Port: 5432, DBName: "plugnmeet",
				Replicas: []ReplicaDBInfo{{Host: "replica.local", Port: -1}},
			},
			wantErr: "database_info.replicas[0].port: port -1 must be between 1 and 65535",
		},
		{
			name: "postgres replica invalid ssl_mode",
			info: &DatabaseInfo{
				DriverName: DriverNamePostgres, Host: "pg.local", Port: 5432, DBName: "plugnmeet",
				Replicas: []ReplicaDBInfo{{Host: "replica.local", SSLMode: strPtr("bogus")}},
			},
			wantErr: `database_info.replicas[0].ssl_mode: unsupported value "bogus"`,
		},
		{
			name: "postgres rejects failover hosts",
			info: &DatabaseInfo{
				DriverName: DriverNamePostgres, Host: "pg.local", Port: 5432, DBName: "plugnmeet",
				Failover: &FailoverSettings{Hosts: []ReplicaDBInfo{{Host: "db2.local", Port: 5432}}},
			},
			wantErr: "database_info.failover: not supported with postgres driver; use Patroni/HAProxy or Pgpool-II",
		},
		{
			name: "postgres rejects galera_check",
			info: &DatabaseInfo{
				DriverName: DriverNamePostgres, Host: "pg.local", Port: 5432, DBName: "plugnmeet",
				Failover: &FailoverSettings{GaleraCheck: boolPtr(false)},
			},
			wantErr: "database_info.failover: not supported with postgres driver; use Patroni/HAProxy or Pgpool-II",
		},
		{
			name: "postgres allows empty failover settings",
			info: &DatabaseInfo{
				DriverName: DriverNamePostgres, Host: "pg.local", Port: 5432, DBName: "plugnmeet",
				Failover: &FailoverSettings{},
			},
		},
		{
			name: "mysql still accepts failover and ignores ssl_mode",
			info: &DatabaseInfo{
				DriverName: DriverNameMySQL, Host: "localhost", Port: 3306, DBName: "plugnmeet",
				SSLMode:  strPtr("bogus"),
				Failover: &FailoverSettings{Hosts: []ReplicaDBInfo{{Host: "db2.local"}}, GaleraCheck: boolPtr(true)},
			},
		},
		{
			name: "sqlite valid minimal",
			info: &DatabaseInfo{DriverName: DriverNameSQLite, DBName: "/data/plugnmeet.db"},
		},
		{
			name: "sqlite valid case-insensitive driver",
			info: &DatabaseInfo{DriverName: "SQLite", DBName: ":memory:"},
		},
		{
			name: "sqlite valid with settings",
			info: &DatabaseInfo{
				DriverName: DriverNameSQLite,
				DBName:     "/data/plugnmeet.db",
				SQLite: &SQLiteSettings{
					JournalMode: strPtr("wal"),
					BusyTimeout: durPtr(500 * time.Millisecond),
					ForeignKeys: boolPtr(true),
					Synchronous: strPtr("normal"),
					TxLock:      strPtr("IMMEDIATE"),
				},
			},
		},
		{
			name:    "sqlite missing db",
			info:    &DatabaseInfo{DriverName: DriverNameSQLite},
			wantErr: "database_info.db: required",
		},
		{
			name:    "sqlite blank db",
			info:    &DatabaseInfo{DriverName: DriverNameSQLite, DBName: "  "},
			wantErr: "database_info.db: required",
		},
		{
			name: "sqlite rejects replicas",
			info: &DatabaseInfo{
				DriverName: DriverNameSQLite,
				DBName:     "/data/plugnmeet.db",
				Replicas:   []ReplicaDBInfo{{Host: "replica.local"}},
			},
			wantErr: "database_info.replicas: not supported with sqlite driver",
		},
		{
			name: "sqlite rejects failover hosts",
			info: &DatabaseInfo{
				DriverName: DriverNameSQLite,
				DBName:     "/data/plugnmeet.db",
				Failover:   &FailoverSettings{Hosts: []ReplicaDBInfo{{Host: "db2.local"}}},
			},
			wantErr: "database_info.failover: not supported with sqlite driver",
		},
		{
			name: "sqlite allows failover without hosts",
			info: &DatabaseInfo{
				DriverName: DriverNameSQLite,
				DBName:     "/data/plugnmeet.db",
				Failover:   &FailoverSettings{},
			},
		},
		{
			name: "sqlite ignores host and port",
			info: &DatabaseInfo{DriverName: DriverNameSQLite, Host: "ignored", Port: -1, DBName: "/data/plugnmeet.db"},
		},
		{
			name: "sqlite invalid journal mode",
			info: &DatabaseInfo{
				DriverName: DriverNameSQLite,
				DBName:     "/data/plugnmeet.db",
				SQLite:     &SQLiteSettings{JournalMode: strPtr("bogus")},
			},
			wantErr: `database_info.sqlite.journal_mode: unsupported value "bogus"`,
		},
		{
			name: "sqlite invalid synchronous",
			info: &DatabaseInfo{
				DriverName: DriverNameSQLite,
				DBName:     "/data/plugnmeet.db",
				SQLite:     &SQLiteSettings{Synchronous: strPtr("bogus")},
			},
			wantErr: `database_info.sqlite.synchronous: unsupported value "bogus"`,
		},
		{
			name: "sqlite invalid txlock",
			info: &DatabaseInfo{
				DriverName: DriverNameSQLite,
				DBName:     "/data/plugnmeet.db",
				SQLite:     &SQLiteSettings{TxLock: strPtr("bogus")},
			},
			wantErr: `database_info.sqlite.txlock: unsupported value "bogus"`,
		},
		{
			name: "sqlite busy timeout too small",
			info: &DatabaseInfo{
				DriverName: DriverNameSQLite,
				DBName:     "/data/plugnmeet.db",
				SQLite:     &SQLiteSettings{BusyTimeout: durPtr(500 * time.Microsecond)},
			},
			wantErr: "database_info.sqlite.busy_timeout: must be at least 1ms",
		},
		{
			name: "sqlite busy timeout negative",
			info: &DatabaseInfo{
				DriverName: DriverNameSQLite,
				DBName:     "/data/plugnmeet.db",
				SQLite:     &SQLiteSettings{BusyTimeout: durPtr(-time.Second)},
			},
			wantErr: "database_info.sqlite.busy_timeout: must be at least 1ms",
		},
	}

	for _, tc := range tt {
		t.Run(tc.name, func(t *testing.T) {
			err := ValidateDatabaseInfo(tc.info)
			assertErr(t, err, tc.wantErr)
			if err2 := tc.info.Validate(); (err2 == nil) != (err == nil) {
				t.Fatalf("Validate() and ValidateDatabaseInfo() disagree: %v vs %v", err2, err)
			}
		})
	}
}

func TestValidateRedisInfo(t *testing.T) {
	tt := []struct {
		name    string
		info    *RedisInfo
		wantErr string
	}{
		{
			name: "valid standalone",
			info: &RedisInfo{Host: "localhost:6379"},
		},
		{
			name:    "standalone missing port",
			info:    &RedisInfo{Host: "localhost"},
			wantErr: `redis_info.host: "localhost" must be in host:port format`,
		},
		{
			name:    "standalone empty host",
			info:    &RedisInfo{},
			wantErr: `redis_info.host: "" must be in host:port format`,
		},
		{
			name:    "standalone invalid port",
			info:    &RedisInfo{Host: "localhost:notaport"},
			wantErr: `redis_info.host: "localhost:notaport" has an invalid port`,
		},
		{
			name:    "standalone port out of range",
			info:    &RedisInfo{Host: "localhost:70000"},
			wantErr: "redis_info.host: port 70000 must be between 1 and 65535",
		},
		{
			name: "valid sentinel",
			info: &RedisInfo{MasterName: "mymaster", SentinelAddresses: []string{"10.0.0.1:26379", "10.0.0.2:26379"}},
		},
		{
			name:    "sentinel without master name",
			info:    &RedisInfo{SentinelAddresses: []string{"10.0.0.1:26379"}},
			wantErr: "redis_info.sentinel_master_name: required when sentinel_addresses is set",
		},
		{
			name:    "sentinel invalid address",
			info:    &RedisInfo{MasterName: "mymaster", SentinelAddresses: []string{"10.0.0.1"}},
			wantErr: `redis_info.sentinel_addresses[0]: "10.0.0.1" must be in host:port format`,
		},
		{
			name: "valid cluster",
			info: &RedisInfo{ClusterAddresses: []string{"10.0.0.1:6379", "10.0.0.2:6379"}},
		},
		{
			name:    "cluster invalid address",
			info:    &RedisInfo{ClusterAddresses: []string{"10.0.0.1:6379", "10.0.0.2:abc"}},
			wantErr: `redis_info.cluster_addresses[1]: "10.0.0.2:abc" has an invalid port`,
		},
		{
			name:    "cluster and sentinel conflict",
			info:    &RedisInfo{MasterName: "mymaster", ClusterAddresses: []string{"10.0.0.1:6379"}, SentinelAddresses: []string{"10.0.0.1:26379"}},
			wantErr: "redis_info: cannot set both cluster_addresses and sentinel_addresses",
		},
	}

	for _, tc := range tt {
		t.Run(tc.name, func(t *testing.T) {
			err := ValidateRedisInfo(tc.info)
			assertErr(t, err, tc.wantErr)
			if err2 := tc.info.Validate(); (err2 == nil) != (err == nil) {
				t.Fatalf("Validate() and ValidateRedisInfo() disagree: %v vs %v", err2, err)
			}
		})
	}
}

func assertErr(t *testing.T, err error, want string) {
	t.Helper()

	if want == "" {
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		return
	}
	if err == nil {
		t.Fatalf("expected error %q, got nil", want)
	}
	if err.Error() != want {
		t.Fatalf("expected error %q, got %q", want, err.Error())
	}
}
