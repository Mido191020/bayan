package bidi

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/Mido191020/bayan/internal/sanitize"
)

type adversarialCase struct {
	ID           string   `json:"id"`
	Category     string   `json:"category"`
	Input        string   `json:"input"`
	Chunks       []string `json:"chunks,omitempty"`
	RawHexChunks []string `json:"rawHexChunks,omitempty"`
	Width        int      `json:"width"`
	Invariant    string   `json:"invariant"`
}

func hasPresentationForm(s string) (rune, bool) {
	for _, r := range s {
		if (r >= 0xFB50 && r <= 0xFDFF) || (r >= 0xFE70 && r <= 0xFEFF) {
			return r, true
		}
	}
	return 0, false
}

func streamFilterRun(t *testing.T, width int, chunks [][]byte) string {
	t.Helper()
	var out bytes.Buffer
	sf := NewStreamFilter(width, &out)
	for _, ch := range chunks {
		if _, err := sf.Write(ch); err != nil {
			t.Fatalf("StreamFilter.Write error: %v", err)
		}
	}
	if err := sf.FlushPartial(true); err != nil {
		t.Fatalf("StreamFilter.FlushPartial error: %v", err)
	}
	return out.String()
}

func oneByteChunks(b []byte) [][]byte {
	chunks := make([][]byte, len(b))
	for i := range b {
		chunks[i] = b[i : i+1]
	}
	return chunks
}

func TestAdversarial100RealWorldCorpus(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("testdata", "adversarial_100.json"))
	if err != nil {
		t.Fatalf("read adversarial_100.json: %v", err)
	}
	var cases []adversarialCase
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatalf("unmarshal adversarial_100.json: %v", err)
	}
	if len(cases) != 100 {
		t.Fatalf("expected 100 cases, got %d", len(cases))
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.ID+"_"+tc.Category, func(t *testing.T) {
			// 1. RenderTerminalMarkdown (no panic + valid UTF-8)
			mdOut := RenderTerminalMarkdown(tc.Input, Options{
				Width:      tc.Width,
				RightAlign: false,
			})
			if !utf8.ValidString(mdOut) {
				t.Fatalf("%s: RenderTerminalMarkdown produced invalid UTF-8: %q", tc.ID, mdOut)
			}

			// 2. StreamFilter: single-write vs 1-byte chunking invariance
			var inputBytes []byte
			if len(tc.RawHexChunks) > 0 {
				var customChunks [][]byte
				for _, hx := range tc.RawHexChunks {
					b, err := hex.DecodeString(hx)
					if err != nil {
						t.Fatalf("%s: bad hex %q: %v", tc.ID, hx, err)
					}
					customChunks = append(customChunks, b)
					inputBytes = append(inputBytes, b...)
				}
				customOut := streamFilterRun(t, tc.Width, customChunks)
				if !utf8.ValidString(customOut) {
					t.Fatalf("%s: StreamFilter(customChunks) invalid UTF-8: %q", tc.ID, customOut)
				}
			} else {
				inputBytes = []byte(tc.Input)
			}

			singleOut := streamFilterRun(t, tc.Width, [][]byte{inputBytes})
			byteOut := streamFilterRun(t, tc.Width, oneByteChunks(inputBytes))
			if !utf8.ValidString(singleOut) || !utf8.ValidString(byteOut) {
				t.Fatalf("%s: StreamFilter produced invalid UTF-8", tc.ID)
			}
			if singleOut != byteOut {
				t.Fatalf("%s: 1-byte chunking diverged from single write:\nsingle=%q\n1-byte=%q", tc.ID, singleOut, byteOut)
			}

			// 3. TransformANSILine + idempotence on single-line Arabic/Persian/mixed cases
			// (pure Hebrew has no Presentation Forms for bayan | bayan detection; exclude raw VT frames).
			if ContainsArabic(tc.Input) && !strings.Contains(tc.Input, "\n") && !strings.Contains(tc.Input, "\r") &&
				!strings.Contains(tc.Input, "\x1b[?") && !strings.Contains(tc.Input, "\x1b[6n") {
				once := TransformANSILine(tc.Input, tc.Width)
				twice := TransformANSILine(once, tc.Width)
				if twice != once {
					t.Fatalf("%s: TransformANSILine not idempotent:\nonce =%q\ntwice=%q", tc.ID, once, twice)
				}
			}

			// 4. sanitize.ForClipboard: zero Presentation Forms leakage
			// (Note: T096/T097/T099 pass raw logical text inside alt-screen, which already has no PF)
			clip := sanitize.ForClipboard(mdOut, true)
			if r, bad := hasPresentationForm(clip); bad {
				t.Fatalf("%s: sanitize.ForClipboard leaked Presentation Form %U in %q", tc.ID, r, clip)
			}

			// 5. Targeted per-case invariant checks
			assertCaseInvariant(t, tc, mdOut, singleOut)
		})
	}
}

func assertCaseInvariant(t *testing.T, tc adversarialCase, mdOut, streamOut string) {
	t.Helper()
	lineOut := TransformANSILine(strings.TrimSuffix(tc.Input, "\n"), 0)

	switch tc.ID {
	case "T002":
		if !strings.ContainsRune(lineOut, '\uFEFB') || VisibleWidth(lineOut) != 1 {
			t.Fatalf("T002: expected U+FEFB width 1, got %q (w=%d)", lineOut, VisibleWidth(lineOut))
		}
	case "T003":
		if !strings.ContainsRune(lineOut, '\uFEFC') || VisibleWidth(lineOut) != 2 {
			t.Fatalf("T003: expected U+FEFC width 2, got %q (w=%d)", lineOut, VisibleWidth(lineOut))
		}
	case "T004":
		if !strings.ContainsRune(lineOut, '\uFEF7') || VisibleWidth(lineOut) != 1 {
			t.Fatalf("T004: expected U+FEF7 width 1, got %q (w=%d)", lineOut, VisibleWidth(lineOut))
		}
	case "T005":
		if !strings.ContainsRune(lineOut, '\uFEF8') || VisibleWidth(lineOut) != 2 {
			t.Fatalf("T005: expected U+FEF8 width 2, got %q (w=%d)", lineOut, VisibleWidth(lineOut))
		}
	case "T006":
		if !strings.ContainsRune(lineOut, '\uFEF9') || VisibleWidth(lineOut) != 1 {
			t.Fatalf("T006: expected U+FEF9 width 1, got %q (w=%d)", lineOut, VisibleWidth(lineOut))
		}
	case "T007":
		if !strings.ContainsRune(lineOut, '\uFEFA') || VisibleWidth(lineOut) != 2 {
			t.Fatalf("T007: expected U+FEFA width 2, got %q (w=%d)", lineOut, VisibleWidth(lineOut))
		}
	case "T008":
		if !strings.ContainsRune(lineOut, '\uFEF5') || !strings.ContainsRune(lineOut, '\uFEF6') {
			t.Fatalf("T008: expected both U+FEF5 and U+FEF6, got %q", lineOut)
		}
	case "T009":
		if !strings.ContainsRune(lineOut, '\uFEFB') || !strings.ContainsRune(lineOut, '\u064E') || VisibleWidth(lineOut) != 1 {
			t.Fatalf("T009: expected U+FEFB + Fatha width 1, got %q (w=%d)", lineOut, VisibleWidth(lineOut))
		}
	case "T011", "T012", "T013", "T014", "T015", "T016", "T017", "T018":
		// Verify combining marks never appear as the first rune (must follow visual base)
		runes := []rune(lineOut)
		if len(runes) == 0 || IsArabicCombining(runes[0]) {
			t.Fatalf("%s: combining mark preceded base in %q", tc.ID, lineOut)
		}
	case "T019":
		if !strings.ContainsRune(lineOut, '\uFEFC') || !strings.ContainsRune(lineOut, '\u064E') {
			t.Fatalf("T019: expected U+FEFC + Fatha, got %q", lineOut)
		}
	case "T020":
		if VisibleWidth(lineOut) != 3 {
			t.Fatalf("T020: expected width 3, got %d (%q)", VisibleWidth(lineOut), lineOut)
		}
	case "T021":
		// Persian Forms-A for پ چ ژ گ
		if !strings.ContainsAny(lineOut, "\uFB56\uFB57\uFB58\uFB59\uFB7A\uFB7B\uFB7C\uFB7D\uFB8A\uFB8B\uFB92\uFB93\uFB94\uFB95") {
			t.Fatalf("T021: expected Persian Forms-A, got %q", lineOut)
		}
	case "T023", "T024", "T025", "T026":
		if strings.ContainsRune(lineOut, '\u200C') || strings.ContainsRune(lineOut, '\uFFFD') {
			t.Fatalf("%s: ZWNJ should be stripped after shaping with no FFFD, got %q", tc.ID, lineOut)
		}
	case "T027":
		if !strings.ContainsRune(lineOut, '\uFEEC') || VisibleWidth(lineOut) != 1 {
			t.Fatalf("T027: expected medial Heh U+FEEC width 1, got %q (w=%d)", lineOut, VisibleWidth(lineOut))
		}
	case "T028", "T029", "T030":
		// Urdu Forms-A range check
		foundFormsA := false
		for _, r := range lineOut {
			if r >= 0xFB50 && r <= 0xFDFF {
				foundFormsA = true
				break
			}
		}
		if !foundFormsA {
			t.Fatalf("%s: expected Urdu Forms-A glyphs, got %q", tc.ID, lineOut)
		}
	case "T031", "T038":
		if _, hasPF := hasPresentationForm(lineOut); hasPF {
			t.Fatalf("%s: Hebrew should have zero Arabic shaping, got %q", tc.ID, lineOut)
		}
	case "T032":
		runes := []rune(lineOut)
		if len(runes) == 0 || (runes[0] >= 0x0591 && runes[0] <= 0x05C7) {
			t.Fatalf("T032: Hebrew Niqqud preceded base in %q", lineOut)
		}
		if VisibleWidth(lineOut) != 4 {
			t.Fatalf("T032: expected width 4, got %d (%q)", VisibleWidth(lineOut), lineOut)
		}
	case "T033":
		if !strings.Contains(lineOut, "main.go") {
			t.Fatalf("T033: expected main.go preserved LTR, got %q", lineOut)
		}
	case "T034":
		if !strings.Contains(lineOut, "75%") {
			t.Fatalf("T034: expected 75%% preserved LTR, got %q", lineOut)
		}
	case "T035":
		if !strings.Contains(lineOut, "-12.5") {
			t.Fatalf("T035: expected -12.5 preserved LTR, got %q", lineOut)
		}
	case "T036":
		if !strings.Contains(lineOut, "052-123-4567") {
			t.Fatalf("T036: expected 052-123-4567 preserved LTR, got %q", lineOut)
		}
	case "T039":
		if !strings.HasPrefix(lineOut, "Error:") || !strings.HasSuffix(lineOut, "at 42") {
			t.Fatalf("T039: expected LTR base paragraph, got %q", lineOut)
		}
	case "T040":
		if !strings.Contains(lineOut, "foo_bar") || strings.ContainsAny(lineOut, "\u2066\u2069") {
			t.Fatalf("T040: expected foo_bar intact and isolate controls stripped, got %q", lineOut)
		}
	case "T041":
		if !strings.Contains(lineOut, `C:\Users\dev\bayan\main.go`) {
			t.Fatalf("T041: Windows path broken: %q", lineOut)
		}
	case "T042":
		if !strings.Contains(lineOut, `\\server\share\file.txt`) {
			t.Fatalf("T042: UNC path broken: %q", lineOut)
		}
	case "T043":
		if !strings.Contains(lineOut, `/usr/local/bin/bayan`) {
			t.Fatalf("T043: Unix path broken: %q", lineOut)
		}
	case "T044":
		if !strings.Contains(lineOut, `https://ex.com/a?x=1&y=2`) {
			t.Fatalf("T044: URL broken: %q", lineOut)
		}
	case "T045":
		if !strings.Contains(lineOut, `--bidi-mode=auto`) {
			t.Fatalf("T045: CLI flag broken: %q", lineOut)
		}
	case "T046":
		if !strings.Contains(lineOut, `a1b2c3d4`) {
			t.Fatalf("T046: Git SHA broken: %q", lineOut)
		}
	case "T047":
		if !strings.Contains(lineOut, `v0.3.1-rc.1`) {
			t.Fatalf("T047: SemVer broken: %q", lineOut)
		}
	case "T048":
		if !strings.Contains(lineOut, `2026-12-13`) {
			t.Fatalf("T048: ISO date broken: %q", lineOut)
		}
	case "T049":
		if !strings.Contains(lineOut, `-42.5`) {
			t.Fatalf("T049: negative decimal broken: %q", lineOut)
		}
	case "T050":
		if !strings.Contains(lineOut, `192.168.1.10`) || !strings.Contains(lineOut, `2001:db8::1`) {
			t.Fatalf("T050: IP addresses broken: %q", lineOut)
		}
	case "T051":
		if !strings.Contains(lineOut, `SELECT id, name FROM users;`) {
			t.Fatalf("T051: SQL clause broken: %q", lineOut)
		}
	case "T053":
		if !strings.Contains(lineOut, `{"ok":true,"count":3}`) {
			t.Fatalf("T053: JSON broken: %q", lineOut)
		}
	case "T055":
		if !strings.Contains(lineOut, `^[a-z0-9_]+|[0-9]+$`) {
			t.Fatalf("T055: Regex broken: %q", lineOut)
		}
	case "T057":
		if !strings.Contains(mdOut, `go test ./...`) {
			t.Fatalf("T057: inline code span broken in mdOut: %q", mdOut)
		}
	case "T058":
		if !strings.Contains(mdOut, `foo()`) || !strings.Contains(mdOut, `bar(1, 2)`) {
			t.Fatalf("T058: multiple code spans broken in mdOut: %q", mdOut)
		}
	case "T059":
		if !strings.Contains(mdOut, `json:"id,omitempty"`) {
			t.Fatalf("T059: Go struct tag broken in mdOut: %q", mdOut)
		}
	case "T060":
		if !strings.Contains(mdOut, `cat a.txt | grep err`) {
			t.Fatalf("T060: pipe command in code span broken in mdOut: %q", mdOut)
		}
	case "T062":
		if !strings.Contains(lineOut, `(status: [200])`) {
			t.Fatalf("T062: nested brackets broken: %q", lineOut)
		}
	case "T067":
		if !strings.Contains(lineOut, `Map<String, Int>`) {
			t.Fatalf("T067: generics broken: %q", lineOut)
		}
	case "T068":
		if !strings.Contains(lineOut, `{key: "val"}`) {
			t.Fatalf("T068: curly braces broken: %q", lineOut)
		}
	case "T071":
		if !strings.Contains(lineOut, "\x1b[31m") || !strings.HasSuffix(lineOut, "\x1b[0m") {
			t.Fatalf("T071: SGR 31/0 order broken: %q", lineOut)
		}
	case "T073":
		if !strings.Contains(lineOut, "\x1b[38;2;0;255;128m") {
			t.Fatalf("T073: TrueColor SGR broken: %q", lineOut)
		}
	case "T075":
		if !strings.ContainsRune(lineOut, '\uFEFB') {
			t.Fatalf("T075: Lam-Alef across SGR failed to ligate: %q", lineOut)
		}
	case "T077":
		if !strings.Contains(lineOut, "\x1b]8;;https://go.dev\x07") {
			t.Fatalf("T077: OSC 8 BEL link broken: %q", lineOut)
		}
	case "T078":
		if !strings.Contains(lineOut, "\x1b]8;id=1;https://ex.com\x1b\\") {
			t.Fatalf("T078: OSC 8 ST link broken: %q", lineOut)
		}
	case "T079":
		if !strings.Contains(lineOut, "    ") && !strings.Contains(lineOut, "\x1b[4C") {
			t.Fatalf("T079: ConPTY CUF 4-cell gap lost: %q", lineOut)
		}
	case "T080":
		if !strings.HasSuffix(lineOut, "\x1b[K") {
			t.Fatalf("T080: EL \\x1b[K moved from tail: %q", lineOut)
		}
	case "T081", "T082", "T083":
		for _, ln := range strings.Split(mdOut, "\n") {
			if VisibleWidth(ln) > tc.Width {
				t.Fatalf("%s: wrapped line exceeded width %d (got %d): %q", tc.ID, tc.Width, VisibleWidth(ln), ln)
			}
		}
		if tc.ID == "T083" && !strings.Contains(mdOut, "https://pkg.go.dev/unicode") {
			t.Fatalf("T083: URL broken across wrap: %q", mdOut)
		}
	case "T085":
		if strings.Count(lineOut, "|") != 4 {
			t.Fatalf("T085: Markdown table pipes lost: %q", lineOut)
		}
	case "T089":
		if !strings.Contains(mdOut, `fmt.Println("hi")`) {
			t.Fatalf("T089: fenced code block altered: %q", mdOut)
		}
	case "T090":
		if !strings.Contains(mdOut, "v0.4") {
			t.Fatalf("T090: SemVer v0.4 broken: %q", mdOut)
		}
	case "T091", "T092":
		if strings.ContainsRune(streamOut, '\uFFFD') {
			t.Fatalf("%s: replacement char U+FFFD emitted on split UTF-8: %q", tc.ID, streamOut)
		}
	case "T093":
		if !strings.Contains(streamOut, "\x1b[38;2;255;0;0m") {
			t.Fatalf("T093: split TrueColor SGR corrupted: %q", streamOut)
		}
	case "T094":
		if !strings.Contains(streamOut, "\x1b]8;;https://a.b\x1b\\") {
			t.Fatalf("T094: split OSC 8 ST corrupted: %q", streamOut)
		}
	case "T095":
		if !strings.Contains(streamOut, "\r") || !strings.Contains(streamOut, "100%") {
			t.Fatalf("T095: CR progress segment broken: %q", streamOut)
		}
	case "T096":
		if !strings.Contains(streamOut, "\x1b[?1049hمرحبا\x1b[?1049l") {
			t.Fatalf("T096: alt-screen ?1049h content was not passed raw: %q", streamOut)
		}
	case "T097":
		if !strings.Contains(streamOut, "\x1b[?47h\x1b[1;1Hقائمة\x1b[?47l") {
			t.Fatalf("T097: alt-screen ?47h content was not passed raw: %q", streamOut)
		}
	case "T098":
		// Verify DSR \x1b[6n is emitted immediately on Write WITHOUT needing \n or Flush
		var dsrOut bytes.Buffer
		sf := NewStreamFilter(80, &dsrOut)
		if _, err := sf.Write([]byte("مرحبا\x1b[6n")); err != nil {
			t.Fatalf("T098: Write error: %v", err)
		}
		if !strings.Contains(dsrOut.String(), "\x1b[6n") {
			t.Fatalf("T098: DSR \\x1b[6n blocked waiting for newline: %q", dsrOut.String())
		}
	case "T099":
		if streamOut != tc.Input {
			t.Fatalf("T099: ?2026h + CUP frame should pass raw 1:1:\nwant=%q\ngot =%q", tc.Input, streamOut)
		}
	case "T100":
		once := TransformANSILine(tc.Input, 80)
		twice := TransformANSILine(once, 80)
		if once != twice {
			t.Fatalf("T100: double-pipe not idempotent:\nonce =%q\ntwice=%q", once, twice)
		}
	}
}
