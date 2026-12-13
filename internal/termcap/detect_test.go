package termcap

import "testing"

func TestResolveBidiModePrecedence(t *testing.T) {
	t.Run("cli_flag_overrides_env", func(t *testing.T) {
		t.Setenv("BAYAN_BIDI_MODE", "off")
		t.Setenv("TMUX", "/tmp/tmux-1000/default,123,0")
		res := Resolve("force", false)
		if res.Mode != ModeForce || !res.Transform {
			t.Fatalf("expected CLI force to override env/tmux, got %+v", res)
		}
	})

	t.Run("env_overrides_auto", func(t *testing.T) {
		t.Setenv("BAYAN_BIDI_MODE", "off")
		t.Setenv("WT_SESSION", "1234-5678")
		res := Resolve("", false)
		if res.Mode != ModeOff || res.Transform {
			t.Fatalf("expected BAYAN_BIDI_MODE=off to disable transform, got %+v", res)
		}
	})

	t.Run("accessible_flag_and_env_force_bypass", func(t *testing.T) {
		t.Setenv("WT_SESSION", "1234-5678")
		if res := Resolve("force", true); res.Transform || !res.Accessible {
			t.Fatalf("expected --accessible to force raw bypass, got %+v", res)
		}
		t.Setenv("BAYAN_ACCESSIBLE", "1")
		if res := Resolve("auto", false); res.Transform || !res.Accessible {
			t.Fatalf("expected BAYAN_ACCESSIBLE=1 to force raw bypass, got %+v", res)
		}
	})

	t.Run("auto_passthrough_terminals", func(t *testing.T) {
		for _, tc := range []struct {
			key, val string
		}{
			{"TMUX", "/tmp/tmux-1/default,1,0"},
			{"STY", "1234.pts-0.host"},
			{"VTE_VERSION", "6800"},
			{"KONSOLE_VERSION", "230800"},
		} {
			t.Run(tc.key, func(t *testing.T) {
				t.Setenv("TMUX", "")
				t.Setenv("STY", "")
				t.Setenv("VTE_VERSION", "")
				t.Setenv("KONSOLE_VERSION", "")
				t.Setenv("WT_SESSION", "")
				t.Setenv("TERM_PROGRAM", "")
				t.Setenv("KITTY_WINDOW_ID", "")
				t.Setenv("GHOSTTY_RESOURCES_DIR", "")
				t.Setenv("ALACRITTY_WINDOW_ID", "")
				t.Setenv("ALACRITTY_SOCKET", "")
				t.Setenv("WEZTERM_PANE", "")
				t.Setenv("WEZTERM_EXECUTABLE", "")
				t.Setenv(tc.key, tc.val)
				res := Resolve("auto", false)
				if res.Transform {
					t.Fatalf("expected auto passthrough for %s=%s, got %+v", tc.key, tc.val, res)
				}
			})
		}
	})

	t.Run("auto_transform_terminals", func(t *testing.T) {
		for _, tc := range []struct {
			key, val string
		}{
			{"VTE_VERSION", "5600"},
			{"WT_SESSION", "abc-123"},
			{"TERM_PROGRAM", "vscode"},
			{"TERM_PROGRAM", "WezTerm"},
			{"WEZTERM_PANE", "0"},
			{"TERM_PROGRAM", "iTerm.app"},
			{"TERM_PROGRAM", "kitty"},
			{"KITTY_WINDOW_ID", "1"},
			{"GHOSTTY_RESOURCES_DIR", "/usr/share/ghostty"},
			{"ALACRITTY_WINDOW_ID", "0x1234"},
		} {
			t.Run(tc.key+"_"+tc.val, func(t *testing.T) {
				t.Setenv("TMUX", "")
				t.Setenv("STY", "")
				t.Setenv("VTE_VERSION", "")
				t.Setenv("KONSOLE_VERSION", "")
				t.Setenv("WT_SESSION", "")
				t.Setenv("TERM_PROGRAM", "")
				t.Setenv("KITTY_WINDOW_ID", "")
				t.Setenv("GHOSTTY_RESOURCES_DIR", "")
				t.Setenv("ALACRITTY_WINDOW_ID", "")
				t.Setenv("ALACRITTY_SOCKET", "")
				t.Setenv("WEZTERM_PANE", "")
				t.Setenv("WEZTERM_EXECUTABLE", "")
				t.Setenv(tc.key, tc.val)
				res := Resolve("auto", false)
				if !res.Transform {
					t.Fatalf("expected auto transform for %s=%s, got %+v", tc.key, tc.val, res)
				}
			})
		}
	})
}
