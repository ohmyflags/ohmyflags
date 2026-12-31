package version

// Version is injected at build time:
//
//	go build -ldflags "-X github.com/ohmyflags/ohmyflags/internal/version.Version=0.1.0-20261231.init"
var Version = "dev"
