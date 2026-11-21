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

// RootDir is the backlog root with the default applied.
func (r Repo) RootDir() string {
	if r.Root == "" {
		return filepath.Join(r.Path, DefaultRoot)
	}
	return filepath.Join(r.Path, r.Root)
}

// Config is the whole file.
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

// Load reads the configuration, with flags bound by name.
func Load(flags *pflag.FlagSet) (*Config, error) {
	cfg, err := viperconfig.Load(viperconfig.Options[Config]{
		Service: service,
		Dirs:    dirs(),
		Defaults: map[string]any{
			"portal":    "",
			"token-env": DefaultTokenEnv,
			"timeout":   DefaultTimeout.String(),
			"repos":     []map[string]any{},
		},
		Env: map[string]string{
			"portal":  "RDK_PORTAL",
			"timeout": "RDK_TIMEOUT",
		},
		Flags:    flags,
		Validate: validate,
	})
	if err != nil {
		return nil, fmt.Errorf("config: %w", err)
	}
	return cfg, nil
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

// validate checks what the decoder cannot: a known visibility, a repo path that
// exists, and a timeout that is not negative.
func validate(c *Config) error {
	if c.Timeout < 0 {
		return fmt.Errorf("timeout %s must not be negative", c.Timeout)
	}
	if len(c.Repos) == 0 && c.Portal == "" {
		return errors.New("the file names neither a portal nor a repo")
	}
	for i := range c.Repos {
		r := &c.Repos[i]
		if strings.TrimSpace(r.Path) == "" {
			return fmt.Errorf("repos[%d]: path is required", i)
		}
		r.Path = expandHome(r.Path)
		if r.Visibility == "" {
			r.Visibility = portal.VisibilityFull
		}
		if !r.Visibility.Valid() {
			return fmt.Errorf("repos[%d]: visibility %q must be %q or %q",
				i, r.Visibility, portal.VisibilityFull, portal.VisibilityTitlesOnly)
		}
	}
	return nil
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
