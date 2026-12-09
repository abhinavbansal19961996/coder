package agenttest

import (
	"os/user"
	"runtime"
	"strings"

	"github.com/coder/coder/v2/agent/usershell"
)

// EnvInfoOption customizes a usershell.EnvInfoer created by NewEnvInfo.
type EnvInfoOption func(*envInfo)

type envInfo struct {
	usershell.SystemEnvInfo
	home          string
	homeSet       bool
	shell         string
	shellSet      bool
	modifyCommand func(name string, args ...string) (string, []string)
}

// NewEnvInfo returns a usershell.EnvInfoer backed by usershell.SystemEnvInfo
// with optional overrides for tests.
func NewEnvInfo(opts ...EnvInfoOption) usershell.EnvInfoer {
	e := &envInfo{}
	for _, opt := range opts {
		if opt != nil {
			opt(e)
		}
	}
	return e
}

// HomeEnvInfo returns a usershell.EnvInfoer whose home directory, user home
// directory, and home environment variables point to dir.
func HomeEnvInfo(dir string) usershell.EnvInfoer {
	return NewEnvInfo(WithHome(dir))
}

// WithHome overrides HomeDir(), User().HomeDir, and the home environment
// variables (HOME on all platforms, plus USERPROFILE on Windows) in Environ().
func WithHome(dir string) EnvInfoOption {
	return func(e *envInfo) {
		e.home = dir
		e.homeSet = true
	}
}

// WithShell overrides Shell() to return shell for any username.
func WithShell(shell string) EnvInfoOption {
	return func(e *envInfo) {
		e.shell = shell
		e.shellSet = true
	}
}

// WithModifyCommand overrides ModifyCommand().
func WithModifyCommand(fn func(name string, args ...string) (string, []string)) EnvInfoOption {
	return func(e *envInfo) {
		e.modifyCommand = fn
	}
}

func (e *envInfo) HomeDir() (string, error) {
	if e.homeSet {
		return e.home, nil
	}
	return e.SystemEnvInfo.HomeDir()
}

func (e *envInfo) User() (*user.User, error) {
	u, err := e.SystemEnvInfo.User()
	if err != nil {
		return nil, err
	}
	if !e.homeSet || u == nil {
		return u, nil
	}
	copied := *u
	copied.HomeDir = e.home
	return &copied, nil
}

func (e *envInfo) Shell(username string) (string, error) {
	if e.shellSet {
		return e.shell, nil
	}
	return e.SystemEnvInfo.Shell(username)
}

func (e *envInfo) ModifyCommand(name string, args ...string) (string, []string) {
	if e.modifyCommand != nil {
		return e.modifyCommand(name, args...)
	}
	return e.SystemEnvInfo.ModifyCommand(name, args...)
}

func (e *envInfo) Environ() []string {
	base := e.SystemEnvInfo.Environ()
	if !e.homeSet {
		return base
	}

	out := make([]string, 0, len(base)+2)
	for _, entry := range base {
		k, _, ok := strings.Cut(entry, "=")
		if ok && isHomeEnvKey(k) {
			continue
		}
		out = append(out, entry)
	}
	out = append(out, "HOME="+e.home)
	if runtime.GOOS == "windows" {
		out = append(out, "USERPROFILE="+e.home)
	}
	return out
}

func isHomeEnvKey(key string) bool {
	if runtime.GOOS == "windows" {
		return strings.EqualFold(key, "HOME") || strings.EqualFold(key, "USERPROFILE")
	}
	return key == "HOME"
}
