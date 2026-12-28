package connections

import (
	"fmt"
	"net"
	"strconv"
	"strings"
	"time"
)

// ValidateDatabaseInfo validates the primary, replica and failover settings.
func ValidateDatabaseInfo(d *DatabaseInfo) error {
	return d.Validate()
}

func (d *DatabaseInfo) Validate() error {
	driver := d.Driver()
	switch driver {
	case DriverNameMySQL:
		// existing MySQL behaviour and error strings are unchanged
	case DriverNamePostgres:
		return d.validatePostgres()
	case DriverNameSQLite:
		if err := d.validateSQLite(); err != nil {
			return err
		}
	default:
		return fmt.Errorf("database_info.driver_name: unsupported driver %q, supported: %s, %s, %s",
			d.DriverName, DriverNameMySQL, DriverNamePostgres, DriverNameSQLite)
	}

	if driver == DriverNameMySQL {
		if strings.TrimSpace(d.Host) == "" {
			return fmt.Errorf("database_info.host: required")
		}
		if err := validatePort("database_info.port", int(d.Port)); err != nil {
			return err
		}
	}
	if strings.TrimSpace(d.DBName) == "" {
		return fmt.Errorf("database_info.db: required")
	}
	if driver == DriverNameSQLite {
		return nil
	}
	for i, r := range d.Replicas {
		if strings.TrimSpace(r.Host) == "" {
			return fmt.Errorf("database_info.replicas[%d].host: required", i)
		}
		if r.Port != 0 {
			if err := validatePort(fmt.Sprintf("database_info.replicas[%d].port", i), int(r.Port)); err != nil {
				return err
			}
		}
	}
	if d.Failover == nil {
		return nil
	}
	for i, h := range d.Failover.Hosts {
		if strings.TrimSpace(h.Host) == "" {
			return fmt.Errorf("database_info.failover.hosts[%d].host: required", i)
		}
		if h.Port != 0 {
			if err := validatePort(fmt.Sprintf("database_info.failover.hosts[%d].port", i), int(h.Port)); err != nil {
				return err
			}
		}
	}
	return nil
}

// validatePostgres validates PostgreSQL-specific settings. Failover is
// rejected because PostgreSQL has no Galera analogue; HA is expected to be
// provided by Patroni+HAProxy or Pgpool-II in front of a single primary
// endpoint.
func (d *DatabaseInfo) validatePostgres() error {
	if strings.TrimSpace(d.Host) == "" {
		return fmt.Errorf("database_info.host: required")
	}
	if err := validatePort("database_info.port", int(d.Port)); err != nil {
		return err
	}
	if strings.TrimSpace(d.DBName) == "" {
		return fmt.Errorf("database_info.db: required")
	}
	if d.SSLMode != nil {
		if err := validatePostgresSSLMode("database_info.ssl_mode", *d.SSLMode); err != nil {
			return err
		}
	}
	for i, r := range d.Replicas {
		if strings.TrimSpace(r.Host) == "" {
			return fmt.Errorf("database_info.replicas[%d].host: required", i)
		}
		if r.Port != 0 {
			if err := validatePort(fmt.Sprintf("database_info.replicas[%d].port", i), int(r.Port)); err != nil {
				return err
			}
		}
		if r.SSLMode != nil {
			if err := validatePostgresSSLMode(fmt.Sprintf("database_info.replicas[%d].ssl_mode", i), *r.SSLMode); err != nil {
				return err
			}
		}
	}
	if failoverConfigured(d.Failover) {
		return fmt.Errorf("database_info.failover: not supported with postgres driver; use Patroni/HAProxy or Pgpool-II")
	}
	return nil
}

// validatePostgresSSLMode ensures the sslmode is one of the libpq values.
// An empty value is allowed and means the default ("disable").
func validatePostgresSSLMode(field, mode string) error {
	if strings.TrimSpace(mode) == "" {
		return nil
	}
	if !isSupportedPostgresSSLMode(mode) {
		return fmt.Errorf("%s: unsupported value %q", field, mode)
	}
	return nil
}

// failoverConfigured reports whether any failover settings are present.
func failoverConfigured(f *FailoverSettings) bool {
	return f != nil && (len(f.Hosts) > 0 || f.GaleraCheck != nil)
}

// validateSQLite validates SQLite-specific settings and rejects MySQL-only
// replication and failover configuration.
func (d *DatabaseInfo) validateSQLite() error {
	if len(d.Replicas) > 0 {
		return fmt.Errorf("database_info.replicas: not supported with %s driver", DriverNameSQLite)
	}
	if d.Failover != nil && len(d.Failover.Hosts) > 0 {
		return fmt.Errorf("database_info.failover: not supported with %s driver", DriverNameSQLite)
	}
	if strings.TrimSpace(d.DBName) == "" {
		return fmt.Errorf("database_info.db: required")
	}

	s := d.SQLite
	if s == nil {
		return nil
	}
	if s.JournalMode != nil {
		switch strings.ToUpper(strings.TrimSpace(*s.JournalMode)) {
		case "DELETE", "TRUNCATE", "PERSIST", "MEMORY", "WAL", "OFF":
		default:
			return fmt.Errorf("database_info.sqlite.journal_mode: unsupported value %q", *s.JournalMode)
		}
	}
	if s.Synchronous != nil {
		switch strings.ToUpper(strings.TrimSpace(*s.Synchronous)) {
		case "OFF", "NORMAL", "FULL", "EXTRA":
		default:
			return fmt.Errorf("database_info.sqlite.synchronous: unsupported value %q", *s.Synchronous)
		}
	}
	if s.TxLock != nil {
		switch strings.ToUpper(strings.TrimSpace(*s.TxLock)) {
		case "DEFERRED", "IMMEDIATE", "EXCLUSIVE":
		default:
			return fmt.Errorf("database_info.sqlite.txlock: unsupported value %q", *s.TxLock)
		}
	}
	if s.BusyTimeout != nil && *s.BusyTimeout < time.Millisecond {
		return fmt.Errorf("database_info.sqlite.busy_timeout: must be at least 1ms")
	}
	return nil
}

// ValidateRedisInfo validates standalone, sentinel and cluster settings.
func ValidateRedisInfo(r *RedisInfo) error {
	return r.Validate()
}

func (r *RedisInfo) Validate() error {
	if len(r.ClusterAddresses) > 0 {
		if len(r.SentinelAddresses) > 0 {
			return fmt.Errorf("redis_info: cannot set both cluster_addresses and sentinel_addresses")
		}
		for i, addr := range r.ClusterAddresses {
			if err := validateHostPort(fmt.Sprintf("redis_info.cluster_addresses[%d]", i), addr); err != nil {
				return err
			}
		}
		return nil
	}
	if len(r.SentinelAddresses) > 0 {
		if strings.TrimSpace(r.MasterName) == "" {
			return fmt.Errorf("redis_info.sentinel_master_name: required when sentinel_addresses is set")
		}
		for i, addr := range r.SentinelAddresses {
			if err := validateHostPort(fmt.Sprintf("redis_info.sentinel_addresses[%d]", i), addr); err != nil {
				return err
			}
		}
		return nil
	}
	return validateHostPort("redis_info.host", r.Host)
}

// validateHostPort ensures raw is in "host:port" format with a valid port.
func validateHostPort(field, raw string) error {
	host, portStr, err := net.SplitHostPort(strings.TrimSpace(raw))
	if err != nil || host == "" {
		return fmt.Errorf("%s: %q must be in host:port format", field, raw)
	}
	port, err := strconv.Atoi(portStr)
	if err != nil {
		return fmt.Errorf("%s: %q has an invalid port", field, raw)
	}
	return validatePort(field, port)
}

// validatePort ensures port is within the valid TCP range.
func validatePort(field string, port int) error {
	if port < 1 || port > 65535 {
		return fmt.Errorf("%s: port %d must be between 1 and 65535", field, port)
	}
	return nil
}
