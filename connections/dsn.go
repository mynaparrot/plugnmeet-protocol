package connections

import (
	"fmt"
	"strings"
	"time"
)

const (
	defaultSQLiteJournalMode = "WAL"
	defaultSQLiteBusyTimeout = 5 * time.Second
	defaultSQLiteForeignKeys = true
	defaultSQLiteSynchronous = "NORMAL"
	defaultSQLiteTxLock      = "immediate"
)

const (
	mysqlDSNFormat = "%s:%s@tcp(%s:%d)/%s?charset=%s&parseTime=True&loc=%s&timeout=%s%s"
)

// BuildMySQLDSN returns the MySQL DSN for the primary database.
func BuildMySQLDSN(info *DatabaseInfo, charset, loc string, connectTimeout time.Duration) string {
	return fmt.Sprintf(mysqlDSNFormat,
		info.Username, info.Password, info.Host, info.Port, info.DBName,
		charset, loc, connectTimeout, timeoutParams(info))
}

// BuildMySQLReplicaDSN returns the MySQL DSN for a read replica.
func BuildMySQLReplicaDSN(info *DatabaseInfo, replica ReplicaDBInfo, charset, loc string, connectTimeout time.Duration) string {
	return fmt.Sprintf(mysqlDSNFormat,
		replica.Username, replica.Password, replica.Host, replica.Port, info.DBName,
		charset, loc, connectTimeout, timeoutParams(info))
}

// BuildSQLiteDSN builds the SQLite DSN from info.DBName and info.SQLite.
// The path may be a regular file path, :memory: or a file: URI. Query
// parameters are appended with '?' or '&' when the path already has a query.
func BuildSQLiteDSN(info *DatabaseInfo) string {
	params := sqliteDSNParams(info)

	path := strings.TrimSpace(info.DBName)
	sep := "?"
	if strings.Contains(path, "?") && !strings.HasSuffix(path, "?") && !strings.HasSuffix(path, "&") {
		sep = "&"
	} else if strings.HasSuffix(path, "?") || strings.HasSuffix(path, "&") {
		sep = ""
	}
	return path + sep + params
}

// sqliteDSNParams returns the SQLite DSN query string with defaults applied.
func sqliteDSNParams(info *DatabaseInfo) string {
	journalMode := defaultSQLiteJournalMode
	busyTimeout := defaultSQLiteBusyTimeout
	foreignKeys := defaultSQLiteForeignKeys
	synchronous := defaultSQLiteSynchronous
	txLock := defaultSQLiteTxLock

	if s := info.SQLite; s != nil {
		if s.JournalMode != nil && strings.TrimSpace(*s.JournalMode) != "" {
			journalMode = strings.ToUpper(strings.TrimSpace(*s.JournalMode))
		}
		if s.BusyTimeout != nil && *s.BusyTimeout > 0 {
			busyTimeout = *s.BusyTimeout
		}
		if s.ForeignKeys != nil {
			foreignKeys = *s.ForeignKeys
		}
		if s.Synchronous != nil && strings.TrimSpace(*s.Synchronous) != "" {
			synchronous = strings.ToUpper(strings.TrimSpace(*s.Synchronous))
		}
		if s.TxLock != nil && strings.TrimSpace(*s.TxLock) != "" {
			txLock = strings.ToLower(strings.TrimSpace(*s.TxLock))
		}
	}

	foreignKeysValue := "off"
	if foreignKeys {
		foreignKeysValue = "on"
	}

	return fmt.Sprintf("_journal_mode=%s&_busy_timeout=%d&_foreign_keys=%s&_synchronous=%s&_txlock=%s",
		journalMode, busyTimeout.Milliseconds(), foreignKeysValue, synchronous, txLock)
}

// timeoutParams returns the optional MySQL DSN read/write timeout parameters.
func timeoutParams(info *DatabaseInfo) string {
	var params string
	if info.ReadTimeout != nil && *info.ReadTimeout > 0 {
		params += fmt.Sprintf("&readTimeout=%s", info.ReadTimeout.String())
	}
	if info.WriteTimeout != nil && *info.WriteTimeout > 0 {
		params += fmt.Sprintf("&writeTimeout=%s", info.WriteTimeout.String())
	}
	return params
}
