package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

var (
	stdin          *bufio.Reader
	stdout         io.Writer = os.Stdout
	color          bool
	restoreConsole func()
)

func main() {
	color = prepareConsole()
	if restoreConsole != nil {
		defer restoreConsole()
	}
	stdin = bufio.NewReader(os.Stdin)
	run()
}

func run() {
	header("Developed for Melody Rowell")
	fmt.Fprintln(stdout, "[OK] Sarcasm module loaded\n[OK] Intellectual curiosity enabled\n[OK] Alcohol not required\n[!!] Cunning allegation received\n\nExpected deliverable: cat picture.\nActual deliverable: twelve-slide exploration of the human condition.\nParticipant satisfaction is exceptionally high.\n\nThis application is offline. No input is saved or transmitted.")
	pause()

	visited := make([]bool, len(modules))
	hasNext := false
	next := 0

	for {
		if !hasNext {
			header("Select a module")
			seen := 0
			for i, item := range modules {
				mark := " "
				if visited[i] {
					mark = "✓"
					seen++
				}
				fmt.Fprintf(stdout, " %s %02d. %s\n", mark, i+1, item.Title)
			}
			fmt.Fprintf(stdout, "\n 00. Exit\n\nProgress: %d/%d\n\n", seen, len(modules))
			fmt.Fprint(stdout, "Selection: ")
			line, ok := readLine()
			if !ok {
				break
			}
			input := strings.ToUpper(strings.TrimSpace(line))
			if input == "0" || input == "00" || input == "EXIT" {
				break
			}
			if message, found := easterEgg(input); found {
				header("Undocumented feature")
				fmt.Fprintln(stdout, message)
				pause()
				continue
			}
			number, parsed := parseInt(input)
			if !parsed || number < 1 || number > len(modules) {
				continue
			}
			next = number - 1
			hasNext = true
		}

		index := next
		visited[index] = true
		header(fmt.Sprintf("MODULE %02d: %s", index+1, modules[index].Title))
		fmt.Fprintln(stdout, modules[index].Body)
		if modules[index].Title == "Submit Feedback" {
			fmt.Fprint(stdout, "Rating (optional): ")
			readLine()
			fmt.Fprintln(stdout, "Feedback acknowledged. No records retained.")
		}
		fmt.Fprintln(stdout, "\n[N] Next   [M] Menu   [Q] Exit")
		actionLine, ok := readLine()
		if !ok {
			break
		}
		action := strings.ToUpper(strings.TrimSpace(actionLine))
		if action == "Q" {
			break
		}
		if action == "N" && index+1 < len(modules) {
			next = index + 1
			hasNext = true
		} else {
			hasNext = false
		}
	}

	header("End of Glimpse")
	fmt.Fprintln(stdout, "Thank you for participating.\nFuture interactions are welcome but not required.\nNo compelling pretext necessary.\n\nApplication closed. Curiosity remains active.")
}

func header(title string) {
	if color {
		// Clear, then cyan, matching the console header. Reset before the blank line.
		fmt.Fprint(stdout, "\x1b[2J\x1b[H\x1b[36m")
	}
	fmt.Fprintln(stdout, "GLIMPSE // HUMAN INTERACTION ENGINE v0.2.0-beta")
	fmt.Fprintln(stdout, strings.Repeat("─", 60))
	fmt.Fprintln(stdout, title)
	if color {
		fmt.Fprint(stdout, "\x1b[0m")
	}
	fmt.Fprintln(stdout)
}

func pause() {
	fmt.Fprintln(stdout, "\nPress Enter to continue.")
	readLine()
}

// readLine matches Console.ReadLine: a line without a newline at EOF is still returned.
func readLine() (string, bool) {
	line, err := stdin.ReadString('\n')
	if len(line) == 0 && err != nil {
		return "", false
	}
	return strings.TrimRight(line, "\r\n"), true
}

func easterEgg(input string) (string, bool) {
	switch input {
	case "GEORGE":
		return "George has administrative privileges.", true
	case "OSCAR":
		return "Best case status acknowledged.", true
	case "MODICUM":
		return "Current level of interest: greater than a modicum.", true
	default:
		return "", false
	}
}

// parseInt accepts the same integers as int.TryParse, including a leading sign.
func parseInt(s string) (int, bool) {
	if strings.HasPrefix(s, "+") {
		s = s[1:]
	}
	n, err := strconv.ParseInt(s, 10, 32)
	if err != nil {
		return 0, false
	}
	return int(n), true
}
