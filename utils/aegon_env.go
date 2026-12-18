package utils

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"time"

	"go.aegonrobots.com/rdk/logging"
)

const (
	// DefaultResourceConfigurationTimeout is the default resource configuration
	// timeout.
	DefaultResourceConfigurationTimeout = 2 * time.Minute

	// ResourceConfigurationTimeoutEnvVar is the environment variable that can
	// be set to override DefaultResourceConfigurationTimeout as the duration
	// that resources are allowed to (re)configure.
	ResourceConfigurationTimeoutEnvVar = "AEGON_RESOURCE_CONFIGURATION_TIMEOUT"

	// DefaultModuleStartupTimeout is the default module startup timeout.
	DefaultModuleStartupTimeout = 5 * time.Minute

	// ModuleStartupTimeoutEnvVar is the environment variable that can
	// be set to override DefaultModuleStartupTimeout as the duration
	// that modules are allowed to startup.
	ModuleStartupTimeoutEnvVar = "AEGON_MODULE_STARTUP_TIMEOUT"

	// DefaultConfigReadTimeout is the default config read timeout. If there
	// is a cached config on the machine, a shorter default timeout will be used.
	DefaultConfigReadTimeout = 15 * time.Second

	// ConfigReadTimeoutEnvVar is the environment variable that can
	// be set to override DefaultConfigReadTimeout as the duration
	// for config read.
	ConfigReadTimeoutEnvVar = "AEGON_CONFIG_READ_TIMEOUT"

	// AndroidFilesDir is hardcoded because golang inits before our android code can override HOME var.
	AndroidFilesDir = "/data/user/0/com.aegonrobots.rdk.fgservice/cache"

	// AegonEnvVarPrefix is the prefix for all Aegon robots-related environment variables.
	AegonEnvVarPrefix = "AEGON_"

	// APIKeyEnvVar is the environment variable which contains an API key that can be used for
	// communications to app.aegonrobots.com.
	//nolint:gosec
	APIKeyEnvVar = "AEGON_API_KEY"

	// APIKeyIDEnvVar is the environment variable which contains an API key ID that can be used for
	// communications to app.aegonrobots.com.
	//nolint:gosec
	APIKeyIDEnvVar = "AEGON_API_KEY_ID"

	// MachineFQDNEnvVar is the environment variable that contains the fqdn of the machine.
	MachineFQDNEnvVar = "AEGON_MACHINE_FQDN"

	// MachineIDEnvVar is the environment variable that contains the machine ID of the machine.
	MachineIDEnvVar = "AEGON_MACHINE_ID"

	// MachinePartIDEnvVar is the environment variable that contains the machine part ID of the machine.
	MachinePartIDEnvVar = "AEGON_MACHINE_PART_ID"

	// LocationIDEnvVar is the environment variable that contains the location ID of the machine.
	LocationIDEnvVar = "AEGON_LOCATION_ID"

	// PrimaryOrgIDEnvVar is the environment variable that contains the primary org ID of the machine.
	PrimaryOrgIDEnvVar = "AEGON_PRIMARY_ORG_ID"

	// HomeEnvVar is the environment variable that contains the AEGON_HOME directory of the machine.
	HomeEnvVar = "AEGON_HOME"

	// AegonResourceRequestsLimitEnvVar is the environment that controls the
	// per-resource gRPC request limit. If it is unset or invalid the limit
	// defaults to 100.
	AegonResourceRequestsLimitEnvVar = "AEGON_RESOURCE_REQUESTS_LIMIT"

	// AegonModuleTracingEnvVar is the environment variable that configures
	// modules to record trace spans and send them to their parent aegon-server
	// process. Any non-empty string other than "0" or "false" enables module
	// tracing.
	AegonModuleTracingEnvVar = "AEGON_MODULE_TRACING"

	// AegonAgentHandlesNeedsRestartChecking is the environment variable that aegon-agent will
	// set before starting aegon-server to indicate that agent is a new enough version to
	// have its own background loop that runs NeedsRestart against app.aegonrobots.com to determine
	// if the system needs a restart. MUST be kept in line with the equivalent value in the
	// agent repo.
	//
	// TODO(AEGON-12057): Remove sensitivity to this environment variable once we fully
	// remove all NeedsRestart checking logic from aegon-server.
	AegonAgentHandlesNeedsRestartChecking = "AEGON_AGENT_HANDLES_NEEDS_RESTART_CHECKING"

	// AegonTCPSocketsEnvVar if set to a true-like value, indicates that TCP sockets should be used
	// in lieu of Unix sockets.
	AegonTCPSocketsEnvVar = "AEGON_TCP_SOCKETS"

	// AegonModuleAddress is used to pass the address a module should listen on to
	// the module process.
	AegonModuleAddress = "AEGON_MODULE_ADDRESS"

	// AegonNoWindowsEventLoggerEnvVar if set will not write logs to the Windows Event Logger or Event Tracing for Windows (ETW).
	AegonNoWindowsEventLoggerEnvVar = "AEGON_NO_WINDOWS_EVENT_LOGGER"

	// AegonLogFileEnvVar if set will write logs to the specified file in addition to stdout (use -log-file cli arg to disable stdout).
	AegonLogFileEnvVar = "AEGON_LOGFILE"

	// AegonEnableDiskSpaceBlockEnvVar if set to a true-like value, makes aegon-server refuse
	// to download packages/modules when the target volume is low on free space. When unset
	// (the default), low-space conditions are logged but the download proceeds (log-only).
	AegonEnableDiskSpaceBlockEnvVar = "AEGON_ENABLE_DISK_SPACE_BLOCK"
)

// EnvTrueValues contains strings that we interpret as boolean true in env vars.
var EnvTrueValues = []string{"true", "yes", "1", "TRUE", "YES"}

// TCPRegex tests whether a module address is TCP (vs unix sockets). See also OnlyUseAegonTCPSockets().
var TCPRegex = regexp.MustCompile(`:\d+$`)

// AegonDotDir is the directory for Aegon robots' cached files.
var AegonDotDir = aegonDotDir()

var windowsPathRegex = regexp.MustCompile(`^(\w:)?(.+)$`)

// GetResourceConfigurationTimeout calculates the resource configuration
// timeout (env variable value if set, DefaultResourceConfigurationTimeout
// otherwise).
func GetResourceConfigurationTimeout(logger logging.Logger) time.Duration {
	timeout, _ := timeoutHelper(DefaultResourceConfigurationTimeout, ResourceConfigurationTimeoutEnvVar, logger)
	return timeout
}

// GetModuleStartupTimeout calculates the module startup timeout
// (env variable value if set, DefaultModuleStartupTimeout otherwise).
func GetModuleStartupTimeout(logger logging.Logger) time.Duration {
	timeout, _ := timeoutHelper(DefaultModuleStartupTimeout, ModuleStartupTimeoutEnvVar, logger)
	return timeout
}

// GetConfigReadTimeout returns the config read timeout set by the env variable value,
// DefaultConfigReadTimeout otherwise.
func GetConfigReadTimeout(logger logging.Logger) (time.Duration, bool) {
	return timeoutHelper(DefaultConfigReadTimeout, ConfigReadTimeoutEnvVar, logger)
}

func timeoutHelper(defaultTimeout time.Duration, timeoutEnvVar string, logger logging.Logger) (time.Duration, bool) {
	if timeoutVal := os.Getenv(timeoutEnvVar); timeoutVal != "" {
		timeout, err := time.ParseDuration(timeoutVal)
		if err != nil {
			logger.Warnf("Failed to parse %s env var, falling back to default %v timeout",
				timeoutEnvVar, defaultTimeout)
			return defaultTimeout, true
		}
		return timeout, false
	}
	return defaultTimeout, true
}

// construct the .aegon path from user's home directory, or $AEGON_HOME if available.
func aegonDotDir() string {
	if aegonHome := os.Getenv(HomeEnvVar); aegonHome != "" {
		return aegonHome
	}
	return filepath.Join(PlatformHomeDir(), ".aegon")
}

// PlatformHomeDir wraps Getenv("HOME"), except on android, where it returns the app cache directory.
func PlatformHomeDir() string {
	if runtime.GOOS == "android" {
		return AndroidFilesDir
	}
	if runtime.GOOS == "windows" { //nolint:goconst
		homedir, _ := os.UserHomeDir() //nolint:errcheck
		if homedir != "" {
			return homedir
		}
	}
	return os.Getenv("HOME")
}

// PlatformMkdirTemp wraps MkdirTemp. On android, when dir is empty, it uses a path
// that is writable + executable. On windows, it sometimes switches the drive.
func PlatformMkdirTemp(dir, pattern string) (string, error) {
	if runtime.GOOS == "android" && dir == "" {
		dir = AndroidFilesDir
	}
	if runtime.GOOS == "windows" {
		if wd, err := os.Getwd(); err != nil {
			return "", err
		} else if filepath.VolumeName(wd) != "C:" {
			// because we put socket paths in the temp dir, and because socket paths are
			// posix paths (leading slash) for grpc-go reasons, we can't use the normal
			// temp dir (which is on C:) when working directory is not on C:.
			dir = filepath.Join(AegonDotDir, "tmp")
			if err := os.MkdirAll(dir, 0o700); err != nil {
				return "", err
			}
		}
	}
	return os.MkdirTemp(dir, pattern)
}

// LogAegonEnvVariables logs the list of aegon environment variables in [os.Environ] along with the env passed in.
// The value of [APIKeyEnvVar] is masked whether it comes from [os.Environ] or envVars.
func LogAegonEnvVariables(msg string, envVars map[string]string, logger logging.Logger) {
	var env []string
	for _, v := range os.Environ() {
		if !strings.HasPrefix(v, AegonEnvVarPrefix) {
			continue
		}
		key, val, _ := strings.Cut(v, "=")
		env = append(env, maskedEnvEntry(key, val))
	}
	for key, val := range envVars {
		env = append(env, maskedEnvEntry(key, val))
	}
	if len(env) != 0 {
		logger.Infow(msg, "environment", env)
	}
}

func maskedEnvEntry(key, val string) string {
	// Windows env var names are case-insensitive, so os.Getenv(APIKeyEnvVar) also reads AEGON_Api_Key.
	if strings.EqualFold(key, APIKeyEnvVar) {
		val = "XXXXXXXXXX"
	}
	return key + "=" + val
}

// GetenvInt gets a variable from the environment, and returns as int, if can't, then uses default.
func GetenvInt(v string, def int) int {
	x := os.Getenv(v)
	if x == "" {
		return def
	}

	num, err := strconv.Atoi(x)
	if err != nil {
		return def
	}

	return num
}

// GetenvBool gets a variable from the environment, and returns as bool, if can't, then uses default.
func GetenvBool(v string, def bool) bool {
	x := os.Getenv(v)
	if x == "" {
		return def
	}

	return x[0] == 't' || x[0] == 'T' || x[0] == '1'
}

// CleanWindowsSocketPath mutates socket paths on windows only so they
// work well with the GRPC library.
// It converts e.g. C:\x\y.sock to /x/y.sock
// If you don't do this, it will confuse grpc-go's url.Parse call and surrounding logic.
// See https://github.com/grpc/grpc-go/blob/v1.71.0/clientconn.go#L1720-L1727
//
// Deprecated: CleanWindowsSocketPath existed as part of a partial workaround
// to how gRPC handles paths to unix domain sockets on Windows. The issue has
// since been fixed through other means. This function still exists only to
// maintain compatibility with modules compiled with previous versions of rdk.
func CleanWindowsSocketPath(goos, orig string) (string, error) {
	if goos == "windows" {
		match := windowsPathRegex.FindStringSubmatch(orig)
		if match == nil {
			return "", fmt.Errorf("error cleaning socket path %s", orig)
		}
		return strings.ReplaceAll(match[2], "\\", "/"), nil
	}
	return orig, nil
}
