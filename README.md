<!-- markdownlint-disable MD033 MD041 -->

<div align="center">

[![Release](https://img.shields.io/github/v/release/aileron-projects/go-properties?sort=semver)](https://github.com/aileron-projects/go-properties/releases)
[![Reference](https://pkg.go.dev/badge/github.com/aileron-projects/go-properties.svg)](https://pkg.go.dev/github.com/aileron-projects/go-properties)
[![Test](https://github.com/aileron-projects/go-properties/actions/workflows/test.yaml/badge.svg)](https://github.com/aileron-projects/go-properties/actions/workflows/test.yaml)
[![Wiki](https://img.shields.io/badge/-DeepWiki-grey?logo=github)](https://deepwiki.com/aileron-projects/go-properties)
[![Insights](https://img.shields.io/badge/-OSS%20Insights-grey?logo=github)](https://deps.dev/go/github.com%2Faileron-projects%2Fgo-properties)

</div>

# go-properties

**Loading properties files for Go.**

Parse Java-style `.properties` files and read values with type conversion.
Optionally autoload `application.properties` and profile-specific files, inspired by Spring Boot.

## Features

- Parser with quoting, escaping, multi-line values, and inline comments
- `${...}` references to environment variables and other properties
- Typed lookup with `GetAs[T]` (string, bool, int, uint, float, complex)
- Autoloading of `application.properties` and `application-${profile}.properties`

## Installation

```sh
go get github.com/aileron-projects/go-properties
```

Requires Go 1.27 or later (see [go.mod](./go.mod)), as the API uses generic methods.

## Quick start

```txt
# application.properties
server.port = 8080
server.tls.cert = /tmp/cert.pem
debug.enabled = true
```

```go
// Load files. Later files override earlier ones.
m, err := properties.Load("application.properties")
if err != nil {
    log.Fatal(err)
}
fmt.Println(m["server.port"]) // "8080"

// Wrap the map for typed lookup.
props := properties.NewProperties(m)
props.Set("server.listen", "0.0.0.0")

fmt.Println(props.GetAs[int]("server.port"))      // 8080 <nil>
fmt.Println(props.GetAs[bool]("debug.enabled"))   // true <nil>
fmt.Println(props.Get("server.listen"))           // 0.0.0.0 <nil>
```

Use `Parse` or `ParseReader` to parse from `[]byte` or `io.Reader`, and `LoadReaders` to merge multiple readers.

## Properties file syntax

```txt
# Keys may contain 'a'-'z', 'A'-'Z', '0'-'9', '_', '.', '-'.
# Whitespace around '=' is allowed.
foo.bar-baz_1 = value

# Enclosing quotes are removed.
foo="bar"          >> bar
foo='b"r'          >> b"r

# Quoted values can span multiple lines. Line breaks are removed.
foo="
bar
baz
"                  >> barbaz

# '#' starts a comment. Use '\#' for a literal '#'.
# comment line
foo=bar # comment  >> bar
foo=bar\#1         >> bar#1

# '\' escapes ', ", \ and #. Inside quotes, \n, \r and \t become LF, CR and TAB.
foo=ba\"r          >> ba"r
foo="ba\nr"        >> ba<LF>r
```

See [GoDoc of Parse](https://pkg.go.dev/github.com/aileron-projects/go-properties#Parse) for the full rules.

### References

`${name}` is resolved in the following order. If none is found, `${name}` is left as is.

1. Environment variable `name`
2. Environment variable converted from `name` (upper-cased, `.` and `-` replaced with `_`)
3. Property `name` defined **earlier** in the same file (or reader)

```txt
foo.bar = baz
ref1 = ${foo.bar}    >> baz, or the value of $FOO_BAR if set
ref2 = ${HOME}       >> value of $HOME
esc = \$\{foo.bar\}  >> ${foo.bar} (escaped)
```

## Autoload

Importing the `autoload` package loads properties files from the current directory during package initialization.

```go
import "github.com/aileron-projects/go-properties/autoload"

func main() {
    fmt.Println(autoload.Props.GetAs[int]("server.port"))
}
```

- `application.properties` is loaded if it exists.
- If `PROPERTIES_ACTIVE_PROFILE` is set (e.g. `dev`), `application-dev.properties` is also loaded and overrides the values.
- Missing files are ignored. Invalid files cause a panic.

## Docs & Examples

- [GoDoc](https://pkg.go.dev/github.com/aileron-projects/go-properties)
- [example_test.go](./example_test.go)
- [examples/autoloading/](./examples/autoloading/): autoload

## References

- [Externalized Configuration - Spring Boot](https://docs.spring.io/spring-boot/reference/features/external-config.html)

## License

[Apache License 2.0](./LICENSE)
