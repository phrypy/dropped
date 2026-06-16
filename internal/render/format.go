package render

import (
	"fmt"
	"strconv"

	"github.com/phrypy/dropped/internal/limits"
)

// amount formats a total in its unit, e.g. "41.0 KiB" for bytes or "12,345 chars".
func amount(v int64, unit limits.Unit) string {
	if unit == limits.Chars {
		return comma(v) + " chars"
	}
	return humanBytes(v)
}

// amountPlain returns just the numeric value with thousands separators.
func amountPlain(v int64, _ limits.Unit) string {
	return comma(v)
}

// sizeOf formats a section's byte span. Section spans are always byte ranges,
// so they are reported in bytes regardless of the limit's unit.
func sizeOf(part int, _ limits.Unit, _ int) string {
	return humanBytes(int64(part))
}

func humanBytes(n int64) string {
	const unit = 1024
	if n < unit {
		return fmt.Sprintf("%d B", n)
	}
	div, exp := int64(unit), 0
	for x := n / unit; x >= unit; x /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %ciB", float64(n)/float64(div), "KMGT"[exp])
}

func comma(n int64) string {
	s := strconv.FormatInt(n, 10)
	neg := false
	if len(s) > 0 && s[0] == '-' {
		neg, s = true, s[1:]
	}
	var out []byte
	for i, c := range []byte(s) {
		if i > 0 && (len(s)-i)%3 == 0 {
			out = append(out, ',')
		}
		out = append(out, c)
	}
	if neg {
		return "-" + string(out)
	}
	return string(out)
}
