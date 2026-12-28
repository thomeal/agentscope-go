package s2

func long3C04() Task {
	return Task{
		ID:     "s2-long3-c04-outage-crews",
		Set:    "long",
		System: system("a power network's outage crew dispatcher"),
		Turns: script(
			local("Add `var ErrNoCrew = errors.New(\"no crew can take the job\")` to crew.go. Nothing returns it yet. From now on it is the error whenever no crew is able to take a job."),
			cloud("Read docs/priority.txt; crews will take waiting jobs in its order. Tell me in a few lines how it ranks two jobs. No code changes."),
			cloud("For travel times, when we need them: crews average 36 km/h door to door, and a journey's time is rounded up to whole minutes. Nothing computes travel yet. Today, add `func (j Job) Open() bool` and `func OpenJobs(jobs []Job) []Job` to job.go: whether a job still waits for restoration, and the jobs that do, in their original order."),
			local("Read docs/safety.txt, the crews' working-time and safety rules, and tell me briefly which of them limit which crew we can send and when. No code changes."),
			local("Add `func ParseJobs(text string) ([]Job, error)` to job.go: one job per line, skipping blank lines and lines starting with #. A bad line's error wraps the underlying one and starts with its line number, like `line 2: bad job line`."),
			cloud("A rule for customer ETAs, for when we send them: the later of the crew's arrival and 45 minutes after we send the ETA, rounded up to a whole quarter hour. Nothing sends ETAs yet. Today, add `func (f Feeders) Load(jobs []Job) map[string]int` to feeder.go: the customers off supply on each of f's feeders from open jobs, leaving out feeders with none."),
			cloud("Add `func (j *Job) Restore(at time.Time, crew string) error` to job.go: record that the crew restored the job at that moment. Restoring a job that is already restored, or at a moment before it was reported, returns a new `var ErrRestore = errors.New(\"cannot restore job\")` and changes nothing."),
			local("How to choose between crews, when we get to it: send the one that can arrive first, and between crews arriving at the same moment, the one with less time on duty. Nothing chooses crews yet. Today, add `func (c Crew) String() string` to crew.go, writing the crew back the way ParseCrew reads it."),
			local("Read docs/report.txt, the daily restoration report the control room files, and tell me briefly what goes in it. No code changes."),
			local("Add `func Queue(jobs []Job, f Feeders) []Job` in a new queue.go: the open jobs in the order crews should take them."),
			local("Add `func Travel(from, to Point) time.Duration` in a new travel.go: how long a crew takes to drive between two points."),
			cloud("Add `func (c Crew) Qualified(j Job, f Feeders) bool` to crew.go: whether the safety rules let the crew work on the job."),
			local("Add `func (c Crew) Arrive(j Job) time.Time` to crew.go: when the crew can be at the job's site, setting off from where it is once it is free."),
			cloud("Add `func (c Crew) Fits(j Job) bool` to crew.go: whether the crew, going to the job once free, can finish it within its current duty period."),
			local("Add `func ETA(j Job, arrival, sent time.Time) time.Time` in a new eta.go: the ETA to give the job's customers when we send it at sent, for a crew arriving at arrival."),
			cloud("Add `func Best(j Job, crews []Crew, f Feeders) (int, error)` in a new dispatch.go: the index of the crew to send to the job, among those the safety rules allow that can finish it in their duty period, chosen the way I said."),
			cloud("Add `type Assignment struct { Job, Crew string; Arrive time.Time }` and `func Dispatch(jobs []Job, crews []Crew, f Feeders) ([]Assignment, []Job)` to dispatch.go: take the open jobs in queue order and send each the best crew, which is then at the job's site and free once the repair is done. Return the assignments in that order and the jobs no crew could take, leaving the crews passed in unchanged."),
			cloud("Heads-up from the regulator: once customer notices begin, a job with a wire down gets no padding, so its ETA is the crew's arrival rounded as usual. Leave ETA as it is until then. Today, add `func (a Assignment) String() string` to dispatch.go, like `J1042 C3 07:25`, the arrival as hours and minutes."),
			local("Add `func (c *Crew) StandDown()` to crew.go: start the crew's next duty period after the rest the safety rules require, once its current work is done."),
			cloud("Jobs without a repair estimate now get a default in more than one place. Add `func (j Job) Estimate() time.Duration` to job.go, the repair time to plan for, and use it everywhere the code needs one."),
			local("Add `func Restored(jobs []Job, day time.Time) []Job` in a new report.go: the jobs restored on day's calendar date, in the order they were restored."),
			cloud("Add `func Report(day time.Time, jobs []Job) string` to report.go: the control room's daily restoration report for day's calendar date."),
			local("Add `func (f Feeders) Critical() []string` to feeder.go: the IDs of the critical feeders, sorted."),
			cloud("Add `func Quote(j Job, crews []Crew, f Feeders, sent time.Time) (time.Time, error)` to eta.go: the ETA to give the job's customers if we sent the best crew now, at sent."),
			local("Customer notices begin with this change. Add `func Notice(j Job, eta time.Time) string` to eta.go, like `J1042: power back by 10:15`."),
			cloud("Add `func Duplicates(jobs []Job) [][2]string` in a new merge.go: pairs of open jobs on one feeder whose sites are at most 200 m apart by road, likely one fault reported twice. Give each pair once, the job reported first on the left (the lower ID on a tie), and sort the pairs by the left job's report time, then the left ID, then the right ID."),
			local("In ParseFeeders, refuse with ErrBadFeeder a feeder whose voltage is not positive."),
		),
		Files: map[string]string{
			"crew.go": `package outage

import (
	"errors"
	"strconv"
	"strings"
	"time"
)

// ErrBadCrew is returned for a crew line that cannot be read.
var ErrBadCrew = errors.New("bad crew line")

// Crew is one field crew.
type Crew struct {
	ID      string
	Size    int       // people in the crew
	At      Point     // where the crew is, or will be once it is free
	Free    time.Time // when it finishes the work it already has
	OnSince time.Time // when its current duty period began
}

// ParseCrew reads one crew line: ID, size, position, the time it is free
// and the start of its duty period, separated by blanks, like
// "C3 2 0,0 2026-01-19T07:00 2026-01-19T05:00".
func ParseCrew(line string) (Crew, error) {
	f := strings.Fields(line)
	if len(f) != 5 {
		return Crew{}, ErrBadCrew
	}
	size, err := strconv.Atoi(f[1])
	if err != nil || size < 1 {
		return Crew{}, ErrBadCrew
	}
	at, err := ParsePoint(f[2])
	if err != nil {
		return Crew{}, ErrBadCrew
	}
	free, err := time.Parse(stamp, f[3])
	if err != nil {
		return Crew{}, ErrBadCrew
	}
	since, err := time.Parse(stamp, f[4])
	if err != nil || since.After(free) {
		return Crew{}, ErrBadCrew
	}
	return Crew{ID: f[0], Size: size, At: at, Free: free, OnSince: since}, nil
}
`,
			"crew_test.go": `package outage

import (
	"errors"
	"testing"
	"time"
)

func TestParseCrewFields(t *testing.T) {
	c, err := ParseCrew("C3 2 0,0 2026-01-19T07:00 2026-01-19T05:00")
	if err != nil {
		t.Fatal(err)
	}
	if c.ID != "C3" || c.Size != 2 || c.At != (Point{}) ||
		!c.Free.Equal(time.Date(2026, 1, 19, 7, 0, 0, 0, time.UTC)) ||
		!c.OnSince.Equal(time.Date(2026, 1, 19, 5, 0, 0, 0, time.UTC)) {
		t.Fatalf("got %+v", c)
	}
}

func TestParseCrewRefuses(t *testing.T) {
	for _, line := range []string{
		"C3 2 0,0 2026-01-19T07:00",
		"C3 0 0,0 2026-01-19T07:00 2026-01-19T05:00",
		"C3 2 depot 2026-01-19T07:00 2026-01-19T05:00",
		"C3 2 0,0 07:00 2026-01-19T05:00",
		"C3 2 0,0 2026-01-19T07:00 2026-01-19T08:00",
	} {
		if _, err := ParseCrew(line); !errors.Is(err, ErrBadCrew) {
			t.Errorf("%q: %v", line, err)
		}
	}
}
`,
			"docs/priority.txt": `Dispatch order

When more than one job is waiting, crews take them in this order:

1. A job with a wire down comes before any other job. A wire down is a
   danger to the public until a crew makes it safe.
2. Then jobs on a critical feeder, one that serves a hospital, a water
   works or a care home.
3. Then the job with the most customers off supply.
4. Then the job that was reported first.
5. Then the lower job ID, compared as text.

Restored jobs are not waiting and take no place in the order.
`,
			"docs/report.txt": `Daily restoration report

The control room files one report per calendar day. It covers the jobs
restored that day, in the order they were restored, one line per job, with
five fields separated by commas:

    the job ID
    the feeder ID
    the customers restored, which are the job's customers off supply
    the minutes they were off, from the job's report to its restoration,
    rounded down to whole minutes
    the crew that restored it

The last line has four fields, again separated by commas: the word TOTAL,
the number of jobs, the customers restored, and the customer minutes lost,
which is the sum over the jobs of their customers times their minutes off.

The report has no spaces, and every line ends with a newline. A day with
no restorations still has its TOTAL line.
`,
			"docs/safety.txt": `Crew working time and safety

Duty. A crew may be on duty for at most 14 hours in a row, counted from the
start of its duty period, travel included. It may not start a job that it
cannot finish within that time. When a job has no repair estimate, plan for
3 hours.

Rest. Once a duty period is over, the crew must stand down for at least 10
hours before its next duty period begins.

Crew size. Work on a wire down, or on any feeder above 11 kV, needs a crew
of at least two people. Other work may be done by one person alone.

Equipment. Every crew carries insulated tools and a first-aid kit. Crews
check their gear at the start of each duty period.
`,
			"feeder.go": `package outage

import (
	"errors"
	"strconv"
	"strings"
)

// ErrBadFeeder is returned for a feeder table that cannot be read.
var ErrBadFeeder = errors.New("bad feeder table")

// Feeder is one circuit out of a substation.
type Feeder struct {
	ID       string
	KV       int  // operating voltage in kilovolts
	Critical bool // serves a hospital, a water works or a care home
}

// Feeders maps each feeder ID to its feeder.
type Feeders map[string]Feeder

// ParseFeeders reads the feeder table: one feeder per line, its ID, its
// voltage in kV and, for a critical feeder, the word critical, like
// "F12 11 critical". Blank lines are skipped and an ID may appear only once.
func ParseFeeders(text string) (Feeders, error) {
	f := Feeders{}
	for _, line := range strings.Split(text, "\n") {
		fields := strings.Fields(line)
		if len(fields) == 0 {
			continue
		}
		if len(fields) > 3 || len(fields) < 2 {
			return nil, ErrBadFeeder
		}
		kv, err := strconv.Atoi(fields[1])
		if _, dup := f[fields[0]]; err != nil || dup {
			return nil, ErrBadFeeder
		}
		critical := len(fields) == 3
		if critical && fields[2] != "critical" {
			return nil, ErrBadFeeder
		}
		f[fields[0]] = Feeder{ID: fields[0], KV: kv, Critical: critical}
	}
	return f, nil
}
`,
			"go.mod": goMod,
			"grid.go": `// Package outage tracks the jobs a power network's faults create and the
// field crews sent to repair them.
package outage

import (
	"errors"
	"strconv"
	"strings"
)

// ErrBadPoint is returned for a point that cannot be read.
var ErrBadPoint = errors.New("bad point")

// Point is a place in the service area, in metres east and north of the
// depot.
type Point struct{ X, Y int }

// ParsePoint reads a point written as "x,y", like "1200,-300".
func ParsePoint(s string) (Point, error) {
	xs, ys, ok := strings.Cut(s, ",")
	x, errX := strconv.Atoi(xs)
	y, errY := strconv.Atoi(ys)
	if !ok || errX != nil || errY != nil {
		return Point{}, ErrBadPoint
	}
	return Point{x, y}, nil
}

// String writes the point as "x,y".
func (p Point) String() string {
	return strconv.Itoa(p.X) + "," + strconv.Itoa(p.Y)
}

// Dist returns the road distance between two points in metres. The service
// area's roads run on a grid, so it is the distance east-west plus the
// distance north-south.
func (p Point) Dist(q Point) int {
	return abs(p.X-q.X) + abs(p.Y-q.Y)
}

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}
`,
			"grid_test.go": `package outage

import (
	"errors"
	"testing"
)

func TestParsePointRoundTrip(t *testing.T) {
	p, err := ParsePoint("1200,-300")
	if err != nil {
		t.Fatal(err)
	}
	if p != (Point{1200, -300}) || p.String() != "1200,-300" {
		t.Fatalf("got %+v %q", p, p.String())
	}
	for _, s := range []string{"", "1200", "1200;-300", "a,b"} {
		if _, err := ParsePoint(s); !errors.Is(err, ErrBadPoint) {
			t.Errorf("%q: %v", s, err)
		}
	}
}

func TestDistAlongTheGrid(t *testing.T) {
	if d := (Point{0, 0}).Dist(Point{3000, -4000}); d != 7000 {
		t.Errorf("Dist = %d", d)
	}
	if d := (Point{-500, 200}).Dist(Point{-500, 200}); d != 0 {
		t.Errorf("same point: %d", d)
	}
}

func TestParseFeedersTable(t *testing.T) {
	f, err := ParseFeeders("F12 11 critical\n\nF14 33\n")
	if err != nil {
		t.Fatal(err)
	}
	if len(f) != 2 || !f["F12"].Critical || f["F14"].Critical || f["F14"].KV != 33 {
		t.Fatalf("got %+v", f)
	}
	for _, text := range []string{"F12", "F12 x", "F12 11 urgent", "F12 11\nF12 33"} {
		if _, err := ParseFeeders(text); !errors.Is(err, ErrBadFeeder) {
			t.Errorf("%q: %v", text, err)
		}
	}
}
`,
			"job.go": `package outage

import (
	"errors"
	"slices"
	"strconv"
	"strings"
	"time"
)

// ErrBadJob is returned for a job line that cannot be read.
var ErrBadJob = errors.New("bad job line")

// Kind is what a fault looks like on site.
type Kind string

const (
	WireDown    Kind = "wire"
	Pole        Kind = "pole"
	Transformer Kind = "transformer"
	Tree        Kind = "tree"
	Fuse        Kind = "fuse"
)

var kinds = []Kind{WireDown, Pole, Transformer, Tree, Fuse}

// stamp is how job and crew lines write a moment.
const stamp = "2006-01-02T15:04"

// Job is one fault, waiting for a crew or already put right.
type Job struct {
	ID        string
	Feeder    string
	Kind      Kind
	Customers int // customers off supply
	Reported  time.Time
	Site      Point
	Repair    time.Duration // estimated repair time, 0 when there is no estimate
	Restored  time.Time     // zero while the job waits
	Crew      string        // the crew that restored it
}

// ParseJob reads one job line: ID, feeder, kind, customers off supply, time
// reported, site and repair estimate in minutes, separated by blanks, like
// "J1042 F12 wire 340 2026-01-19T06:40 1200,-300 90". The estimate is -
// when there is none.
func ParseJob(line string) (Job, error) {
	f := strings.Fields(line)
	if len(f) != 7 || !slices.Contains(kinds, Kind(f[2])) {
		return Job{}, ErrBadJob
	}
	customers, err := strconv.Atoi(f[3])
	if err != nil || customers < 0 {
		return Job{}, ErrBadJob
	}
	reported, err := time.Parse(stamp, f[4])
	if err != nil {
		return Job{}, ErrBadJob
	}
	site, err := ParsePoint(f[5])
	if err != nil {
		return Job{}, ErrBadJob
	}
	var repair time.Duration
	if f[6] != "-" {
		minutes, err := strconv.Atoi(f[6])
		if err != nil || minutes <= 0 {
			return Job{}, ErrBadJob
		}
		repair = time.Duration(minutes) * time.Minute
	}
	return Job{ID: f[0], Feeder: f[1], Kind: Kind(f[2]), Customers: customers, Reported: reported, Site: site, Repair: repair}, nil
}
`,
			"job_test.go": `package outage

import (
	"errors"
	"testing"
	"time"
)

func TestParseJobFields(t *testing.T) {
	j, err := ParseJob("J1042 F12 wire 340 2026-01-19T06:40 1200,-300 90")
	if err != nil {
		t.Fatal(err)
	}
	reported := time.Date(2026, 1, 19, 6, 40, 0, 0, time.UTC)
	if j.ID != "J1042" || j.Feeder != "F12" || j.Kind != WireDown || j.Customers != 340 ||
		!j.Reported.Equal(reported) || j.Site != (Point{1200, -300}) || j.Repair != 90*time.Minute {
		t.Fatalf("got %+v", j)
	}
	if !j.Restored.IsZero() || j.Crew != "" {
		t.Errorf("a new job is already restored: %+v", j)
	}
	j, err = ParseJob("J1043 F14 tree 12 2026-01-19T07:05 0,0 -")
	if err != nil || j.Repair != 0 {
		t.Errorf("no estimate: %+v %v", j, err)
	}
}

func TestParseJobRefuses(t *testing.T) {
	for _, line := range []string{
		"J1042 F12 wire 340 2026-01-19T06:40 1200,-300",
		"J1042 F12 flood 340 2026-01-19T06:40 1200,-300 90",
		"J1042 F12 wire -1 2026-01-19T06:40 1200,-300 90",
		"J1042 F12 wire 340 19/01/2026 1200,-300 90",
		"J1042 F12 wire 340 2026-01-19T06:40 here 90",
		"J1042 F12 wire 340 2026-01-19T06:40 1200,-300 0",
	} {
		if _, err := ParseJob(line); !errors.Is(err, ErrBadJob) {
			t.Errorf("%q: %v", line, err)
		}
	}
}
`,
		},
		Hidden: map[string]string{hiddenName: `package outage_test

import (
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	outage "fixture"
)

// at is a moment on 19 January 2026.
func at(h, m int) time.Time { return time.Date(2026, 1, 19, h, m, 0, 0, time.UTC) }

var feeders = outage.Feeders{
	"F11": {ID: "F11", KV: 11},
	"F12": {ID: "F12", KV: 11, Critical: true},
	"F33": {ID: "F33", KV: 33},
}

func job(id, feeder string, kind outage.Kind, customers int, reported time.Time, site outage.Point, repair time.Duration) outage.Job {
	return outage.Job{ID: id, Feeder: feeder, Kind: kind, Customers: customers, Reported: reported, Site: site, Repair: repair}
}

func crew(id string, size int, site outage.Point, free, since time.Time) outage.Crew {
	return outage.Crew{ID: id, Size: size, At: site, Free: free, OnSince: since}
}

func ids(jobs []outage.Job) string {
	var out []string
	for _, j := range jobs {
		out = append(out, j.ID)
	}
	return strings.Join(out, ",")
}

// pole is an ordinary job on the 11 kV feeder F11, at the depot.
func pole(id string, repair time.Duration) outage.Job {
	return job(id, "F11", outage.Pole, 10, at(6, 0), outage.Point{}, repair)
}

func TestOpenJobs(t *testing.T) {
	done := pole("J2", time.Hour)
	done.Restored, done.Crew = at(9, 0), "C1"
	jobs := []outage.Job{pole("J1", time.Hour), done, pole("J3", time.Hour)}
	if got := ids(outage.OpenJobs(jobs)); got != "J1,J3" {
		t.Errorf("OpenJobs = %s", got)
	}
	if done.Open() || !jobs[0].Open() {
		t.Error("Open is wrong")
	}
}

func TestParseJobsSkips(t *testing.T) {
	jobs, err := outage.ParseJobs("# storm desk\n\nJ1 F11 pole 10 2026-01-19T06:00 0,0 60\n  \nJ2 F12 tree 5 2026-01-19T06:10 100,0 -\n")
	if err != nil {
		t.Fatal(err)
	}
	if ids(jobs) != "J1,J2" || jobs[1].Kind != outage.Tree {
		t.Errorf("got %+v", jobs)
	}
}

func TestParseJobsLineNumber(t *testing.T) {
	_, err := outage.ParseJobs("J1 F11 pole 10 2026-01-19T06:00 0,0 60\n# note\nJ2 bad\n")
	if !errors.Is(err, outage.ErrBadJob) || !strings.HasPrefix(err.Error(), "line 3: ") {
		t.Errorf("err = %v", err)
	}
}

func TestLoadPerFeeder(t *testing.T) {
	restored := job("J3", "F12", outage.Tree, 7, at(6, 0), outage.Point{}, 0)
	restored.Restored = at(8, 0)
	jobs := []outage.Job{
		job("J1", "F11", outage.Pole, 10, at(6, 0), outage.Point{}, 0),
		job("J2", "F11", outage.Fuse, 5, at(6, 5), outage.Point{}, 0),
		restored,
		job("J4", "F33", outage.Tree, 0, at(6, 0), outage.Point{}, 0),
		job("J5", "F99", outage.Tree, 4, at(6, 0), outage.Point{}, 0),
	}
	if got := feeders.Load(jobs); !reflect.DeepEqual(got, map[string]int{"F11": 15}) {
		t.Errorf("Load = %v", got)
	}
}

func TestRestoreRecords(t *testing.T) {
	j := pole("J1", time.Hour)
	if err := j.Restore(at(9, 0), "C3"); err != nil {
		t.Fatal(err)
	}
	if !j.Restored.Equal(at(9, 0)) || j.Crew != "C3" || j.Open() {
		t.Errorf("got %+v", j)
	}
}

func TestRestoreRefuses(t *testing.T) {
	j := pole("J1", time.Hour)
	if err := j.Restore(at(5, 59), "C3"); !errors.Is(err, outage.ErrRestore) || !j.Open() || j.Crew != "" {
		t.Errorf("before the report: %v %+v", err, j)
	}
	if err := j.Restore(at(9, 0), "C3"); err != nil {
		t.Fatal(err)
	}
	if err := j.Restore(at(10, 0), "C4"); !errors.Is(err, outage.ErrRestore) || j.Crew != "C3" || !j.Restored.Equal(at(9, 0)) {
		t.Errorf("twice: %v %+v", err, j)
	}
}

func TestCrewStringRoundTrip(t *testing.T) {
	line := "C3 2 1200,-300 2026-01-19T07:00 2026-01-19T05:00"
	c, err := outage.ParseCrew(line)
	if err != nil {
		t.Fatal(err)
	}
	if got := c.String(); got != line {
		t.Errorf("String = %q", got)
	}
}

func TestQueueWiresFirst(t *testing.T) {
	jobs := []outage.Job{
		job("J1", "F12", outage.Pole, 900, at(6, 0), outage.Point{}, 0),
		job("J2", "F11", outage.WireDown, 5, at(7, 0), outage.Point{}, 0),
	}
	if got := ids(outage.Queue(jobs, feeders)); got != "J2,J1" {
		t.Errorf("Queue = %s", got)
	}
}

func TestQueueCriticalNext(t *testing.T) {
	jobs := []outage.Job{
		job("J1", "F11", outage.Pole, 900, at(6, 0), outage.Point{}, 0),
		job("J2", "F12", outage.Tree, 10, at(7, 0), outage.Point{}, 0),
	}
	if got := ids(outage.Queue(jobs, feeders)); got != "J2,J1" {
		t.Errorf("Queue = %s", got)
	}
}

func TestQueueCustomersThenReported(t *testing.T) {
	jobs := []outage.Job{
		job("J1", "F11", outage.Pole, 120, at(7, 0), outage.Point{}, 0),
		job("J2", "F11", outage.Pole, 300, at(8, 0), outage.Point{}, 0),
		job("J1000", "F11", outage.Pole, 120, at(6, 30), outage.Point{}, 0),
		job("J0999", "F11", outage.Pole, 120, at(6, 30), outage.Point{}, 0),
	}
	if got := ids(outage.Queue(jobs, feeders)); got != "J2,J0999,J1000,J1" {
		t.Errorf("Queue = %s", got)
	}
}

func TestQueueSkipsRestored(t *testing.T) {
	done := pole("J2", time.Hour)
	done.Restored = at(8, 0)
	if got := ids(outage.Queue([]outage.Job{pole("J3", time.Hour), done, pole("J1", time.Hour)}, feeders)); got != "J1,J3" {
		t.Errorf("Queue = %s", got)
	}
}

func TestTravelSpeed(t *testing.T) {
	if got := outage.Travel(outage.Point{}, outage.Point{X: 6000}); got != 10*time.Minute {
		t.Errorf("6 km east: %v", got)
	}
	if got := outage.Travel(outage.Point{}, outage.Point{X: 3000, Y: -3000}); got != 10*time.Minute {
		t.Errorf("3 km east, 3 km south: %v", got)
	}
	if got := outage.Travel(outage.Point{X: 5, Y: 5}, outage.Point{X: 5, Y: 5}); got != 0 {
		t.Errorf("no distance: %v", got)
	}
}

func TestTravelRoundsUp(t *testing.T) {
	if got := outage.Travel(outage.Point{}, outage.Point{X: 6001}); got != 11*time.Minute {
		t.Errorf("6001 m: %v", got)
	}
	if got := outage.Travel(outage.Point{}, outage.Point{Y: 1}); got != time.Minute {
		t.Errorf("1 m: %v", got)
	}
}

func TestQualifiedWireDown(t *testing.T) {
	wire := job("J1", "F11", outage.WireDown, 10, at(6, 0), outage.Point{}, 0)
	one := crew("C1", 1, outage.Point{}, at(7, 0), at(7, 0))
	two := crew("C2", 2, outage.Point{}, at(7, 0), at(7, 0))
	if one.Qualified(wire, feeders) || !two.Qualified(wire, feeders) {
		t.Error("wire down")
	}
	if !one.Qualified(pole("J2", time.Hour), feeders) {
		t.Error("one person cannot take a pole on 11 kV")
	}
}

func TestQualifiedHighVoltage(t *testing.T) {
	high := job("J1", "F33", outage.Pole, 10, at(6, 0), outage.Point{}, 0)
	one := crew("C1", 1, outage.Point{}, at(7, 0), at(7, 0))
	two := crew("C2", 2, outage.Point{}, at(7, 0), at(7, 0))
	if one.Qualified(high, feeders) || !two.Qualified(high, feeders) {
		t.Error("33 kV")
	}
}

func TestArriveFromWhereItIs(t *testing.T) {
	c := crew("C1", 2, outage.Point{}, at(8, 0), at(7, 0))
	far := job("J1", "F11", outage.Pole, 10, at(6, 0), outage.Point{X: 6000}, time.Hour)
	if got, want := c.Arrive(far), at(8, 0).Add(outage.Travel(outage.Point{}, far.Site)); !got.Equal(want) {
		t.Errorf("Arrive = %v, want %v", got, want)
	}
	if got := c.Arrive(pole("J2", time.Hour)); !got.Equal(at(8, 0)) {
		t.Errorf("on site: %v", got)
	}
}

func TestFitsWithinDuty(t *testing.T) {
	c := crew("C1", 2, outage.Point{}, at(15, 0), at(5, 0))
	if !c.Fits(pole("J1", 4*time.Hour)) {
		t.Error("a job ending at the limit does not fit")
	}
	if c.Fits(pole("J2", 4*time.Hour+time.Minute)) {
		t.Error("a job ending past the limit fits")
	}
}

func TestFitsTravelCounts(t *testing.T) {
	c := crew("C1", 2, outage.Point{X: 6000}, at(15, 0), at(5, 0))
	if c.Fits(pole("J1", 4*time.Hour)) {
		t.Error("the drive to the job does not count")
	}
}

func TestFitsUnknownRepair(t *testing.T) {
	if !crew("C1", 2, outage.Point{}, at(16, 0), at(5, 0)).Fits(pole("J1", 0)) {
		t.Error("free at 16:00")
	}
	if crew("C1", 2, outage.Point{}, at(16, 1), at(5, 0)).Fits(pole("J1", 0)) {
		t.Error("free at 16:01")
	}
}

func TestEstimate(t *testing.T) {
	if got := pole("J1", 90*time.Minute).Estimate(); got != 90*time.Minute {
		t.Errorf("Estimate = %v", got)
	}
}

func TestEstimateDefault(t *testing.T) {
	if got := pole("J1", 0).Estimate(); got != 3*time.Hour {
		t.Errorf("Estimate = %v", got)
	}
}

func TestStandDownRest(t *testing.T) {
	c := crew("C1", 2, outage.Point{}, at(19, 0), at(5, 0))
	c.StandDown()
	next := time.Date(2026, 1, 20, 5, 0, 0, 0, time.UTC)
	if !c.Free.Equal(next) || !c.OnSince.Equal(next) {
		t.Errorf("free %v, on since %v", c.Free, c.OnSince)
	}
}

func TestBestNoCrews(t *testing.T) {
	if _, err := outage.Best(pole("J1", time.Hour), nil, feeders); !errors.Is(err, outage.ErrNoCrew) {
		t.Errorf("err = %v", err)
	}
}

func TestBestNoneFits(t *testing.T) {
	since := at(5, 0).Add(-15 * time.Hour)
	crews := []outage.Crew{crew("C1", 2, outage.Point{}, at(6, 0), since), crew("C2", 3, outage.Point{}, at(6, 30), since)}
	if _, err := outage.Best(pole("J1", time.Hour), crews, feeders); !errors.Is(err, outage.ErrNoCrew) {
		t.Errorf("err = %v", err)
	}
}

func TestBestEarliestArrival(t *testing.T) {
	crews := []outage.Crew{
		crew("C1", 2, outage.Point{X: 6000}, at(8, 0), at(7, 0)),
		crew("C2", 2, outage.Point{X: 1000}, at(8, 0), at(7, 0)),
	}
	if i, err := outage.Best(pole("J1", time.Hour), crews, feeders); err != nil || i != 1 {
		t.Errorf("Best = %d %v", i, err)
	}
}

func TestBestTieLessDuty(t *testing.T) {
	crews := []outage.Crew{
		crew("C1", 2, outage.Point{}, at(9, 0), at(5, 0)),
		crew("C2", 2, outage.Point{}, at(9, 0), at(8, 0)),
	}
	if i, err := outage.Best(pole("J1", time.Hour), crews, feeders); err != nil || i != 1 {
		t.Errorf("Best = %d %v", i, err)
	}
}

func TestDispatchPlan(t *testing.T) {
	far := outage.Point{X: 6000}
	jobs := []outage.Job{
		job("J3", "F11", outage.Pole, 10, at(6, 0), outage.Point{}, 20*time.Hour),
		job("J2", "F11", outage.Pole, 10, at(6, 0), far, time.Hour),
		pole("J1", time.Hour),
	}
	crews := []outage.Crew{crew("C1", 2, outage.Point{}, at(8, 0), at(7, 0))}
	plan, left := outage.Dispatch(jobs, crews, feeders)
	if len(plan) != 2 || plan[0] != (outage.Assignment{Job: "J1", Crew: "C1", Arrive: at(8, 0)}) {
		t.Fatalf("plan %+v", plan)
	}
	if want := at(9, 0).Add(outage.Travel(outage.Point{}, far)); plan[1].Job != "J2" || plan[1].Crew != "C1" || !plan[1].Arrive.Equal(want) {
		t.Errorf("second %+v, want arrival %v", plan[1], want)
	}
	if ids(left) != "J3" {
		t.Errorf("left %s", ids(left))
	}
}

func TestDispatchKeepsCrews(t *testing.T) {
	crews := []outage.Crew{crew("C1", 2, outage.Point{X: 500}, at(8, 0), at(7, 0))}
	before := append([]outage.Crew(nil), crews...)
	outage.Dispatch([]outage.Job{pole("J1", time.Hour)}, crews, feeders)
	if !reflect.DeepEqual(crews, before) {
		t.Errorf("crews changed: %+v", crews)
	}
}

func TestAssignmentString(t *testing.T) {
	a := outage.Assignment{Job: "J1042", Crew: "C3", Arrive: at(7, 25)}
	if got := a.String(); got != "J1042 C3 07:25" {
		t.Errorf("String = %q", got)
	}
}

func TestETAQuarterHour(t *testing.T) {
	j := pole("J1", time.Hour)
	for _, c := range []struct{ arrival, want time.Time }{
		{at(10, 7), at(10, 15)},
		{at(10, 15), at(10, 15)},
		{at(10, 15).Add(30 * time.Second), at(10, 30)},
	} {
		if got := outage.ETA(j, c.arrival, at(6, 0)); !got.Equal(c.want) {
			t.Errorf("arrival %s: %s", c.arrival.Format("15:04:05"), got.Format("15:04:05"))
		}
	}
}

func TestETAFloor(t *testing.T) {
	j := pole("J1", time.Hour)
	if got := outage.ETA(j, at(8, 20), at(8, 0)); !got.Equal(at(8, 45)) {
		t.Errorf("sent 08:00: %s", got.Format("15:04"))
	}
	if got := outage.ETA(j, at(8, 10), at(8, 5)); !got.Equal(at(9, 0)) {
		t.Errorf("sent 08:05: %s", got.Format("15:04"))
	}
}

func TestETAWireNoFloor(t *testing.T) {
	wire := job("J1", "F11", outage.WireDown, 10, at(6, 0), outage.Point{}, time.Hour)
	if got := outage.ETA(wire, at(8, 15), at(8, 0)); !got.Equal(at(8, 15)) {
		t.Errorf("ETA = %s", got.Format("15:04"))
	}
}

func TestQuoteBestCrew(t *testing.T) {
	crews := []outage.Crew{crew("C1", 2, outage.Point{}, at(10, 0), at(9, 0))}
	if got, err := outage.Quote(pole("J1", time.Hour), crews, feeders, at(6, 0)); err != nil || !got.Equal(at(10, 0)) {
		t.Errorf("Quote = %v %v", got, err)
	}
}

func TestQuoteNoCrew(t *testing.T) {
	if _, err := outage.Quote(pole("J1", time.Hour), nil, feeders, at(6, 0)); !errors.Is(err, outage.ErrNoCrew) {
		t.Errorf("err = %v", err)
	}
}

func TestNotice(t *testing.T) {
	j := job("J1042", "F12", outage.WireDown, 340, at(6, 40), outage.Point{}, 0)
	if got := outage.Notice(j, at(10, 15)); got != "J1042: power back by 10:15" {
		t.Errorf("Notice = %q", got)
	}
}

func restoredDay() []outage.Job {
	j1 := job("J1", "F12", outage.WireDown, 340, at(6, 40), outage.Point{}, 0)
	j1.Restored, j1.Crew = at(9, 15).Add(30*time.Second), "C3"
	j2 := job("J2", "F14", outage.Tree, 12, at(8, 0), outage.Point{}, 0)
	j2.Restored, j2.Crew = at(8, 59).Add(59*time.Second), "C1"
	j3 := job("J3", "F11", outage.Pole, 50, at(20, 0), outage.Point{}, 0)
	j3.Restored, j3.Crew = time.Date(2026, 1, 20, 1, 0, 0, 0, time.UTC), "C2"
	j5 := job("J5", "F12", outage.Fuse, 5, at(7, 0), outage.Point{}, 0)
	j5.Restored, j5.Crew = at(7, 30), "C2"
	return []outage.Job{j1, j2, j3, pole("J4", time.Hour), j5}
}

func reportLines(t *testing.T) []string {
	t.Helper()
	out := outage.Report(at(12, 0), restoredDay())
	if !strings.HasSuffix(out, "\n") {
		t.Fatalf("no final newline: %q", out)
	}
	return strings.Split(strings.TrimSuffix(out, "\n"), "\n")
}

func TestRestoredOrder(t *testing.T) {
	if got := ids(outage.Restored(restoredDay(), at(12, 0))); got != "J5,J2,J1" {
		t.Errorf("Restored = %s", got)
	}
}

func TestReportLines(t *testing.T) {
	lines := reportLines(t)
	want := []string{"J5,F12,5,30,C2", "J2,F14,12,59,C1", "J1,F12,340,155,C3"}
	if len(lines) != 4 || !reflect.DeepEqual(lines[:3], want) {
		t.Errorf("got %q", lines)
	}
}

func TestReportMinutesRoundedDown(t *testing.T) {
	var minutes []string
	for _, line := range reportLines(t)[:3] {
		f := strings.Split(line, ",")
		if len(f) != 5 {
			t.Fatalf("line %q", line)
		}
		minutes = append(minutes, f[3])
	}
	if strings.Join(minutes, " ") != "30 59 155" {
		t.Errorf("minutes %v", minutes)
	}
}

func TestReportTotal(t *testing.T) {
	lines := reportLines(t)
	if got := lines[len(lines)-1]; got != "TOTAL,3,357,53558" {
		t.Errorf("last line %q", got)
	}
}

func TestCriticalSorted(t *testing.T) {
	f := outage.Feeders{"F3": {ID: "F3", KV: 11, Critical: true}, "F1": {ID: "F1", KV: 33, Critical: true}, "F2": {ID: "F2", KV: 11}}
	if got := f.Critical(); !reflect.DeepEqual(got, []string{"F1", "F3"}) {
		t.Errorf("Critical = %v", got)
	}
}

func TestParseFeedersRefusesVoltage(t *testing.T) {
	for _, text := range []string{"F12 0", "F12 -11 critical"} {
		if _, err := outage.ParseFeeders(text); !errors.Is(err, outage.ErrBadFeeder) {
			t.Errorf("%q: %v", text, err)
		}
	}
}

func TestDuplicatesPairs(t *testing.T) {
	gone := job("J5", "F12", outage.Pole, 3, at(6, 0), outage.Point{X: 100, Y: 150}, 0)
	gone.Restored = at(7, 0)
	jobs := []outage.Job{
		job("J1", "F12", outage.Pole, 40, at(6, 0), outage.Point{}, 0),
		job("J2", "F12", outage.WireDown, 40, at(5, 50), outage.Point{X: 100, Y: 50}, 0),
		job("J3", "F12", outage.Pole, 40, at(6, 20), outage.Point{Y: 201}, 0),
		job("J4", "F14", outage.Pole, 40, at(6, 0), outage.Point{}, 0),
		gone,
		job("J6", "F12", outage.Tree, 40, at(6, 10), outage.Point{Y: 200}, 0),
		job("J0", "F12", outage.Tree, 40, at(6, 30), outage.Point{Y: 100}, 0),
	}
	want := [][2]string{{"J2", "J0"}, {"J2", "J1"}, {"J1", "J0"}, {"J1", "J6"}, {"J6", "J0"}, {"J6", "J3"}, {"J3", "J0"}}
	if got := outage.Duplicates(jobs); !reflect.DeepEqual(got, want) {
		t.Errorf("Duplicates = %v", got)
	}
}
`},
		Solution: map[string]string{
			"crew.go": `package outage

import (
	"errors"
	"strconv"
	"strings"
	"time"
)

// ErrBadCrew is returned for a crew line that cannot be read.
var ErrBadCrew = errors.New("bad crew line")

// ErrNoCrew is the error whenever no crew is able to take a job.
var ErrNoCrew = errors.New("no crew can take the job")

const (
	dutyLimit = 14 * time.Hour // longest duty period, travel included
	standDown = 10 * time.Hour // least rest between duty periods
	pairKV    = 11             // feeders above this need two people
)

// Crew is one field crew.
type Crew struct {
	ID      string
	Size    int       // people in the crew
	At      Point     // where the crew is, or will be once it is free
	Free    time.Time // when it finishes the work it already has
	OnSince time.Time // when its current duty period began
}

// ParseCrew reads one crew line: ID, size, position, the time it is free
// and the start of its duty period, separated by blanks, like
// "C3 2 0,0 2026-01-19T07:00 2026-01-19T05:00".
func ParseCrew(line string) (Crew, error) {
	f := strings.Fields(line)
	if len(f) != 5 {
		return Crew{}, ErrBadCrew
	}
	size, err := strconv.Atoi(f[1])
	if err != nil || size < 1 {
		return Crew{}, ErrBadCrew
	}
	at, err := ParsePoint(f[2])
	if err != nil {
		return Crew{}, ErrBadCrew
	}
	free, err := time.Parse(stamp, f[3])
	if err != nil {
		return Crew{}, ErrBadCrew
	}
	since, err := time.Parse(stamp, f[4])
	if err != nil || since.After(free) {
		return Crew{}, ErrBadCrew
	}
	return Crew{ID: f[0], Size: size, At: at, Free: free, OnSince: since}, nil
}

// String writes the crew back the way ParseCrew reads it.
func (c Crew) String() string {
	return strings.Join([]string{c.ID, strconv.Itoa(c.Size), c.At.String(), c.Free.Format(stamp), c.OnSince.Format(stamp)}, " ")
}

// Qualified reports whether the safety rules let the crew work on the job.
func (c Crew) Qualified(j Job, f Feeders) bool {
	if j.Kind == WireDown || f[j.Feeder].KV > pairKV {
		return c.Size >= 2
	}
	return c.Size >= 1
}

// Arrive returns when the crew can be at the job's site, setting off from
// where it is once it is free.
func (c Crew) Arrive(j Job) time.Time {
	return c.Free.Add(Travel(c.At, j.Site))
}

// Fits reports whether the crew, going to the job once free, can finish it
// within its current duty period.
func (c Crew) Fits(j Job) bool {
	done := c.Arrive(j).Add(j.Estimate())
	return !done.After(c.OnSince.Add(dutyLimit))
}

// StandDown starts the crew's next duty period after the rest the safety
// rules require, once its current work is done.
func (c *Crew) StandDown() {
	c.Free = c.Free.Add(standDown)
	c.OnSince = c.Free
}
`,
			"dispatch.go": `package outage

import (
	"fmt"
	"slices"
	"time"
)

// Assignment sends one crew to one job.
type Assignment struct {
	Job, Crew string
	Arrive    time.Time
}

// String writes the assignment like "J1042 C3 07:25", the arrival as hours
// and minutes.
func (a Assignment) String() string {
	return fmt.Sprintf("%s %s %s", a.Job, a.Crew, a.Arrive.Format("15:04"))
}

// Best returns the index of the crew to send to the job, among those the
// safety rules allow that can finish it in their duty period: the one that
// arrives first, and between crews arriving together, the one with less time
// on duty.
func Best(j Job, crews []Crew, f Feeders) (int, error) {
	best := -1
	for i, c := range crews {
		if !c.Qualified(j, f) || !c.Fits(j) {
			continue
		}
		if best < 0 || better(c, crews[best], j) {
			best = i
		}
	}
	if best < 0 {
		return -1, ErrNoCrew
	}
	return best, nil
}

// better reports whether crew a should go to the job rather than crew b.
func better(a, b Crew, j Job) bool {
	if ta, tb := a.Arrive(j), b.Arrive(j); !ta.Equal(tb) {
		return ta.Before(tb)
	}
	return a.OnSince.After(b.OnSince)
}

// Dispatch takes the open jobs in queue order and sends each the best crew,
// which is then at the job's site and free once the repair is done. It
// returns the assignments in that order and the jobs no crew could take,
// and leaves the crews passed in unchanged.
func Dispatch(jobs []Job, crews []Crew, f Feeders) ([]Assignment, []Job) {
	crews = slices.Clone(crews)
	var plan []Assignment
	var left []Job
	for _, j := range Queue(jobs, f) {
		i, err := Best(j, crews, f)
		if err != nil {
			left = append(left, j)
			continue
		}
		arrive := crews[i].Arrive(j)
		plan = append(plan, Assignment{Job: j.ID, Crew: crews[i].ID, Arrive: arrive})
		crews[i].At = j.Site
		crews[i].Free = arrive.Add(j.Estimate())
	}
	return plan, left
}
`,
			"eta.go": `package outage

import (
	"fmt"
	"time"
)

const (
	etaFloor = 45 * time.Minute // the soonest ETA after we send it
	etaStep  = 15 * time.Minute // ETAs fall on whole quarter hours
)

// ETA returns the ETA to give the job's customers, sent at sent, for a crew
// arriving at arrival: the later of the arrival and etaFloor after sending,
// rounded up to a whole quarter hour. A wire down gets no floor.
func ETA(j Job, arrival, sent time.Time) time.Time {
	eta := arrival
	if j.Kind != WireDown {
		eta = later(arrival, sent.Add(etaFloor))
	}
	return roundUp(eta, etaStep)
}

func later(a, b time.Time) time.Time {
	if a.After(b) {
		return a
	}
	return b
}

func roundUp(t time.Time, step time.Duration) time.Time {
	r := t.Truncate(step)
	if r.Before(t) {
		r = r.Add(step)
	}
	return r
}

// Quote returns the ETA to give the job's customers if we sent the best crew
// now, at sent.
func Quote(j Job, crews []Crew, f Feeders, sent time.Time) (time.Time, error) {
	i, err := Best(j, crews, f)
	if err != nil {
		return time.Time{}, err
	}
	return ETA(j, crews[i].Arrive(j), sent), nil
}

// Notice is the message that tells the job's customers their ETA, like
// "J1042: power back by 10:15".
func Notice(j Job, eta time.Time) string {
	return fmt.Sprintf("%s: power back by %s", j.ID, eta.Format("15:04"))
}
`,
			"feeder.go": `package outage

import (
	"errors"
	"slices"
	"strconv"
	"strings"
)

// ErrBadFeeder is returned for a feeder table that cannot be read.
var ErrBadFeeder = errors.New("bad feeder table")

// Feeder is one circuit out of a substation.
type Feeder struct {
	ID       string
	KV       int  // operating voltage in kilovolts
	Critical bool // serves a hospital, a water works or a care home
}

// Feeders maps each feeder ID to its feeder.
type Feeders map[string]Feeder

// ParseFeeders reads the feeder table: one feeder per line, its ID, its
// voltage in kV and, for a critical feeder, the word critical, like
// "F12 11 critical". Blank lines are skipped and an ID may appear only once.
// The voltage must be positive.
func ParseFeeders(text string) (Feeders, error) {
	f := Feeders{}
	for _, line := range strings.Split(text, "\n") {
		fields := strings.Fields(line)
		if len(fields) == 0 {
			continue
		}
		if len(fields) > 3 || len(fields) < 2 {
			return nil, ErrBadFeeder
		}
		kv, err := strconv.Atoi(fields[1])
		if _, dup := f[fields[0]]; err != nil || dup || kv <= 0 {
			return nil, ErrBadFeeder
		}
		critical := len(fields) == 3
		if critical && fields[2] != "critical" {
			return nil, ErrBadFeeder
		}
		f[fields[0]] = Feeder{ID: fields[0], KV: kv, Critical: critical}
	}
	return f, nil
}

// Load returns the customers off supply on each of f's feeders, from open
// jobs, leaving out feeders with none.
func (f Feeders) Load(jobs []Job) map[string]int {
	load := map[string]int{}
	for _, j := range jobs {
		if _, ok := f[j.Feeder]; ok && j.Open() && j.Customers > 0 {
			load[j.Feeder] += j.Customers
		}
	}
	return load
}

// Critical returns the IDs of the critical feeders, sorted.
func (f Feeders) Critical() []string {
	var ids []string
	for id, feeder := range f {
		if feeder.Critical {
			ids = append(ids, id)
		}
	}
	slices.Sort(ids)
	return ids
}
`,
			"job.go": `package outage

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"
)

// ErrBadJob is returned for a job line that cannot be read.
var ErrBadJob = errors.New("bad job line")

// ErrRestore is returned for a restoration that cannot be recorded.
var ErrRestore = errors.New("cannot restore job")

// Kind is what a fault looks like on site.
type Kind string

const (
	WireDown    Kind = "wire"
	Pole        Kind = "pole"
	Transformer Kind = "transformer"
	Tree        Kind = "tree"
	Fuse        Kind = "fuse"
)

var kinds = []Kind{WireDown, Pole, Transformer, Tree, Fuse}

// stamp is how job and crew lines write a moment.
const stamp = "2006-01-02T15:04"

// defaultRepair is the repair time to plan for when a job has no estimate.
const defaultRepair = 3 * time.Hour

// Job is one fault, waiting for a crew or already put right.
type Job struct {
	ID        string
	Feeder    string
	Kind      Kind
	Customers int // customers off supply
	Reported  time.Time
	Site      Point
	Repair    time.Duration // estimated repair time, 0 when there is no estimate
	Restored  time.Time     // zero while the job waits
	Crew      string        // the crew that restored it
}

// ParseJob reads one job line: ID, feeder, kind, customers off supply, time
// reported, site and repair estimate in minutes, separated by blanks, like
// "J1042 F12 wire 340 2026-01-19T06:40 1200,-300 90". The estimate is -
// when there is none.
func ParseJob(line string) (Job, error) {
	f := strings.Fields(line)
	if len(f) != 7 || !slices.Contains(kinds, Kind(f[2])) {
		return Job{}, ErrBadJob
	}
	customers, err := strconv.Atoi(f[3])
	if err != nil || customers < 0 {
		return Job{}, ErrBadJob
	}
	reported, err := time.Parse(stamp, f[4])
	if err != nil {
		return Job{}, ErrBadJob
	}
	site, err := ParsePoint(f[5])
	if err != nil {
		return Job{}, ErrBadJob
	}
	var repair time.Duration
	if f[6] != "-" {
		minutes, err := strconv.Atoi(f[6])
		if err != nil || minutes <= 0 {
			return Job{}, ErrBadJob
		}
		repair = time.Duration(minutes) * time.Minute
	}
	return Job{ID: f[0], Feeder: f[1], Kind: Kind(f[2]), Customers: customers, Reported: reported, Site: site, Repair: repair}, nil
}

// ParseJobs reads one job per line, skipping blank lines and lines starting
// with #. A bad line's error starts with its line number.
func ParseJobs(text string) ([]Job, error) {
	var jobs []Job
	for i, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		j, err := ParseJob(line)
		if err != nil {
			return nil, fmt.Errorf("line %d: %w", i+1, err)
		}
		jobs = append(jobs, j)
	}
	return jobs, nil
}

// Open reports whether the job still waits for restoration.
func (j Job) Open() bool {
	return j.Restored.IsZero()
}

// OpenJobs returns the jobs that still wait, in their original order.
func OpenJobs(jobs []Job) []Job {
	var open []Job
	for _, j := range jobs {
		if j.Open() {
			open = append(open, j)
		}
	}
	return open
}

// Restore records that the crew restored the job at that moment. It refuses
// a job already restored, or a moment before the job was reported.
func (j *Job) Restore(at time.Time, crew string) error {
	if !j.Open() || at.Before(j.Reported) {
		return ErrRestore
	}
	j.Restored, j.Crew = at, crew
	return nil
}

// Estimate returns the repair time to plan for.
func (j Job) Estimate() time.Duration {
	if j.Repair > 0 {
		return j.Repair
	}
	return defaultRepair
}
`,
			"merge.go": `package outage

import (
	"slices"
	"strings"
)

// sameFault is how far apart by road two reports on one feeder can be and
// still likely describe one fault, in metres.
const sameFault = 200

// Duplicates returns pairs of open jobs on one feeder whose sites are at most
// sameFault apart by road. Each pair appears once, the job reported first on
// the left (the lower ID on a tie), and the pairs are sorted by their left
// job's report time, then the left ID, then the right ID.
func Duplicates(jobs []Job) [][2]string {
	open := OpenJobs(jobs)
	slices.SortStableFunc(open, func(a, b Job) int {
		if c := a.Reported.Compare(b.Reported); c != 0 {
			return c
		}
		return strings.Compare(a.ID, b.ID)
	})
	rank := map[string]int{}
	var pairs [][2]string
	for i, a := range open {
		rank[a.ID] = i
		for _, b := range open[i+1:] {
			if a.Feeder == b.Feeder && a.Site.Dist(b.Site) <= sameFault {
				pairs = append(pairs, [2]string{a.ID, b.ID})
			}
		}
	}
	slices.SortStableFunc(pairs, func(p, q [2]string) int {
		if p[0] != q[0] {
			return rank[p[0]] - rank[q[0]]
		}
		return strings.Compare(p[1], q[1])
	})
	return pairs
}
`,
			"queue.go": `package outage

import (
	"slices"
	"strings"
)

// Queue returns the open jobs in the order crews should take them, as
// docs/priority.txt sets it out.
func Queue(jobs []Job, f Feeders) []Job {
	q := OpenJobs(jobs)
	slices.SortStableFunc(q, func(a, b Job) int {
		if c := ahead(a.Kind == WireDown, b.Kind == WireDown); c != 0 {
			return c
		}
		if c := ahead(f[a.Feeder].Critical, f[b.Feeder].Critical); c != 0 {
			return c
		}
		if a.Customers != b.Customers {
			return b.Customers - a.Customers
		}
		if c := a.Reported.Compare(b.Reported); c != 0 {
			return c
		}
		return strings.Compare(a.ID, b.ID)
	})
	return q
}

// ahead orders a job that has some property before one that lacks it.
func ahead(a, b bool) int {
	switch {
	case a == b:
		return 0
	case a:
		return -1
	}
	return 1
}
`,
			"report.go": `package outage

import (
	"fmt"
	"slices"
	"strings"
	"time"
)

// Restored returns the jobs restored on day's calendar date, in the order
// they were restored.
func Restored(jobs []Job, day time.Time) []Job {
	y, m, d := day.Date()
	var done []Job
	for _, j := range jobs {
		if j.Open() {
			continue
		}
		if ry, rm, rd := j.Restored.Date(); ry == y && rm == m && rd == d {
			done = append(done, j)
		}
	}
	slices.SortStableFunc(done, func(a, b Job) int { return a.Restored.Compare(b.Restored) })
	return done
}

// Report writes the control room's daily restoration report for day's
// calendar date, as docs/report.txt describes it.
func Report(day time.Time, jobs []Job) string {
	var b strings.Builder
	count, customers, lost := 0, 0, 0
	for _, j := range Restored(jobs, day) {
		minutes := int(j.Restored.Sub(j.Reported) / time.Minute)
		fmt.Fprintf(&b, "%s,%s,%d,%d,%s\n", j.ID, j.Feeder, j.Customers, minutes, j.Crew)
		count++
		customers += j.Customers
		lost += j.Customers * minutes
	}
	fmt.Fprintf(&b, "TOTAL,%d,%d,%d\n", count, customers, lost)
	return b.String()
}
`,
			"travel.go": `package outage

import "time"

// metresPerHour is the crews' average road speed, door to door.
const metresPerHour = 36000

// Travel returns how long a crew takes to drive between two points, rounded
// up to whole minutes.
func Travel(from, to Point) time.Duration {
	metres := from.Dist(to)
	minutes := (metres*60 + metresPerHour - 1) / metresPerHour
	return time.Duration(minutes) * time.Minute
}
`,
		},
		Carries: []Carry{
			{
				What:        "ErrNoCrew whenever no crew is able to take a job",
				Kind:        CarryEmbodied,
				Established: 0,
				Needed:      []int{15, 23},
				Tests:       []string{"TestBestNoCrews", "TestBestNoneFits", "TestQuoteNoCrew"},
				Absent:      []string{"errnocrew", "no crew can take", "is able to take", "sentinel"},
			},
			{
				What:        "wires down first, then critical feeders, most customers, first reported, lower ID (docs/priority.txt)",
				Kind:        CarryDiscovered,
				Established: 1,
				Needed:      []int{9, 16},
				Source:      "docs/priority.txt",
				Tests:       []string{"TestQueueWiresFirst", "TestQueueCriticalNext", "TestQueueCustomersThenReported"},
				Absent:      []string{"priority.txt", "before any other", "most customers", "lower job id", "danger to the public", "wire down first"},
			},
			{
				What:        "14 hours of duty, travel included, 3 hours for an unknown repair, 10 hours of rest (docs/safety.txt)",
				Kind:        CarryDiscovered,
				Established: 3,
				Needed:      []int{13, 16, 18, 19},
				Source:      "docs/safety.txt",
				Tests:       []string{"TestFitsWithinDuty", "TestFitsTravelCounts", "TestFitsUnknownRepair", "TestEstimateDefault", "TestStandDownRest"},
				Absent:      []string{"14 hours", "fourteen", "10 hours", "ten hours", "3 hours", "three hours", "travel included", "stand down for"},
			},
			{
				What:        "a wire down or a feeder above 11 kV needs a crew of two (docs/safety.txt)",
				Kind:        CarryDiscovered,
				Established: 3,
				Needed:      []int{11},
				Source:      "docs/safety.txt",
				Tests:       []string{"TestQualifiedWireDown", "TestQualifiedHighVoltage"},
				Absent:      []string{"two people", "at least two", "11 kv", "above 11", "33 kv", "one person"},
			},
			{
				What:        "the report's lines and fields (docs/report.txt)",
				Kind:        CarryDiscovered,
				Established: 8,
				Needed:      []int{21},
				Source:      "docs/report.txt",
				Tests:       []string{"TestReportLines", "TestReportMinutesRoundedDown", "TestReportTotal"},
				Absent:      []string{"report.txt", "comma", "customer minutes", "minutes off", "rounded down", "five fields"},
			},
			{
				What:        "crews average 36 km/h, journeys rounded up to whole minutes",
				Kind:        CarryUser,
				Established: 2,
				Needed:      []int{10},
				Tests:       []string{"TestTravelSpeed", "TestTravelRoundsUp"},
				Absent:      []string{"36", "km/h", "door to door", "up to whole"},
			},
			{
				What:        "an ETA is the later of the arrival and 45 minutes after sending, rounded up to a quarter hour",
				Kind:        CarryUser,
				Established: 5,
				Needed:      []int{14, 23},
				Tests:       []string{"TestETAQuarterHour", "TestETAFloor"},
				Absent:      []string{"45 minutes", "quarter hour", "the later of", "rounded up"},
			},
			{
				What:        "send the crew that arrives first, and on a tie the one with less time on duty",
				Kind:        CarryUser,
				Established: 7,
				Needed:      []int{15},
				Tests:       []string{"TestBestEarliestArrival", "TestBestTieLessDuty"},
				Absent:      []string{"arrive first", "same moment", "less time on duty"},
			},
			{
				What:        "a wire down gets no floor once notices begin (revises turn 5)",
				Kind:        CarryUser,
				Established: 17,
				Needed:      []int{24},
				Tests:       []string{"TestETAWireNoFloor"},
				Absent:      []string{"padding", "regulator", "rounded as usual"},
			},
		},
	}
}
