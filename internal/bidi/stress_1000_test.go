package bidi

import (
	"bytes"
	"fmt"
	"math/rand"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/Mido191020/bayan/internal/sanitize"
)

func TestStress1000TerminalPowerShellCases(t *testing.T) {
	rng := rand.New(rand.NewSource(20261213))

	arabicPhrases := []string{
		"مرحبا بالعالم",
		"لا لأ لإ لآ فَلَا تَقْلَقْ",
		"السَّلَامُ عَلَيْكُمْ وَرَحْمَةُ اللَّهِ",
		"تم تحديث الملف بنجاح",
		"تحذير: فشل الاتصال بالخادم",
		"نتيجة الفحص مكتملة",
		"مُحَمَّدٌ وَآدَمُ فِي الدَّارِ",
	}
	persianPhrases := []string{
		"من می‌خواهم برنامه‌نویسی با پایتون انجام دهم",
		"پژوهشگر چابک کیک فارسی کتاب‌ها",
		"نمی‌توانستم خانه‌ام را پیدا کنم",
	}
	urduPhrases := []string{
		"ٹماٹر ڈبہ سڑک میں ہوں",
		"یہ کتابیں ہیں کہاں گھر",
	}
	hebrewPhrases := []string{
		"שלום עולם",
		"הקובץ נשמר בהצלחה",
		"מלך ארץ יוסף",
	}
	psCmdlets := []string{
		"Get-ChildItem | Where-Object { $_.Length -gt 1024 }",
		"Get-Process | Sort-Object CPU -Descending",
		"Select-String -Pattern 'ERROR' -Path logs",
		"Invoke-WebRequest -Uri https://example.com/api",
	}
	winPaths := []string{
		`C:\Users\dev\Projects\bayan\main.go`,
		`D:\workspace\app-v2\config.json`,
		`C:\Program Files\PowerShell\7\pwsh.exe`,
	}
	uncPaths := []string{
		`\\server\share\logs\2026-12-13.log`,
		`\\nas01\backups\db\dump.sql`,
	}
	isoDates := []string{
		"2026-12-13",
		"2026-01-05T14:30:00Z",
	}
	urls := []string{
		"https://github.com/Mido191020/bayan",
		"https://ex.com/a?x=1&y=2",
	}
	cliFlags := []string{
		"--bidi-mode=auto",
		"--width=80",
		"--no-color",
		"--accessible",
	}
	sqlClauses := []string{
		"SELECT COUNT(*) FROM users;",
		"SELECT id, name FROM orders WHERE total > 100;",
	}
	jsonPayloads := []string{
		`{"ok":true,"count":42}`,
		`{"status":"ready","port":8080}`,
	}
	brackets := []string{
		"(status: [200])",
		"Map<String, Int>",
		"{key: \"val\"}",
		"(أول [ثاني {3}])",
	}
	sgrPrefixes := []string{
		"",
		"\x1b[31m",
		"\x1b[38;5;208m",
		"\x1b[38;2;0;255;128m",
		"\x1b[1;36m",
	}

	pick := func(pool []string) string {
		return pool[rng.Intn(len(pool))]
	}

	const totalCases = 1000
	for i := 0; i < totalCases; i++ {
		caseID := fmt.Sprintf("S%04d", i+1)
		width := []int{40, 60, 80, 100, 120}[rng.Intn(5)]
		mode := i % 10

		var payload string
		var requiredTokens []string
		isAltScreen := false
		isSyncRedraw := false
		isDSR := false
		isTable := false
		isStructured := false

		switch mode {
		case 0, 1: // Mixed Arabic/Persian/Urdu + Windows/UNC paths + ISO dates + flags
			rtl := pick(arabicPhrases)
			if rng.Intn(3) == 0 {
				rtl = pick(persianPhrases)
			} else if rng.Intn(4) == 0 {
				rtl = pick(urduPhrases)
			}
			wp := pick(winPaths)
			dt := pick(isoDates)
			fl := pick(cliFlags)
			sgr := pick(sgrPrefixes)
			sgrEnd := ""
			if sgr != "" {
				sgrEnd = "\x1b[0m"
			}
			payload = fmt.Sprintf("%s%s%s %s %s %s", sgr, rtl, sgrEnd, wp, dt, fl)
			requiredTokens = []string{wp, dt, fl}

		case 2: // PowerShell cmdlet + Arabic + URL + SQL/JSON
			rtl := pick(arabicPhrases)
			cmd := pick(psCmdlets)
			u := pick(urls)
			sq := pick(sqlClauses)
			payload = fmt.Sprintf("%s: %s | %s | %s", rtl, cmd, u, sq)
			requiredTokens = []string{u, sq}

		case 3: // Hebrew + numbers + UNC path + brackets
			heb := pick(hebrewPhrases)
			unc := pick(uncPaths)
			br := pick(brackets)
			payload = fmt.Sprintf("%s %s %s 75%% -42.5", heb, unc, br)
			requiredTokens = []string{unc, "75%", "-42.5"}

		case 4: // OSC 8 BEL / ST + ANSI TrueColor + Arabic
			rtl := pick(arabicPhrases)
			u := pick(urls)
			js := pick(jsonPayloads)
			if rng.Intn(2) == 0 {
				payload = fmt.Sprintf("\x1b]8;;%s\x07%s\x1b]8;;\x07 %s", u, rtl, js)
			} else {
				payload = fmt.Sprintf("\x1b]8;id=%d;%s\x1b\\%s\x1b]8;;\x1b\\ %s", i, u, rtl, js)
			}
			requiredTokens = []string{u, js}

		case 5: // Markdown table (vertical border equality check)
			isTable = true
			c1 := pick(arabicPhrases)
			c2 := pick(cliFlags)
			c3 := pick(isoDates)
			payload = fmt.Sprintf("| العمود | الحالة | التاريخ |\n| :--- | :--- | :--- |\n| %s | %s | %s |", c1, c2, c3)
			requiredTokens = []string{c2, c3}

		case 6: // git diff + tree views + progress bars
			isStructured = true
			rtl1 := pick(arabicPhrases)
			rtl2 := pick(arabicPhrases)
			wp := pick(winPaths)
			switch rng.Intn(3) {
			case 0:
				payload = fmt.Sprintf("diff --git a/main.go b/main.go\n@@ -1,2 +1,2 @@\n-%s\n+%s %s", rtl1, rtl2, wp)
			case 1:
				payload = fmt.Sprintf("├── %s (%s)\n└── %s (%s)", wp, rtl1, pick(cliFlags), rtl2)
			default:
				payload = fmt.Sprintf("%s: ███░░░ 45%% [=====>    ]", rtl1)
			}

		case 7: // Alt-screen ?1049h..?1049l exact byte conservation
			isAltScreen = true
			inner := fmt.Sprintf("\x1b[1;1H%s %s %s", pick(arabicPhrases), pick(winPaths), pick(psCmdlets))
			payload = "\x1b[?1049h" + inner + "\x1b[?1049l" + pick(arabicPhrases) + "\n"

		case 8: // Inline-redraw ?2026h + CUU/ED exact byte conservation
			isSyncRedraw = true
			payload = fmt.Sprintf("\x1b[?2026h\x1b[2A\x1b[J%s %s\x1b[?2026l", pick(arabicPhrases), pick(persianPhrases))

		case 9: // DSR \x1b[6n non-blocking + bare \r spinner
			if rng.Intn(2) == 0 {
				isDSR = true
				payload = pick(arabicPhrases) + "\x1b[6n" + pick(arabicPhrases) + "\n"
			} else {
				payload = fmt.Sprintf("%s 20%%\r%s 100%%\n", pick(arabicPhrases), pick(arabicPhrases))
			}
		}

		// Invariant 1 & 2: RenderTerminalMarkdown (no panic, valid UTF-8)
		if !isAltScreen && !isSyncRedraw && !isDSR {
			mdOut := RenderTerminalMarkdown(payload, Options{Width: width, RightAlign: false})
			if !utf8.ValidString(mdOut) {
				t.Fatalf("%s (mode=%d): RenderTerminalMarkdown invalid UTF-8: %q", caseID, mode, mdOut)
			}

			// Invariant 6: Technical token preservation in RenderTerminalMarkdown
			// Use width=120 for token check if wrapping at narrow width could split a long token
			mdWide := mdOut
			if width < 100 {
				mdWide = RenderTerminalMarkdown(payload, Options{Width: 120, RightAlign: false})
			}
			for _, tok := range requiredTokens {
				if !strings.Contains(mdWide, tok) {
					t.Fatalf("%s (mode=%d): token %q lost in RenderTerminalMarkdown:\nin =%q\nout=%q", caseID, mode, tok, payload, mdWide)
				}
			}

			// Invariant 7: Zero Presentation Forms after sanitize.ForClipboard
			clip := sanitize.ForClipboard(mdOut, true)
			if r, bad := hasPresentationForm(clip); bad {
				t.Fatalf("%s (mode=%d): sanitize.ForClipboard leaked %U in %q", caseID, mode, r, clip)
			}

			// Invariant 8: Table vertical-border width equality across rows
			if isTable {
				rows := strings.Split(strings.TrimSpace(mdOut), "\n")
				if len(rows) < 3 {
					t.Fatalf("%s: expected >=3 table rows, got %d (%q)", caseID, len(rows), mdOut)
				}
				w0 := VisibleWidth(rows[0])
				for rIdx, row := range rows[1:] {
					if VisibleWidth(row) != w0 {
						t.Fatalf("%s: table row %d width=%d != row0 width=%d:\n%s", caseID, rIdx+1, VisibleWidth(row), w0, mdOut)
					}
				}
			}
		}

		// Invariant 4: StreamFilter chunk-size invariance (single write vs random 1..17-byte splits)
		rawBytes := []byte(payload)
		if !strings.HasSuffix(payload, "\n") && !isAltScreen && !isSyncRedraw && !isDSR {
			rawBytes = append(rawBytes, '\n')
		}
		singleOut := streamFilterRun(t, width, [][]byte{rawBytes})
		if !utf8.ValidString(singleOut) {
			t.Fatalf("%s (mode=%d): StreamFilter singleOut invalid UTF-8", caseID, mode)
		}

		var randChunks [][]byte
		for pos := 0; pos < len(rawBytes); {
			sz := 1 + rng.Intn(17)
			if pos+sz > len(rawBytes) {
				sz = len(rawBytes) - pos
			}
			randChunks = append(randChunks, rawBytes[pos:pos+sz])
			pos += sz
		}
		chunkedOut := streamFilterRun(t, width, randChunks)
		if singleOut != chunkedOut {
			t.Fatalf("%s (mode=%d): random 1..17-byte chunking diverged:\nsingle =%q\nchunked=%q", caseID, mode, singleOut, chunkedOut)
		}

		// Invariant 3: Exact byte-for-byte conservation in ?1049h..?1049l and ?2026h+CUU/ED
		if isAltScreen {
			start := strings.Index(payload, "\x1b[?1049h")
			end := strings.Index(payload, "\x1b[?1049l") + len("\x1b[?1049l")
			wantAlt := payload[start:end]
			if !strings.Contains(singleOut, wantAlt) {
				t.Fatalf("%s: alt-screen bytes altered:\nwant=%q\ngot =%q", caseID, wantAlt, singleOut)
			}
		}
		if isSyncRedraw {
			if singleOut != payload {
				t.Fatalf("%s: ?2026h+CUU/ED frame not conserved 1:1:\nwant=%q\ngot =%q", caseID, payload, singleOut)
			}
		}

		// Invariant 9: Non-blocking DSR \x1b[6n immediate emission
		if isDSR {
			var dsrBuf bytes.Buffer
			sf := NewStreamFilter(width, &dsrBuf)
			before := strings.SplitN(payload, "\x1b[6n", 2)[0] + "\x1b[6n"
			if _, err := sf.Write([]byte(before)); err != nil {
				t.Fatalf("%s: DSR Write error: %v", caseID, err)
			}
			if !strings.Contains(dsrBuf.String(), "\x1b[6n") {
				t.Fatalf("%s: DSR \\x1b[6n did not flush immediately: %q", caseID, dsrBuf.String())
			}
		}

		// Invariant 5: Idempotence for Arabic/Persian/mixed lines
		if !isAltScreen && !isSyncRedraw && !isDSR && !isTable && !isStructured && ContainsArabic(payload) && !strings.Contains(payload, "\r") {
			singleLine := strings.TrimSuffix(payload, "\n")
			once := TransformANSILine(singleLine, width)
			twice := TransformANSILine(once, width)
			if twice != once {
				t.Fatalf("%s (mode=%d): TransformANSILine not idempotent:\nonce =%q\ntwice=%q", caseID, mode, once, twice)
			}
		}
	}
	t.Logf("Successfully verified all %d deterministic stress cases!", totalCases)
}
