package main

import (
	"bufio"
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func capture(input string, ansi bool) string {
	previousIn, previousOut, previousColor := stdin, stdout, color
	previousRestore := restoreConsole
	defer func() {
		stdin, stdout, color = previousIn, previousOut, previousColor
		restoreConsole = previousRestore
	}()
	restoreConsole = nil
	color = ansi
	stdin = bufio.NewReader(strings.NewReader(input))
	var buf bytes.Buffer
	stdout = &buf
	run()
	return buf.String()
}

func TestContentMatchesCSharp(t *testing.T) {
	path := filepath.Join("..", "Program.cs")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read Program.cs: %v", err)
	}
	text := strings.ReplaceAll(string(data), "\r\n", "\n")
	titles := regexp.MustCompile(`\("([^"]+)", """`).FindAllStringSubmatch(text, -1)
	bodies := regexp.MustCompile(`(?s)"""\n(.*?)"""`).FindAllStringSubmatch(text, -1)
	if len(titles) != len(modules) || len(bodies) != len(modules) {
		t.Fatalf("Program.cs has %d titles and %d bodies, Go has %d modules", len(titles), len(bodies), len(modules))
	}
	for i := range modules {
		raw := bodies[i][1]
		if !strings.HasSuffix(raw, "\n    ") {
			t.Fatalf("module %d closing indent changed", i+1)
		}
		raw = strings.TrimSuffix(raw, "\n    ")
		var lines []string
		for _, line := range strings.Split(raw, "\n") {
			if line == "" {
				lines = append(lines, "")
				continue
			}
			if !strings.HasPrefix(line, "    ") {
				t.Fatalf("module %d indent changed: %q", i+1, line)
			}
			lines = append(lines, strings.TrimPrefix(line, "    "))
		}
		body := strings.Join(lines, "\n")
		if modules[i].Title != titles[i][1] || modules[i].Body != body {
			t.Fatalf("module %d does not match Program.cs", i+1)
		}
	}
}

func TestNavigationProgressAndEggs(t *testing.T) {
	script := strings.Join([]string{
		"",     // opening pause
		"nope", // rejected selection redraws the menu
		"1",    // George
		"n",    // paternal
		"m",    // menu, two visited
		"",     // empty selection is not an exit
		"george",
		"",
		"OSCAR",
		"",
		"Modicum",
		"",
		"14",
		"laugh react",
		"n", // last module returns to the menu
		"00",
	}, "\n") + "\n"

	out := capture(script, false)

	requireOrder(t, out,
		"GLIMPSE // HUMAN INTERACTION ENGINE v0.2.0-beta",
		"Developed for Melody Rowell",
		"[OK] Sarcasm module loaded",
		"[!!] Cunning allegation received",
		"Expected deliverable: cat picture.",
		"Actual deliverable: twelve-slide exploration of the human condition.",
		"This application is offline. No input is saved or transmitted.",
		"Press Enter to continue.",
		"Select a module",
		"   01. George Appreciation Module",
		"   14. Submit Feedback",
		" 00. Exit",
		"Progress: 0/14",
		"Selection: ",
		"Progress: 0/14",
		"MODULE 01: George Appreciation Module",
		"George looks like a delightful little psychopath.",
		"Additional photographic submissions are encouraged.",
		"[N] Next   [M] Menu   [Q] Exit",
		"MODULE 02: Paternal Happiness Observations",
		"Select a module",
		" ✓ 01. George Appreciation Module",
		" ✓ 02. Paternal Happiness Observations",
		"   03. Hostile Vegetation",
		"Progress: 2/14",
		"Progress: 2/14",
		"Undocumented feature",
		"George has administrative privileges.",
		"Best case status acknowledged.",
		"Current level of interest: greater than a modicum.",
		"MODULE 14: Submit Feedback",
		"Please rate your experience:",
		"  1. Surprisingly tolerable",
		"  4. Laugh react",
		"Feedback is entirely local. Nothing is transmitted or saved.",
		"Feedback acknowledged. No records retained.",
		" ✓ 14. Submit Feedback",
		"Progress: 3/14",
		"End of Glimpse",
		"Thank you for participating.",
		"Future interactions are welcome but not required.",
		"No compelling pretext necessary.",
		"Application closed. Curiosity remains active.",
	)

	if strings.Contains(out, "laugh react") {
		t.Fatal("rating was written back to the output")
	}
	if strings.Contains(strings.ToLower(out), "unrecognized") || strings.Contains(strings.ToLower(out), "invalid") {
		t.Fatal("invalid selection produced an error the console app does not show")
	}
	if strings.Contains(out, "\x1b") {
		t.Fatal("plain mode emitted ANSI")
	}
	if !strings.Contains(out, strings.Repeat("─", 60)) {
		t.Fatal("header rule is not 60 characters")
	}
}

func TestExitQuitAndColor(t *testing.T) {
	exitOut := capture("\nEXIT\n", false)
	if !strings.Contains(exitOut, "Selection: GLIMPSE // HUMAN INTERACTION ENGINE v0.2.0-beta") {
		t.Fatal("exit prompt did not match the console's unterminated Selection line")
	}
	if strings.Contains(exitOut, "MODULE ") {
		t.Fatal("EXIT opened a module")
	}

	quitOut := capture("\n1\nq\n", false)
	if !strings.Contains(quitOut, "delightful little psychopath") || !strings.Contains(quitOut, "Application closed.") {
		t.Fatal("Q did not leave the module for the closing screen")
	}

	eofOut := capture("", false)
	if !strings.Contains(eofOut, "Press Enter to continue.") || !strings.Contains(eofOut, "Application closed.") {
		t.Fatal("EOF did not reach the closing screen")
	}

	colored := capture("\n00\n", true)
	if !strings.Contains(colored, "\x1b[36m") || !strings.Contains(colored, "\x1b[0m") || !strings.Contains(colored, "\x1b[2J\x1b[H") {
		t.Fatal("terminal mode did not emit cyan and clear")
	}
}

func TestEveryModuleIsReachable(t *testing.T) {
	lines := []string{""}
	lines = append(lines, "1")
	for i := 1; i < len(modules); i++ {
		lines = append(lines, "n")
	}
	lines = append(lines, "q")
	out := capture(strings.Join(lines, "\n")+"\n", false)
	for i, item := range modules {
		needle := fmt.Sprintf("MODULE %02d: %s", i+1, item.Title)
		if !strings.Contains(out, needle) || !strings.Contains(out, item.Body) {
			t.Fatalf("missing module %d", i+1)
		}
	}
}

func requireOrder(t *testing.T, text string, parts ...string) {
	t.Helper()
	pos := 0
	for _, part := range parts {
		at := strings.Index(text[pos:], part)
		if at < 0 {
			t.Fatalf("missing %q", part)
		}
		pos += at + len(part)
	}
}
