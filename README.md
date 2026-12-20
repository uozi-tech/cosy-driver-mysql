# cosy-driver-mysql
 MySQL Driver for Cosy

## TLS

The connection does not use TLS by default. To change it, give the settings a `GetSSLMode() string`
method that returns a value of the `tls` parameter of
[go-sql-driver/mysql](https://github.com/go-sql-driver/mysql#tls): `true`, `skip-verify`, `preferred`,
`false`, or the name of a registered TLS config. Only `true` checks the certificate and the host name.
An empty value keeps the default.

## Connection values

The database name is escaped, so it may contain any character. Write it as it is: parameters behind the
name are no longer read as parameters. The password may contain any character too. The user name cannot
contain a colon.
