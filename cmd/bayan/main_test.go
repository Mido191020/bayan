package main

import (
	"bytes"
	"context"
	"debug/buildinfo"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestBuildRenderOptsDefaultsAndFlags(t *testing.T) {
	opts := buildRenderOpts(80, true, true)
	if opts.Width != 80 {
		t.Fatalf("expected Width=80, got %d", opts.Width)
	}
	if !opts.DisableBiDi {
		t.Fatalf("expected DisableBiDi=true when raw=true")
	}
	if opts.Color {
		t.Fatalf("expected Color=false when noColor=true")
	}
	if !opts.RightAlign {
		t.Fatalf("expected RightAlign=true")
	}
}

func TestHasWatchOnlyFlag(t *testing.T) {
	if !hasWatchOnlyFlag([]string{"-c", "abc"}) {
		t.Fatalf("expected -c to be detected as watch-only flag")
	}
	if !hasWatchOnlyFlag([]string{"--conversation=abc"}) {
		t.Fatalf("expected --conversation=abc to be detected as watch-only flag")
	}
	if hasWatchOnlyFlag([]string{"--width", "80"}) {
		t.Fatalf("did not expect --width 80 to be a watch-only flag")
	}
}

func TestCLISubcommandsEndToEnd(t *testing.T) {
	bin := filepath.Join(t.TempDir(), "bayan-test")
	if os.PathSeparator == '\\' {
		bin += ".exe"
	}
	build := exec.Command("go", "build", "-o", bin, ".")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("go build failed: %v\n%s", err, string(out))
	}

	t.Run("version", func(t *testing.T) {
		out, err := exec.Command(bin, "--version").CombinedOutput()
		if err != nil {
			t.Fatalf("--version failed: %v", err)
		}
		info, err := buildinfo.ReadFile(bin)
		if err != nil {
			t.Fatal(err)
		}
		want := info.Main.Version
		if want == "" || want == "(devel)" {
			want = "dev"
		}
		if got := strings.TrimSpace(string(out)); got != "bayan "+want {
			t.Fatalf("--version = %q, want bayan %s", got, want)
		}
	})

	t.Run("help", func(t *testing.T) {
		out, err := exec.Command(bin, "--help").CombinedOutput()
		if err != nil {
			t.Fatalf("--help failed: %v", err)
		}
		if !strings.Contains(string(out), "bayan run") || !strings.Contains(string(out), "bayan render [flags] [file|-]") {
			t.Fatalf("unexpected --help output: %q", string(out))
		}
	})

	t.Run("init_pwsh", func(t *testing.T) {
		out, err := exec.Command(bin, "init", "pwsh").CombinedOutput()
		if err != nil {
			t.Fatalf("init pwsh failed: %v", err)
		}
		if !strings.Contains(string(out), "Out-Bayan") || !strings.Contains(string(out), "UTF8Encoding") {
			t.Fatalf("unexpected init pwsh output: %q", string(out))
		}
	})

	t.Run("render_stdin_raw", func(t *testing.T) {
		cmd := exec.Command(bin, "render", "--raw", "-")
		cmd.Stdin = strings.NewReader("مرحبا C:\\Users\\dev")
		var stdout bytes.Buffer
		cmd.Stdout = &stdout
		if err := cmd.Run(); err != nil {
			t.Fatalf("render --raw failed: %v", err)
		}
		if strings.TrimSpace(stdout.String()) != "مرحبا C:\\Users\\dev" {
			t.Fatalf("render --raw altered input: %q", stdout.String())
		}
	})

	t.Run("render_bidi_mode_off_and_accessible", func(t *testing.T) {
		for _, flagArg := range []string{"--bidi-mode=off", "--accessible"} {
			cmd := exec.Command(bin, "render", flagArg, "-")
			cmd.Stdin = strings.NewReader("مرحبا")
			var stdout bytes.Buffer
			cmd.Stdout = &stdout
			if err := cmd.Run(); err != nil {
				t.Fatalf("render %s failed: %v", flagArg, err)
			}
			if strings.TrimSpace(stdout.String()) != "مرحبا" {
				t.Fatalf("render %s altered logical input: %q", flagArg, stdout.String())
			}
		}
	})

	t.Run("demo", func(t *testing.T) {
		out, err := exec.Command(bin, "demo", "--no-color", "--width", "80").CombinedOutput()
		if err != nil {
			t.Fatalf("demo failed: %v", err)
		}
		if !strings.Contains(string(out), "Daily_Progress_Log.md") {
			t.Fatalf("expected demo output to contain Daily_Progress_Log.md, got: %q", string(out))
		}
	})

	t.Run("flag_validation_before_stdin", func(t *testing.T) {
		cases := [][]string{
			{"render", "--width=-5"},
			{"render", "--bidi-mode=bogus"},
			{"last", "-n", "-1"},
			{"last", "--width=-5"},
			{"run", "--bidi-mode=bogus", "cmd"},
		}
		for _, args := range cases {
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			pr, pw, pipeErr := os.Pipe()
			if pipeErr != nil {
				t.Fatalf("os.Pipe: %v", pipeErr)
			}
			cmd := exec.CommandContext(ctx, bin, args...)
			cmd.Stdin = pr // OS pipe with no EOF; process must reject flags before reading stdin
			err := cmd.Run()
			_ = pw.Close()
			_ = pr.Close()
			timedOut := ctx.Err() != nil
			cancel()
			if timedOut {
				t.Fatalf("bayan %v hung waiting on stdin", args)
			}
			exitErr, ok := err.(*exec.ExitError)
			if !ok || exitErr.ExitCode() != 2 {
				t.Fatalf("bayan %v expected exit code 2, got err=%v", args, err)
			}
		}
	})
}
