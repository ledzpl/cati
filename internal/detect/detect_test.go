package detect

import "testing"

func TestChoose(t *testing.T) {
	tests := []struct {
		name string
		env  map[string]string
		tty  bool
		want Backend
	}{
		{name: "pipe", env: map[string]string{"KITTY_WINDOW_ID": "1"}, tty: false, want: ANSI},
		{name: "iterm", env: map[string]string{"TERM_PROGRAM": "iTerm.app"}, tty: true, want: ITerm2},
		{name: "kitty", env: map[string]string{"KITTY_WINDOW_ID": "1"}, tty: true, want: Kitty},
		{name: "ghostty", env: map[string]string{"TERM_PROGRAM": "ghostty"}, tty: true, want: Kitty},
		{name: "wezterm", env: map[string]string{"WEZTERM_PANE": "1"}, tty: true, want: Kitty},
		{name: "fallback", env: map[string]string{"TERM": "xterm-256color"}, tty: true, want: ANSI},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Choose(tt.env, tt.tty); got != tt.want {
				t.Fatalf("Choose() = %s, want %s", got, tt.want)
			}
		})
	}
}
