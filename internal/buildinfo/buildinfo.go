// Package buildinfo carries the Chase release version. Release
// builds stamp it with -ldflags -X; source builds report the
// current stable version below.
package buildinfo

// Version is the Chase release version (without the leading v).
var Version = "0.21.10"
