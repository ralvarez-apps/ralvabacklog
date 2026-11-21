// Package config loads rdk's client configuration: where the portal is, which
// environment variable holds the service token, and the registry of local repos
// to push.
//
// The precedence is the house one, flag > environment > TOML > default, through
// go.ralva.dev/lib/config/viper. The file is rdk.toml, searched in
// $XDG_CONFIG_HOME/rdk (or ~/.config/rdk); CONFIG_FILE_rdk points at another one.
// A key the struct does not consume is a decode error, so a typo fails here
// instead of being ignored.
package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/spf13/pflag"

	viperconfig "go.ralva.dev/lib/config/viper"

	"go.ralva.dev/autobacklog/portal"
)

// Repo is one local repository in the registry. The portal never learns the path.
type Repo struct {
	// Path is the repository root, with ~ expanded. A relative path means
	// relative to the working directory.
	Path string `mapstructure:"path"`
	// Root is the backlog root inside Path; empty means docs/backlog.
	Root string `mapstructure:"root"`
	// Visibility is full or titles-only; empty means full.
	Visibility portal.Visibility `mapstructure:"visibility"`
}

// Config is the whole file. The zero value is not a valid configuration: Load
// fills it and validates it once.
type Config struct {
	// Portal is the gRPC address of the portal.
	Portal string `mapstructure:"portal"`
	// TokenEnv names the environment variable that holds the service token.
	TokenEnv string `mapstructure:"token-env"`
	// Timeout bounds one push, dial included.
	Timeout time.Duration `mapstructure:"timeout"`
	// Repos is the registry, in file order.
	Repos []Repo `mapstructure:"repos"`
}

const (
	// service is the config file name and the suffix of CONFIG_FILE_<service>.
	service = "rdk"
	// DefaultTokenEnv is the environment variable that holds the service token
	// unless the file names another one.
	DefaultTokenEnv = "RDK_PORTAL_TOKEN"
	// DefaultTimeout bounds one push, dial included.
	DefaultTimeout = 30 * time.Second
	// DefaultRoot is the backlog root inside every repo in the registry.
	DefaultRoot = "docs/backlog"
)

var (
	// ErrNoTarget is returned when the file names neither a portal nor a repo,
	// so there is nothing a push could do.
	ErrNoTarget = errors.New("the file names neither a portal nor a repo")
	// ErrUnknownVisibility is wrapped when a repo names a visibility the wire
	// does not know.
	ErrUnknownVisibility = errors.New("unknown visibility")
	// ErrUnsetVariable is wrapped when a repo path names a variable that is not
	// set: a missing HOME must not become an empty path.
	ErrUnsetVariable = errors.New("unset variable")
	// ErrRemoteRepo is wrapped when a repo path is a git remote. A push reads a
	// local checkout, so the registry names paths, not URLs.
	ErrRemoteRepo = errors.New("remote repo, clone it and use the local path")
)

// Load reads the configuration, with flags bound by name, and returns it
// normalized: paths expanded and every visibility defaulted.
func Load(flags *pflag.FlagSet) (*Config, error) {
	cfg, err := viperconfig.Load(viperconfig.Options[Config]{
		Service: service,
		Dirs:    dirs(),
		Defaults: map[string]any{
			"portal":    "",
			"token-env": DefaultTokenEnv,
			"timeout":   DefaultTimeout.String(),
			"repos":     []Repo{},
		},
		Env: map[string]string{
			"portal":  "RDK_PORTAL",
			"timeout": "RDK_TIMEOUT",
		},
		Flags:    flags,
		Validate: (*Config).Validate,
	})
	if err != nil {
		return nil, fmt.Errorf("config: %w", err)
	}
	if err := cfg.normalize(); err != nil {
		return nil, fmt.Errorf("config: %w", err)
	}
	return cfg, nil
}

// Validate checks what the decoder cannot: a usable target, a known visibility
// and a timeout that is not negative. Every problem is reported at once, so a
// file with two typos does not take two runs to fix.
func (c *Config) Validate() error {
	var errs []error
	if c.Timeout < 0 {
		errs = append(errs, fmt.Errorf("timeout %s must not be negative", c.Timeout))
	}
	if c.Portal == "" && len(c.Repos) == 0 {
		errs = append(errs, ErrNoTarget)
	}
	for i := range c.Repos {
		r := c.Repos[i]
		if strings.TrimSpace(r.Path) == "" {
			errs = append(errs, fmt.Errorf("repos[%d]: path is required", i))
		}
		if r.Visibility != "" && !r.Visibility.Valid() {
			errs = append(errs, fmt.Errorf("repos[%d]: %w %q, want %q or %q",
				i, ErrUnknownVisibility, r.Visibility, portal.VisibilityFull, portal.VisibilityTitlesOnly))
		}
	}
	return errors.Join(errs...)
}

// RootDir is the backlog root with the default applied.
func (r Repo) RootDir() string {
	if r.Root == "" {
		return filepath.Join(r.Path, DefaultRoot)
	}
	return filepath.Join(r.Path, r.Root)
}

// normalize applies the values an absent field means and resolves every path, so
// callers never see an empty visibility, an unexpanded variable or a bare ~.
func (c *Config) normalize() error {
	var errs []error
	for i := range c.Repos {
		r := &c.Repos[i]
		path, err := resolvePath(r.Path)
		if err != nil {
			errs = append(errs, fmt.Errorf("repos[%d]: %w", i, err))
			continue
		}
		r.Path = path
		if r.Visibility == "" {
			r.Visibility = portal.VisibilityFull
		}
	}
	return errors.Join(errs...)
}

// resolvePath expands $VAR and ${VAR}, expands a leading ~, and rejects a git
// remote. Relative paths are left for Repo.RootDir, which joins them from the
// working directory.
func resolvePath(raw string) (string, error) {
	var missing []string
	expanded := os.Expand(strings.TrimSpace(raw), func(name string) string {
		value, ok := os.LookupEnv(name)
		if !ok {
			missing = append(missing, name)
		}
		return value
	})
	if len(missing) > 0 {
		return "", fmt.Errorf("%w: %s", ErrUnsetVariable, strings.Join(missing, ", "))
	}
	if strings.Contains(expanded, "://") || strings.HasPrefix(expanded, "git@") {
		return "", fmt.Errorf("%w: %s", ErrRemoteRepo, expanded)
	}
	return expandHome(expanded), nil
}

// dirs is where rdk.toml is looked for. It follows the XDG convention, which the
// house default search path (/etc) does not.
func dirs() []string {
	base := ""
	if xdg := os.Getenv("XDG_CONFIG_HOME"); xdg != "" {
		base = xdg
	} else if home, err := os.UserHomeDir(); err == nil {
		base = filepath.Join(home, ".config")
	}
	if base == "" {
		return nil
	}
	return []string{filepath.Join(base, service)}
}

// expandHome turns a leading ~ into the home directory, the only expansion rdk
// makes; everything else stays as written.
func expandHome(path string) string {
	if path != "~" && !strings.HasPrefix(path, "~/") {
		return path
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return path
	}
	return filepath.Join(home, strings.TrimPrefix(path, "~"))
}
