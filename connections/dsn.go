package connections

import (
	"fmt"
	"strconv"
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
	defaultPostgresSSLMode  = "prefer"
	defaultPostgresTimezone = "UTC"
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

// BuildPostgresDSN returns the libpq keyword/value DSN for the primary
// PostgreSQL database. sslMode defaults to "prefer" when empty (matching libpq),
// the time zone is info.Loc when set and UTC otherwise.
func BuildPostgresDSN(info *DatabaseInfo, sslMode string, connectTimeout time.Duration) string {
	return buildPostgresDSN(info, nil, sslMode, connectTimeout, defaultPostgresTimezone)
}

// BuildPostgresReplicaDSN returns the libpq keyword/value DSN for a read
// replica. Username, password, port and ssl_mode are inherited from the
// primary database when not set on the replica.
func BuildPostgresReplicaDSN(info *DatabaseInfo, replica ReplicaDBInfo, sslMode string, connectTimeout time.Duration) string {
	return buildPostgresDSN(info, &replica, sslMode, connectTimeout, defaultPostgresTimezone)
}

// buildPostgresDSN builds the libpq keyword/value DSN for the primary when
// replica is nil, otherwise for that replica (inheriting unset values from the
// primary). defaultTimezone is used when info.Loc is not set.
func buildPostgresDSN(info *DatabaseInfo, replica *ReplicaDBInfo, sslMode string, connectTimeout time.Duration, defaultTimezone string) string {
	host := info.Host
	port := info.Port
	username := info.Username
	password := info.Password
	effectiveSSLMode := sslMode

	if replica != nil {
		host = replica.Host
		if replica.Port != 0 {
			port = replica.Port
		}
		if replica.Username != "" {
			username = replica.Username
		}
		if replica.Password != "" {
			password = replica.Password
		}
		if replica.SSLMode != nil && strings.TrimSpace(*replica.SSLMode) != "" {
			effectiveSSLMode = *replica.SSLMode
		}
	}

	timezone := strings.TrimSpace(defaultTimezone)
	if timezone == "" {
		timezone = defaultPostgresTimezone
	}
	if info.Loc != nil && strings.TrimSpace(*info.Loc) != "" {
		timezone = strings.TrimSpace(*info.Loc)
	}

	// libpq keyword/value connection string. MySQL-only parameters such as
	// charset, readTimeout and writeTimeout are deliberately not included.
	params := []postgresParam{
		{key: "host", value: host},
		{key: "port", value: strconv.FormatInt(int64(port), 10)},
		{key: "user", value: username},
		{key: "password", value: password},
		{key: "dbname", value: info.DBName},
		{key: "sslmode", value: resolvePostgresSSLMode(effectiveSSLMode)},
		{key: "connect_timeout", value: strconv.FormatInt(postgresConnectTimeoutSeconds(connectTimeout), 10)},
		{key: "TimeZone", value: timezone},
	}
	return formatPostgresDSN(params)
}

// postgresParam is a single libpq keyword/value pair.
type postgresParam struct {
	key   string
	value string
}

// formatPostgresDSN formats params as space-separated key=value pairs.
func formatPostgresDSN(params []postgresParam) string {
	parts := make([]string, 0, len(params))
	for _, p := range params {
		parts = append(parts, p.key+"="+escapePostgresValue(p.value))
	}
	return strings.Join(parts, " ")
}

// escapePostgresValue formats a libpq keyword/value parameter. Simple values
// are kept unquoted; values containing whitespace, quotes or backslashes are
// single-quoted with escaping. Keeping simple values (especially TimeZone)
// unquoted matters because gorm.io/driver/postgres extracts TimeZone from the
// raw DSN with a regexp that does not understand quotes.
func escapePostgresValue(v string) string {
	if v != "" && !strings.ContainsAny(v, " 	\n\r\v\f'\\") {
		return v
	}
	v = strings.ReplaceAll(v, `\`, `\\`)
	v = strings.ReplaceAll(v, `'`, `\'`)
	return "'" + v + "'"
}

// resolvePostgresSSLMode trims and lowercases the sslmode, defaulting to
// "prefer" when empty.
func resolvePostgresSSLMode(mode string) string {
	mode = strings.ToLower(strings.TrimSpace(mode))
	if mode == "" {
		return defaultPostgresSSLMode
	}
	return mode
}

// isSupportedPostgresSSLMode reports whether mode is one of the sslmode values
// understood by libpq.
func isSupportedPostgresSSLMode(mode string) bool {
	switch strings.ToLower(strings.TrimSpace(mode)) {
	case "disable", "allow", "prefer", "require", "verify-ca", "verify-full":
		return true
	}
	return false
}

// postgresConnectTimeoutSeconds converts a duration into libpq connect_timeout
// seconds (whole seconds, rounded up, minimum 1).
func postgresConnectTimeoutSeconds(d time.Duration) int64 {
	if d <= 0 {
		return 1
	}
	secs := int64(d / time.Second)
	if d%time.Second != 0 {
		secs++
	}
	if secs < 1 {
		return 1
	}
	return secs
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
