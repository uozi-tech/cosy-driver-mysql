package mysql

import (
	"fmt"
	"net"
	"net/url"
	"strconv"
	"strings"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

type DBSettings interface {
	GetHost() string
	GetUser() string
	GetPassword() string
	GetName() string
	GetPort() uint
}

// SSLModeSettings is optional. Settings that implement it choose the tls
// parameter of the connection: true, skip-verify, preferred, false, or a name
// passed to RegisterTLSConfig of github.com/go-sql-driver/mysql.
// Without it, or with an empty value, the connection does not use TLS.
type SSLModeSettings interface {
	GetSSLMode() string
}

func Open(dbs DBSettings) gorm.Dialector {
	// JoinHostPort adds the brackets an IPv6 address needs.
	addr := net.JoinHostPort(strings.Trim(dbs.GetHost(), "[]"), strconv.FormatUint(uint64(dbs.GetPort()), 10))

	// The parser takes the user and the password literally, up to the last @.
	dsn := fmt.Sprintf("%s:%s@tcp(%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		dbs.GetUser(), dbs.GetPassword(), addr, url.PathEscape(dbs.GetName()))

	if s, ok := dbs.(SSLModeSettings); ok && s.GetSSLMode() != "" {
		dsn += "&tls=" + url.QueryEscape(s.GetSSLMode())
	}

	return mysql.Open(dsn)
}
