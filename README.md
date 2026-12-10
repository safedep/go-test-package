# go-test-package

Go test package for SafeDep tools testing and verification.

This module is harmless. It has one package with one constant and no dependencies.
SafeDep marks selected versions of this module as malware in its database, so that
tools such as [PMG](https://github.com/safedep/pmg) can test a block on a Go module.

## Usage

```bash
go get github.com/safedep/go-test-package@<version>
```

```go
import testpkg "github.com/safedep/go-test-package"
```

The module also has a program that prints the package name.

```bash
go install github.com/safedep/go-test-package/cmd/go-test-package@<version>
go run github.com/safedep/go-test-package/cmd/go-test-package@<version>
```

`go install` needs the `cmd/go-test-package` path. The module root is a library package.

## Versions

A published version is permanent. The Go module proxy and the Go checksum database
keep each version. Do not move or delete a tag. To change the content, publish a new
version.
