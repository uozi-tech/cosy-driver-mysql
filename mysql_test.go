package mysql

import (
	"testing"
	"time"

	driver "github.com/go-sql-driver/mysql"
	"gorm.io/driver/mysql"
)

type DataBase struct {
	User     string
	Password string
	Host     string
	Port     uint
	Name     string
}

func (d *DataBase) GetName() string {
	return d.Name
}

func (d *DataBase) GetHost() string {
	return d.Host
}

func (d *DataBase) GetPassword() string {
	return d.Password
}

func (d *DataBase) GetPort() uint {
	return d.Port
}

func (d *DataBase) GetUser() string {
	return d.User
}

func TestOpen(t *testing.T) {
	dbs := &DataBase{
		User:     "cosy",
		Password: "cosy",
		Host:     "127.0.0.1",
		Port:     3306,
		Name:     "cosy",
	}

	dialector := Open(dbs)

	d, ok := dialector.(*mysql.Dialector)
	if !ok {
		t.Fatal("dialector is not *Dialector")
	}
	if d.DSN == "" {
		t.Error("dialector.DSN is empty")
	}
}

type tlsDataBase struct {
	DataBase
	SSLMode string
}

func (d *tlsDataBase) GetSSLMode() string {
	return d.SSLMode
}

var trickyValues = []string{
	"two words", " lead and trail ", `it's`, `'`, `''`, `"quoted"`, `back\slash`, `ends with \`, `\'`, `\\''\`,
	"a@b", "a:b", "a/b", "/", "@", ":", "user:pass@tcp(other)/db", "a?b=c&d=e", "a=b", "50%", "%2F", "#;()[]{}",
	"x sslmode=require host=other", "x' host='other", "密码 🔑", "tab\tnew\nline",
}

func parse(t *testing.T, dbs DBSettings) *driver.Config {
	t.Helper()

	dsn := Open(dbs).(*mysql.Dialector).DSN
	cfg, err := driver.ParseDSN(dsn)
	if err != nil {
		t.Fatalf("parse %s: %v", dsn, err)
	}
	return cfg
}

func TestOpenKeepsEveryValue(t *testing.T) {
	for _, value := range trickyValues {
		cfg := parse(t, &DataBase{User: "cosy", Password: value, Host: "127.0.0.1", Port: 3307, Name: value})

		if cfg.User != "cosy" || cfg.Passwd != value || cfg.DBName != value {
			t.Errorf("%q: got user %q, password %q, database %q", value, cfg.User, cfg.Passwd, cfg.DBName)
		}
		if cfg.Addr != "127.0.0.1:3307" || cfg.TLSConfig != "" || !cfg.ParseTime || cfg.Loc != time.Local {
			t.Errorf("%q changed the rest of the connection: %+v", value, cfg)
		}
	}
}

func TestOpenIPv6(t *testing.T) {
	for _, host := range []string{"::1", "[::1]"} {
		if cfg := parse(t, &DataBase{User: "cosy", Host: host, Port: 3306, Name: "cosy"}); cfg.Addr != "[::1]:3306" {
			t.Errorf("%s: got address %s", host, cfg.Addr)
		}
	}
}

func TestOpenSSLMode(t *testing.T) {
	database := DataBase{User: "cosy", Password: "cosy", Host: "db.example.com", Port: 3306, Name: "cosy"}

	if cfg := parse(t, &tlsDataBase{DataBase: database}); cfg.TLS != nil {
		t.Error("an empty mode must keep the default, no TLS")
	}

	cfg := parse(t, &tlsDataBase{DataBase: database, SSLMode: "true"})
	if cfg.TLS == nil || cfg.TLS.InsecureSkipVerify || cfg.TLS.ServerName != "db.example.com" || cfg.AllowFallbackToPlaintext {
		t.Error("true must check the certificate and the host name")
	}

	cfg = parse(t, &tlsDataBase{DataBase: database, SSLMode: "skip-verify"})
	if cfg.TLS == nil || cfg.AllowFallbackToPlaintext {
		t.Error("skip-verify must not connect without TLS")
	}

	dsn := Open(&tlsDataBase{DataBase: database, SSLMode: "require"}).(*mysql.Dialector).DSN
	if _, err := driver.ParseDSN(dsn); err == nil {
		t.Error("an unknown mode must be an error")
	}
}
