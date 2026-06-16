package detect

import (
	"os"
	"strings"
)

type Backend string

const (
	Auto   Backend = "auto"
	Kitty  Backend = "kitty"
	ITerm2 Backend = "iterm2"
	ANSI   Backend = "ansi"
)

func Environ() map[string]string {
	env := make(map[string]string)
	for _, item := range os.Environ() {
		key, value, ok := strings.Cut(item, "=")
		if ok {
			env[key] = value
		}
	}
	return env
}

func Choose(env map[string]string, stdoutTTY bool) Backend {
	if !stdoutTTY {
		return ANSI
	}

	termProgram := strings.ToLower(env["TERM_PROGRAM"])
	term := strings.ToLower(env["TERM"])
	lcTerminal := strings.ToLower(env["LC_TERMINAL"])

	if termProgram == "iterm.app" {
		return ITerm2
	}
	if env["KITTY_WINDOW_ID"] != "" {
		return Kitty
	}
	if strings.Contains(termProgram, "ghostty") || strings.Contains(term, "ghostty") {
		return Kitty
	}
	if strings.Contains(termProgram, "wezterm") || env["WEZTERM_PANE"] != "" {
		return Kitty
	}
	if strings.Contains(lcTerminal, "kitty") || strings.Contains(term, "kitty") {
		return Kitty
	}
	return ANSI
}
