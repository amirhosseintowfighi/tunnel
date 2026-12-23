// Package ui: small ANSI helpers for the setup wizard.
package ui

import (
	"bufio"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
)

var in = bufio.NewReader(os.Stdin)

var eofs int // reads after the end of the input

const (
	Reset = "\033[0m"
	Bold  = "\033[1m"
	Dim   = "\033[2m"
	Red   = "\033[31m"
	Green = "\033[32m"
	Yel   = "\033[33m"
	Cyan  = "\033[36m"
	Mag   = "\033[35m"
)

func Banner() {
	fmt.Print(Cyan + Bold + `
  _____         _   _                      
 |  ___|_ _ ___| |_| |    __ _ _ __   ___ 
 | |_ / _` + "`" + ` / __| __| |   / _` + "`" + ` | '_ \ / _ \
 |  _| (_| \__ \ |_| |__| (_| | | | |  __/
 |_|  \__,_|___/\__|_____\__,_|_| |_|\___|
` + Reset + Dim + "  multi-carrier tunnel manager with automatic failover\n" + Reset + "\n")
}

func Step(n, total int, title string) {
	fmt.Printf("\n%s%s[%d/%d]%s %s%s%s\n%s\n", Bold, Cyan, n, total, Reset, Bold, title, Reset, Dim+strings.Repeat("─", 58)+Reset)
}

func OK(f string, a ...any)   { fmt.Printf("  %s✔%s %s\n", Green, Reset, fmt.Sprintf(f, a...)) }
func Warn(f string, a ...any) { fmt.Printf("  %s!%s %s\n", Yel, Reset, fmt.Sprintf(f, a...)) }
func Fail(f string, a ...any) { fmt.Printf("  %s✘%s %s\n", Red, Reset, fmt.Sprintf(f, a...)) }
func Info(f string, a ...any) { fmt.Printf("  %s%s%s\n", Dim, fmt.Sprintf(f, a...), Reset) }

func readLine() string {
	s, err := in.ReadString('\n')
	if err != nil && s == "" {
		// the input ended: accept the defaults, but do not ask the same
		// question for ever
		if eofs++; eofs > 50 {
			fmt.Println()
			Fail("no more input")
			os.Exit(1)
		}
	}
	return strings.TrimSpace(s)
}

func Ask(prompt, def string) string {
	if def != "" {
		fmt.Printf("  %s?%s %s %s[%s]%s: ", Mag, Reset, prompt, Dim, def, Reset)
	} else {
		fmt.Printf("  %s?%s %s: ", Mag, Reset, prompt)
	}
	if s := readLine(); s != "" {
		return s
	}
	return def
}

func Confirm(prompt string, def bool) bool {
	d := "Y/n"
	if !def {
		d = "y/N"
	}
	for {
		fmt.Printf("  %s?%s %s %s[%s]%s: ", Mag, Reset, prompt, Dim, d, Reset)
		switch strings.ToLower(readLine()) {
		case "":
			return def
		case "y", "yes":
			return true
		case "n", "no":
			return false
		}
	}
}

func AskInt(prompt string, def, lo, hi int) int {
	for {
		v, err := strconv.Atoi(Ask(prompt, strconv.Itoa(def)))
		if err == nil && v >= lo && v <= hi {
			return v
		}
		Fail("enter a number between %d and %d", lo, hi)
	}
}

// Choose shows a numbered list and returns the selected index.
func Choose(prompt string, items []string, def int) int {
	for i, it := range items {
		fmt.Printf("    %s%d)%s %s\n", Bold, i+1, Reset, it)
	}
	return AskInt(prompt, def+1, 1, len(items)) - 1
}

// MultiChoose accepts "1,3,5" or "all"; defaults is the pre-selected set.
func MultiChoose(prompt string, items []string, defaults []int) []int {
	for i, it := range items {
		fmt.Printf("    %s%d)%s %s\n", Bold, i+1, Reset, it)
	}
	var d []string
	for _, x := range defaults {
		d = append(d, strconv.Itoa(x+1))
	}
	for {
		s := Ask(prompt+" (e.g. 1,2,4 or all)", strings.Join(d, ","))
		var out []int
		ok := true
		if s == "all" {
			for i := range items {
				out = append(out, i)
			}
			return out
		}
		for _, p := range strings.Split(s, ",") {
			n, err := strconv.Atoi(strings.TrimSpace(p))
			if err != nil || n < 1 || n > len(items) {
				ok = false
				break
			}
			if !slices.Contains(out, n-1) {
				out = append(out, n-1)
			}
		}
		if ok && len(out) > 0 {
			return out
		}
		Fail("invalid selection")
	}
}

func Table(rows [][]string) {
	w := make([]int, 0)
	for _, r := range rows {
		for i, c := range r {
			if i >= len(w) {
				w = append(w, 0)
			}
			if n := len([]rune(stripANSI(c))); n > w[i] {
				w[i] = n
			}
		}
	}
	for ri, r := range rows {
		fmt.Print("  ")
		for i, c := range r {
			pad := w[i] - len([]rune(stripANSI(c)))
			if ri == 0 {
				fmt.Printf("%s%s%s%s  ", Bold, c, Reset, strings.Repeat(" ", pad))
			} else {
				fmt.Printf("%s%s  ", c, strings.Repeat(" ", pad))
			}
		}
		fmt.Println()
	}
}

func stripANSI(s string) string {
	var b strings.Builder
	skip := false
	for _, r := range s {
		switch {
		case r == 0x1b:
			skip = true
		case skip && r == 'm':
			skip = false
		case !skip:
			b.WriteRune(r)
		}
	}
	return b.String()
}
