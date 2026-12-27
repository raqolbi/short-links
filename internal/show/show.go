// Package show prints results as a table in the terminal, with the numbers on the right.
package show

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

// Table prints a line with names and then one line per row.
func Table(names []string, rows [][]any) {
	text := [][]string{names}
	right := make([]bool, len(names))
	for _, row := range rows {
		line := make([]string, len(row))
		for i, cell := range row {
			line[i] = Text(cell)
			if _, ok := cell.(string); !ok {
				right[i] = true
			}
		}
		text = append(text, line)
	}

	widths := make([]int, len(names))
	for _, line := range text {
		for i, cell := range line {
			widths[i] = max(widths[i], len([]rune(cell)))
		}
	}
	for _, line := range text {
		var out strings.Builder
		for i, cell := range line {
			space := strings.Repeat(" ", widths[i]-len([]rune(cell)))
			if right[i] {
				cell = space + cell
			} else {
				cell += space
			}
			out.WriteString(cell + "   ")
		}
		fmt.Println(strings.TrimRight(out.String(), " "))
	}
}

// Text writes a number the way you would write it yourself: 1,234,567 and 1.23, 45.6 ms and 789 µs.
func Text(value any) string {
	switch v := value.(type) {
	case string:
		return v
	case int:
		return thousands(strconv.Itoa(v))
	case int64:
		return thousands(strconv.FormatInt(v, 10))
	case float64:
		return digits(v)
	case time.Duration:
		switch {
		case v < time.Microsecond:
			return fmt.Sprintf("%d ns", v.Nanoseconds())
		case v < time.Millisecond:
			return digits(float64(v)/1e3) + " µs"
		case v < time.Second:
			return digits(float64(v)/1e6) + " ms"
		default:
			return digits(v.Seconds()) + " s"
		}
	default:
		return fmt.Sprint(v)
	}
}

func digits(v float64) string {
	switch {
	case v >= 100:
		return thousands(strconv.FormatFloat(v, 'f', 0, 64))
	case v >= 10:
		return strconv.FormatFloat(v, 'f', 1, 64)
	default:
		return strconv.FormatFloat(v, 'f', 2, 64)
	}
}

func thousands(s string) string {
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + "," + s[i:]
	}
	return s
}
