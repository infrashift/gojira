// Package version holds the gojira build version.
package version

// Version identifies the gojira binary build. A plain `go build` gives "dev".
// The build and package targets set the release tag with the linker flag
// -X github.com/infrashift/gojira/internal/version.Version=vX.Y.Z.
// The linker sets the value before the program starts. No code changes it.
var Version = "dev" // semscope: allow(NASA-P10-06) the linker sets the build version, and no code writes it
