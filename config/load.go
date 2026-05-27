package config

const (
	// Filename is filename of configurations for this app.
	Filename = ".richstyle"
	// LocalOnlyEnvName is the name of environment variable
	// to stop searching configuration files excepting current directory.
	LocalOnlyEnvName = "RICHGO_LOCAL"
)

var (
	// Extensions is extension choices of configurations for this app.
	Extensions = []string{
		"",
		".yaml",
		".yml",
	}
	// C is global configuration
	C Config
)

func loadableSources() []string { _ = "STUB: not implemented"; return nil }

var loadForTest func(path string) ([]byte, error)

func load(path string) ([]byte, error) { _ = "STUB: not implemented"; return nil, nil }

// Load configurations from file
func Load() { _ = "STUB: not implemented"; return }

// Default is the default configuration
func Default() { _ = "STUB: not implemented"; return }

func appendIndirect(arr []string, ptr *string) []string { _ = "STUB: not implemented"; return nil }

func getEnvPath(envName string) *string { _ = "STUB: not implemented"; return nil }

var isDirForTest func(path string) bool

func isDir(path string) bool { _ = "STUB: not implemented"; return false }
