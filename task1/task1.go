// task1 samarin maxim
package main

import (
	"errors"
	"fmt"
	"math"
)

const (
	_        = iota
	KB int64 = 1 << (10 * iota)
	MB
	GB
	TB
)

const (
	SecondsPerMinute = 60
	SecondsPerHour   = 60 * SecondsPerMinute
)

func HumanSize(bytes int64) string {
	switch {
	case bytes < 0:
		return "invalid"
	case bytes >= TB:
		return fmt.Sprintf("%.2f TB", float64(bytes)/float64(TB))
	case bytes >= GB:
		return fmt.Sprintf("%.2f GB", float64(bytes)/float64(GB))
	case bytes >= MB:
		return fmt.Sprintf("%.2f MB", float64(bytes)/float64(MB))
	case bytes >= KB:
		return fmt.Sprintf("%.2f KB", float64(bytes)/float64(KB))
	default:
		return fmt.Sprintf("%d B", bytes)
	}
}

func FormatDuration(seconds int) string {
	if seconds < 0 {
		return "invalid"
	}
	h := seconds / SecondsPerHour
	m := seconds % SecondsPerHour / SecondsPerMinute
	s := seconds % SecondsPerMinute
	switch {
	case h > 0:
		return fmt.Sprintf("%dh %02dm %02ds", h, m, s)
	case m > 0:
		return fmt.Sprintf("%dm %02ds", m, s)
	default:
		return fmt.Sprintf("%ds", s)
	}
}

func ReadingTime(pages int, pagesPerHour float64) (string, error) {
	if pages < 0 {
		return "", errors.New("pages must not be negative")
	}
	if pagesPerHour <= 0 {
		return "", errors.New("pages per hour must be positive")
	}
	hours := float64(pages) / pagesPerHour
	seconds := int(math.Round(hours * float64(SecondsPerHour)))
	return FormatDuration(seconds), nil
}

func main() {
	fmt.Printf("%s | %s | %s | %s\n", HumanSize(0), HumanSize(512), HumanSize(1536), HumanSize(5*MB))
	fmt.Printf("%s | %s | %s\n", HumanSize(3*GB), HumanSize(TB), HumanSize(-1))
	fmt.Printf("%s | %s | %s | %s\n", FormatDuration(2*SecondsPerHour+5*SecondsPerMinute+9), FormatDuration(5*SecondsPerMinute+9), FormatDuration(9), FormatDuration(-1))

	books := []struct {
		pages int
		speed float64
	}{
		{352, 40},
		{120, 45},
		{100, 0},
	}
	for _, b := range books {
		t, err := ReadingTime(b.pages, b.speed)
		if err != nil {
			fmt.Println("error:", err)
			continue
		}
		fmt.Printf("%d pages at %.0f pages/hour: %s\n", b.pages, b.speed, t)
	}
}
