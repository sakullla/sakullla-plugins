package dockerapp

import (
	"errors"
	"testing"
	"time"
)

func TestParseCronStandardAndPresets(t *testing.T) {
	t.Parallel()

	cases := []struct {
		expr    string
		wantStr string
		matchAt time.Time
		missAt  time.Time
	}{
		{
			expr:    "30 2 * * 1-5",
			wantStr: "30 2 * * 1-5",
			matchAt: time.Date(2026, 12, 17, 2, 30, 0, 0, time.UTC), // Thursday
			missAt:  time.Date(2026, 12, 19, 2, 30, 0, 0, time.UTC), // Saturday
		},
		{
			expr:    "*/15 * * * *",
			wantStr: "*/15 * * * *",
			matchAt: time.Date(2026, 12, 17, 14, 45, 0, 0, time.UTC),
			missAt:  time.Date(2026, 12, 17, 14, 46, 0, 0, time.UTC),
		},
		{
			expr:    "0 4 * * 7",
			wantStr: "0 4 * * 7",
			matchAt: time.Date(2026, 12, 20, 4, 0, 0, 0, time.UTC), // Sunday
			missAt:  time.Date(2026, 12, 21, 4, 0, 0, 0, time.UTC), // Monday
		},
		{
			expr:    "0 9 1,15 JAN,DEC MON",
			wantStr: "0 9 1,15 JAN,DEC MON",
			matchAt: time.Date(2026, 12, 14, 9, 0, 0, 0, time.UTC), // Monday in Dec (OR semantics)
			missAt:  time.Date(2026, 11, 15, 9, 0, 0, 0, time.UTC), // Wrong month
		},
		{
			expr:    "5/20 10-12 * * *",
			wantStr: "5/20 10-12 * * *",
			matchAt: time.Date(2026, 12, 17, 11, 25, 0, 0, time.UTC),
			missAt:  time.Date(2026, 12, 17, 11, 15, 0, 0, time.UTC),
		},
		{
			expr:    "@daily",
			wantStr: "@daily",
			matchAt: time.Date(2026, 12, 17, 0, 0, 0, 0, time.UTC),
			missAt:  time.Date(2026, 12, 17, 0, 1, 0, 0, time.UTC),
		},
		{
			expr:    "@weekly",
			wantStr: "@weekly",
			matchAt: time.Date(2026, 12, 20, 0, 0, 0, 0, time.UTC), // Sunday
			missAt:  time.Date(2026, 12, 19, 0, 0, 0, 0, time.UTC), // Saturday
		},
		{
			expr:    "@hourly",
			wantStr: "@hourly",
			matchAt: time.Date(2026, 12, 17, 7, 0, 0, 0, time.UTC),
			missAt:  time.Date(2026, 12, 17, 7, 30, 0, 0, time.UTC),
		},
		{
			expr:    "@monthly",
			wantStr: "@monthly",
			matchAt: time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC),
			missAt:  time.Date(2026, 12, 2, 0, 0, 0, 0, time.UTC),
		},
		{
			expr:    "@every 6h",
			wantStr: "@every 6h",
			matchAt: time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC),
			missAt:  time.Date(2026, 12, 17, 13, 0, 0, 0, time.UTC),
		},
		{
			expr:    "@every 30m",
			wantStr: "@every 30m",
			matchAt: time.Date(2026, 12, 17, 12, 30, 0, 0, time.UTC),
			missAt:  time.Date(2026, 12, 17, 12, 15, 0, 0, time.UTC),
		},
		{
			expr:    "0 9 * * 1/2",
			wantStr: "0 9 * * 1/2",
			matchAt: time.Date(2026, 12, 16, 9, 0, 0, 0, time.UTC), // Wednesday (3)
			missAt:  time.Date(2026, 12, 20, 9, 0, 0, 0, time.UTC), // Sunday (0) must NOT match 1/2
		},
		{
			expr:    "0 9 * * 7/2",
			wantStr: "0 9 * * 7/2",
			matchAt: time.Date(2026, 12, 20, 9, 0, 0, 0, time.UTC), // Sunday (7->0)
			missAt:  time.Date(2026, 12, 21, 9, 0, 0, 0, time.UTC), // Monday (1)
		},
		{
			expr:    "0 9 * * 5-7",
			wantStr: "0 9 * * 5-7",
			matchAt: time.Date(2026, 12, 20, 9, 0, 0, 0, time.UTC), // Sunday (7->0) in explicit range 5-7
			missAt:  time.Date(2026, 12, 17, 9, 0, 0, 0, time.UTC), // Thursday (4)
		},
	}

	for _, tc := range cases {
		sched, err := ParseCron(tc.expr)
		if err != nil {
			t.Fatalf("ParseCron(%q) unexpected error: %v", tc.expr, err)
		}
		if sched.String() != tc.wantStr {
			t.Fatalf("ParseCron(%q).String() = %q, want %q", tc.expr, sched.String(), tc.wantStr)
		}
		if !sched.Matches(tc.matchAt) {
			t.Fatalf("ParseCron(%q).Matches(%v) = false, want true", tc.expr, tc.matchAt)
		}
		if sched.Matches(tc.missAt) {
			t.Fatalf("ParseCron(%q).Matches(%v) = true, want false", tc.expr, tc.missAt)
		}
	}
}

func TestParseCronRejectsInvalidExpressions(t *testing.T) {
	t.Parallel()

	invalid := []string{
		"",
		"   ",
		"* * * *",
		"* * * * * *",
		"60 * * * *",
		"* 24 * * *",
		"* * 0 * *",
		"* * 32 * *",
		"* * * 0 *",
		"* * * 13 *",
		"* * * * 8",
		"*/0 * * * *",
		"10-5 * * * *",
		"1,,2 * * * *",
		"a b c d e",
		"@unknown",
		"@daily extra",
		"@every",
		"@every 0h",
		"@every -2h",
		"@every 169h",
		"@every 1441m",
		"@every 5d",
		"0 0 * * *\n",
	}

	for _, expr := range invalid {
		if _, err := ParseCron(expr); !errors.Is(err, ErrInvalidCron) {
			t.Fatalf("ParseCron(%q) err = %v, want ErrInvalidCron", expr, err)
		}
	}
}

func TestCronNextAndIsDueDeterministic(t *testing.T) {
	t.Parallel()

	// Leap year jump: Feb 29.
	leapSched, err := ParseCron("0 0 29 2 *")
	if err != nil {
		t.Fatal(err)
	}
	gotLeap := leapSched.Next(time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC))
	wantLeap := time.Date(2028, 2, 29, 0, 0, 0, 0, time.UTC)
	if !gotLeap.Equal(wantLeap) {
		t.Fatalf("leap Next = %v, want %v", gotLeap, wantLeap)
	}

	// Impossible date (Feb 31) returns zero time without looping forever.
	impossible, err := ParseCron("0 0 31 2 *")
	if err != nil {
		t.Fatal(err)
	}
	if next := impossible.Next(time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)); !next.IsZero() {
		t.Fatalf("impossible date Next = %v, want zero", next)
	}

	// Calendar cron IsDue behavior.
	daily3am, err := ParseCron("0 3 * * *")
	if err != nil {
		t.Fatal(err)
	}
	at2am := time.Date(2026, 12, 17, 2, 0, 0, 0, time.UTC)
	at3am := time.Date(2026, 12, 17, 3, 0, 0, 0, time.UTC)
	at301am := time.Date(2026, 12, 17, 3, 1, 0, 0, time.UTC)
	nextDay3am := time.Date(2026, 12, 18, 3, 0, 0, 0, time.UTC)
	if daily3am.IsDue(time.Time{}, at2am) {
		t.Fatal("calendar cron should not fire at 02:00 when lastRun is zero")
	}
	if !daily3am.IsDue(time.Time{}, at3am) {
		t.Fatal("calendar cron should fire at matching 03:00 when lastRun is zero")
	}
	if daily3am.IsDue(at3am, at301am) {
		t.Fatal("calendar cron should not re-fire 1 minute after running")
	}
	if !daily3am.IsDue(at3am, nextDay3am) {
		t.Fatal("calendar cron should fire on next day at 03:00")
	}
	if !daily3am.IsDue(at3am, nextDay3am.Add(2*time.Minute)) {
		t.Fatal("calendar cron should catch up when tick lands after missed minute")
	}
	if daily3am.IsDue(nextDay3am, at3am) {
		t.Fatal("calendar cron should not fire on backwards clock skew")
	}

	// Interval @every 6h IsDue & Next behavior.
	every6h, err := ParseCron("@every 6h")
	if err != nil {
		t.Fatal(err)
	}
	if every6h.Interval() != 6*time.Hour {
		t.Fatalf("Interval() = %v, want 6h", every6h.Interval())
	}
	if !every6h.IsDue(time.Time{}, at2am) {
		t.Fatal("@every schedule should be due when lastRun is zero")
	}
	if every6h.IsDue(at2am, at2am.Add(5*time.Hour+59*time.Minute)) {
		t.Fatal("@every 6h should not be due before 6h elapsed")
	}
	if !every6h.IsDue(at2am, at2am.Add(6*time.Hour)) {
		t.Fatal("@every 6h should be due at 6h")
	}
	if !every6h.Next(at2am).Equal(at2am.Add(6 * time.Hour)) {
		t.Fatalf("Next = %v, want %v", every6h.Next(at2am), at2am.Add(6*time.Hour))
	}
}

func TestMaintenanceWindowEvaluation(t *testing.T) {
	t.Parallel()

	// Unconfigured window is always open.
	open, err := ParseMaintenanceWindow("", "")
	if err != nil || !open.AlwaysOpen() {
		t.Fatalf("empty window = %#v err=%v", open, err)
	}
	if !open.Contains(time.Date(2026, 12, 17, 15, 30, 0, 0, time.UTC)) {
		t.Fatal("empty window must contain any valid time")
	}

	// Same-day window: 02:00-05:00.
	dayWin, err := ParseMaintenanceWindow("02:00", "05:00")
	if err != nil || dayWin.AlwaysOpen() {
		t.Fatalf("day window = %#v err=%v", dayWin, err)
	}
	if dayWin.Contains(time.Date(2026, 12, 17, 1, 59, 0, 0, time.UTC)) {
		t.Fatal("01:59 should be outside 02:00-05:00")
	}
	if !dayWin.Contains(time.Date(2026, 12, 17, 2, 0, 0, 0, time.UTC)) {
		t.Fatal("02:00 should be inside 02:00-05:00")
	}
	if !dayWin.Contains(time.Date(2026, 12, 17, 4, 59, 0, 0, time.UTC)) {
		t.Fatal("04:59 should be inside 02:00-05:00")
	}
	if dayWin.Contains(time.Date(2026, 12, 17, 5, 0, 0, 0, time.UTC)) {
		t.Fatal("05:00 should be outside half-open 02:00-05:00")
	}

	// Overnight wrap-around window: 23:00-03:00.
	nightWin, err := ParseMaintenanceWindow("23:00", "03:00")
	if err != nil {
		t.Fatal(err)
	}
	if nightWin.Contains(time.Date(2026, 12, 17, 22, 59, 0, 0, time.UTC)) {
		t.Fatal("22:59 should be outside 23:00-03:00")
	}
	if !nightWin.Contains(time.Date(2026, 12, 17, 23, 0, 0, 0, time.UTC)) {
		t.Fatal("23:00 should be inside 23:00-03:00")
	}
	if !nightWin.Contains(time.Date(2026, 12, 18, 0, 30, 0, 0, time.UTC)) {
		t.Fatal("00:30 should be inside 23:00-03:00")
	}
	if nightWin.Contains(time.Date(2026, 12, 18, 3, 0, 0, 0, time.UTC)) {
		t.Fatal("03:00 should be outside 23:00-03:00")
	}

	// Equal start/end means always open.
	fullDay, err := ParseMaintenanceWindow("00:00", "00:00")
	if err != nil || !fullDay.AlwaysOpen() || !fullDay.Contains(time.Date(2026, 12, 17, 13, 0, 0, 0, time.UTC)) {
		t.Fatalf("equal start/end window = %#v err=%v", fullDay, err)
	}

	// Invalid windows.
	for _, pair := range [][2]string{
		{"02:00", ""},
		{"", "05:00"},
		{"24:00", "05:00"},
		{"02:60", "05:00"},
		{"2:00", "05:00"},
		{"ab:cd", "05:00"},
	} {
		if err := ValidMaintenanceWindow(pair[0], pair[1]); !errors.Is(err, ErrInvalidMaintenanceWindow) {
			t.Fatalf("ValidMaintenanceWindow(%q, %q) = %v, want ErrInvalidMaintenanceWindow", pair[0], pair[1], err)
		}
	}
}
