module github.com/mayflower-tech/gopdq

go 1.25.5

// Pin a patched toolchain: go1.25.11 closes the crypto/tls, crypto/x509,
// net, net/url and net/textproto stdlib advisories that govulncheck flags
// against the 1.25.5 standard library.
toolchain go1.25.11

require (
	github.com/nfnt/resize v0.0.0-20180221191011-83c6a9932646
	github.com/urfave/cli/v3 v3.6.1
	golang.org/x/image v0.42.0
)
