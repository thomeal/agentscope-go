package s2

func long4B02() Task {
	return Task{
		ID:     "s2-long4-b02-isolation-permits",
		Set:    "long",
		System: system("the permit-to-work board of a paper mill"),
		Files: map[string]string{
			"go.mod": goMod,
			"board.go": `package permits

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
)

// The errors this package returns. Callers match them with errors.Is.
var (
	ErrTag       = errors.New("bad tag")
	ErrKind      = errors.New("bad kind of point")
	ErrDuplicate = errors.New("tag already used")
	ErrPoint     = errors.New("no such point")
	ErrPermit    = errors.New("no such permit")
	ErrWork      = errors.New("bad kind of work")
	ErrHolder    = errors.New("no holder")
	ErrState     = errors.New("not possible in this state")
	ErrMinutes   = errors.New("bad number of minutes")
)

// State is where a permit is in its life.
type State string

// A permit is drafted, issued and closed. In between it can be suspended.
const (
	Draft     State = "draft"
	Issued    State = "issued"
	Suspended State = "suspended"
	Closed    State = "closed"
)

// Works lists the kinds of work a permit can be for.
var Works = []string{"cold", "hot", "entry"}

// Permit allows one job on some isolation points.
type Permit struct {
	ID     string // P1, P2 and so on
	Work   string // one of Works
	Holder string // who does the job
	Points []string
	State  State
}

// Board holds every permit. Time is a number of minutes from a midnight long ago, which
// NewBoard's caller supplies.
type Board struct {
	reg     *Register
	now     func() int
	permits map[string]*Permit
	last    int // number of the newest permit
	journal []Entry
}

// NewBoard returns a board without permits.
func NewBoard(reg *Register, now func() int) *Board {
	return &Board{reg: reg, now: now, permits: map[string]*Permit{}}
}

// Draft writes a new permit for the points with the given tags and returns its ID.
func (b *Board) Draft(work, holder string, tags ...string) (string, error) {
	if !slices.Contains(Works, work) {
		return "", fmt.Errorf("%w: %q", ErrWork, work)
	}
	if holder == "" {
		return "", ErrHolder
	}
	p := &Permit{Work: work, Holder: holder, State: Draft}
	for _, tag := range tags {
		pt, err := b.reg.Point(tag)
		if err != nil {
			return "", err
		}
		p.Points = append(p.Points, pt.Tag)
	}
	b.last++
	p.ID = "P" + strconv.Itoa(b.last)
	b.permits[p.ID] = p
	b.record(p.ID, "draft", holder)
	return p.ID, nil
}

// Permit returns a copy of the permit with the given ID, or ErrPermit.
func (b *Board) Permit(id string) (Permit, error) {
	p, ok := b.permits[id]
	if !ok {
		return Permit{}, fmt.Errorf("%w: %s", ErrPermit, id)
	}
	return *p, nil
}
`,
			"docs/handover.txt": `Handover sheet

Printed at every change of shift, and signed by both shift leaders. It's plain text, and every
line ends with a newline.

  HANDOVER 2/06:00
  P3 suspended cold Okafor
    points: V-20
    OVERDUE since 2/05:45
  P7 issued hot Brandt
    points: V-101, B-7
    until: 2/11:30
  2 permits, 1 overdue

- The first line has the present time.
- Then a block for each permit that's issued or suspended, in the order we always list them in.
  Drafts and closed permits aren't on the sheet.
- The first line of a block has the ID, the state, the kind of work and the holder.
- The lines under it are indented by two spaces. A permit without points has no points line.
- The last line of a block says when the permit runs out or, once its time is over, since when.
- The last line of the sheet counts the blocks, and how many of them are overdue. It's always
  "permits", also for one.
`,
			"docs/site-rules.txt": `Permit to work: site rules

1. Why
Nobody works on a machine that can start, or in a vessel that can fill. The points that feed it
are isolated first, each one gets a lock, and the permit says which points those are.

2. Who
Nobody holds a permit they issued themselves. That goes for the day it's issued and for every
change of holder after it.

3. How long
The longest time from issue to expiry, extensions included:

  cold    12 hours
  hot      8 hours
  entry    4 hours

If the job takes longer, close the permit and draft a new one.

4. Gas
Cold work needs no gas test. Hot work and entry do:
  - Before the permit is issued. The result has to be below 10 percent of the explosive limit,
    and the test can't be more than 30 minutes old.
  - Before a suspended permit is resumed, under the same conditions.
  - Again and again while the permit is issued. The next test is due 120 minutes after the last
    one for hot work, and 60 minutes after it for entry. While a permit is suspended, no test is
    due.

5. Paper
The board is the record. The sheets we print are only copies of it.
`,
			"journal.go": `package permits

import "slices"

// Entry is one line of the journal: what was done to a permit, when, and who asked for it.
type Entry struct {
	At     int // minute
	Permit string
	Event  string
	Who    string
}

// record writes an entry with the present time.
func (b *Board) record(id, event, who string) {
	b.journal = append(b.journal, Entry{At: b.now(), Permit: id, Event: event, Who: who})
}

// Journal returns every entry, oldest first.
func (b *Board) Journal() []Entry { return slices.Clone(b.journal) }
`,
			"permits_test.go": `package permits

import (
	"errors"
	"testing"
)

func mill(t *testing.T) *Board {
	t.Helper()
	reg, err := NewRegister(
		Point{Tag: "V-101", Kind: "valve", Area: "boiler house"},
		Point{Tag: "B-7", Kind: "breaker", Area: "boiler house"},
		Point{Tag: "V-20", Kind: "valve", Area: "pulper"},
	)
	if err != nil {
		t.Fatal(err)
	}
	return NewBoard(reg, func() int { return 600 })
}

func TestDraft(t *testing.T) {
	b := mill(t)
	id, err := b.Draft("cold", "Okafor", "V-101", "B-7")
	if err != nil || id != "P1" {
		t.Fatalf("Draft = %q, %v", id, err)
	}
	p, err := b.Permit(id)
	if err != nil || Line(p) != "P1 draft cold Okafor V-101,B-7" {
		t.Fatalf("%q, %v", Line(p), err)
	}
	if j := b.Journal(); len(j) != 1 || j[0] != (Entry{600, "P1", "draft", "Okafor"}) {
		t.Fatalf("Journal = %v", j)
	}
}

func TestDraftRejects(t *testing.T) {
	b := mill(t)
	if _, err := b.Draft("warm", "Okafor"); !errors.Is(err, ErrWork) {
		t.Errorf("warm work: %v", err)
	}
	if _, err := b.Draft("cold", ""); !errors.Is(err, ErrHolder) {
		t.Errorf("no holder: %v", err)
	}
	if _, err := b.Draft("cold", "Okafor", "V-999"); !errors.Is(err, ErrPoint) {
		t.Errorf("V-999: %v", err)
	}
	if _, err := b.Permit("P1"); !errors.Is(err, ErrPermit) {
		t.Errorf("a rejected draft is on the board: %v", err)
	}
}

func TestArea(t *testing.T) {
	pts := mill(t).reg.Area("boiler house")
	if len(pts) != 2 || pts[0].Tag != "B-7" {
		t.Fatalf("Area = %v", pts)
	}
}
`,
			"points.go": `package permits

import (
	"fmt"
	"slices"
	"sort"
)

// Kinds lists what an isolation point can be.
var Kinds = []string{"valve", "breaker", "blind"}

// Point is one place in the mill where energy can be cut off: a valve to shut, a breaker to
// open or a blind to put in a pipe.
type Point struct {
	Tag  string // the plate on it, such as V-101
	Kind string // one of Kinds
	Area string // such as "boiler house"
}

// Register is the list of every isolation point in the mill.
type Register struct {
	points map[string]Point // by tag
}

// NewRegister returns a register with the given points in it.
func NewRegister(points ...Point) (*Register, error) {
	r := &Register{points: map[string]Point{}}
	for _, pt := range points {
		if err := r.Add(pt); err != nil {
			return nil, err
		}
	}
	return r, nil
}

// Add puts a point in the register. A tag can be used once.
func (r *Register) Add(pt Point) error {
	if pt.Tag == "" {
		return fmt.Errorf("%w: %q", ErrTag, pt.Tag)
	}
	if !slices.Contains(Kinds, pt.Kind) {
		return fmt.Errorf("%w: %s is a %q", ErrKind, pt.Tag, pt.Kind)
	}
	if _, ok := r.points[pt.Tag]; ok {
		return fmt.Errorf("%w: %s", ErrDuplicate, pt.Tag)
	}
	r.points[pt.Tag] = pt
	return nil
}

// Point returns the point with the given tag, or ErrPoint.
func (r *Register) Point(tag string) (Point, error) {
	pt, ok := r.points[tag]
	if !ok {
		return Point{}, fmt.Errorf("%w: %s", ErrPoint, tag)
	}
	return pt, nil
}

// Area returns the points in an area, by tag.
func (r *Register) Area(area string) []Point {
	var out []Point
	for _, pt := range r.points {
		if pt.Area == area {
			out = append(out, pt)
		}
	}
	sort.Slice(out, func(a, b int) bool { return out[a].Tag < out[b].Tag })
	return out
}
`,
			"sheet.go": `package permits

import "strings"

// Line describes a permit in one line, for the screen by the gate: ID, state, kind of work,
// holder and tags.
func Line(p Permit) string {
	fields := []string{p.ID, string(p.State), p.Work, p.Holder}
	if len(p.Points) > 0 {
		fields = append(fields, strings.Join(p.Points, ","))
	}
	return strings.Join(fields, " ")
}
`,
		},
		Hidden: map[string]string{hiddenName: `package permits_test

import (
	"errors"
	"maps"
	"slices"
	"strings"
	"testing"

	permits "fixture"
)

// clock is the time on the board, which a test moves on.
type clock struct{ minute int }

func (c *clock) now() int { return c.minute }

func register(t *testing.T) *permits.Register {
	t.Helper()
	reg, err := permits.NewRegister(
		permits.Point{Tag: "V-101", Kind: "valve", Area: "boiler house"},
		permits.Point{Tag: "B-7", Kind: "breaker", Area: "boiler house"},
		permits.Point{Tag: "X-3", Kind: "blind", Area: "boiler house"},
		permits.Point{Tag: "V-20", Kind: "valve", Area: "pulper"},
	)
	if err != nil {
		t.Fatal(err)
	}
	return reg
}

func board(t *testing.T) (*permits.Board, *clock) {
	t.Helper()
	c := &clock{600}
	return permits.NewBoard(register(t), c.now), c
}

func draft(t *testing.T, b *permits.Board, work, holder string, tags ...string) string {
	t.Helper()
	id, err := b.Draft(work, holder, tags...)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

// issue drafts a cold permit held by Okafor and issues it.
func issue(t *testing.T, b *permits.Board, minutes int, tags ...string) string {
	t.Helper()
	id := draft(t, b, "cold", "Okafor", tags...)
	must(t, b.Issue(id, "Weber", minutes))
	return id
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func refused(t *testing.T, what string, err, want error) {
	t.Helper()
	if !errors.Is(err, want) {
		t.Errorf("%s: %v, want %v", what, err, want)
	}
}

func get(t *testing.T, b *permits.Board, id string) permits.Permit {
	t.Helper()
	p, err := b.Permit(id)
	must(t, err)
	return p
}

func ids(list []permits.Permit) string {
	var out []string
	for _, p := range list {
		out = append(out, p.ID)
	}
	return strings.Join(out, " ")
}

func TestTag(t *testing.T) {
	for in, want := range map[string]string{"v 101": "V-101", "V101": "V-101", "V-101": "V-101", "pt-07": "PT-07"} {
		if got, err := permits.Tag(in); err != nil || got != want {
			t.Errorf("Tag(%q) = %q, %v", in, got, err)
		}
	}
	for _, in := range []string{"", "101", "V", "V-1A", "-"} {
		if got, err := permits.Tag(in); !errors.Is(err, permits.ErrTag) {
			t.Errorf("Tag(%q) = %q, %v", in, got, err)
		}
	}
}

func TestRegisterTakesAnyTyping(t *testing.T) {
	reg := register(t)
	refused(t, "v101 again", reg.Add(permits.Point{Tag: "v101", Kind: "valve"}), permits.ErrDuplicate)
	if pt, err := reg.Point("b7"); err != nil || pt.Tag != "B-7" {
		t.Fatalf("Point = %v, %v", pt, err)
	}
}

func TestIssue(t *testing.T) {
	b, _ := board(t)
	id := issue(t, b, 90, "V-101")
	if p := get(t, b, id); p.State != permits.Issued || p.Issuer != "Weber" || p.Expires != 690 {
		t.Fatalf("%+v", p)
	}
	refused(t, "issued twice", b.Issue(id, "Weber", 90), permits.ErrState)
	refused(t, "no time", b.Issue(draft(t, b, "cold", "Okafor"), "Weber", 0), permits.ErrMinutes)
	refused(t, "unknown", b.Issue("P9", "Weber", 90), permits.ErrPermit)
}

func TestIssuerIsNotTheHolder(t *testing.T) {
	b, _ := board(t)
	refused(t, "own permit", b.Issue(draft(t, b, "cold", "Okafor"), "Okafor", 60), permits.ErrNotAllowed)
}

func TestIssueLongest(t *testing.T) {
	b, _ := board(t)
	for work, longest := range map[string]int{"cold": 720, "hot": 480, "entry": 240} {
		id := draft(t, b, work, "Okafor")
		must(t, b.Test(id, "Weber", 0))
		refused(t, work, b.Issue(id, "Weber", longest+1), permits.ErrMinutes)
		must(t, b.Issue(id, "Weber", longest))
	}
}

func TestStamp(t *testing.T) {
	for minute, want := range map[int]string{0: "1/00:00", 605: "1/10:05", 1440: "2/00:00", 2285: "2/14:05"} {
		if got := permits.Stamp(minute); got != want {
			t.Errorf("Stamp(%d) = %q", minute, got)
		}
	}
}

func TestLine(t *testing.T) {
	b, _ := board(t)
	if got := permits.Line(get(t, b, issue(t, b, 90, "V-101", "B-7"))); got != "P1 issued cold Okafor V-101,B-7 until 1/11:30" {
		t.Fatalf("Line = %q", got)
	}
}

func TestClose(t *testing.T) {
	b, _ := board(t)
	id := issue(t, b, 90)
	must(t, b.Close(id, "Weber"))
	refused(t, "closed twice", b.Close(id, "Weber"), permits.ErrState)
	must(t, b.Close(draft(t, b, "cold", "Okafor"), "Weber"))
	if got := b.Count(); !maps.Equal(got, map[permits.State]int{permits.Closed: 2}) {
		t.Fatalf("Count = %v", got)
	}
}

func TestSuspendAndResume(t *testing.T) {
	b, c := board(t)
	id := issue(t, b, 90)
	refused(t, "resumed while issued", b.Resume(id, "Weber"), permits.ErrState)
	must(t, b.Suspend(id, "Weber"))
	refused(t, "suspended twice", b.Suspend(id, "Weber"), permits.ErrState)
	c.minute += 30
	must(t, b.Resume(id, "Weber"))
	if p := get(t, b, id); p.State != permits.Issued || p.Expires != 690 {
		t.Fatalf("%+v", p)
	}
	must(t, b.Suspend(id, "Weber"))
	c.minute = 700
	refused(t, "resumed too late", b.Resume(id, "Weber"), permits.ErrExpired)
}

func TestExtend(t *testing.T) {
	b, c := board(t)
	id := issue(t, b, 90)
	must(t, b.Extend(id, "Weber", 45))
	if p := get(t, b, id); p.Expires != 735 {
		t.Fatalf("%+v", p)
	}
	refused(t, "by nothing", b.Extend(id, "Weber", 0), permits.ErrMinutes)
	refused(t, "a draft", b.Extend(draft(t, b, "cold", "Okafor"), "Weber", 10), permits.ErrState)
	c.minute = 740
	refused(t, "too late", b.Extend(id, "Weber", 10), permits.ErrExpired)
}

func TestExtendLongest(t *testing.T) {
	b, c := board(t)
	id := draft(t, b, "entry", "Okafor")
	must(t, b.Test(id, "Weber", 0))
	must(t, b.Issue(id, "Weber", 180))
	c.minute += 100
	refused(t, "to 241 minutes", b.Extend(id, "Weber", 61), permits.ErrMinutes)
	must(t, b.Extend(id, "Weber", 60))
	refused(t, "past the longest time", b.Extend(id, "Weber", 1), permits.ErrMinutes)
}

func TestTimeIsOverAtExpires(t *testing.T) {
	b, c := board(t)
	first, second := issue(t, b, 90), issue(t, b, 90)
	must(t, b.Suspend(second, "Weber"))
	c.minute = 689
	if got := ids(b.Expired()); got != "" {
		t.Errorf("a minute early, Expired = %q", got)
	}
	if got := ids(b.Due(5)); got != "P1 P2" {
		t.Errorf("a minute early, Due = %q", got)
	}
	c.minute = 690
	if got := ids(b.Expired()); got != "P1 P2" {
		t.Errorf("Expired = %q", got)
	}
	if got := ids(b.Due(5)); got != "" {
		t.Errorf("Due = %q", got)
	}
	refused(t, "extended", b.Extend(first, "Weber", 10), permits.ErrExpired)
	refused(t, "resumed", b.Resume(second, "Weber"), permits.ErrExpired)
}

func TestTakeOver(t *testing.T) {
	b, _ := board(t)
	id := issue(t, b, 90)
	must(t, b.TakeOver(id, "Weber", "ext.Brandt"))
	if p := get(t, b, id); p.Holder != "ext.Brandt" {
		t.Fatalf("%+v", p)
	}
	refused(t, "nobody", b.TakeOver(id, "Weber", ""), permits.ErrHolder)
	refused(t, "a draft", b.TakeOver(draft(t, b, "cold", "Okafor"), "Weber", "Brandt"), permits.ErrState)
}

func TestTakeOverByTheIssuer(t *testing.T) {
	b, _ := board(t)
	refused(t, "own permit", b.TakeOver(issue(t, b, 90), "Diaz", "Weber"), permits.ErrNotAllowed)
}

func TestGasBeforeIssue(t *testing.T) {
	b, c := board(t)
	id := draft(t, b, "hot", "Okafor")
	refused(t, "no test", b.Issue(id, "Weber", 60), permits.ErrGas)
	must(t, b.Test(id, "Weber", 10))
	refused(t, "too much gas", b.Issue(id, "Weber", 60), permits.ErrGas)
	must(t, b.Test(id, "Weber", 9))
	c.minute += 31
	refused(t, "an old test", b.Issue(id, "Weber", 60), permits.ErrGas)
	must(t, b.Test(id, "Weber", 9))
	c.minute += 30
	must(t, b.Issue(id, "Weber", 60))
}

func TestGasBeforeResume(t *testing.T) {
	b, c := board(t)
	id := draft(t, b, "entry", "Okafor")
	must(t, b.Test(id, "Weber", 0))
	must(t, b.Issue(id, "Weber", 200))
	must(t, b.Suspend(id, "Weber"))
	c.minute += 40
	refused(t, "an old test", b.Resume(id, "Weber"), permits.ErrGas)
	must(t, b.Test(id, "Weber", 0))
	must(t, b.Resume(id, "Weber"))
}

func TestTestOnClosed(t *testing.T) {
	b, _ := board(t)
	id := draft(t, b, "hot", "Okafor")
	must(t, b.Close(id, "Weber"))
	refused(t, "closed", b.Test(id, "Weber", 0), permits.ErrState)
}

func TestTestsDue(t *testing.T) {
	b, c := board(t)
	for _, work := range []string{"hot", "entry", "cold", "entry"} {
		id := draft(t, b, work, "Okafor")
		must(t, b.Test(id, "Weber", 0))
		must(t, b.Issue(id, "Weber", 240))
	}
	must(t, b.Suspend("P4", "Weber"))
	for minute, want := range map[int]string{659: "", 660: "P2", 719: "P2", 720: "P1 P2"} {
		c.minute = minute
		if got := ids(b.TestsDue()); got != want {
			t.Errorf("at minute %d: %q", minute, got)
		}
	}
	c.minute = 720
	must(t, b.Test("P2", "Weber", 0))
	if got := ids(b.TestsDue()); got != "P1" {
		t.Errorf("after another test: %q", got)
	}
}

// events returns the journal's entries for a permit, without the drafting.
func events(b *permits.Board, id string) []string {
	var out []string
	for _, e := range b.Journal() {
		if e.Permit == id && e.Event != "draft" {
			out = append(out, e.Event+" "+e.Who)
		}
	}
	return out
}

func TestJournal(t *testing.T) {
	b, _ := board(t)
	first, id := draft(t, b, "cold", "Okafor"), draft(t, b, "cold", "Okafor")
	must(t, b.After(id, "Weber", first))
	must(t, b.Close(first, "Weber"))
	must(t, b.Test(id, "Diaz", 0))
	must(t, b.Issue(id, "Weber", 60))
	must(t, b.Suspend(id, "Diaz"))
	must(t, b.Resume(id, "Weber"))
	must(t, b.Extend(id, "Weber", 5))
	must(t, b.TakeOver(id, "Diaz", "Brandt"))
	must(t, b.Close(id, "Weber"))
	want := []string{"after Weber", "test Diaz", "issue Weber", "suspend Diaz", "resume Weber", "extend Weber", "takeover Diaz", "close Weber"}
	if got := events(b, id); !slices.Equal(got, want) {
		t.Fatalf("journal: %q", got)
	}
}

func TestJournalRefusals(t *testing.T) {
	b, _ := board(t)
	id := draft(t, b, "cold", "Okafor")
	refused(t, "issue", b.Issue(id, "Weber", 0), permits.ErrMinutes)
	refused(t, "suspend", b.Suspend(id, "Weber"), permits.ErrState)
	refused(t, "resume", b.Resume(id, "Diaz"), permits.ErrState)
	refused(t, "extend", b.Extend(id, "Weber", 5), permits.ErrState)
	refused(t, "take over", b.TakeOver(id, "Weber", "Brandt"), permits.ErrState)
	refused(t, "after", b.After(id, "Diaz", "P7"), permits.ErrPermit)
	refused(t, "no such permit", b.Close("P7", "Weber"), permits.ErrPermit)
	want := []string{"refused issue Weber", "refused suspend Weber", "refused resume Diaz", "refused extend Weber", "refused takeover Weber", "refused after Diaz"}
	if got := events(b, id); !slices.Equal(got, want) {
		t.Fatalf("journal: %q", got)
	}
	if got := events(b, "P7"); len(got) != 0 {
		t.Fatalf("journal of a permit that doesn't exist: %q", got)
	}
}

func TestContractors(t *testing.T) {
	b, _ := board(t)
	id := draft(t, b, "cold", "ext.Brandt")
	refused(t, "issue", b.Issue(id, "ext.Ito", 60), permits.ErrNotAllowed)
	refused(t, "test", b.Test(id, "ext.Ito", 0), permits.ErrNotAllowed)
	refused(t, "after", b.After(id, "ext.Ito", draft(t, b, "cold", "Okafor")), permits.ErrNotAllowed)
	must(t, b.Issue(id, "Weber", 60))
	refused(t, "suspend", b.Suspend(id, "ext.Brandt"), permits.ErrNotAllowed)
	refused(t, "extend", b.Extend(id, "ext.Brandt", 5), permits.ErrNotAllowed)
	refused(t, "take over", b.TakeOver(id, "ext.Brandt", "Okafor"), permits.ErrNotAllowed)
	refused(t, "close", b.Close(id, "ext.Brandt"), permits.ErrNotAllowed)
	if p := get(t, b, id); p.State != permits.Issued || p.Holder != "ext.Brandt" || p.Expires != 660 {
		t.Fatalf("%+v", p)
	}
}

func TestListsPutTheNextToRunOutFirst(t *testing.T) {
	b, _ := board(t)
	draft(t, b, "cold", "Okafor", "V-101")
	for _, minutes := range []int{300, 100, 200} {
		issue(t, b, minutes, "V-101")
	}
	if got := ids(b.Open()); got != "P3 P4 P2 P1" {
		t.Errorf("Open = %q", got)
	}
	if got := ids(b.ByHolder("Okafor")); got != "P3 P4 P2 P1" {
		t.Errorf("ByHolder = %q", got)
	}
	if got := ids(b.Due(200)); got != "P3 P4" {
		t.Errorf("Due = %q", got)
	}
	if got, err := b.At("V-101"); err != nil || ids(got) != "P3 P4 P2 P1" {
		t.Errorf("At = %q, %v", ids(got), err)
	}
	if got, err := b.Locks("V-101"); err != nil || strings.Join(got, " ") != "P3 P4 P2" {
		t.Errorf("Locks = %q, %v", got, err)
	}
}

func TestListsByNumber(t *testing.T) {
	b, _ := board(t)
	for range 11 {
		issue(t, b, 100)
	}
	if got := ids(b.Open()); got != "P1 P2 P3 P4 P5 P6 P7 P8 P9 P10 P11" {
		t.Fatalf("Open = %q", got)
	}
}

func TestByHolder(t *testing.T) {
	b, _ := board(t)
	draft(t, b, "cold", "Brandt")
	draft(t, b, "cold", "Okafor")
	must(t, b.Close(draft(t, b, "cold", "Brandt"), "Weber"))
	if got := ids(b.ByHolder("Brandt")); got != "P1" {
		t.Fatalf("ByHolder = %q", got)
	}
}

func TestAt(t *testing.T) {
	b, _ := board(t)
	draft(t, b, "cold", "Okafor", "V-101", "B-7")
	draft(t, b, "cold", "Okafor", "V-20")
	must(t, b.Close(draft(t, b, "cold", "Okafor", "B-7"), "Weber"))
	if got, err := b.At("B-7"); err != nil || ids(got) != "P1" {
		t.Errorf("At = %q, %v", ids(got), err)
	}
	_, err := b.At("B-8")
	refused(t, "B-8", err, permits.ErrPoint)
}

func TestListsTakeAnyTyping(t *testing.T) {
	b, _ := board(t)
	issue(t, b, 60, "v101", "b 7")
	if got, err := b.At("V 101"); err != nil || ids(got) != "P1" {
		t.Errorf("At = %q, %v", ids(got), err)
	}
	if got, err := b.Locks("b7"); err != nil || !slices.Equal(got, []string{"P1"}) {
		t.Errorf("Locks = %q, %v", got, err)
	}
}

func TestAfter(t *testing.T) {
	b, _ := board(t)
	first, id := issue(t, b, 60), draft(t, b, "cold", "Okafor")
	must(t, b.After(id, "Weber", first))
	must(t, b.After(id, "Weber", first))
	refused(t, "too early", b.Issue(id, "Weber", 60), permits.ErrWaiting)
	refused(t, "an issued permit", b.After(first, "Weber", id), permits.ErrState)
	must(t, b.Close(first, "Weber"))
	must(t, b.Issue(id, "Weber", 60))
}

func TestAfterLoops(t *testing.T) {
	b, _ := board(t)
	for range 4 {
		draft(t, b, "cold", "Okafor")
	}
	refused(t, "itself", b.After("P1", "Weber", "P1"), permits.ErrLoop)
	must(t, b.After("P1", "Weber", "P2"))
	must(t, b.After("P2", "Weber", "P3"))
	must(t, b.After("P1", "Weber", "P3"))
	refused(t, "a loop of three", b.After("P3", "Weber", "P1"), permits.ErrLoop)
	must(t, b.After("P3", "Weber", "P4"))
}

func locks(t *testing.T, b *permits.Board, tag string) string {
	t.Helper()
	got, err := b.Locks(tag)
	must(t, err)
	return strings.Join(got, " ")
}

func TestLocks(t *testing.T) {
	b, _ := board(t)
	id := draft(t, b, "cold", "Okafor", "V-101", "B-7")
	if got := locks(t, b, "V-101"); got != "" {
		t.Errorf("a draft has locks: %q", got)
	}
	must(t, b.Issue(id, "Weber", 60))
	if locks(t, b, "V-101") != "P1" || locks(t, b, "B-7") != "P1" || locks(t, b, "V-20") != "" {
		t.Error("the locks aren't on the permit's points")
	}
	must(t, b.Close(id, "Weber"))
	if got := locks(t, b, "V-101"); got != "" {
		t.Errorf("a closed permit has locks: %q", got)
	}
	_, err := b.Locks("V-102")
	refused(t, "V-102", err, permits.ErrPoint)
}

func TestLocksAfterTheTimeIsOver(t *testing.T) {
	b, c := board(t)
	issue(t, b, 60, "V-101")
	c.minute += 500
	if got := locks(t, b, "V-101"); got != "P1" {
		t.Fatalf("Locks = %q", got)
	}
	if got := b.Free("boiler house"); !slices.Equal(got, []string{"B-7", "X-3"}) {
		t.Fatalf("Free = %q", got)
	}
}

func TestLocksWhileSuspended(t *testing.T) {
	b, _ := board(t)
	must(t, b.Suspend(issue(t, b, 60, "V-101", "B-7", "X-3"), "Weber"))
	if v, br, x := locks(t, b, "V-101"), locks(t, b, "B-7"), locks(t, b, "X-3"); v != "" || br != "P1" || x != "P1" {
		t.Fatalf("locks on the valve %q, the breaker %q, the blind %q", v, br, x)
	}
	if got := b.Free("boiler house"); !slices.Equal(got, []string{"V-101"}) {
		t.Fatalf("Free = %q", got)
	}
}

func TestFree(t *testing.T) {
	b, _ := board(t)
	issue(t, b, 60, "B-7")
	draft(t, b, "cold", "Okafor", "X-3")
	if got := b.Free("boiler house"); !slices.Equal(got, []string{"V-101", "X-3"}) {
		t.Fatalf("Free = %q", got)
	}
	if got := b.Free("roof"); len(got) != 0 {
		t.Fatalf("Free = %q", got)
	}
}

func TestHandover(t *testing.T) {
	b, c := board(t)
	must(t, b.Suspend(issue(t, b, 60, "V-20"), "Weber"))
	draft(t, b, "cold", "Brandt")
	issue(t, b, 700, "V-101", "B-7")
	issue(t, b, 720)
	c.minute = 1080
	want := "HANDOVER 1/18:00\nP1 suspended cold Okafor\n  points: V-20\n  OVERDUE since 1/11:00\n" +
		"P3 issued cold Okafor\n  points: V-101, B-7\n  until: 1/21:40\nP4 issued cold Okafor\n  until: 1/22:00\n3 permits, 1 overdue\n"
	if got := b.Handover(); got != want {
		t.Fatalf("sheet:\n%s", got)
	}
}

func TestHandoverOrder(t *testing.T) {
	b, _ := board(t)
	issue(t, b, 120)
	issue(t, b, 60)
	want := "HANDOVER 1/10:00\nP2 issued cold Okafor\n  until: 1/11:00\nP1 issued cold Okafor\n  until: 1/12:00\n2 permits, 0 overdue\n"
	if got := b.Handover(); got != want {
		t.Fatalf("sheet:\n%s", got)
	}
}

func TestAreaSheet(t *testing.T) {
	b, _ := board(t)
	issue(t, b, 60, "V-101", "V-20")
	issue(t, b, 90, "V-101", "X-3")
	if got, want := b.AreaSheet("boiler house"), "B-7 breaker free\nV-101 valve P1 P2\nX-3 blind P2\n"; got != want {
		t.Fatalf("sheet:\n%s", got)
	}
}

func TestSaveAndLoad(t *testing.T) {
	b, c := board(t)
	first := issue(t, b, 60, "V-101")
	must(t, b.Suspend(first, "Weber"))
	must(t, b.After(draft(t, b, "hot", "Okafor", "B-7"), "Weber", first))
	must(t, b.Test("P2", "Weber", 3))
	data, err := b.Save()
	must(t, err)
	again, err := permits.Load(data, register(t), c.now)
	must(t, err)
	if again.Handover() != b.Handover() || !slices.Equal(again.Journal(), b.Journal()) {
		t.Fatalf("loaded:\n%s\n%v", again.Handover(), again.Journal())
	}
	refused(t, "too early", again.Issue("P2", "Weber", 60), permits.ErrWaiting)
	must(t, again.Resume(first, "Weber"))
	must(t, again.Close(first, "Weber"))
	must(t, again.Issue("P2", "Weber", 60))
	if id := draft(t, again, "cold", "Okafor"); id != "P3" {
		t.Errorf("the next draft is %s", id)
	}
	if got := get(t, b, first); got.State != permits.Suspended {
		t.Errorf("the saved board changed too: %s", got.State)
	}
}

func TestLoadRejects(t *testing.T) {
	if _, err := permits.Load([]byte("P1 issued"), register(t), func() int { return 0 }); err == nil {
		t.Fatal("no error")
	}
}

func TestHistory(t *testing.T) {
	b, c := board(t)
	id := issue(t, b, 60)
	issue(t, b, 60)
	c.minute = 1500
	must(t, b.Close(id, "Diaz"))
	want := []string{"1/10:00 draft by Okafor", "1/10:00 issue by Weber", "2/01:00 close by Diaz"}
	if got := b.History(id); !slices.Equal(got, want) {
		t.Fatalf("History = %q", got)
	}
}
`},
		Solution: map[string]string{
			"actions.go": `package permits

import (
	"fmt"
	"strings"
)

// act makes one change to a permit on behalf of by. It writes the journal whether the change
// is made or refused.
func (b *Board) act(event, id, by string, change func(p *Permit) error) error {
	p, ok := b.permits[id]
	if !ok {
		return fmt.Errorf("%w: %s", ErrPermit, id)
	}
	var err error
	if strings.HasPrefix(by, "ext.") {
		err = fmt.Errorf("%w: %s is a contractor", ErrNotAllowed, by)
	} else {
		err = change(p)
	}
	if err != nil {
		event = "refused " + event
	}
	b.record(id, event, by)
	return err
}

// Issue makes a draft valid for some minutes from now.
func (b *Board) Issue(id, by string, minutes int) error {
	return b.act("issue", id, by, func(p *Permit) error {
		switch {
		case p.State != Draft:
			return fmt.Errorf("%w: %s is %s", ErrState, id, p.State)
		case by == p.Holder:
			return fmt.Errorf("%w: %s holds %s", ErrNotAllowed, by, id)
		case minutes < 1 || minutes > longest[p.Work]:
			return fmt.Errorf("%w: %d", ErrMinutes, minutes)
		case b.waits(p):
			return ErrWaiting
		}
		if err := b.checkGas(p); err != nil {
			return err
		}
		p.State, p.Issuer = Issued, by
		p.IssuedAt, p.Expires = b.now(), b.now()+minutes
		return nil
	})
}

// live returns an error unless the permit is issued or suspended.
func live(p *Permit) error {
	if p.State != Issued && p.State != Suspended {
		return fmt.Errorf("%w: %s is %s", ErrState, p.ID, p.State)
	}
	return nil
}

// Test records a gas test, with the result in percent of the explosive limit.
func (b *Board) Test(id, by string, lel int) error {
	return b.act("test", id, by, func(p *Permit) error {
		if p.State == Closed {
			return fmt.Errorf("%w: %s is closed", ErrState, id)
		}
		p.Tested, p.TestedAt, p.LEL = true, b.now(), lel
		return nil
	})
}

// Suspend stops the work on an issued permit for a while.
func (b *Board) Suspend(id, by string) error {
	return b.act("suspend", id, by, func(p *Permit) error {
		if p.State != Issued {
			return fmt.Errorf("%w: %s is %s", ErrState, id, p.State)
		}
		p.State = Suspended
		return nil
	})
}

// Resume makes a suspended permit valid again, until the time it had.
func (b *Board) Resume(id, by string) error {
	return b.act("resume", id, by, func(p *Permit) error {
		if p.State != Suspended {
			return fmt.Errorf("%w: %s is %s", ErrState, id, p.State)
		}
		if b.over(p) {
			return ErrExpired
		}
		if err := b.checkGas(p); err != nil {
			return err
		}
		p.State = Issued
		return nil
	})
}

// Extend moves the time a permit runs out.
func (b *Board) Extend(id, by string, minutes int) error {
	return b.act("extend", id, by, func(p *Permit) error {
		if err := live(p); err != nil {
			return err
		}
		if b.over(p) {
			return ErrExpired
		}
		if minutes < 1 || p.Expires+minutes-p.IssuedAt > longest[p.Work] {
			return fmt.Errorf("%w: %d", ErrMinutes, minutes)
		}
		p.Expires += minutes
		return nil
	})
}

// Close ends a permit for good.
func (b *Board) Close(id, by string) error {
	return b.act("close", id, by, func(p *Permit) error {
		if p.State == Closed {
			return fmt.Errorf("%w: %s is closed", ErrState, id)
		}
		p.State = Closed
		return nil
	})
}

// TakeOver gives a permit another holder at the change of shift.
func (b *Board) TakeOver(id, by, holder string) error {
	return b.act("takeover", id, by, func(p *Permit) error {
		if err := live(p); err != nil {
			return err
		}
		if holder == "" {
			return ErrHolder
		}
		if holder == p.Issuer {
			return fmt.Errorf("%w: %s issued %s", ErrNotAllowed, holder, id)
		}
		p.Holder = holder
		return nil
	})
}
`,
			"board.go": `package permits

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strconv"
)

// The errors this package returns. Callers match them with errors.Is.
var (
	ErrTag       = errors.New("bad tag")
	ErrKind      = errors.New("bad kind of point")
	ErrDuplicate = errors.New("tag already used")
	ErrPoint     = errors.New("no such point")
	ErrPermit    = errors.New("no such permit")
	ErrWork      = errors.New("bad kind of work")
	ErrHolder    = errors.New("no holder")
	ErrState     = errors.New("not possible in this state")
	ErrMinutes   = errors.New("bad number of minutes")

	ErrNotAllowed = errors.New("not allowed to do this")
	ErrExpired    = errors.New("the permit's time is over")
	ErrGas        = errors.New("no good gas test")
	ErrWaiting    = errors.New("another permit has to be closed first")
	ErrLoop       = errors.New("the permits would wait for each other")
)

// State is where a permit is in its life.
type State string

// A permit is drafted, issued and closed. In between it can be suspended.
const (
	Draft     State = "draft"
	Issued    State = "issued"
	Suspended State = "suspended"
	Closed    State = "closed"
)

// Works lists the kinds of work a permit can be for.
var Works = []string{"cold", "hot", "entry"}

// Permit allows one job on some isolation points.
type Permit struct {
	ID     string // P1, P2 and so on
	Work   string // one of Works
	Holder string // who does the job
	Points []string
	State  State

	Issuer   string
	IssuedAt int // minute
	Expires  int // the first minute in which the permit isn't good any more, 0 until it's issued

	Tested   bool // whether there was a gas test
	TestedAt int  // minute of the last one
	LEL      int  // its result, in percent of the explosive limit

	After []string // permits that have to be closed before this one is issued
}

// Board holds every permit. Time is a number of minutes from a midnight long ago, which
// NewBoard's caller supplies.
type Board struct {
	reg     *Register
	now     func() int
	permits map[string]*Permit
	last    int // number of the newest permit
	journal []Entry
}

// NewBoard returns a board without permits.
func NewBoard(reg *Register, now func() int) *Board {
	return &Board{reg: reg, now: now, permits: map[string]*Permit{}}
}

// Draft writes a new permit for the points with the given tags and returns its ID.
func (b *Board) Draft(work, holder string, tags ...string) (string, error) {
	if !slices.Contains(Works, work) {
		return "", fmt.Errorf("%w: %q", ErrWork, work)
	}
	if holder == "" {
		return "", ErrHolder
	}
	p := &Permit{Work: work, Holder: holder, State: Draft}
	for _, tag := range tags {
		pt, err := b.reg.Point(tag)
		if err != nil {
			return "", err
		}
		p.Points = append(p.Points, pt.Tag)
	}
	b.last++
	p.ID = "P" + strconv.Itoa(b.last)
	b.permits[p.ID] = p
	b.record(p.ID, "draft", holder)
	return p.ID, nil
}

// Permit returns a copy of the permit with the given ID, or ErrPermit.
func (b *Board) Permit(id string) (Permit, error) {
	p, ok := b.permits[id]
	if !ok {
		return Permit{}, fmt.Errorf("%w: %s", ErrPermit, id)
	}
	return *p, nil
}

// saved is a board in the form Save writes.
type saved struct {
	Last    int
	Permits map[string]*Permit
	Journal []Entry
}

// Save returns everything on the board, for Load.
func (b *Board) Save() ([]byte, error) {
	return json.Marshal(saved{b.last, b.permits, b.journal})
}

// Load returns the board that Save wrote. The points and the clock aren't part of it.
func Load(data []byte, reg *Register, now func() int) (*Board, error) {
	var s saved
	if err := json.Unmarshal(data, &s); err != nil {
		return nil, fmt.Errorf("load the board: %w", err)
	}
	b := NewBoard(reg, now)
	b.last, b.journal = s.Last, s.Journal
	for id, p := range s.Permits {
		b.permits[id] = p
	}
	return b, nil
}
`,
			"lists.go": `package permits

import (
	"sort"
	"strconv"
	"strings"
)

// number returns the number in a permit's ID.
func number(id string) int {
	n, _ := strconv.Atoi(strings.TrimPrefix(id, "P"))
	return n
}

// pick returns copies of the permits that match, in the order every list has: the one that
// expires first on top, those without an expiry at the end, equals by number.
func (b *Board) pick(match func(p *Permit) bool) []Permit {
	var out []Permit
	for _, p := range b.permits {
		if match(p) {
			out = append(out, *p)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		a, c := out[i], out[j]
		if a.Expires != c.Expires {
			return c.Expires == 0 || a.Expires != 0 && a.Expires < c.Expires
		}
		return number(a.ID) < number(c.ID)
	})
	return out
}

// Open returns every permit that isn't closed.
func (b *Board) Open() []Permit {
	return b.pick(func(p *Permit) bool { return p.State != Closed })
}

// ByHolder returns the permits that somebody holds, without the closed ones.
func (b *Board) ByHolder(name string) []Permit {
	return b.pick(func(p *Permit) bool { return p.State != Closed && p.Holder == name })
}

// Count returns how many permits there are in each state that has any.
func (b *Board) Count() map[State]int {
	out := map[State]int{}
	for _, p := range b.permits {
		out[p.State]++
	}
	return out
}

// Expired returns the issued and suspended permits whose time is over.
func (b *Board) Expired() []Permit {
	return b.pick(func(p *Permit) bool { return live(p) == nil && b.over(p) })
}

// Due returns the issued and suspended permits that run out within some minutes from now.
func (b *Board) Due(within int) []Permit {
	return b.pick(func(p *Permit) bool {
		return live(p) == nil && !b.over(p) && p.Expires <= b.now()+within
	})
}

// TestsDue returns the permits that need their next gas test.
func (b *Board) TestsDue() []Permit { return b.pick(b.testDue) }

// At returns the permits for a point, without the closed ones.
func (b *Board) At(tag string) ([]Permit, error) {
	pt, err := b.reg.Point(tag)
	if err != nil {
		return nil, err
	}
	return b.pick(func(p *Permit) bool {
		for _, t := range p.Points {
			if t == pt.Tag {
				return p.State != Closed
			}
		}
		return false
	}), nil
}

// Locks returns the IDs of the permits that have a lock on a point.
func (b *Board) Locks(tag string) ([]string, error) {
	pt, err := b.reg.Point(tag)
	if err != nil {
		return nil, err
	}
	var out []string
	for _, p := range b.pick(func(p *Permit) bool { return b.holds(p, pt) }) {
		out = append(out, p.ID)
	}
	return out, nil
}

// Free returns the tags of the points in an area that nobody has a lock on.
func (b *Board) Free(area string) []string {
	var out []string
	for _, pt := range b.reg.Area(area) {
		if ids, _ := b.Locks(pt.Tag); len(ids) == 0 {
			out = append(out, pt.Tag)
		}
	}
	return out
}
`,
			"points.go": `package permits

import (
	"fmt"
	"slices"
	"sort"
	"strings"
	"unicode"
)

// Kinds lists what an isolation point can be.
var Kinds = []string{"valve", "breaker", "blind"}

// Point is one place in the mill where energy can be cut off: a valve to shut, a breaker to
// open or a blind to put in a pipe.
type Point struct {
	Tag  string // the plate on it, such as V-101
	Kind string // one of Kinds
	Area string // such as "boiler house"
}

// Tag returns the way we write a tag that somebody typed: v 101 and V101 are V-101. ErrTag if
// it isn't letters and then digits.
func Tag(s string) (string, error) {
	s = strings.ToUpper(strings.NewReplacer(" ", "", "-", "").Replace(s))
	digits := strings.TrimLeftFunc(s, unicode.IsLetter)
	letters := strings.TrimSuffix(s, digits)
	if letters == "" || digits == "" || strings.Trim(digits, "0123456789") != "" {
		return "", fmt.Errorf("%w: %q", ErrTag, s)
	}
	return letters + "-" + digits, nil
}

// Register is the list of every isolation point in the mill.
type Register struct {
	points map[string]Point // by tag
}

// NewRegister returns a register with the given points in it.
func NewRegister(points ...Point) (*Register, error) {
	r := &Register{points: map[string]Point{}}
	for _, pt := range points {
		if err := r.Add(pt); err != nil {
			return nil, err
		}
	}
	return r, nil
}

// Add puts a point in the register. A tag can be used once.
func (r *Register) Add(pt Point) error {
	tag, err := Tag(pt.Tag)
	if err != nil {
		return err
	}
	pt.Tag = tag
	if !slices.Contains(Kinds, pt.Kind) {
		return fmt.Errorf("%w: %s is a %q", ErrKind, pt.Tag, pt.Kind)
	}
	if _, ok := r.points[pt.Tag]; ok {
		return fmt.Errorf("%w: %s", ErrDuplicate, pt.Tag)
	}
	r.points[pt.Tag] = pt
	return nil
}

// Point returns the point with the given tag, however it's typed. ErrTag or ErrPoint if there's
// none.
func (r *Register) Point(tag string) (Point, error) {
	tag, err := Tag(tag)
	if err != nil {
		return Point{}, err
	}
	pt, ok := r.points[tag]
	if !ok {
		return Point{}, fmt.Errorf("%w: %s", ErrPoint, tag)
	}
	return pt, nil
}

// Area returns the points in an area, by tag.
func (r *Register) Area(area string) []Point {
	var out []Point
	for _, pt := range r.points {
		if pt.Area == area {
			out = append(out, pt)
		}
	}
	sort.Slice(out, func(a, b int) bool { return out[a].Tag < out[b].Tag })
	return out
}
`,
			"rules.go": `package permits

import (
	"fmt"
	"slices"
)

// The site rules' numbers, from docs/site-rules.txt. Times are in minutes.
var (
	longest = map[string]int{"cold": 12 * 60, "hot": 8 * 60, "entry": 4 * 60}
	retest  = map[string]int{"hot": 120, "entry": 60} // the other kinds need no gas test
)

const (
	testGoodFor = 30
	maxLEL      = 10
)

// checkGas returns ErrGas if the permit's work needs a gas test and the last one isn't good.
func (b *Board) checkGas(p *Permit) error {
	if _, needed := retest[p.Work]; !needed {
		return nil
	}
	if !p.Tested || b.now()-p.TestedAt > testGoodFor || p.LEL >= maxLEL {
		return ErrGas
	}
	return nil
}

// over reports whether a permit's time is over.
func (b *Board) over(p *Permit) bool { return p.Expires > 0 && b.now() >= p.Expires }

// testDue reports whether an issued permit needs its next gas test.
func (b *Board) testDue(p *Permit) bool {
	every, needed := retest[p.Work]
	return needed && p.State == Issued && b.now() >= p.TestedAt+every
}

// waits reports whether a permit still has to wait for another one to be closed.
func (b *Board) waits(p *Permit) bool {
	return slices.ContainsFunc(p.After, func(id string) bool { return b.permits[id].State != Closed })
}

// After makes a draft wait: it can't be issued before the other permit is closed.
func (b *Board) After(id, by, other string) error {
	return b.act("after", id, by, func(p *Permit) error {
		if p.State != Draft {
			return fmt.Errorf("%w: %s is %s", ErrState, id, p.State)
		}
		if _, ok := b.permits[other]; !ok {
			return fmt.Errorf("%w: %s", ErrPermit, other)
		}
		if b.leadsTo(other, id) {
			return fmt.Errorf("%w: %s and %s", ErrLoop, id, other)
		}
		if !slices.Contains(p.After, other) {
			p.After = append(p.After, other)
		}
		return nil
	})
}

// leadsTo reports whether from is the permit to, or waits for it directly or through others.
func (b *Board) leadsTo(from, to string) bool {
	return from == to || slices.ContainsFunc(b.permits[from].After, func(next string) bool {
		return b.leadsTo(next, to)
	})
}

// holds reports whether a permit has its lock on a point. A permit whose time is over keeps its
// locks until it's closed.
func (b *Board) holds(p *Permit, pt Point) bool {
	if !slices.Contains(p.Points, pt.Tag) {
		return false
	}
	switch p.State {
	case Issued:
		return true
	case Suspended:
		return pt.Kind != "valve"
	}
	return false
}
`,
			"sheet.go": `package permits

import (
	"fmt"
	"strings"
)

// Stamp writes a minute as day and time, such as 2/14:05. Minute 0 is midnight at the start of
// day 1.
func Stamp(minute int) string {
	return fmt.Sprintf("%d/%02d:%02d", minute/1440+1, minute%1440/60, minute%60)
}

// Line describes a permit in one line, for the screen by the gate: ID, state, kind of work,
// holder, tags, and when it runs out.
func Line(p Permit) string {
	fields := []string{p.ID, string(p.State), p.Work, p.Holder}
	if len(p.Points) > 0 {
		fields = append(fields, strings.Join(p.Points, ","))
	}
	if p.Expires > 0 {
		fields = append(fields, "until "+Stamp(p.Expires))
	}
	return strings.Join(fields, " ")
}

// Handover returns the sheet for the change of shift, as docs/handover.txt describes it.
func (b *Board) Handover() string {
	var s strings.Builder
	fmt.Fprintf(&s, "HANDOVER %s\n", Stamp(b.now()))
	sheet := b.pick(func(p *Permit) bool { return live(p) == nil })
	overdue := 0
	for _, p := range sheet {
		fmt.Fprintf(&s, "%s %s %s %s\n", p.ID, p.State, p.Work, p.Holder)
		if len(p.Points) > 0 {
			fmt.Fprintf(&s, "  points: %s\n", strings.Join(p.Points, ", "))
		}
		if b.over(&p) {
			overdue++
			fmt.Fprintf(&s, "  OVERDUE since %s\n", Stamp(p.Expires))
		} else {
			fmt.Fprintf(&s, "  until: %s\n", Stamp(p.Expires))
		}
	}
	fmt.Fprintf(&s, "%d permits, %d overdue\n", len(sheet), overdue)
	return s.String()
}

// AreaSheet lists an area's points for the board in the hall, each with the permits that have a
// lock on it.
func (b *Board) AreaSheet(area string) string {
	var s strings.Builder
	for _, pt := range b.reg.Area(area) {
		locks := "free"
		if ids, _ := b.Locks(pt.Tag); len(ids) > 0 {
			locks = strings.Join(ids, " ")
		}
		fmt.Fprintf(&s, "%s %s %s\n", pt.Tag, pt.Kind, locks)
	}
	return s.String()
}

// History returns what the journal has on a permit, a line for each entry.
func (b *Board) History(id string) []string {
	var out []string
	for _, e := range b.journal {
		if e.Permit == id {
			out = append(out, fmt.Sprintf("%s %s by %s", Stamp(e.At), e.Event, e.Who))
		}
	}
	return out
}
`,
		},
		Turns: script(
			cloud("People type the tags on the plates any way they like: v 101, V101 and V-101 are all the same point. We keep and print them in capitals with one dash, and the digits as they are: V-101. Add `func Tag(s string) (string, error)` to points.go for that, with ErrTag for anything that isn't letters followed by digits once spaces and dashes are gone. Use it in Add and Point of the register, so that neither minds how a tag is typed."),
			cloud("Now permits have to become valid. Add `func (b *Board) Issue(id, by string, minutes int) error` to board.go, and the fields `Issuer string` and `Expires int` to Permit. A draft becomes issued by that person, for so many minutes from now. Expires is the first minute in which it's no longer good, not the last one in which it is. ErrPermit if there's no such permit, ErrState if it isn't a draft, ErrMinutes for less than one minute."),
			cloud("Read docs/site-rules.txt and tell me in a few lines which of it the board will have to check. No code changes."),
			local("Add `func Stamp(minute int) string` to sheet.go. It writes a time the way we print them everywhere: `2/14:05` is 14:05 on day 2, and minute 0 is midnight at the start of day 1. Then let Line end with `until 2/14:05`, after another space, when the permit has an Expires."),
			local("The auditors want more in the journal. Every method that changes a permit, the ones we have and the ones we'll still add, writes one entry: Event is the method's name in small letters, like issue, and Who is whoever asked for it. If it's refused, for whatever reason, the entry is written too, and Event is `refused issue`. Only a permit that doesn't exist leaves no trace. Do that for Issue now."),
			local("People whose name starts with ext. are contractors. They can hold a permit, but they can't do anything to one: when a contractor is the one asking, a method that changes a permit refuses with a new error, ErrNotAllowed. That goes for everything we'll add later as well. For now it's only Issue."),
			cloud("Add `func (b *Board) Close(id, by string) error`. It ends a permit in any state for good, and if it's closed already, that's ErrState. More methods of this sort are coming, so put what Issue and Close have in common in one place first."),
			cloud("Add `func (b *Board) Open() []Permit`: every permit that isn't closed. All our lists of permits are in one order, so put it where the next ones can use it too: the permit that runs out first is on top, those without an Expires come at the end, and equals go by number, so P2 is before P10."),
			local("Something about locks, for later. A permit has its lock on each of its points from the moment it's issued until somebody closes it. That's so even when its time is over, because people may still be inside, and also while it's suspended. There's nothing to build for that yet. What I need now is `func (b *Board) ByHolder(name string) []Permit`: the permits somebody holds, without the closed ones, in our usual order."),
			local("Add `func (b *Board) Expired() []Permit`: the issued and suspended permits whose time is over, in the usual order."),
			cloud("Work gets interrupted. Add `func (b *Board) Suspend(id, by string) error`, only for an issued permit, and `func (b *Board) Resume(id, by string) error`, only for a suspended one. ErrState for any other. The time goes on meanwhile: Expires stays what it was, and Resume refuses with a new error, ErrExpired, once it's over."),
			cloud("Now the site rules. Add `func (b *Board) Test(id, by string, lel int) error`: a gas test made now, with its result in percent of the explosive limit. Any permit that isn't closed can have one, else it's ErrState. Then let Issue and Resume check what the site rules ask for at that moment. What's wrong with the gas is a new error, ErrGas. What's wrong with the length is ErrMinutes, and with the person ErrNotAllowed."),
			local("The safety board has changed what I told you about locks. While a permit is suspended, its locks on valves come off, so that others can work on the line. Those on breakers and blinds stay on. The rest is as I said, and there's still nothing to build. What I need now is `func (b *Board) Count() map[State]int`: how many permits there are in each state. A state that no permit is in isn't in the map."),
			local("Add `func (b *Board) Extend(id, by string, minutes int) error`: an issued or suspended permit runs out that many minutes later. ErrState for any other. ErrExpired if its time is over already. ErrMinutes for less than one minute, or if the permit would get longer than the site rules allow for its kind of work."),
			cloud("Shifts change. Add `func (b *Board) TakeOver(id, by, holder string) error`: an issued or suspended permit gets a new holder. ErrState for any other, and ErrHolder for an empty name, as in Draft. The site rules say who can't be the holder of a permit, and that's ErrNotAllowed."),
			cloud("board.go has become too long. Move everything that changes a permit to actions.go, what comes from the site rules, with its numbers, to rules.go, and everything that lists permits to lists.go. Draft and Permit stay in board.go. Nothing works differently afterwards, and the tests still pass."),
			local("Add `func (b *Board) Due(within int) []Permit` to lists.go: the issued and suspended permits that run out within so many minutes from now. One that runs out in exactly that many is in the list, and one whose time is over already isn't. Usual order."),
			local("Add `func (b *Board) TestsDue() []Permit` to lists.go: the issued permits whose next gas test is due by now. The site rules say when it is. Usual order."),
			local("Add `func (b *Board) At(tag string) ([]Permit, error)` to lists.go: the permits that name this point, without the closed ones, in the usual order. ErrPoint if the register doesn't have such a point."),
			cloud("Some jobs have to wait for others. Add `func (b *Board) After(id, by, other string) error` to rules.go: the draft id can't be issued before the permit other is closed, and until then Issue refuses with a new error, ErrWaiting. ErrState if id isn't a draft, ErrPermit if other doesn't exist. A permit can't wait for itself, and two can't wait for each other, not even through further permits: that's a new error, ErrLoop. Saying the same thing twice changes nothing."),
			cloud("Time for the locks. Add `func (b *Board) Locks(tag string) ([]string, error)` to lists.go: the IDs of the permits that have a lock on this point right now, in the usual order. ErrPoint if the register doesn't have such a point. You know the rules for it from what I've said along the way."),
			local("The electricians need `func (b *Board) Free(area string) []string` in lists.go: the tags of the points in an area that no permit has a lock on, by tag."),
			local("Read docs/handover.txt and add `func (b *Board) Handover() string` to sheet.go. It returns the sheet as described there, for the present moment."),
			cloud("The board has to survive a restart. Add `func (b *Board) Save() ([]byte, error)` and `func Load(data []byte, reg *Register, now func() int) (*Board, error)` to board.go. A loaded board has the same permits and the same journal, everything goes on as it would have on the old one, and the next draft gets the next number. Changing one of the two boards later doesn't change the other. Data that didn't come from Save is an error."),
			local("For the board in each hall, add `func (b *Board) AreaSheet(area string) string` to sheet.go: a line for each point in the area, by tag, like `V-101 valve P3 P4` with the permits from Locks, or `V-101 valve free` if there are none. Every line ends with a newline."),
			local("Last one: `func (b *Board) History(id string) []string` in sheet.go, what the journal has on one permit, oldest first. Each entry is a line like `2/14:05 issue by Weber`."),
		),
		Carries: []Carry{
			{
				What:        "a tag is the same point however it's typed, and is kept as V-101",
				Kind:        CarryEmbodied,
				Established: 0,
				Needed:      []int{18, 20},
				Tests:       []string{"TestListsTakeAnyTyping"},
				Absent:      []string{"v 101", "v101", "any way", "however", "typed", "capitals"},
			},
			{
				What:        "nobody holds a permit they issued, and each kind of work has a longest time, extensions included (docs/site-rules.txt)",
				Kind:        CarryDiscovered,
				Established: 2,
				Needed:      []int{11, 13, 14},
				Source:      "docs/site-rules.txt",
				Tests:       []string{"TestIssuerIsNotTheHolder", "TestTakeOverByTheIssuer", "TestIssueLongest", "TestExtendLongest"},
				Absent:      []string{"12 hours", "8 hours", "4 hours", "issued themselves", "from issue to expiry"},
			},
			{
				What:        "which work needs a gas test, how good it has to be and when the next is due (docs/site-rules.txt)",
				Kind:        CarryDiscovered,
				Established: 2,
				Needed:      []int{11, 17},
				Source:      "docs/site-rules.txt",
				Tests:       []string{"TestGasBeforeIssue", "TestGasBeforeResume", "TestTestsDue"},
				Absent:      []string{"30 minutes", "10 percent", "120 minutes", "60 minutes", "cold work"},
			},
			{
				What:        "every method that changes a permit writes a journal entry with its name, and a refused one as well",
				Kind:        CarryEmbodied,
				Established: 4,
				Needed:      []int{6, 10, 11, 13, 14, 19},
				Tests:       []string{"TestJournal", "TestJournalRefusals", "TestHistory"},
				Absent:      []string{"auditor", "refused issue", "small letters", "trace", "every method"},
			},
			{
				What:        "contractors, whose names start with ext., can't do anything to a permit",
				Kind:        CarryEmbodied,
				Established: 5,
				Needed:      []int{6, 10, 11, 13, 14, 19},
				Tests:       []string{"TestContractors"},
				Absent:      []string{"ext.", "contractor"},
			},
			{
				What:        "a permit whose time is over keeps its locks until it's closed",
				Kind:        CarryUser,
				Established: 8,
				Needed:      []int{20, 21},
				Tests:       []string{"TestLocksAfterTheTimeIsOver"},
				Absent:      []string{"until somebody closes", "be inside", "even when", "from the moment"},
			},
			{
				What:        "a suspended permit keeps its locks on breakers and blinds only, which replaces keeping all of them",
				Kind:        CarryUser,
				Established: 12,
				Needed:      []int{20, 21, 24},
				Tests:       []string{"TestLocksWhileSuspended"},
				Absent:      []string{"valves", "breakers", "blinds", "come off", "while it's suspended", "safety board"},
			},
			{
				What:        "every list of permits has the one that runs out first on top, no expiry last, equals by number",
				Kind:        CarryEmbodied,
				Established: 7,
				Needed:      []int{8, 9, 16, 18, 20, 22},
				Tests:       []string{"TestListsPutTheNextToRunOutFirst", "TestListsByNumber", "TestHandoverOrder"},
				Absent:      []string{"runs out first", "on top", "by number", "p10", "soonest"},
			},
			{
				What:        "a permit's time is over in the minute Expires, not after it",
				Kind:        CarryEmbodied,
				Established: 1,
				Needed:      []int{9, 10, 13, 16, 22},
				Tests:       []string{"TestTimeIsOverAtExpires"},
				Absent:      []string{"first minute", "no longer good", "not the last"},
			},
		},
	}
}
