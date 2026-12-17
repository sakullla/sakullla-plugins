package dockerapp

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
)

const (
	MaxCronExpressionLength = 128
	MaxCronEveryHours       = 168
	MaxCronEveryMinutes     = 1440
)

var (
	// ErrInvalidCron reports an unsupported or malformed cron expression.
	ErrInvalidCron = errors.New("cron expression is invalid")
	// ErrInvalidMaintenanceWindow reports an invalid HH:MM maintenance window.
	ErrInvalidMaintenanceWindow = errors.New("maintenance window is invalid")
)

var cronMonthNames = map[string]int{
	"JAN": 1, "FEB": 2, "MAR": 3, "APR": 4,
	"MAY": 5, "JUN": 6, "JUL": 7, "AUG": 8,
	"SEP": 9, "OCT": 10, "NOV": 11, "DEC": 12,
}

var cronDOWNames = map[string]int{
	"SUN": 0, "MON": 1, "TUE": 2, "WED": 3,
	"THU": 4, "FRI": 5, "SAT": 6,
}

// CronSchedule represents a parsed 5-field cron schedule or @preset/@every interval.
type CronSchedule struct {
	expr        string
	interval    time.Duration
	minute      uint64
	hour        uint64
	dom         uint64
	month       uint64
	dow         uint64
	domWildcard bool
	dowWildcard bool
}

// String returns the normalized cron expression.
func (s CronSchedule) String() string {
	return s.expr
}

// IsZero reports whether the schedule is uninitialized.
func (s CronSchedule) IsZero() bool {
	return s.expr == ""
}

// Interval returns the fixed duration for @every schedules, or 0 for calendar crons.
func (s CronSchedule) Interval() time.Duration {
	return s.interval
}

// ValidCronExpression validates a standard 5-field cron expression or supported preset.
func ValidCronExpression(expr string) error {
	_, err := ParseCron(expr)
	return err
}

// ParseCron parses a standard 5-field cron expression (<min> <hour> <dom> <month> <dow>)
// or preset (@hourly, @daily, @midnight, @weekly, @monthly, @every <N>h, @every <N>m).
func ParseCron(raw string) (CronSchedule, error) {
	if strings.ContainsAny(raw, "\x00\r\n") {
		return CronSchedule{}, ErrInvalidCron
	}
	trimmed := strings.TrimSpace(raw)
	if !boundedText(trimmed, MaxCronExpressionLength) {
		return CronSchedule{}, ErrInvalidCron
	}
	if strings.HasPrefix(trimmed, "@") {
		return parseCronPreset(trimmed)
	}
	fields := strings.Fields(trimmed)
	if len(fields) != 5 {
		return CronSchedule{}, ErrInvalidCron
	}
	minuteMask, _, err := parseCronField(fields[0], 0, 59, nil, false)
	if err != nil {
		return CronSchedule{}, ErrInvalidCron
	}
	hourMask, _, err := parseCronField(fields[1], 0, 23, nil, false)
	if err != nil {
		return CronSchedule{}, ErrInvalidCron
	}
	domMask, domWildcard, err := parseCronField(fields[2], 1, 31, nil, false)
	if err != nil {
		return CronSchedule{}, ErrInvalidCron
	}
	monthMask, _, err := parseCronField(fields[3], 1, 12, cronMonthNames, false)
	if err != nil {
		return CronSchedule{}, ErrInvalidCron
	}
	dowMask, dowWildcard, err := parseCronField(fields[4], 0, 7, cronDOWNames, true)
	if err != nil {
		return CronSchedule{}, ErrInvalidCron
	}
	return CronSchedule{
		expr:        strings.Join(fields, " "),
		minute:      minuteMask,
		hour:        hourMask,
		dom:         domMask,
		month:       monthMask,
		dow:         dowMask,
		domWildcard: domWildcard,
		dowWildcard: dowWildcard,
	}, nil
}

func parseCronPreset(trimmed string) (CronSchedule, error) {
	fields := strings.Fields(trimmed)
	if len(fields) == 0 {
		return CronSchedule{}, ErrInvalidCron
	}
	preset := strings.ToLower(fields[0])
	switch preset {
	case "@hourly":
		if len(fields) != 1 {
			return CronSchedule{}, ErrInvalidCron
		}
		sched, err := ParseCron("0 * * * *")
		sched.expr = "@hourly"
		return sched, err
	case "@daily", "@midnight":
		if len(fields) != 1 {
			return CronSchedule{}, ErrInvalidCron
		}
		sched, err := ParseCron("0 0 * * *")
		sched.expr = preset
		return sched, err
	case "@weekly":
		if len(fields) != 1 {
			return CronSchedule{}, ErrInvalidCron
		}
		sched, err := ParseCron("0 0 * * 0")
		sched.expr = "@weekly"
		return sched, err
	case "@monthly":
		if len(fields) != 1 {
			return CronSchedule{}, ErrInvalidCron
		}
		sched, err := ParseCron("0 0 1 * *")
		sched.expr = "@monthly"
		return sched, err
	case "@every":
		if len(fields) != 2 {
			return CronSchedule{}, ErrInvalidCron
		}
		arg := strings.ToLower(fields[1])
		if len(arg) < 2 {
			return CronSchedule{}, ErrInvalidCron
		}
		unit := arg[len(arg)-1]
		numStr := arg[:len(arg)-1]
		if !allASCIIPositiveDigits(numStr) {
			return CronSchedule{}, ErrInvalidCron
		}
		n, err := strconv.Atoi(numStr)
		if err != nil || n <= 0 {
			return CronSchedule{}, ErrInvalidCron
		}
		switch unit {
		case 'h':
			if n > MaxCronEveryHours {
				return CronSchedule{}, ErrInvalidCron
			}
			return CronSchedule{
				expr:     fmt.Sprintf("@every %dh", n),
				interval: time.Duration(n) * time.Hour,
			}, nil
		case 'm':
			if n > MaxCronEveryMinutes {
				return CronSchedule{}, ErrInvalidCron
			}
			return CronSchedule{
				expr:     fmt.Sprintf("@every %dm", n),
				interval: time.Duration(n) * time.Minute,
			}, nil
		default:
			return CronSchedule{}, ErrInvalidCron
		}
	default:
		return CronSchedule{}, ErrInvalidCron
	}
}

func allASCIIPositiveDigits(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

func parseCronField(field string, minVal, maxVal int, names map[string]int, foldSunday bool) (uint64, bool, error) {
	if field == "" {
		return 0, false, ErrInvalidCron
	}
	if field == "*" {
		return rangeBitmask(minVal, maxVal, 1, foldSunday), true, nil
	}
	parts := strings.Split(field, ",")
	var mask uint64
	for _, part := range parts {
		if part == "" {
			return 0, false, ErrInvalidCron
		}
		partMask, err := parseCronSegment(part, minVal, maxVal, names, foldSunday)
		if err != nil {
			return 0, false, err
		}
		mask |= partMask
	}
	if mask == 0 {
		return 0, false, ErrInvalidCron
	}
	return mask, false, nil
}

func parseCronSegment(segment string, minVal, maxVal int, names map[string]int, foldSunday bool) (uint64, error) {
	rangeExpr := segment
	step := 1
	if strings.Contains(segment, "/") {
		pieces := strings.Split(segment, "/")
		if len(pieces) != 2 || pieces[0] == "" || !allASCIIPositiveDigits(pieces[1]) {
			return 0, ErrInvalidCron
		}
		parsedStep, err := strconv.Atoi(pieces[1])
		if err != nil || parsedStep <= 0 {
			return 0, ErrInvalidCron
		}
		rangeExpr = pieces[0]
		step = parsedStep
	}
	if rangeExpr == "*" {
		openMax := maxVal
		if foldSunday {
			openMax = 6
		}
		return rangeBitmask(minVal, openMax, step, foldSunday), nil
	}
	if strings.Contains(rangeExpr, "-") {
		bounds := strings.Split(rangeExpr, "-")
		if len(bounds) != 2 {
			return 0, ErrInvalidCron
		}
		start, err := parseCronAtom(bounds[0], minVal, maxVal, names)
		if err != nil {
			return 0, err
		}
		end, err := parseCronAtom(bounds[1], minVal, maxVal, names)
		if err != nil {
			return 0, err
		}
		if start > end {
			return 0, ErrInvalidCron
		}
		return rangeBitmask(start, end, step, foldSunday), nil
	}
	val, err := parseCronAtom(rangeExpr, minVal, maxVal, names)
	if err != nil {
		return 0, err
	}
	if strings.Contains(segment, "/") {
		// Standard N/step runs from N through maxVal by step.
		// For DOW, fold 7->0 and cap open-ended upper bound at 6 so e.g. 1/2
		// matches Mon/Wed/Fri (1,3,5) without wrapping onto Sunday (7->0).
		start := val
		openMax := maxVal
		if foldSunday {
			if start == 7 {
				start = 0
			}
			openMax = 6
		}
		return rangeBitmask(start, openMax, step, foldSunday), nil
	}
	return rangeBitmask(val, val, 1, foldSunday), nil
}

func parseCronAtom(atom string, minVal, maxVal int, names map[string]int) (int, error) {
	if atom == "" {
		return 0, ErrInvalidCron
	}
	if names != nil {
		if val, ok := names[strings.ToUpper(atom)]; ok {
			return val, nil
		}
	}
	if !allASCIIPositiveDigits(atom) {
		return 0, ErrInvalidCron
	}
	val, err := strconv.Atoi(atom)
	if err != nil || val < minVal || val > maxVal {
		return 0, ErrInvalidCron
	}
	return val, nil
}

func rangeBitmask(start, end, step int, foldSunday bool) uint64 {
	var mask uint64
	for v := start; v <= end; v += step {
		bit := v
		if foldSunday && bit == 7 {
			bit = 0
		}
		mask |= 1 << uint(bit)
	}
	return mask
}

// Matches reports whether t matches the cron schedule at minute granularity.
func (s CronSchedule) Matches(t time.Time) bool {
	if s.IsZero() || t.IsZero() {
		return false
	}
	if s.interval > 0 {
		intervalMinutes := int64(s.interval / time.Minute)
		if intervalMinutes <= 0 {
			return false
		}
		if intervalMinutes <= 1440 && 1440%intervalMinutes == 0 {
			return int64(t.Hour()*60+t.Minute())%intervalMinutes == 0
		}
		return (t.Unix()/60)%intervalMinutes == 0
	}
	if (s.month & (1 << uint(t.Month()))) == 0 {
		return false
	}
	if !s.matchesDay(t) {
		return false
	}
	if (s.hour & (1 << uint(t.Hour()))) == 0 {
		return false
	}
	return (s.minute & (1 << uint(t.Minute()))) != 0
}

func (s CronSchedule) matchesDay(t time.Time) bool {
	domMatch := (s.dom & (1 << uint(t.Day()))) != 0
	dowMatch := (s.dow & (1 << uint(t.Weekday()))) != 0
	if !s.domWildcard && !s.dowWildcard {
		return domMatch || dowMatch
	}
	return domMatch && dowMatch
}

// Next returns the next activation strictly after the given time.
// Returns the zero time if the schedule is zero or has no valid date within 5 years.
func (s CronSchedule) Next(after time.Time) time.Time {
	if s.IsZero() || after.IsZero() {
		return time.Time{}
	}
	if s.interval > 0 {
		return after.Add(s.interval)
	}
	loc := after.Location()
	t := time.Date(after.Year(), after.Month(), after.Day(), after.Hour(), after.Minute(), 0, 0, loc).Add(time.Minute)
	maxYear := t.Year() + 5
	for t.Year() <= maxYear {
		if (s.month & (1 << uint(t.Month()))) == 0 {
			t = time.Date(t.Year(), t.Month()+1, 1, 0, 0, 0, 0, loc)
			continue
		}
		if !s.matchesDay(t) {
			t = time.Date(t.Year(), t.Month(), t.Day()+1, 0, 0, 0, 0, loc)
			continue
		}
		if (s.hour & (1 << uint(t.Hour()))) == 0 {
			t = time.Date(t.Year(), t.Month(), t.Day(), t.Hour()+1, 0, 0, 0, loc)
			continue
		}
		if (s.minute & (1 << uint(t.Minute()))) == 0 {
			t = t.Add(time.Minute)
			continue
		}
		return t
	}
	return time.Time{}
}

// IsDue reports whether the schedule should fire at now given lastRun.
// For calendar crons with a zero lastRun, IsDue fires only when Matches(now) is true.
// For @every intervals with a zero lastRun, IsDue returns true immediately.
func (s CronSchedule) IsDue(lastRun, now time.Time) bool {
	if s.IsZero() || now.IsZero() {
		return false
	}
	if s.interval > 0 {
		if lastRun.IsZero() {
			return true
		}
		if now.Before(lastRun) {
			return false
		}
		return now.Sub(lastRun) >= s.interval
	}
	if lastRun.IsZero() {
		return s.Matches(now)
	}
	if now.Before(lastRun) {
		return false
	}
	next := s.Next(lastRun)
	return !next.IsZero() && !now.Before(next)
}

// MaintenanceWindow defines an optional daily HH:MM–HH:MM time window.
// When unconfigured (both Start and End empty) or when Start == End, the window
// is always open. Overnight windows (Start > End, e.g. 23:00–03:00) wrap midnight.
type MaintenanceWindow struct {
	Start        string
	End          string
	startMinutes int
	endMinutes   int
	configured   bool
}

// ValidMaintenanceWindow checks whether start and end form a valid maintenance window.
func ValidMaintenanceWindow(start, end string) error {
	_, err := ParseMaintenanceWindow(start, end)
	return err
}

// ParseMaintenanceWindow parses an optional daily HH:MM maintenance window.
func ParseMaintenanceWindow(start, end string) (MaintenanceWindow, error) {
	if strings.ContainsAny(start, "\x00\r\n") || strings.ContainsAny(end, "\x00\r\n") {
		return MaintenanceWindow{}, ErrInvalidMaintenanceWindow
	}
	s := strings.TrimSpace(start)
	e := strings.TrimSpace(end)
	if s == "" && e == "" {
		return MaintenanceWindow{}, nil
	}
	if s == "" || e == "" {
		return MaintenanceWindow{}, ErrInvalidMaintenanceWindow
	}
	startMin, startNorm, err := parseHHMM(s)
	if err != nil {
		return MaintenanceWindow{}, ErrInvalidMaintenanceWindow
	}
	endMin, endNorm, err := parseHHMM(e)
	if err != nil {
		return MaintenanceWindow{}, ErrInvalidMaintenanceWindow
	}
	return MaintenanceWindow{
		Start:        startNorm,
		End:          endNorm,
		startMinutes: startMin,
		endMinutes:   endMin,
		configured:   true,
	}, nil
}

func parseHHMM(raw string) (int, string, error) {
	if len(raw) != 5 || raw[2] != ':' {
		return 0, "", ErrInvalidMaintenanceWindow
	}
	hhStr := raw[0:2]
	mmStr := raw[3:5]
	if !allASCIIPositiveDigits(hhStr) || !allASCIIPositiveDigits(mmStr) {
		return 0, "", ErrInvalidMaintenanceWindow
	}
	hh, err := strconv.Atoi(hhStr)
	if err != nil || hh < 0 || hh > 23 {
		return 0, "", ErrInvalidMaintenanceWindow
	}
	mm, err := strconv.Atoi(mmStr)
	if err != nil || mm < 0 || mm > 59 {
		return 0, "", ErrInvalidMaintenanceWindow
	}
	return hh*60 + mm, fmt.Sprintf("%02d:%02d", hh, mm), nil
}

// AlwaysOpen reports whether the window allows execution at all times of day.
func (w MaintenanceWindow) AlwaysOpen() bool {
	return !w.configured || w.startMinutes == w.endMinutes
}

// Contains reports whether at falls within the maintenance window [Start, End).
func (w MaintenanceWindow) Contains(at time.Time) bool {
	if at.IsZero() {
		return false
	}
	if w.AlwaysOpen() {
		return true
	}
	cur := at.Hour()*60 + at.Minute()
	if w.startMinutes < w.endMinutes {
		return cur >= w.startMinutes && cur < w.endMinutes
	}
	// Overnight wrap-around window, e.g. 23:00–03:00.
	return cur >= w.startMinutes || cur < w.endMinutes
}

// InMaintenanceWindow parses start/end and evaluates whether at is inside the window.
func InMaintenanceWindow(start, end string, at time.Time) (bool, error) {
	window, err := ParseMaintenanceWindow(start, end)
	if err != nil {
		return false, err
	}
	return window.Contains(at), nil
}
