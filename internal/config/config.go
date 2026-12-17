// Package config loads rbg's client configuration: where the portal is, which
// environment variable holds the service token, and the registry of local repos
// to push.
//
// The precedence is the house one, flag > environment > TOML > default, through
// go.ralva.dev/lib/config/viper. The file is rbg.toml, searched in
// $XDG_CONFIG_HOME/rbg (or ~/.config/rbg); CONFIG_FILE_rbg points at another one.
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

	libconfig "go.ralva.dev/lib/config"

	"github.com/spf13/pflag"

	viperconfig "go.ralva.dev/lib/config/viper"

	"go.ralva.dev/ralvabacklog/portal"
)

// Repo is one local repository in the registry. The portal never learns the path.
type Repo struct {
	// Path is the repository root, with ~ expanded. A relative path means
	// relative to the working directory.
	Path string `mapstructure:"path"`
	// Root is the backlog root inside Path; empty means docs/backlog.
	Root string `mapstructure:"root"`
	// Visibility is full or titles-only. Empty takes the employer default:
	// titles-only for an employer repo, full otherwise.
	Visibility portal.Visibility `mapstructure:"visibility"`
	// Employer marks a repo whose content belongs to an employer. It changes no
	// path and no root; it only moves the default visibility to titles-only, so
	// the body stays on the laptop unless the file says otherwise.
	Employer bool `mapstructure:"employer"`
}

// Config is the whole file. The zero value is not a valid configuration: Load
// fills it and validates it once.
type Config struct {
	// Portal is the gRPC address of the portal.
	Portal string `mapstructure:"portal"`
	// IdentityURL is the identity service base URL used for the service
	// account's client_credentials token.
	IdentityURL string `mapstructure:"identity-url"`
	// IdentityClientID and IdentityClientSecret are the service account's
	// credentials. RBG_IDENTITY_CLIENT_ID / RBG_IDENTITY_CLIENT_SECRET and their
	// _FILE indirections override or fill them.
	IdentityClientID     string `mapstructure:"identity-client-id"`
	IdentityClientSecret string `mapstructure:"identity-client-secret"`
	// Timeout bounds one push, dial included.
	Timeout time.Duration `mapstructure:"timeout"`
	// Repos is the registry, in file order.
	Repos []Repo `mapstructure:"repos"`
}

const (
	// service is the config file name and the suffix of CONFIG_FILE_<service>.
	service = "rbg"
	// DefaultIdentityURL is the homelab identity base URL.
	DefaultIdentityURL = "http://ralvapass.localhost"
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
	ErrUnsetVariable = libconfig.ErrUnsetVariable
	// ErrRemoteRepo is wrapped when a repo path is a git remote. A push reads a
	// local checkout, so the registry names paths, not URLs.
	ErrRemoteRepo = errors.New("remote repo, clone it and use the local path")
)

// Load reads the configuration, with flags bound by name, and returns it
// normalized: paths expanded and every visibility defaulted.
func Load(flags *pflag.FlagSet) (*Config, error) {
	dir, err := libconfig.AppConfigDir(service)
	if err != nil {
		return nil, fmt.Errorf("config: %w", err)
	}
	if err := libconfig.ResolveFileSecrets("RBG_IDENTITY_CLIENT_ID", "RBG_IDENTITY_CLIENT_SECRET"); err != nil {
		return nil, fmt.Errorf("config: %w", err)
	}
	cfg, err := viperconfig.Load(viperconfig.Options[Config]{
		Service: service,
		Dirs:    []string{dir},
		Defaults: map[string]any{
			"portal":                 "",
			"identity-url":           DefaultIdentityURL,
			"identity-client-id":     "",
			"identity-client-secret": "",
			"timeout":                DefaultTimeout.String(),
			"repos":                  []Repo{},
		},
		Env: map[string]string{
			"portal":                 "RBG_PORTAL",
			"identity-url":           "RBG_IDENTITY_URL",
			"identity-client-id":     "RBG_IDENTITY_CLIENT_ID",
			"identity-client-secret": "RBG_IDENTITY_CLIENT_SECRET",
			"timeout":                "RBG_TIMEOUT",
		},
		Flags: flags,
	})
	if err != nil {
		return nil, fmt.Errorf("config: %w", err)
	}
	if err := applyLegacyEnv(cfg, flags); err != nil {
		return nil, fmt.Errorf("config: %w", err)
	}
	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("config: %w", err)
	}
	if err := cfg.normalize(); err != nil {
		return nil, fmt.Errorf("config: %w", err)
	}
	return cfg, nil
}

// applyLegacyEnv preserves deprecated RDK_* environment variables while callers
// migrate to RBG_*, honoring flag > RBG_* > RDK_* > TOML precedence.
func applyLegacyEnv(cfg *Config, flags *pflag.FlagSet) error {
	if !flagChanged(flags, "portal") && os.Getenv("RBG_PORTAL") == "" {
		if legacy := os.Getenv("RDK_PORTAL"); legacy != "" {
			cfg.Portal = legacy
		}
	}
	if !flagChanged(flags, "timeout") && os.Getenv("RBG_TIMEOUT") == "" {
		if legacy := os.Getenv("RDK_TIMEOUT"); legacy != "" {
			dur, err := time.ParseDuration(legacy)
			if err != nil {
				return fmt.Errorf("RDK_TIMEOUT: %w", err)
			}
			cfg.Timeout = dur
		}
	}
	return nil
}

func flagChanged(flags *pflag.FlagSet, name string) bool {
	if flags == nil {
		return false
	}
	flag := flags.Lookup(name)
	return flag != nil && flag.Changed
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
			r.Visibility = r.defaultVisibility()
		}
	}
	return errors.Join(errs...)
}

// defaultVisibility is what an absent visibility means: an employer repo sends
// titles only, so its body never leaves the laptop by accident, and every other
// repo sends the whole item.
func (r Repo) defaultVisibility() portal.Visibility {
	if r.Employer {
		return portal.VisibilityTitlesOnly
	}
	return portal.VisibilityFull
}

// resolvePath expands $VAR and ${VAR}, expands a leading ~, and rejects a git
// remote. Relative paths are left for Repo.RootDir, which joins them from the
// working directory.
func resolvePath(raw string) (string, error) {
	expanded, err := libconfig.Expand(strings.TrimSpace(raw))
	if err != nil {
		return "", fmt.Errorf("resolve path: %w", err)
	}
	if strings.Contains(expanded, "://") || strings.HasPrefix(expanded, "git@") {
		return "", fmt.Errorf("%w: %s", ErrRemoteRepo, expanded)
	}
	return expanded, nil
}

// dirs is where rbg.toml is looked for: the XDG per-user config directory,
// which the house default search path (/etc) does not cover.
