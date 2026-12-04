package dateutil

import "time"

const DateLayout = "2006-01-02"

// Today 返回本地日期（Asia/Shanghai）。
func Today() string { return time.Now().Format(DateLayout) }

func Format(t time.Time) string { return t.Format(DateLayout) }

func Parse(s string) time.Time {
	t, err := time.ParseInLocation(DateLayout, s, time.Local)
	if err != nil {
		return time.Time{}
	}
	return t
}

func AddDays(s string, n int) string {
	return Parse(s).AddDate(0, 0, n).Format(DateLayout)
}

// DaysDiff 返回 to 相对 from 的天数差，to 早于 from 时为负数。
func DaysDiff(from, to string) int {
	return int(Parse(to).Sub(Parse(from)).Hours() / 24)
}

// Weekday 返回 1(周一)~7(周日)。
func Weekday(s string) int {
	wd := int(Parse(s).Weekday())
	if wd == 0 {
		return 7
	}
	return wd
}

// WeekStart 返回所在周的周一。
func WeekStart(s string) string {
	t := Parse(s)
	offset := int(t.Weekday())
	if offset == 0 {
		offset = 7
	}
	return t.AddDate(0, 0, -(offset - 1)).Format(DateLayout)
}

func DaysBetween(start, end string) []string {
	var out []string
	cur := Parse(start)
	last := Parse(end)
	for !cur.After(last) {
		out = append(out, cur.Format(DateLayout))
		cur = cur.AddDate(0, 0, 1)
	}
	return out
}

func Min(a, b string) string {
	if a == "" {
		return b
	}
	if b == "" {
		return a
	}
	if a < b {
		return a
	}
	return b
}

func Max(a, b string) string {
	if a == "" {
		return b
	}
	if b == "" {
		return a
	}
	if a > b {
		return a
	}
	return b
}

func MonthStart(s string) string {
	t := Parse(s)
	return time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, time.Local).Format(DateLayout)
}

func MonthEnd(s string) string {
	t := Parse(s)
	return time.Date(t.Year(), t.Month()+1, 0, 0, 0, 0, 0, time.Local).Format(DateLayout)
}

func Now() time.Time { return time.Now() }
