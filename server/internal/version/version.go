package version

var (
	version   = "dev"
	buildTime = "unknown"
	gitCommit = "unknown"
)

// Get returns the current version string
func Get() string {
	return version
}

// Info returns detailed version information
func Info() map[string]string {
	return map[string]string{
		"version":   version,
		"buildTime": buildTime,
		"gitCommit": gitCommit,
	}
}
