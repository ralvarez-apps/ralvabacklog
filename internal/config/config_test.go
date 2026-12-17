package config

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/spf13/pflag"

	"go.ralva.dev/ralvabacklog/portal"
)

// withFile writes rbg.toml under a temporary XDG_CONFIG_HOME and returns nothing;
// the loader looks there because dirs() follows XDG first.
func withFile(t *testing.T, body string) {
	t.Helper()
	base := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", base)
	t.Setenv("CONFIG_FILE_rbg", "")
	t.Setenv("RBG_PORTAL", "")
	t.Setenv("RDK_PORTAL", "")
	t.Setenv("RBG_TIMEOUT", "")
	t.Setenv("RDK_TIMEOUT", "")
	t.Setenv("RBG_IDENTITY_URL", "")
	t.Setenv("RBG_IDENTITY_CLIENT_ID", "")
	t.Setenv("RBG_IDENTITY_CLIENT_ID_FILE", "")
	t.Setenv("RBG_IDENTITY_CLIENT_SECRET", "")
	t.Setenv("RBG_IDENTITY_CLIENT_SECRET_FILE", "")
	dir := filepath.Join(base, "rbg")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "rbg.toml")
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
}

//nolint:paralleltest // the config loader reads the process environment, which is global.
func TestLoadFile(t *testing.T) {

	withFile(t, `
portal = "portal.example:9090"
identity-url = "https://identity.example"
identity-client-id = "client-id"
identity-client-secret = "client-secret"
timeout = "5s"

[[repos]]
path = "~/work/one"

[[repos]]
path = "two"
root = "backlog"
visibility = "titles-only"
`)
	cfg, err := Load(pflag.NewFlagSet("test", pflag.ContinueOnError))
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.Portal != "portal.example:9090" ||
		cfg.IdentityURL != "https://identity.example" ||
		cfg.IdentityClientID != "client-id" ||
		cfg.IdentityClientSecret != "client-secret" {
		t.Errorf("portal/identity = %q/%q/%q/%q",
			cfg.Portal, cfg.IdentityURL, cfg.IdentityClientID, cfg.IdentityClientSecret)
	}
	if cfg.Timeout != 5*time.Second {
		t.Errorf("timeout = %s, want 5s", cfg.Timeout)
	}
	if len(cfg.Repos) != 2 {
		t.Fatalf("repos = %d, want 2", len(cfg.Repos))
	}
	home, err := os.UserHomeDir()
	if err != nil {
		t.Fatal(err)
	}
	if got, want := cfg.Repos[0].Path, filepath.Join(home, "work", "one"); got != want {
		t.Errorf("repo path = %q, want %q", got, want)
	}
	if cfg.Repos[1].Visibility != portal.VisibilityTitlesOnly {
		t.Errorf("visibility = %q, want titles-only", cfg.Repos[1].Visibility)
	}
	if got, want := cfg.Repos[1].RootDir(), filepath.Join("two", "backlog"); got != want {
		t.Errorf("root dir = %q, want %q", got, want)
	}
}

// The employer flag moves the default only: a marked repo is titles-only unless
// the file says otherwise, and an explicit setting wins either way.
//
//nolint:paralleltest // the config loader reads the process environment, which is global.
func TestEmployerDefaultsVisibility(t *testing.T) {
	cases := []struct {
		name string
		repo string
		want portal.Visibility
	}{
		{name: "employer", repo: "employer = true\n", want: portal.VisibilityTitlesOnly},
		{name: "other", repo: "", want: portal.VisibilityFull},
		{name: "explicit full wins", repo: "employer = true\nvisibility = \"full\"\n", want: portal.VisibilityFull},
		{name: "explicit titles-only wins", repo: "visibility = \"titles-only\"\n", want: portal.VisibilityTitlesOnly},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			withFile(t, "portal = \"p:1\"\n\n[[repos]]\npath = \"x\"\n"+tc.repo)
			cfg, err := Load(pflag.NewFlagSet("test", pflag.ContinueOnError))
			if err != nil {
				t.Fatalf("Load: %v", err)
			}
			if got := cfg.Repos[0].Visibility; got != tc.want {
				t.Errorf("visibility = %q, want %q", got, tc.want)
			}
		})
	}
}

// The precedence is flag > environment > file > default, and an unset flag never
// overrides: that is the house loader's contract, asserted here because rbg
// depends on it.
func TestLoadPrecedence(t *testing.T) {
	withFile(t, "portal = \"from-file:1\"\n"+
		"identity-client-id = \"file-id\"\n"+
		"identity-client-secret = \"file-secret\"\n")
	t.Setenv("RBG_PORTAL", "from-env:2")
	t.Setenv("RBG_IDENTITY_CLIENT_ID", "env-id")

	flags := pflag.NewFlagSet("test", pflag.ContinueOnError)
	flags.String("portal", "", "")
	flags.String("identity-url", "", "")
	flags.Duration("timeout", DefaultTimeout, "")

	cfg, err := Load(flags)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.Portal != "from-env:2" {
		t.Errorf("portal = %q, want the environment to beat the file", cfg.Portal)
	}
	if cfg.IdentityClientID != "env-id" {
		t.Errorf("client id = %q, want the environment to beat the file", cfg.IdentityClientID)
	}
	if cfg.IdentityClientSecret != "file-secret" {
		t.Errorf("client secret = %q, want the file value", cfg.IdentityClientSecret)
	}
	if cfg.Timeout != DefaultTimeout {
		t.Errorf("timeout = %s, want the default", cfg.Timeout)
	}

	if err := flags.Set("portal", "from-flag:3"); err != nil {
		t.Fatal(err)
	}
	if err := flags.Set("identity-url", "https://flag.example"); err != nil {
		t.Fatal(err)
	}
	if err := flags.Set("timeout", "1s"); err != nil {
		t.Fatal(err)
	}
	cfg, err = Load(flags)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.Portal != "from-flag:3" || cfg.IdentityURL != "https://flag.example" || cfg.Timeout != time.Second {
		t.Errorf("flags did not win: %q/%q/%s", cfg.Portal, cfg.IdentityURL, cfg.Timeout)
	}
}

// A key the struct does not consume is an error, so a typo in the file fails
// here instead of being silently ignored.
//
//nolint:paralleltest // the config loader reads the process environment, which is global.
func TestLoadRejectsUnknownKey(t *testing.T) {

	withFile(t, "portal = \"p:1\"\nprotal = \"typo:2\"\n")
	if _, err := Load(pflag.NewFlagSet("test", pflag.ContinueOnError)); err == nil {
		t.Fatal("Load accepted an unknown key")
	}
}

//nolint:paralleltest // the config loader reads the process environment, which is global.
func TestLoadRejectsBadVisibility(t *testing.T) {

	withFile(t, "portal = \"p:1\"\n\n[[repos]]\npath = \"x\"\nvisibility = \"private\"\n")
	if _, err := Load(pflag.NewFlagSet("test", pflag.ContinueOnError)); !errors.Is(err, ErrUnknownVisibility) {
		t.Fatalf("Load = %v, want ErrUnknownVisibility", err)
	}
}

// A repo path can come from the environment; a variable that is not set fails
// instead of becoming an empty path.
func TestLoadExpandsVariables(t *testing.T) {
	withFile(t, "portal = \"p:1\"\n\n[[repos]]\npath = \"${TEST_REPO}/work\"\n")
	t.Setenv("TEST_REPO", "srv")
	cfg, err := Load(pflag.NewFlagSet("test", pflag.ContinueOnError))
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if got, want := cfg.Repos[0].Path, filepath.Join("srv", "work"); got != want {
		t.Errorf("path = %q, want %q", got, want)
	}
}

//
//nolint:paralleltest // the config loader reads the process environment, which is global.
func TestLoadRejectsUnsetVariable(t *testing.T) {
	withFile(t, "portal = \"p:1\"\n\n[[repos]]\npath = \"${RBG_TEST_UNSET}/work\"\n")
	if _, err := Load(pflag.NewFlagSet("test", pflag.ContinueOnError)); !errors.Is(err, ErrUnsetVariable) {
		t.Fatalf("Load = %v, want ErrUnsetVariable", err)
	}
}

func TestLoadLegacyRDKEnvFallback(t *testing.T) {
	withFile(t, "")
	t.Setenv("RDK_PORTAL", "legacy-env:9090")
	t.Setenv("RDK_TIMEOUT", "12s")
	cfg, err := Load(pflag.NewFlagSet("test", pflag.ContinueOnError))
	if err != nil {
		t.Fatalf("Load legacy env: %v", err)
	}
	if cfg.Portal != "legacy-env:9090" || cfg.Timeout != 12*time.Second {
		t.Fatalf("legacy env got %q / %s", cfg.Portal, cfg.Timeout)
	}
	t.Setenv("RBG_PORTAL", "rbg-env:9090")
	cfg, err = Load(pflag.NewFlagSet("test", pflag.ContinueOnError))
	if err != nil {
		t.Fatalf("Load RBG_PORTAL override: %v", err)
	}
	if cfg.Portal != "rbg-env:9090" {
		t.Fatalf("portal = %q, want RBG_PORTAL to override RDK_PORTAL", cfg.Portal)
	}
}

// The registry names local checkouts: a remote is rejected with a message
// instead of being treated as a relative path.
//
//nolint:paralleltest // the config loader reads the process environment, which is global.
func TestLoadRejectsRemote(t *testing.T) {
	withFile(t, "portal = \"p:1\"\n\n[[repos]]\npath = \"git@github.com:org/repo.git\"\n")
	if _, err := Load(pflag.NewFlagSet("test", pflag.ContinueOnError)); !errors.Is(err, ErrRemoteRepo) {
		t.Fatalf("Load = %v, want ErrRemoteRepo", err)
	}
}
