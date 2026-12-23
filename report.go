package main

import (
	"fmt"
	"math"
	"os"
	"os/exec"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

const barWidth = 20

type itemSum struct {
	name string
	sum  float64
	last Item // most recent log for this name
}

func (t *Training) Report() {
	clearScreen()

	fmt.Println(Blue + Bold + "\n  VK TRAINING\n" + Reset)
	if n := len(t.Training); n > 0 {
		d := t.Training[n-1].Date
		if !d.IsZero() {
			fmt.Printf("%s  Last log: %s (%s)%s\n",
				Gray, d.Local().Format("Mon 02 Jan 2006, 15:04"), daysAgo(d), Reset)
		}
	}
	fmt.Println()

	t.printSummary()

	fmt.Println(Blue + "\n  < log, undo >" + Reset)
}

// summarize expects items in the order they were logged.
func summarize(items []Item) []itemSum {
	totals := make(map[string]float64)
	latest := make(map[string]Item)
	for _, item := range items {
		totals[item.Name] += item.Value
		latest[item.Name] = item
	}

	pairs := make([]itemSum, 0, len(totals))
	for name, sum := range totals {
		if sum != 0 {
			pairs = append(pairs, itemSum{name, sum, latest[name]})
		}
	}

	sort.Slice(pairs, func(a, b int) bool {
		if pairs[a].sum != pairs[b].sum {
			return pairs[a].sum > pairs[b].sum
		}
		return pairs[a].name < pairs[b].name // stable order for ties
	})
	return pairs
}

func (t *Training) printSummary() {
	pairs := summarize(t.Training)
	if len(pairs) == 0 {
		fmt.Println(Gray + "  No training logged yet" + Reset)
		return
	}

	newest := t.Training[len(t.Training)-1].Name
	maxSum := pairs[0].sum // sorted descending, so first is the largest

	// Column widths, at least as wide as the headers
	nameW, totalW, lastW := len("EXERCISE"), len("TOTAL"), len("LAST")
	for _, p := range pairs {
		nameW = max(nameW, utf8.RuneCountInString(p.name))
		totalW = max(totalW, len(formatValue(p.sum)))
		lastW = max(lastW, len(formatDelta(p.last.Value)))
	}

	header := fmt.Sprintf("  %-*s  %*s  %-*s  %*s  %s",
		nameW, "EXERCISE", totalW, "TOTAL", barWidth, "", lastW, "LAST", "WHEN")
	fmt.Println(Gray + header)
	fmt.Println("  " + strings.Repeat("─", utf8.RuneCountInString(header)+8) + Reset)

	for _, p := range pairs {
		color := ""
		if p.name == newest {
			color = Bold + Yellow // highlight the most recent log
		}

		fmt.Printf("  %s%-*s%s  %*s  %s%-*s%s  %s%*s  %s%s\n",
			color, nameW, p.name, Reset,
			totalW, formatValue(p.sum),
			Cyan, barWidth, bar(p.sum, maxSum), Reset,
			color, lastW, formatDelta(p.last.Value), formatWhen(p.last.Date), Reset,
		)
	}
}

func bar(sum, maxSum float64) string {
	if sum <= 0 || maxSum <= 0 {
		return ""
	}
	n := int(math.Round(sum / maxSum * barWidth))
	return strings.Repeat("█", max(n, 1))
}

func formatValue(v float64) string {
	s := strconv.FormatFloat(v, 'f', 2, 64)
	s = strings.TrimRight(s, "0")
	return strings.TrimSuffix(s, ".")
}

// formatDelta adds a "+" to positive values.
func formatDelta(v float64) string {
	if v > 0 {
		return "+" + formatValue(v)
	}
	return formatValue(v)
}

// formatWhen returns "-" for old entries saved without a date.
func formatWhen(d time.Time) string {
	if d.IsZero() {
		return "-"
	}
	return fmt.Sprintf("%s (%s)", d.Local().Format("02 Jan 2006"), daysAgo(d))
}

// daysAgo counts calendar days, not 24-hour periods.
func daysAgo(d time.Time) string {
	day := func(t time.Time) time.Time {
		y, m, dd := t.Local().Date()
		return time.Date(y, m, dd, 0, 0, 0, 0, time.UTC)
	}
	switch n := int(day(time.Now()).Sub(day(d)).Hours() / 24); n {
	case 0:
		return "today"
	case 1:
		return "yesterday"
	default:
		return fmt.Sprintf("%d days ago", n)
	}
}

func clearScreen() {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "linux", "darwin":
		cmd = exec.Command("clear")
	case "windows":
		cmd = exec.Command("cmd", "/c", "cls")
	default:
		return
	}
	cmd.Stdout = os.Stdout
	cmd.Run()
}
