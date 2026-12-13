//go:build windows

package pty

import "testing"

func TestQA_StripCtrlYArabic101AndBundledKeys(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want string
	}{
		{
			name: "arabic101_win32_input_mode_uc_1594",
			in:   "abc\x1b[89;21;1594;1;8;1_def",
			want: "abcdef",
		},
		{
			name: "win32_input_mode_uc_0",
			in:   "abc\x1b[89;21;0;1;8;1_def",
			want: "abcdef",
		},
		{
			name: "altgr_preserved",
			in:   "abc\x1b[89;21;1594;1;9;1_def",
			want: "abc\x1b[89;21;1594;1;9;1_def",
		},
		{
			name: "kitty_1594_121_5u",
			in:   "abc\x1b[1594::121;5u" + "def",
			want: "abcdef",
		},
		{
			name: "kitty_121_5u",
			in:   "abc\x1b[121;5udef",
			want: "abcdef",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := string(stripCtrlY([]byte(tc.in)))
			if got != tc.want {
				t.Fatalf("stripCtrlY(%q) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}
