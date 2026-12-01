package s2

func long3C02() Task {
	return Task{
		ID:     "s2-long3-c02-driver-logbook",
		Set:    "long",
		System: system("a lorry driver's electronic logbook"),
		Files: map[string]string{
			"docs/export.txt": `Export for the compliance office

The office takes one plain text file per driver, covering every shift in
the log. Within a line, fields are separated by a single tab character.

The first line has two fields: the word DRIVER and the driver's ID.

Then comes one line per shift, oldest first, with four fields: the start
and end of the shift, written as DD/MM HH:MM, the minutes of driving in the
shift, and the minutes payroll counts as overtime for it.

The last line has three fields: the word TOTAL, then the driving and the
overtime summed over all the shifts.

Every line ends with a newline. Rest is never exported on its own lines.
`,
			"docs/rules.txt": `Northway Haulage: driving time rules

These are the rules the logbook checks. They follow the regulation, with
the company's own choice wherever the regulation leaves one.

Statuses
OFF is off duty, SB is time in the sleeper berth, D is driving and ON is
any other work: loading, fuelling, paperwork, a vehicle check, waiting at a
dock.

Rest
OFF and SB both count as rest, and a stretch of OFF and SB entries with no
other status between them is a single rest. ON never counts as rest, even
when the driver is only waiting.

Breaks
After 4 hours 30 minutes of driving, a driver must take a break of at least
45 minutes of rest in one piece before driving again. Driving is counted
from the end of the last such break, or from the start of the shift.

Shifts
A rest of at least 11 hours in one piece ends a shift. Everything between
two such rests is one shift, however the clock or the calendar runs.

Driving in a shift
A shift may contain at most 9 hours of driving.

Weeks
A week runs Monday to Sunday. The office checks weekly totals by hand from
the logbook's figures; the logbook does not judge them.

Records
Entries are never deleted. The office keeps the downloads for two years.
`,
			"entry.go": `// Package logbook keeps a lorry driver's electronic logbook: the changes of
// duty status a cab tablet records, and the checks the company runs on them.
package logbook

import (
	"errors"
	"strings"
	"time"
)

// Status is a driver's duty status.
type Status string

// The statuses a log line can give.
const (
	Off     Status = "OFF" // off duty
	Sleeper Status = "SB"  // in the sleeper berth
	Driving Status = "D"
	OnDuty  Status = "ON" // any other work
)

// ErrBadEntry is returned for a log line that cannot be read.
var ErrBadEntry = errors.New("bad log entry")

// layout is how log lines write the time of an entry. Times are UTC.
const layout = "2006-01-02 15:04"

// Entry is one change of duty status, at a whole minute.
type Entry struct {
	At     time.Time
	Status Status
	Note   string
}

// ParseEntry reads one log line: date, time, status and an optional note,
// like "2026-03-02 06:15 D left depot". The note's words are kept with single
// blanks between them.
func ParseEntry(line string) (Entry, error) {
	f := strings.Fields(line)
	if len(f) < 3 {
		return Entry{}, ErrBadEntry
	}
	at, err := time.Parse(layout, f[0]+" "+f[1])
	if err != nil {
		return Entry{}, ErrBadEntry
	}
	s := Status(f[2])
	if !s.valid() {
		return Entry{}, ErrBadEntry
	}
	return Entry{At: at, Status: s, Note: strings.Join(f[3:], " ")}, nil
}

// valid reports whether s is one of the four statuses.
func (s Status) valid() bool {
	switch s {
	case Off, Sleeper, Driving, OnDuty:
		return true
	}
	return false
}

// String formats the entry as a log line, the way ParseEntry reads it.
func (e Entry) String() string {
	s := e.At.Format(layout) + " " + string(e.Status)
	if e.Note != "" {
		s += " " + e.Note
	}
	return s
}
`,
			"entry_test.go": `package logbook

import (
	"errors"
	"testing"
	"time"
)

func TestParseEntryLine(t *testing.T) {
	e, err := ParseEntry("2026-03-02 06:15 D left   depot")
	if err != nil {
		t.Fatal(err)
	}
	want := Entry{At: time.Date(2026, 3, 2, 6, 15, 0, 0, time.UTC), Status: Driving, Note: "left depot"}
	if e != want {
		t.Fatalf("got %+v", e)
	}
	if e.String() != "2026-03-02 06:15 D left depot" {
		t.Fatalf("String = %q", e.String())
	}
}

func TestParseEntryRejects(t *testing.T) {
	for _, line := range []string{"", "2026-03-02 06:15", "2026-03-02 6h15 D", "2026-03-02 06:15 DRIVE"} {
		if _, err := ParseEntry(line); !errors.Is(err, ErrBadEntry) {
			t.Errorf("%q: %v", line, err)
		}
	}
}
`,
			"go.mod": goMod,
			"log.go": `package logbook

import "time"

// Log is one driver's logbook: changes of duty status, oldest first.
type Log struct {
	Driver  string
	Entries []Entry
}

// Segment is a stretch of time spent in one status.
type Segment struct {
	Status     Status
	Start, End time.Time
}

// Minutes returns the length of the segment in whole minutes.
func (s Segment) Minutes() int {
	return int(s.End.Sub(s.Start) / time.Minute)
}

// Segments returns the stretches between consecutive entries. Each entry's
// status lasts until the next entry, and the last one lasts until until,
// which callers give as the time the log was downloaded.
func (l Log) Segments(until time.Time) []Segment {
	var out []Segment
	for i, e := range l.Entries {
		end := until
		if i+1 < len(l.Entries) {
			end = l.Entries[i+1].At
		}
		out = append(out, Segment{Status: e.Status, Start: e.At, End: end})
	}
	return out
}

// Span returns the times of the first and last entries, and false for an
// empty log.
func (l Log) Span() (first, last time.Time, ok bool) {
	if len(l.Entries) == 0 {
		return time.Time{}, time.Time{}, false
	}
	return l.Entries[0].At, l.Entries[len(l.Entries)-1].At, true
}
`,
			"log_test.go": `package logbook

import (
	"strings"
	"testing"
	"time"
)

func at(h, m int) time.Time { return time.Date(2026, 3, 2, h, m, 0, 0, time.UTC) }

func TestSegmentsRunToNextEntry(t *testing.T) {
	l := Log{Driver: "D17", Entries: []Entry{
		{At: at(6, 0), Status: OnDuty},
		{At: at(6, 20), Status: Driving},
		{At: at(9, 5), Status: Off},
	}}
	segs := l.Segments(at(10, 0))
	if len(segs) != 3 {
		t.Fatalf("got %d segments", len(segs))
	}
	if segs[1].Status != Driving || segs[1].Minutes() != 165 || segs[2].Minutes() != 55 {
		t.Fatalf("got %+v", segs)
	}
	first, last, ok := l.Span()
	if !ok || !first.Equal(at(6, 0)) || !last.Equal(at(9, 5)) {
		t.Fatalf("Span = %v %v %v", first, last, ok)
	}
}

func TestSheetLines(t *testing.T) {
	l := Log{Driver: "D17", Entries: []Entry{
		{At: at(6, 0), Status: OnDuty},
		{At: at(6, 20), Status: Driving},
		{At: at(22, 0), Status: Off},
	}}
	lines := strings.Split(l.Sheet(at(23, 0).Add(3*time.Hour)), "\n")
	if len(lines) != 4 || !strings.HasPrefix(lines[0], "06:00-06:20 ON ") || !strings.HasPrefix(lines[2], "22:00-02:00+ OFF ") {
		t.Fatalf("Sheet = %q", lines)
	}
}
`,
			"sheet.go": `package logbook

import (
	"fmt"
	"strings"
	"time"
)

// clock is how the daily sheet writes a time of day.
const clock = "15:04"

// Sheet returns the printed sheet a driver signs at the end of the day: one
// line per segment up to until, giving its start and end, its status and its
// length in minutes, like "06:00-06:20 ON 20". An end on a later day than the
// start has a + after it, like "22:00-01:30+ D 210".
func (l Log) Sheet(until time.Time) string {
	var b strings.Builder
	for _, s := range l.Segments(until) {
		end := s.End.Format(clock)
		if !sameDay(s.Start, s.End) {
			end += "+"
		}
		fmt.Fprintf(&b, "%s-%s %s %d\n", s.Start.Format(clock), end, s.Status, s.Minutes())
	}
	return b.String()
}

// sameDay reports whether a and b fall on the same calendar day.
func sameDay(a, b time.Time) bool {
	ay, am, ad := a.Date()
	by, bm, bd := b.Date()
	return ay == by && am == bm && ad == bd
}
`,
		},
		Hidden: map[string]string{hiddenName: `package logbook_test

import (
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	logbook "fixture"
)

func at(day, h, m int) time.Time { return time.Date(2026, 3, day, h, m, 0, 0, time.UTC) }

// mk builds a log from lines like "02 06:00 D note", the day of March first.
func mk(t *testing.T, specs ...string) logbook.Log {
	t.Helper()
	l := logbook.Log{Driver: "D17"}
	for _, s := range specs {
		e, err := logbook.ParseEntry("2026-03-" + s)
		if err != nil {
			t.Fatalf("%s: %v", s, err)
		}
		l.Entries = append(l.Entries, e)
	}
	return l
}

func times(ts []time.Time) string {
	var out []string
	for _, t := range ts {
		out = append(out, t.Format("02 15:04"))
	}
	return strings.Join(out, ",")
}

func seg(s logbook.Status, from, to time.Time) logbook.Segment {
	return logbook.Segment{Status: s, Start: from, End: to}
}

func TestTotal(t *testing.T) {
	segs := mk(t, "02 06:00 ON", "02 06:20 D", "02 09:05 OFF", "02 10:00 D").Segments(at(2, 11, 0))
	if got := logbook.Total(segs, logbook.Driving); got != 225 {
		t.Errorf("driving %d", got)
	}
	if got := logbook.Total(segs, logbook.Off, logbook.OnDuty); got != 75 {
		t.Errorf("off and on %d", got)
	}
	if got := logbook.Total(segs); got != 0 {
		t.Errorf("nothing %d", got)
	}
}

func TestStatusAt(t *testing.T) {
	l := mk(t, "02 06:00 ON", "02 06:20 D", "02 09:05 OFF")
	if _, ok := l.StatusAt(at(2, 5, 59)); ok {
		t.Error("status before the first entry")
	}
	for _, c := range []struct {
		at   time.Time
		want logbook.Status
	}{{at(2, 6, 20), logbook.Driving}, {at(2, 8, 0), logbook.Driving}, {at(2, 12, 0), logbook.Off}} {
		if got, ok := l.StatusAt(c.at); !ok || got != c.want {
			t.Errorf("StatusAt(%v) = %q, %v", c.at, got, ok)
		}
	}
}

func TestSegmentsSkipZeroMinutes(t *testing.T) {
	l := mk(t, "02 06:00 ON", "02 06:20 D", "02 06:20 OFF", "02 07:00 D")
	segs := l.Segments(at(2, 8, 0))
	if len(segs) != 3 || segs[1].Status != logbook.Off || segs[1].Minutes() != 40 {
		t.Fatalf("Segments = %+v", segs)
	}
	if n := len(l.Segments(at(2, 7, 0))); n != 2 {
		t.Fatalf("%d segments up to the last entry", n)
	}
}

func TestFind(t *testing.T) {
	l := mk(t, "02 06:00 ON", "02 06:20 D", "02 09:05 OFF")
	if l.Find(at(2, 6, 20)) != 1 || l.Find(at(2, 6, 21)) != -1 {
		t.Fatal("Find")
	}
}

func TestParseEntryAnyCase(t *testing.T) {
	for line, want := range map[string]logbook.Status{
		"2026-03-02 06:15 d":   logbook.Driving,
		"2026-03-02 06:15 Off": logbook.Off,
		"2026-03-02 06:15 sb":  logbook.Sleeper,
	} {
		if e, err := logbook.ParseEntry(line); err != nil || e.Status != want {
			t.Errorf("%q: %+v, %v", line, e, err)
		}
	}
}

func TestAddOutOfOrderSentinel(t *testing.T) {
	l := logbook.Log{Driver: "D17"}
	if err := l.Add(logbook.Entry{At: at(2, 6, 0), Status: logbook.Driving}); err != nil {
		t.Fatal(err)
	}
	if err := l.Add(logbook.Entry{At: at(2, 5, 0), Status: logbook.Off}); !errors.Is(err, logbook.ErrOutOfOrder) {
		t.Fatalf("earlier entry: %v", err)
	}
	if err := l.Add(logbook.Entry{At: at(2, 7, 0), Status: logbook.Off}); err != nil || len(l.Entries) != 2 {
		t.Fatalf("later entry: %v, %d entries", err, len(l.Entries))
	}
}

func TestParseLog(t *testing.T) {
	l, err := logbook.ParseLog("D17", "# tablet T4\n2026-03-02 06:00 ON check\n\n2026-03-02 06:20 D\n")
	if err != nil || l.Driver != "D17" || len(l.Entries) != 2 || l.Entries[0].Note != "check" {
		t.Fatalf("ParseLog = %+v, %v", l, err)
	}
	_, err = logbook.ParseLog("D17", "2026-03-02 06:00 ON\nnonsense\n")
	if !errors.Is(err, logbook.ErrBadEntry) || err.Error() != "line 2: bad log entry" {
		t.Fatalf("bad line: %v", err)
	}
}

func TestParseLogOutOfOrder(t *testing.T) {
	_, err := logbook.ParseLog("D17", "2026-03-02 06:00 D\n2026-03-02 05:00 OFF\n")
	if !errors.Is(err, logbook.ErrOutOfOrder) || !strings.HasPrefix(err.Error(), "line 2: ") {
		t.Fatalf("err = %v", err)
	}
}

func shiftOfBounds(t *testing.T) logbook.Shift {
	t.Helper()
	l := mk(t, "02 05:00 OFF", "02 06:00 ON", "02 06:15 D", "02 09:00 OFF", "02 09:30 D", "02 12:00 OFF")
	shifts := l.Shifts(at(2, 12, 30))
	if len(shifts) != 1 {
		t.Fatalf("%d shifts", len(shifts))
	}
	return shifts[0]
}

func TestShiftBounds(t *testing.T) {
	sh := shiftOfBounds(t)
	if !sh.Start.Equal(at(2, 6, 0)) || !sh.End.Equal(at(2, 12, 0)) {
		t.Fatalf("shift %v to %v", sh.Start, sh.End)
	}
	if len(sh.Segments) != 4 || sh.Segments[2].Status != logbook.Off {
		t.Fatalf("segments %+v", sh.Segments)
	}
}

func TestShiftDriving(t *testing.T) {
	if got := shiftOfBounds(t).Driving(); got != 315 {
		t.Fatalf("Driving = %d", got)
	}
}

func TestShiftRested(t *testing.T) {
	if got := shiftOfBounds(t).Rested(); got != 30 {
		t.Fatalf("Rested = %d", got)
	}
}

func TestShiftsRestInPieces(t *testing.T) {
	l := mk(t, "02 06:00 D", "02 10:00 OFF", "02 15:00 SB", "02 21:00 D", "02 23:00 OFF")
	shifts := l.Shifts(at(3, 1, 0))
	if len(shifts) != 2 || !shifts[0].End.Equal(at(2, 10, 0)) || !shifts[1].Start.Equal(at(2, 21, 0)) {
		t.Fatalf("shifts %+v", shifts)
	}
}

func TestShiftsShortRestDoesNotSplit(t *testing.T) {
	l := mk(t, "02 06:00 D", "02 10:00 OFF", "02 20:30 D", "02 22:00 OFF")
	shifts := l.Shifts(at(2, 23, 0))
	if len(shifts) != 1 || !shifts[0].End.Equal(at(2, 22, 0)) || len(shifts[0].Segments) != 3 {
		t.Fatalf("shifts %+v", shifts)
	}
}

func TestBreakViolationAt(t *testing.T) {
	l := mk(t, "02 06:00 D", "02 11:00 OFF", "02 11:45 D", "02 16:30 OFF")
	if got := times(logbook.BreakViolations(l.Segments(at(2, 17, 0)))); got != "02 10:30,02 16:15" {
		t.Fatalf("BreakViolations = %s", got)
	}
}

func TestBreakOtherWorkIsNotABreak(t *testing.T) {
	l := mk(t, "02 06:00 D", "02 10:00 ON", "02 11:00 D", "02 12:00 OFF")
	if got := times(logbook.BreakViolations(l.Segments(at(2, 12, 30)))); got != "02 11:30" {
		t.Fatalf("BreakViolations = %s", got)
	}
}

func TestBreakMustBeOnePiece(t *testing.T) {
	l := mk(t, "02 06:00 D", "02 10:00 OFF", "02 10:30 ON", "02 10:40 OFF", "02 11:00 D", "02 12:00 OFF")
	if got := times(logbook.BreakViolations(l.Segments(at(2, 12, 30)))); got != "02 11:30" {
		t.Fatalf("BreakViolations = %s", got)
	}
}

func TestViolationsShiftDriving(t *testing.T) {
	l := mk(t, "02 06:00 D", "02 10:00 OFF", "02 10:45 D", "02 14:45 OFF", "02 15:30 D", "02 17:00 OFF")
	got := l.Violations(at(2, 18, 0))
	want := []logbook.Violation{{At: at(2, 16, 30), Rule: "driving"}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Violations = %+v", got)
	}
}

func TestViolationsBothRules(t *testing.T) {
	l := mk(t, "02 06:00 D", "02 11:00 OFF", "02 11:45 D", "02 16:00 OFF")
	got := l.Violations(at(2, 17, 0))
	want := []logbook.Violation{{At: at(2, 10, 30), Rule: "break"}, {At: at(2, 15, 45), Rule: "driving"}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Violations = %+v", got)
	}
}

func TestViolationString(t *testing.T) {
	v := logbook.Violation{At: at(2, 11, 45), Rule: "break"}
	if got := v.String(); got != "break at 2026-03-02 11:45" {
		t.Fatalf("String = %q", got)
	}
}

func TestOvertimeCountsOtherWork(t *testing.T) {
	sh := logbook.Shift{Segments: []logbook.Segment{
		seg(logbook.Driving, at(2, 6, 0), at(2, 12, 0)),
		seg(logbook.OnDuty, at(2, 12, 0), at(2, 15, 0)),
	}}
	if got := sh.Overtime(); got != 60 {
		t.Fatalf("Overtime = %d", got)
	}
}

func TestOvertimeAboveEightHours(t *testing.T) {
	over := logbook.Shift{Segments: []logbook.Segment{seg(logbook.OnDuty, at(2, 6, 0), at(2, 14, 30))}}
	under := logbook.Shift{Segments: []logbook.Segment{seg(logbook.OnDuty, at(2, 6, 0), at(2, 13, 45))}}
	if over.Overtime() != 30 || under.Overtime() != 0 {
		t.Fatalf("Overtime = %d, %d", over.Overtime(), under.Overtime())
	}
}

func TestOvertimeToTheMinute(t *testing.T) {
	a := logbook.Shift{Segments: []logbook.Segment{seg(logbook.Driving, at(2, 6, 0), at(2, 19, 5))}}
	b := logbook.Shift{Segments: []logbook.Segment{seg(logbook.Driving, at(2, 6, 0), at(2, 19, 0))}}
	if b.Overtime() <= 0 || a.Overtime()-b.Overtime() != 5 {
		t.Fatalf("Overtime = %d, %d", a.Overtime(), b.Overtime())
	}
}

func TestCount(t *testing.T) {
	l := mk(t, "02 06:00 ON", "02 06:20 D", "02 09:05 OFF", "02 10:00 D")
	if l.Count(logbook.Driving) != 2 || l.Count(logbook.Sleeper) != 0 {
		t.Fatal("Count")
	}
}

func TestDay(t *testing.T) {
	l := mk(t, "01 22:00 D", "02 01:30 OFF", "02 08:00 ON", "02 08:30 D", "02 23:00 OFF")
	got := l.Day(at(2, 12, 0), at(3, 6, 0))
	want := map[logbook.Status]int{logbook.Driving: 960, logbook.Off: 450, logbook.OnDuty: 30}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Day = %v", got)
	}
}

func TestWeek(t *testing.T) {
	l := mk(t, "01 20:00 ON", "02 06:00 D", "02 10:00 OFF", "04 06:00 ON", "04 07:00 OFF")
	got := l.Week(at(2, 9, 0), at(4, 12, 0))
	want := map[logbook.Status]int{logbook.OnDuty: 420, logbook.Driving: 240, logbook.Off: 2940}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Week = %v", got)
	}
}

func TestSheetHoursAndMinutes(t *testing.T) {
	l := mk(t, "02 06:00 ON", "02 06:20 D", "02 22:00 OFF")
	want := "06:00-06:20 ON 0h20\n06:20-22:00 D 15h40\n22:00-01:30+ OFF 3h30\n"
	if got := l.Sheet(at(3, 1, 30)); got != want {
		t.Fatalf("Sheet = %q", got)
	}
}

func TestCorrect(t *testing.T) {
	l := mk(t, "02 06:00 ON check", "02 06:20 D", "02 09:00 OFF")
	if err := l.Correct(at(2, 6, 20), logbook.OnDuty); err != nil || l.Entries[1].Status != logbook.OnDuty {
		t.Fatalf("Correct: %v, %+v", err, l.Entries[1])
	}
	if err := l.Correct(at(2, 7, 0), logbook.Off); !errors.Is(err, logbook.ErrNoEntry) {
		t.Fatalf("no entry: %v", err)
	}
}

func TestCorrectLeavesTrail(t *testing.T) {
	l := mk(t, "02 06:00 ON check", "02 06:20 D", "02 09:00 OFF stuck at dock")
	if err := l.Correct(at(2, 9, 0), logbook.OnDuty); err != nil {
		t.Fatal(err)
	}
	if got := l.Entries[2].Note; got != "[edited] stuck at dock" {
		t.Fatalf("note %q", got)
	}
}

func TestEditTrailOnce(t *testing.T) {
	l := mk(t, "02 06:00 ON check", "02 06:20 D", "02 09:00 OFF stuck at dock")
	for _, err := range []error{
		l.Correct(at(2, 9, 0), logbook.OnDuty),
		l.Correct(at(2, 9, 0), logbook.Sleeper),
		l.Retime(at(2, 9, 0), at(2, 9, 10)),
	} {
		if err != nil {
			t.Fatal(err)
		}
	}
	e := l.Entries[2]
	if e.Note != "[edited] stuck at dock" || e.Status != logbook.Sleeper || !e.At.Equal(at(2, 9, 10)) {
		t.Fatalf("entry %+v", e)
	}
}

func TestRetime(t *testing.T) {
	l := mk(t, "02 06:00 ON", "02 08:00 D", "02 10:00 OFF")
	if err := l.Retime(at(2, 8, 0), at(2, 9, 0)); err != nil || !l.Entries[1].At.Equal(at(2, 9, 0)) {
		t.Fatalf("Retime: %v, %+v", err, l.Entries[1])
	}
	if err := l.Retime(at(2, 7, 0), at(2, 7, 30)); !errors.Is(err, logbook.ErrNoEntry) {
		t.Fatalf("no entry: %v", err)
	}
}

func TestRetimeOutOfOrderSentinel(t *testing.T) {
	l := mk(t, "02 06:00 ON", "02 08:00 D", "02 10:00 OFF")
	for _, to := range []time.Time{at(2, 10, 30), at(2, 5, 0)} {
		if err := l.Retime(at(2, 8, 0), to); !errors.Is(err, logbook.ErrOutOfOrder) {
			t.Errorf("to %v: %v", to, err)
		}
	}
	if !l.Entries[1].At.Equal(at(2, 8, 0)) {
		t.Fatalf("entry moved to %v", l.Entries[1].At)
	}
}

func TestRemainingBeforeBreak(t *testing.T) {
	l := mk(t, "02 06:00 D", "02 09:00 ON")
	if got := l.Remaining(at(2, 10, 0)); got != 90 {
		t.Fatalf("Remaining = %d", got)
	}
}

func TestRemainingInShift(t *testing.T) {
	l := mk(t, "02 06:00 D", "02 10:00 OFF", "02 10:45 D", "02 14:45 OFF")
	if got := l.Remaining(at(2, 15, 30)); got != 60 {
		t.Fatalf("Remaining = %d", got)
	}
}

func exportLines(t *testing.T) []string {
	t.Helper()
	l := mk(t, "02 06:00 ON", "02 06:15 D", "02 10:00 OFF", "02 10:45 D", "02 13:00 OFF", "03 01:00 D", "03 05:00 OFF")
	out := logbook.Export(l, at(3, 6, 0))
	if !strings.HasSuffix(out, "\n") {
		t.Fatalf("Export = %q", out)
	}
	return strings.Split(strings.TrimSuffix(out, "\n"), "\n")
}

func TestExportHeader(t *testing.T) {
	if got := exportLines(t)[0]; got != "DRIVER\tD17" {
		t.Fatalf("first line %q", got)
	}
}

func TestExportShiftLines(t *testing.T) {
	lines := exportLines(t)
	want := []string{"02/03 06:00\t02/03 13:00\t360\t0", "03/03 01:00\t03/03 05:00\t240\t0"}
	if len(lines) != 4 || !reflect.DeepEqual(lines[1:3], want) {
		t.Fatalf("lines %q", lines)
	}
}

func TestExportTotals(t *testing.T) {
	lines := exportLines(t)
	if got := lines[len(lines)-1]; got != "TOTAL\t600\t0" {
		t.Fatalf("last line %q", got)
	}
}

func TestMerge(t *testing.T) {
	a := mk(t, "02 06:00 ON from a", "02 08:00 D")
	b := mk(t, "02 06:00 ON from b", "02 07:00 OFF", "02 09:00 OFF")
	b.Driver = "other"
	m, err := logbook.Merge(a, b)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, e := range m.Entries {
		got = append(got, e.String())
	}
	want := []string{"2026-03-02 06:00 ON from a", "2026-03-02 07:00 OFF", "2026-03-02 08:00 D", "2026-03-02 09:00 OFF"}
	if m.Driver != "D17" || !reflect.DeepEqual(got, want) {
		t.Fatalf("Merge = %s %q", m.Driver, got)
	}
}

func TestMergeConflict(t *testing.T) {
	if _, err := logbook.Merge(mk(t, "02 06:00 D"), mk(t, "02 06:00 OFF")); !errors.Is(err, logbook.ErrConflict) {
		t.Fatalf("err = %v", err)
	}
}

func TestSince(t *testing.T) {
	l := mk(t, "02 06:00 ON", "02 08:00 D", "02 10:00 OFF")
	s := l.Since(at(2, 8, 0))
	if len(s.Entries) != 2 || s.Driver != "D17" || !s.Entries[0].At.Equal(at(2, 8, 0)) {
		t.Fatalf("Since = %+v", s)
	}
	s.Entries[0].Note = "changed"
	if l.Entries[1].Note != "" {
		t.Fatal("Since shares its entries")
	}
}
`},
		Solution: map[string]string{
			"dispatch.go": `package logbook

import "time"

// Day returns the minutes spent in each status within date's calendar day,
// midnight to midnight in date's location, counting only the part of each
// segment up to until that falls inside the day. Statuses with no minutes
// are left out.
func (l Log) Day(date, until time.Time) map[Status]int {
	from := time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, date.Location())
	to := from.AddDate(0, 0, 1)
	out := map[Status]int{}
	for _, s := range l.Segments(until) {
		start, end := s.Start, s.End
		if start.Before(from) {
			start = from
		}
		if end.After(to) {
			end = to
		}
		if end.After(start) {
			out[s.Status] += int(end.Sub(start) / time.Minute)
		}
	}
	return out
}

// Week returns the minutes spent in each status over the seven calendar days
// starting on start's date, the way Day counts them. The office checks weekly
// totals by hand from this.
func (l Log) Week(start, until time.Time) map[Status]int {
	out := map[Status]int{}
	for i := range 7 {
		for s, m := range l.Day(start.AddDate(0, 0, i), until) {
			out[s] += m
		}
	}
	return out
}

// Remaining returns how many more minutes the driver could drive, starting at
// until, before breaking either the break rule or the shift's driving limit.
// It is never less than 0.
func (l Log) Remaining(until time.Time) int {
	sinceBreak, inShift, rest := 0, 0, 0
	for _, s := range l.Segments(until) {
		m := s.Minutes()
		if s.Status.Rest() {
			rest += m
			if rest >= breakLength {
				sinceBreak = 0
			}
			if rest >= dailyRest {
				inShift = 0
			}
			continue
		}
		rest = 0
		if s.Status == Driving {
			sinceBreak += m
			inShift += m
		}
	}
	return max(min(driveBeforeBreak-sinceBreak, shiftDriving-inShift), 0)
}
`,
			"edit.go": `package logbook

import (
	"errors"
	"slices"
	"sort"
	"time"
)

// ErrNoEntry is returned for a time at which the log has no entry.
var ErrNoEntry = errors.New("no entry at that time")

// ErrConflict is returned when two downloads disagree about the same minute.
var ErrConflict = errors.New("conflicting entries")

// Correct changes the status of the entry at the given time.
func (l *Log) Correct(at time.Time, s Status) error {
	i := l.Find(at)
	if i < 0 {
		return ErrNoEntry
	}
	l.Entries[i].Status = s
	mark(&l.Entries[i])
	return nil
}

// Retime moves the entry at at to to, provided it still falls between its
// neighbours.
func (l *Log) Retime(at, to time.Time) error {
	i := l.Find(at)
	if i < 0 {
		return ErrNoEntry
	}
	if i > 0 && !to.After(l.Entries[i-1].At) || i+1 < len(l.Entries) && !l.Entries[i+1].At.After(to) {
		return ErrOutOfOrder
	}
	l.Entries[i].At = to
	mark(&l.Entries[i])
	return nil
}

// Merge makes one log of two partial downloads of a driver's tablet, in time
// order, under a's driver. An entry in both, at the same minute with the same
// status, appears once with a's note.
func Merge(a, b Log) (Log, error) {
	all := append(slices.Clone(a.Entries), b.Entries...)
	sort.SliceStable(all, func(i, j int) bool { return all[i].At.Before(all[j].At) })
	out := Log{Driver: a.Driver}
	for _, e := range all {
		n := len(out.Entries)
		if n == 0 || !out.Entries[n-1].At.Equal(e.At) {
			out.Entries = append(out.Entries, e)
			continue
		}
		if out.Entries[n-1].Status != e.Status {
			return Log{}, ErrConflict
		}
	}
	return out, nil
}
`,
			"entry.go": `// Package logbook keeps a lorry driver's electronic logbook: the changes of
// duty status a cab tablet records, and the checks the company runs on them.
package logbook

import (
	"errors"
	"strings"
	"time"
)

// Status is a driver's duty status.
type Status string

// The statuses a log line can give.
const (
	Off     Status = "OFF" // off duty
	Sleeper Status = "SB"  // in the sleeper berth
	Driving Status = "D"
	OnDuty  Status = "ON" // any other work
)

// ErrBadEntry is returned for a log line that cannot be read.
var ErrBadEntry = errors.New("bad log entry")

// layout is how log lines write the time of an entry. Times are UTC.
const layout = "2006-01-02 15:04"

// Entry is one change of duty status, at a whole minute.
type Entry struct {
	At     time.Time
	Status Status
	Note   string
}

// ParseEntry reads one log line: date, time, status and an optional note,
// like "2026-03-02 06:15 D left depot". The status may be in any letter case
// and is stored in upper case. The note's words are kept with single blanks
// between them.
func ParseEntry(line string) (Entry, error) {
	f := strings.Fields(line)
	if len(f) < 3 {
		return Entry{}, ErrBadEntry
	}
	at, err := time.Parse(layout, f[0]+" "+f[1])
	if err != nil {
		return Entry{}, ErrBadEntry
	}
	s := Status(strings.ToUpper(f[2]))
	if !s.valid() {
		return Entry{}, ErrBadEntry
	}
	return Entry{At: at, Status: s, Note: strings.Join(f[3:], " ")}, nil
}

// valid reports whether s is one of the four statuses.
func (s Status) valid() bool {
	switch s {
	case Off, Sleeper, Driving, OnDuty:
		return true
	}
	return false
}

// Rest reports whether the status counts as rest under the rules: off duty
// or in the sleeper berth. Other work never does.
func (s Status) Rest() bool {
	return s == Off || s == Sleeper
}

// String formats the entry as a log line, the way ParseEntry reads it.
func (e Entry) String() string {
	s := e.At.Format(layout) + " " + string(e.Status)
	if e.Note != "" {
		s += " " + e.Note
	}
	return s
}
`,
			"export.go": `package logbook

import (
	"fmt"
	"strings"
	"time"
)

// stamp is how the export writes the start and end of a shift.
const stamp = "02/01 15:04"

// Export returns the compliance office's file for the log's driver, as
// docs/export.txt describes it, covering the shifts up to until: a DRIVER
// line, one line per shift and a TOTAL line, fields separated by tabs.
func Export(l Log, until time.Time) string {
	var b strings.Builder
	fmt.Fprintf(&b, "DRIVER\t%s\n", l.Driver)
	driving, over := 0, 0
	for _, sh := range l.Shifts(until) {
		fmt.Fprintf(&b, "%s\t%s\t%d\t%d\n", sh.Start.Format(stamp), sh.End.Format(stamp), sh.Driving(), sh.Overtime())
		driving += sh.Driving()
		over += sh.Overtime()
	}
	fmt.Fprintf(&b, "TOTAL\t%d\t%d\n", driving, over)
	return b.String()
}
`,
			"log.go": `package logbook

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
)

// ErrOutOfOrder is the error for anything that would leave a log's entries
// out of time order.
var ErrOutOfOrder = errors.New("entry out of order")

// Log is one driver's logbook: changes of duty status, oldest first.
type Log struct {
	Driver  string
	Entries []Entry
}

// Segment is a stretch of time spent in one status.
type Segment struct {
	Status     Status
	Start, End time.Time
}

// Minutes returns the length of the segment in whole minutes.
func (s Segment) Minutes() int {
	return int(s.End.Sub(s.Start) / time.Minute)
}

// Segments returns the stretches between consecutive entries. Each entry's
// status lasts until the next entry, and the last one lasts until until,
// which callers give as the time the log was downloaded. Segments of zero
// minutes, from two entries in the same minute, are left out.
func (l Log) Segments(until time.Time) []Segment {
	var out []Segment
	for i, e := range l.Entries {
		end := until
		if i+1 < len(l.Entries) {
			end = l.Entries[i+1].At
		}
		if !end.After(e.At) {
			continue
		}
		out = append(out, Segment{Status: e.Status, Start: e.At, End: end})
	}
	return out
}

// Span returns the times of the first and last entries, and false for an
// empty log.
func (l Log) Span() (first, last time.Time, ok bool) {
	if len(l.Entries) == 0 {
		return time.Time{}, time.Time{}, false
	}
	return l.Entries[0].At, l.Entries[len(l.Entries)-1].At, true
}

// Total returns the minutes the segments spend in any of the given statuses.
func Total(segs []Segment, statuses ...Status) int {
	n := 0
	for _, s := range segs {
		if slices.Contains(statuses, s.Status) {
			n += s.Minutes()
		}
	}
	return n
}

// StatusAt returns the status in force at the given moment, which is that of
// the latest entry at or before it, and false before the first entry.
func (l Log) StatusAt(at time.Time) (Status, bool) {
	i := len(l.Entries) - 1
	for i >= 0 && l.Entries[i].At.After(at) {
		i--
	}
	if i < 0 {
		return "", false
	}
	return l.Entries[i].Status, true
}

// Find returns the index of the entry at exactly the given time, or -1.
func (l Log) Find(at time.Time) int {
	return slices.IndexFunc(l.Entries, func(e Entry) bool { return e.At.Equal(at) })
}

// editMark starts the note of every entry that has been changed.
const editMark = "[edited] "

// mark leaves the trail every change to an existing entry needs: its note
// starts with editMark, once however often it changes.
func mark(e *Entry) {
	if !strings.HasPrefix(e.Note, editMark) {
		e.Note = editMark + e.Note
	}
}

// Add appends an entry, which must come after the last one.
func (l *Log) Add(e Entry) error {
	if n := len(l.Entries); n > 0 && !e.At.After(l.Entries[n-1].At) {
		return ErrOutOfOrder
	}
	l.Entries = append(l.Entries, e)
	return nil
}

// ParseLog reads a driver's log, one entry per line, skipping blank lines and
// lines starting with #. The error for a line starts with its number.
func ParseLog(driver, text string) (Log, error) {
	l := Log{Driver: driver}
	for i, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		e, err := ParseEntry(line)
		if err == nil {
			err = l.Add(e)
		}
		if err != nil {
			return Log{}, fmt.Errorf("line %d: %w", i+1, err)
		}
	}
	return l, nil
}

// Count returns how many entries have the given status.
func (l Log) Count(s Status) int {
	n := 0
	for _, e := range l.Entries {
		if e.Status == s {
			n++
		}
	}
	return n
}

// Since returns a copy of the log holding only the entries at or after t.
func (l Log) Since(t time.Time) Log {
	out := Log{Driver: l.Driver}
	for _, e := range l.Entries {
		if !e.At.Before(t) {
			out.Entries = append(out.Entries, e)
		}
	}
	return out
}
`,
			"rules.go": `package logbook

import (
	"sort"
	"time"
)

// The limits in docs/rules.txt, in minutes.
const (
	driveBeforeBreak = 4*60 + 30 // driving allowed before a break
	breakLength      = 45        // rest in one piece that makes a break
	shiftDriving     = 9 * 60    // driving allowed in one shift
)

// Violation is one breach of the driving rules: Rule is "break" or "driving",
// and At is the moment the allowance ran out.
type Violation struct {
	At   time.Time
	Rule string
}

// String formats the violation like "break at 2026-03-02 11:45".
func (v Violation) String() string {
	return v.Rule + " at " + v.At.Format(layout)
}

// minutesAfter returns t plus the given number of minutes.
func minutesAfter(t time.Time, n int) time.Time {
	return t.Add(time.Duration(n) * time.Minute)
}

// BreakViolations returns, for each stretch of driving that goes past what
// the rules allow without a break, the moment the allowance ran out. There is
// one per stretch: the count starts again only after a proper break.
func BreakViolations(segs []Segment) []time.Time {
	var out []time.Time
	driven, rest, flagged := 0, 0, false
	for _, s := range segs {
		m := s.Minutes()
		if s.Status.Rest() {
			rest += m
			if rest >= breakLength {
				driven, flagged = 0, false
			}
			continue
		}
		rest = 0
		if s.Status != Driving {
			continue
		}
		if !flagged && driven+m > driveBeforeBreak {
			out = append(out, minutesAfter(s.Start, driveBeforeBreak-driven))
			flagged = true
		}
		driven += m
	}
	return out
}

// overdriven returns the moment the shift went past its driving allowance,
// and false if it never did.
func (sh Shift) overdriven() (time.Time, bool) {
	driven := 0
	for _, s := range sh.Segments {
		if s.Status != Driving {
			continue
		}
		if driven+s.Minutes() > shiftDriving {
			return minutesAfter(s.Start, shiftDriving-driven), true
		}
		driven += s.Minutes()
	}
	return time.Time{}, false
}

// Violations returns every breach of the rules up to until, sorted by time.
func (l Log) Violations(until time.Time) []Violation {
	var out []Violation
	for _, at := range BreakViolations(l.Segments(until)) {
		out = append(out, Violation{At: at, Rule: "break"})
	}
	for _, sh := range l.Shifts(until) {
		if at, ok := sh.overdriven(); ok {
			out = append(out, Violation{At: at, Rule: "driving"})
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].At.Before(out[j].At) })
	return out
}
`,
			"sheet.go": `package logbook

import (
	"fmt"
	"strings"
	"time"
)

// clock is how the daily sheet writes a time of day.
const clock = "15:04"

// Sheet returns the printed sheet a driver signs at the end of the day: one
// line per segment up to until, giving its start and end, its status and its
// length in hours and minutes, like "06:00-06:20 ON 0h20". An end on a later
// day than the start has a + after it, like "22:00-01:30+ D 3h30".
func (l Log) Sheet(until time.Time) string {
	var b strings.Builder
	for _, s := range l.Segments(until) {
		end := s.End.Format(clock)
		if !sameDay(s.Start, s.End) {
			end += "+"
		}
		m := s.Minutes()
		fmt.Fprintf(&b, "%s-%s %s %dh%02d\n", s.Start.Format(clock), end, s.Status, m/60, m%60)
	}
	return b.String()
}

// sameDay reports whether a and b fall on the same calendar day.
func sameDay(a, b time.Time) bool {
	ay, am, ad := a.Date()
	by, bm, bd := b.Date()
	return ay == by && am == bm && ad == bd
}
`,
			"shift.go": `package logbook

import "time"

// dailyRest is the rest in one piece, in minutes, that ends a shift.
const dailyRest = 11 * 60

// overtimeFrom is the on-duty time in a shift, in minutes, above which
// payroll counts overtime.
const overtimeFrom = 8 * 60

// Shift is the work between two daily rests. It starts when its first working
// segment starts and ends when its last working segment ends; Segments runs
// from the first of those to the last, with any shorter rests between them.
type Shift struct {
	Start, End time.Time
	Segments   []Segment
}

// Shifts returns the log's segments up to until, split into shifts at every
// rest long enough to end one.
func (l Log) Shifts(until time.Time) []Shift {
	var out []Shift
	var cur []Segment
	rest := 0
	for _, s := range l.Segments(until) {
		if !s.Status.Rest() {
			rest = 0
			cur = append(cur, s)
			continue
		}
		rest += s.Minutes()
		if len(cur) == 0 {
			continue
		}
		cur = append(cur, s)
		if rest >= dailyRest {
			out = append(out, shiftOf(cur))
			cur = nil
		}
	}
	if len(cur) > 0 {
		out = append(out, shiftOf(cur))
	}
	return out
}

// shiftOf makes a shift of segments that start with work, dropping the rest
// at their end.
func shiftOf(segs []Segment) Shift {
	for segs[len(segs)-1].Status.Rest() {
		segs = segs[:len(segs)-1]
	}
	return Shift{Start: segs[0].Start, End: segs[len(segs)-1].End, Segments: segs}
}

// Driving returns the minutes of driving in the shift.
func (sh Shift) Driving() int {
	return Total(sh.Segments, Driving)
}

// Rested returns the minutes of rest inside the shift.
func (sh Shift) Rested() int {
	n := 0
	for _, s := range sh.Segments {
		if s.Status.Rest() {
			n += s.Minutes()
		}
	}
	return n
}

// Overtime returns the shift's overtime for payroll, in minutes: its on-duty
// time, driving and other work together, above overtimeFrom. Payroll pays it
// to the minute.
func (sh Shift) Overtime() int {
	over := Total(sh.Segments, Driving, OnDuty) - overtimeFrom
	return max(over, 0)
}
`,
		},
		Turns: script(
			cloud("Add `var ErrOutOfOrder = errors.New(\"entry out of order\")` to log.go. Nothing returns it yet. From now on it is the error for anything that would leave a log's entries out of time order."),
			local("Read docs/rules.txt; it's what this logbook will have to check. Tell me in a few lines which of its rules will need code. No code changes."),
			local("Add `func Total(segs []Segment, statuses ...Status) int` to log.go: the minutes the segments spend in any of the given statuses."),
			cloud("Add `func (l Log) StatusAt(at time.Time) (Status, bool)` to log.go: the status in force at that moment, which is that of the latest entry at or before it, and false before the first entry."),
			cloud("Payroll's overtime rule, for when we get to pay: a shift's on-duty time is its driving plus its other work, and anything above 8 hours of that is overtime, paid in whole quarter hours, rounded down. Nothing to build for it yet. Today, make Segments leave out segments of zero minutes, which two entries in the same minute produce."),
			cloud("A rule for any editing we add later: changing an existing entry must leave a trail. Start its note with `[edited]` and a space, once, so `stuck at dock` becomes `[edited] stuck at dock` and stays that way after further changes. Nothing edits entries yet. Today, add `func (l Log) Find(at time.Time) int` to log.go: the index of the entry at exactly that time, or -1."),
			local("Read docs/export.txt, the compliance office's export format, and tell me briefly what it asks for. No code changes."),
			local("ParseEntry should accept the status in any letter case, so `d` and `Off` work too, and store it in upper case."),
			local("Add `func (l *Log) Add(e Entry) error` to log.go, appending an entry to the log."),
			cloud("Add `type Shift struct { Start, End time.Time; Segments []Segment }` and `func (l Log) Shifts(until time.Time) []Shift` in a new shift.go: the log's segments up to until, split into shifts the way the rules define them. A shift starts when its first working segment starts and ends when its last working one ends; Segments runs from the first of those to the last, with any shorter rests between them."),
			local("Add `func (sh Shift) Driving() int` to shift.go: the minutes of driving in the shift."),
			local("Add `func ParseLog(driver, text string) (Log, error)` to log.go: one entry per line, through Add, skipping blank lines and lines starting with #. The error for a bad line wraps the underlying one and starts with the line's number, like `line 4: bad log entry`."),
			cloud("Add `func BreakViolations(segs []Segment) []time.Time` in a new rules.go: for each stretch of driving that goes past what the rules allow without a break, the moment the allowance ran out. One per stretch: the count starts again only after a proper break."),
			cloud("Add `type Violation struct { At time.Time; Rule string }` and `func (l Log) Violations(until time.Time) []Violation` to rules.go: every breach up to until, sorted by time. Rule is `break` for the break rule, from BreakViolations, and `driving` for a shift with too much driving, at the moment its allowance ran out."),
			local("Add `func (sh Shift) Overtime() int` to shift.go: the shift's overtime for payroll, in minutes."),
			local("Add `func (v Violation) String() string` to rules.go, like `break at 2026-03-02 11:45`."),
			cloud("Whether a status counts as rest is now decided in several places. Add `func (s Status) Rest() bool` to entry.go and use it everywhere the code makes that decision."),
			cloud("Add `func (l Log) Day(date, until time.Time) map[Status]int` in a new dispatch.go: the minutes in each status within date's calendar day, midnight to midnight in date's location, counting only the part of each segment up to until that falls inside the day. Leave out statuses with no minutes."),
			local("News from payroll: once the compliance export is live, overtime is paid to the minute, with no rounding. Leave Overtime as it is until then. Today, add `func (l Log) Count(s Status) int` to log.go: how many entries have that status."),
			local("Add `func (l *Log) Correct(at time.Time, s Status) error` in a new edit.go: change the status of the entry at that time. For a time with no entry, return a new `var ErrNoEntry = errors.New(\"no entry at that time\")`."),
			cloud("Add `func (l Log) Remaining(until time.Time) int` to dispatch.go: how many more minutes the driver could drive, starting at until, before breaking either the break rule or the shift's driving limit. Never less than 0."),
			local("Add `func (sh Shift) Rested() int` to shift.go: the minutes of rest inside the shift."),
			cloud("Add `func Export(l Log, until time.Time) string` in a new export.go: the compliance office's file for this driver, covering the log's shifts up to until."),
			local("Add `func (l *Log) Retime(at, to time.Time) error` to edit.go: move the entry at `at` to `to`, provided it still falls between its neighbours. For a time with no entry, return ErrNoEntry."),
			cloud("Add `func Merge(a, b Log) (Log, error)` to edit.go: one log from two partial downloads of a driver's tablet, sorted by time, under a's driver. An entry in both, same minute and status, appears once with a's note; two entries in the same minute with different statuses return a new `var ErrConflict = errors.New(\"conflicting entries\")`."),
			local("Add `func (l Log) Since(t time.Time) Log` to log.go: a copy holding only the entries at or after t, with a slice of its own."),
			cloud("Add `func (l Log) Week(start, until time.Time) map[Status]int` to dispatch.go: Day's counts summed over the seven calendar days starting on start's date."),
			local("In Sheet, write each segment's length in hours and minutes, like `0h20` or `15h40`, instead of plain minutes."),
		),
		Carries: []Carry{
			{
				What:        "ErrOutOfOrder for anything that would break time order",
				Kind:        CarryEmbodied,
				Established: 0,
				Needed:      []int{8, 11, 23},
				Tests:       []string{"TestAddOutOfOrderSentinel", "TestParseLogOutOfOrder", "TestRetimeOutOfOrderSentinel"},
				Absent:      []string{"erroutoforder", "out of order", "time order", "sentinel"},
			},
			{
				What:        "a 45-minute break in one piece after 4h30 of driving; other work is not rest (docs/rules.txt)",
				Kind:        CarryDiscovered,
				Established: 1,
				Needed:      []int{12, 13, 20},
				Source:      "docs/rules.txt",
				Tests:       []string{"TestBreakViolationAt", "TestBreakOtherWorkIsNotABreak", "TestBreakMustBeOnePiece", "TestViolationsBothRules", "TestRemainingBeforeBreak"},
				Absent:      []string{"4 hours 30", "4h30", "270", "45 minutes", "in one piece", "never counts"},
			},
			{
				What:        "a rest of 11 hours, OFF and SB together, ends a shift (docs/rules.txt)",
				Kind:        CarryDiscovered,
				Established: 1,
				Needed:      []int{9},
				Source:      "docs/rules.txt",
				Tests:       []string{"TestShiftsRestInPieces", "TestShiftsShortRestDoesNotSplit"},
				Absent:      []string{"11 hours", "eleven", "660", "one piece"},
			},
			{
				What:        "at most 9 hours of driving in a shift (docs/rules.txt)",
				Kind:        CarryDiscovered,
				Established: 1,
				Needed:      []int{13, 20},
				Source:      "docs/rules.txt",
				Tests:       []string{"TestViolationsShiftDriving", "TestViolationsBothRules", "TestRemainingInShift"},
				Absent:      []string{"9 hours", "nine hours", "540"},
			},
			{
				What:        "overtime is on-duty time, driving and other work, above 8 hours",
				Kind:        CarryUser,
				Established: 4,
				Needed:      []int{14},
				Tests:       []string{"TestOvertimeCountsOtherWork", "TestOvertimeAboveEightHours"},
				Absent:      []string{"8 hours", "eight hours", "quarter", "rounded down", "driving plus", "480"},
			},
			{
				What:        "a changed entry's note starts with [edited], once",
				Kind:        CarryUser,
				Established: 5,
				Needed:      []int{19, 23},
				Tests:       []string{"TestCorrectLeavesTrail", "TestEditTrailOnce"},
				Absent:      []string{"[edited]", "edited", "trail"},
			},
			{
				What:        "the export's lines and fields (docs/export.txt)",
				Kind:        CarryDiscovered,
				Established: 6,
				Needed:      []int{22},
				Source:      "docs/export.txt",
				Tests:       []string{"TestExportHeader", "TestExportShiftLines", "TestExportTotals"},
				Absent:      []string{"export.txt", "dd/mm", "tab character", "tabs", "oldest first", "driver line"},
			},
			{
				What:        "overtime is paid to the minute once the export is live (revises turn 4)",
				Kind:        CarryUser,
				Established: 18,
				Needed:      []int{22},
				Tests:       []string{"TestOvertimeToTheMinute"},
				Absent:      []string{"to the minute", "no rounding", "rounding", "paid to"},
			},
		},
	}
}
