package helper

import (
	"fmt"
	"time"
)

func Percent(n1, n2 int) int {
	if n2 == 0 || n2 < n1 {
		return 0
	}
	return (n1 * 100) / n2
}

func FmtDuration(d time.Duration) string {

	d = d.Round(time.Second)
	h := d / time.Hour
	d -= h * time.Hour
	m := d / time.Minute
	d -= m * time.Minute

	return fmt.Sprintf("%02dh:%02dm", h, m)
}
