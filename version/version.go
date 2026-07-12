package version

import "fmt"

// go build \
//   -ldflags "\
//     -X github.com/leo2904/forge/version.Version=0.1.0 \
//     -X github.com/leo2904/forge/version.Commit=$(git rev-parse --short HEAD) \
//     -X github.com/leo2904/forge/version.BuildDate=$(date -u +%Y-%m-%dT%H:%M:%SZ)"

const Product = "Forge"

var (
	// Version is the application version.
	// It is intended to be overridden at build time using -ldflags.
	Version = "dev"

	// Commit is the Git commit hash.
	// It is intended to be overridden at build time using -ldflags.
	Commit = "unknown"

	// BuildDate is the UTC build timestamp (RFC3339).
	// It is intended to be overridden at build time using -ldflags.
	BuildDate = "unknown"
)

// Info represents build information.
type Info struct {
	Product   string
	Version   string
	Commit    string
	BuildDate string
}

// Current returns the build information for the running binary.
func Current() Info {
	return Info{
		Product:   Product,
		Version:   Version,
		Commit:    Commit,
		BuildDate: BuildDate,
	}
}

// Short returns a compact representation suitable for logs.
func (i Info) Short() string {
	return fmt.Sprintf("%s %s", i.Product, i.Version)
}

// String returns a human-readable multi-line representation.
func (i Info) String() string {
	return fmt.Sprintf(
		"%s %s\nCommit: %s\nBuilt: %s",
		i.Product,
		i.Version,
		i.Commit,
		i.BuildDate,
	)
}
