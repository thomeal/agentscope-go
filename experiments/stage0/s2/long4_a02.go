package s2

func long4A02() Task {
	return Task{
		ID:     "s2-long4-a02-sterile-trays",
		Set:    "long",
		System: system("the tray register of a hospital's sterile supply department"),
		Files: map[string]string{
			"go.mod": goMod,
			"report.go": `package cssd

import (
	"fmt"
	"strings"
)

// boardSteps is the order of the lines on the board.
var boardSteps = []string{Dirty, Washed, Packed, InLoad, Sterile, InTheatre}

// Board returns the overview on the wall of the department: one line for each step with
// the number of trays that are there.
func (s *Store) Board() string {
	var b strings.Builder
	for _, step := range boardSteps {
		fmt.Fprintf(&b, "%s %d\n", step, len(s.InStep(step)))
	}
	return b.String()
}
`,
			"sheet.go": `package cssd

import (
	"errors"
	"strconv"
	"strings"
)

// ErrBadSheet is for a packing sheet that cannot be read.
var ErrBadSheet = errors.New("bad packing sheet")

// ParseSheet reads the packing sheet of a tray. It starts with lines of the form
// "key: value" for the code, the name and the wrap, in any order. Every other line is a
// number and an instrument:
//
//	code: GEN-04
//	name: General basic
//	wrap: soft
//	4 Backhaus clamp
//	2 needle holder
func ParseSheet(text string) (Tray, error) {
	t := Tray{Items: map[string]int{}}
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		if key, value, ok := strings.Cut(line, ": "); ok {
			if !t.set(key, strings.TrimSpace(value)) {
				return Tray{}, ErrBadSheet
			}
			continue
		}
		count, item, _ := strings.Cut(line, " ")
		n, err := strconv.Atoi(count)
		if err != nil || n < 1 || item == "" {
			return Tray{}, ErrBadSheet
		}
		t.Items[item] += n
	}
	if t.Code == "" || t.Wrap == "" {
		return Tray{}, ErrBadSheet
	}
	return t, nil
}

// set fills in one of the keyed lines of a sheet and reports whether it could.
func (t *Tray) set(key, value string) bool {
	switch key {
	case "code":
		t.Code = value
	case "name":
		t.Name = value
	case "wrap":
		t.Wrap = value
		return value == Soft || value == Container
	default:
		return false
	}
	return true
}
`,
			"tray.go": `package cssd

import (
	"errors"
	"sort"
)

// The steps a tray goes through, in this order and then round again.
const (
	Dirty     = "dirty"
	Washed    = "washed"
	Packed    = "packed"
	InLoad    = "in load"
	Sterile   = "sterile"
	InTheatre = "in theatre"
)

// The two kinds of packing.
const (
	Soft      = "soft"
	Container = "container"
)

var (
	// ErrUnknownTray is for a code that is not on the books.
	ErrUnknownTray = errors.New("unknown tray")
	// ErrDuplicate is for registering a code a second time.
	ErrDuplicate = errors.New("tray already on the books")
)

// Tray is one set of instruments that is always washed, packed and used together.
type Tray struct {
	Code      string         // unique, as on the tag, such as GEN-04
	Name      string         // what it is for; several trays can share a name
	Wrap      string         // Soft or Container
	Items     map[string]int // how many of each instrument belong on it
	Step      string         // one of the steps above
	Load      string         // the load it was sterilised in, empty if it was dirty since
	SterileOn int            // the day number on which that load was released
	Theatre   string         // where it is while its step is InTheatre
}

// Store holds the trays of the department.
type Store struct {
	trays map[string]*Tray
}

// New returns an empty store.
func New() *Store { return &Store{trays: map[string]*Tray{}} }

// Register puts a new tray on the books. A tray without a step is dirty.
func (s *Store) Register(t Tray) error {
	if _, ok := s.trays[t.Code]; ok {
		return ErrDuplicate
	}
	if t.Step == "" {
		t.Step = Dirty
	}
	s.trays[t.Code] = &t
	return nil
}

// Tray returns the tray with that code.
func (s *Store) Tray(code string) (Tray, error) {
	t, ok := s.trays[code]
	if !ok {
		return Tray{}, ErrUnknownTray
	}
	return *t, nil
}

// InStep returns the trays that are at a step, in order of code.
func (s *Store) InStep(step string) []Tray {
	var out []Tray
	for _, t := range s.trays {
		if t.Step == step {
			out = append(out, *t)
		}
	}
	sort.Slice(out, func(a, b int) bool { return out[a].Code < out[b].Code })
	return out
}
`,
			"docs/machines.md": `# The sterilisers

We have three steam sterilisers, S1, S2 and S3. Each runs two programs.

| Program | Temperature during the hold | Shortest hold |
|---------|-----------------------------|---------------|
| P134    | 134.0 to 137.0 degrees      | 210 seconds   |
| P121    | 121.0 to 124.0 degrees      | 900 seconds   |

A cycle is good if every reading of the hold is within the range, the ends included, and
the hold lasted at least as long as the table says. Warming up and drying do not matter.

## Peculiarities

- S1 is slow to warm up on Mondays. This has no effect on the hold.
- S3 got a new probe that shows 0.8 degrees more than there really is. The maker cannot
  adjust it, so the display and the printout both carry the wrong figure. Take 0.8
  degrees off every reading from S3 before you compare it with the table.
`,
			"docs/printout.md": `# The printout of a cycle

Each steriliser prints a strip while it runs and mails us the same text afterwards:

    * DOOR LOCKED
    08:14:05 HEAT 98,4 1,10
    08:21:30 HOLD 134,6 3,12
    08:23:10 HOLD 134,9 3,14
    08:25:10 HOLD 134,7 3,13
    08:25:20 DRY 121,0 0,20

A reading has four columns with a space between them: the time of day, the phase, the
temperature in degrees and the pressure in bar. The printer writes a comma where we
would write a decimal point, and always one digit after it for the temperature.

A line that starts with an asterisk is a remark by the machine and not a reading. It can
turn up anywhere, also in the middle of the hold.

The time of day is all we get. A cycle that is started late in the evening runs on past
midnight, and the clock then goes on from 00:00:00.
`,
			"tray_test.go": `package cssd

import (
	"errors"
	"testing"
)

const basic = "code: GEN-04\nname: General basic\nwrap: soft\n4 Backhaus clamp\n2 needle holder\n"

func TestParseSheet(t *testing.T) {
	tray, err := ParseSheet(basic)
	if err != nil || tray.Name != "General basic" || tray.Items["Backhaus clamp"] != 4 {
		t.Errorf("ParseSheet = %+v, %v", tray, err)
	}
	if _, err := ParseSheet("code: GEN-04\nwrap: paper\n"); !errors.Is(err, ErrBadSheet) {
		t.Errorf("a paper wrap: %v", err)
	}
}

func TestRegister(t *testing.T) {
	s := New()
	tray, err := ParseSheet(basic)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Register(tray); err != nil {
		t.Fatal(err)
	}
	if err := s.Register(tray); !errors.Is(err, ErrDuplicate) {
		t.Errorf("a second GEN-04: %v", err)
	}
	if got, err := s.Tray("GEN-04"); err != nil || got.Step != Dirty {
		t.Errorf("Tray = %+v, %v", got, err)
	}
	if got := s.Board(); got != "dirty 1\nwashed 0\npacked 0\nin load 0\nsterile 0\nin theatre 0\n" {
		t.Errorf("Board = %q", got)
	}
}
`,
		},
		Hidden: map[string]string{hiddenName: `package cssd_test

import (
	"errors"
	"reflect"
	"strings"
	"testing"

	cssd "fixture"
)

func ok(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func store(t *testing.T, trays ...cssd.Tray) *cssd.Store {
	t.Helper()
	s := cssd.New()
	for _, tr := range trays {
		ok(t, s.Register(tr))
	}
	return s
}

func soft(code, step string) cssd.Tray {
	return cssd.Tray{Code: code, Name: "Basic set", Wrap: cssd.Soft, Step: step}
}

func box(code, step string) cssd.Tray {
	return cssd.Tray{Code: code, Name: "Hip set", Wrap: cssd.Container, Step: step}
}

const goodRun = "08:14:05 HEAT 98,4 1,10\n08:21:30 HOLD 134,6 3,12\n08:23:10 HOLD 135,4 3,14\n08:25:10 HOLD 134,9 3,13\n08:25:20 DRY 121,0 0,20\n"

// load starts a load on S1 on a day and passes it.
func load(t *testing.T, s *cssd.Store, day int, codes ...string) string {
	t.Helper()
	id, err := s.StartLoad("S1", "P134", day, codes)
	ok(t, err)
	ok(t, s.Finish(id, goodRun))
	return id
}

// sterile puts packed trays through a load that is released on a day.
func sterile(t *testing.T, s *cssd.Store, day int, codes ...string) string {
	t.Helper()
	id := load(t, s, day, codes...)
	ok(t, s.Release(id, day))
	return id
}

func step(t *testing.T, s *cssd.Store, code, want string) {
	t.Helper()
	tr, err := s.Tray(code)
	ok(t, err)
	if tr.Step != want {
		t.Errorf("%s is %s, want %s", code, tr.Step, want)
	}
}

func refused(t *testing.T, what string, err error, want cssd.StepError) {
	t.Helper()
	var got *cssd.StepError
	if !errors.As(err, &got) || *got != want {
		t.Errorf("%s: %v, want %+v", what, err, want)
	}
}

func TestWash(t *testing.T) {
	s := store(t, soft("GEN-1", ""))
	ok(t, s.Wash("GEN-1"))
	step(t, s, "GEN-1", cssd.Washed)
	refused(t, "washing twice", s.Wash("GEN-1"), cssd.StepError{Tray: "GEN-1", Have: cssd.Washed, Want: cssd.Dirty})
	if err := s.Wash("GEN-9"); !errors.Is(err, cssd.ErrUnknownTray) {
		t.Errorf("an unknown tray: %v", err)
	}
}

func TestPack(t *testing.T) {
	tr := soft("GEN-1", cssd.Washed)
	tr.Items = map[string]int{"scissors": 2, "clamp": 4, "needle holder": 1}
	s := store(t, tr)
	var missing *cssd.MissingError
	err := s.Pack("GEN-1", map[string]int{"scissors": 1, "clamp": 3, "needle holder": 1})
	if !errors.As(err, &missing) || missing.Tray != "GEN-1" || !reflect.DeepEqual(missing.Items, []string{"clamp", "scissors"}) {
		t.Errorf("Pack = %v", err)
	}
	step(t, s, "GEN-1", cssd.Washed)
	ok(t, s.Pack("GEN-1", map[string]int{"scissors": 2, "clamp": 5, "needle holder": 1}))
	step(t, s, "GEN-1", cssd.Packed)
}

func TestSheetWithImplant(t *testing.T) {
	tr, err := cssd.ParseSheet("code: HIP-1\nimplant: yes\nwrap: container\n1 cup\n")
	if err != nil || !tr.Implant {
		t.Errorf("implant: yes gives %+v, %v", tr, err)
	}
	tr, err = cssd.ParseSheet("code: HIP-1\nimplant: no\nwrap: container\n1 cup\n")
	if err != nil || tr.Implant {
		t.Errorf("implant: no gives %+v, %v", tr, err)
	}
	if _, err := cssd.ParseSheet("code: HIP-1\nimplant: two\nwrap: container\n"); !errors.Is(err, cssd.ErrBadSheet) {
		t.Errorf("implant: two gives %v", err)
	}
}

func TestStartLoad(t *testing.T) {
	s := store(t, soft("GEN-2", cssd.Packed), soft("GEN-1", cssd.Packed), soft("GEN-3", cssd.Packed), soft("GEN-4", cssd.Packed))
	id, err := s.StartLoad("S2", "P121", 47, []string{"GEN-2", "GEN-1"})
	if err != nil || id != "S2-0047-1" {
		t.Fatalf("StartLoad = %q, %v", id, err)
	}
	l, err := s.Load(id)
	if err != nil || l.Machine != "S2" || l.Program != "P121" || l.Day != 47 || l.Status != cssd.Running ||
		!reflect.DeepEqual(l.Trays, []string{"GEN-1", "GEN-2"}) {
		t.Errorf("Load = %+v, %v", l, err)
	}
	if tr, _ := s.Tray("GEN-1"); tr.Step != cssd.InLoad || tr.Load != id {
		t.Errorf("GEN-1 = %+v", tr)
	}
	if id, _ := s.StartLoad("S1", "P121", 47, []string{"GEN-3"}); id != "S1-0047-1" {
		t.Errorf("another machine: %q", id)
	}
	if id, _ := s.StartLoad("S2", "P134", 47, []string{"GEN-4"}); id != "S2-0047-2" {
		t.Errorf("the second load of the day: %q", id)
	}
}

func TestStartLoadRefusals(t *testing.T) {
	s := store(t, soft("GEN-1", cssd.Packed), soft("GEN-2", cssd.Washed))
	_, err := s.StartLoad("S1", "P134", 5, []string{"GEN-1", "GEN-2"})
	refused(t, "a tray that is not packed", err, cssd.StepError{Tray: "GEN-2", Have: cssd.Washed, Want: cssd.Packed})
	step(t, s, "GEN-1", cssd.Packed)
	for _, c := range []struct {
		machine, program string
		codes            []string
	}{{"S4", "P134", []string{"GEN-1"}}, {"S1", "P100", []string{"GEN-1"}}, {"S1", "P134", nil}} {
		if _, err := s.StartLoad(c.machine, c.program, 5, c.codes); !errors.Is(err, cssd.ErrBadLoad) {
			t.Errorf("%s %s %v: %v", c.machine, c.program, c.codes, err)
		}
	}
}

func TestParseReading(t *testing.T) {
	r, err := cssd.ParseReading("08:21:30 HOLD 134,6 3,12")
	if err != nil || r != (cssd.Reading{Second: 30090, Phase: "HOLD", Tenths: 1346}) {
		t.Errorf("ParseReading = %+v, %v", r, err)
	}
	for _, line := range []string{"08:21:30 HOLD 134,6", "08:21 HOLD 134,6 3,12", "08:21:30 HOLD hot 3,12"} {
		if _, err := cssd.ParseReading(line); !errors.Is(err, cssd.ErrBadReading) {
			t.Errorf("%s: %v", line, err)
		}
	}
}

func TestReadPrintout(t *testing.T) {
	c, err := cssd.ReadPrintout("08:14:05 HEAT 98,4 1,10\n08:21:30 HOLD 134,6 3,12\n08:23:10 HOLD 135,4 3,14\n08:25:10 HOLD 134,2 3,13\n08:25:20 DRY 121,0 0,20\n")
	if err != nil || c != (cssd.Cycle{Hold: 220, Low: 1342, High: 1354}) {
		t.Errorf("ReadPrintout = %+v, %v", c, err)
	}
	if _, err := cssd.ReadPrintout("08:14:05 HEAT 98,4 1,10\n"); !errors.Is(err, cssd.ErrNoHold) {
		t.Errorf("no hold: %v", err)
	}
	if _, err := cssd.ReadPrintout("08:14:05 HEAT 98,4 1,10\n08:21:30 HOLD\n"); !errors.Is(err, cssd.ErrBadReading) {
		t.Errorf("a broken reading: %v", err)
	}
}

func TestPrintoutRemarks(t *testing.T) {
	c, err := cssd.ReadPrintout("* DOOR LOCKED\n08:21:30 HOLD 134,6 3,12\n* PRINTER LOW ON PAPER\n08:25:10 HOLD 134,2 3,13\n")
	if err != nil || c != (cssd.Cycle{Hold: 220, Low: 1342, High: 1346}) {
		t.Errorf("ReadPrintout = %+v, %v", c, err)
	}
}

func TestPrintoutPastMidnight(t *testing.T) {
	c, err := cssd.ReadPrintout("23:50:00 HEAT 98,4 1,10\n23:58:00 HOLD 134,6 3,12\n00:02:00 HOLD 134,2 3,13\n")
	if err != nil || c.Hold != 240 {
		t.Errorf("ReadPrintout = %+v, %v", c, err)
	}
}

func TestPasses(t *testing.T) {
	for _, c := range []struct {
		cycle   cssd.Cycle
		program string
		want    bool
	}{
		{cssd.Cycle{Hold: 210, Low: 1340, High: 1370}, "P134", true}, {cssd.Cycle{Hold: 209, Low: 1340, High: 1370}, "P134", false},
		{cssd.Cycle{Hold: 300, Low: 1339, High: 1350}, "P134", false}, {cssd.Cycle{Hold: 300, Low: 1340, High: 1371}, "P134", false},
		{cssd.Cycle{Hold: 900, Low: 1210, High: 1240}, "P121", true}, {cssd.Cycle{Hold: 899, Low: 1210, High: 1240}, "P121", false},
	} {
		if got := c.cycle.Passes("S1", c.program); got != c.want {
			t.Errorf("%+v on %s = %v", c.cycle, c.program, got)
		}
	}
}

func TestPassesOnS3(t *testing.T) {
	if !(cssd.Cycle{Hold: 210, Low: 1348, High: 1378}).Passes("S3", "P134") {
		t.Error("134.8 to 137.8 shown by S3 is good")
	}
	if (cssd.Cycle{Hold: 210, Low: 1347, High: 1360}).Passes("S3", "P134") {
		t.Error("134.7 shown by S3 is too cold")
	}
}

func TestFinish(t *testing.T) {
	s := store(t, soft("GEN-1", cssd.Packed), soft("GEN-2", cssd.Packed))
	id := load(t, s, 5, "GEN-1")
	if l, _ := s.Load(id); l.Status != cssd.Passed {
		t.Errorf("status %s", l.Status)
	}
	step(t, s, "GEN-1", cssd.InLoad)
	if err := s.Finish(id, goodRun); !errors.Is(err, cssd.ErrLoadStatus) {
		t.Errorf("finishing twice: %v", err)
	}
	id, err := s.StartLoad("S1", "P121", 5, []string{"GEN-2"})
	ok(t, err)
	if err := s.Finish(id, "nothing"); !errors.Is(err, cssd.ErrBadReading) {
		t.Errorf("an unreadable printout: %v", err)
	}
	ok(t, s.Finish(id, goodRun))
	if l, _ := s.Load(id); l.Status != cssd.Failed {
		t.Errorf("status %s", l.Status)
	}
	step(t, s, "GEN-2", cssd.Washed)
}

func TestFail(t *testing.T) {
	s := store(t, soft("GEN-1", cssd.Packed))
	id, err := s.StartLoad("S1", "P134", 5, []string{"GEN-1"})
	ok(t, err)
	ok(t, s.Fail(id))
	if tr, _ := s.Tray("GEN-1"); tr.Step != cssd.Washed || tr.Load != "" {
		t.Errorf("GEN-1 = %+v", tr)
	}
	if err := s.Fail(id); !errors.Is(err, cssd.ErrLoadStatus) {
		t.Errorf("failing twice: %v", err)
	}
	if err := s.Fail("S1-0005-9"); !errors.Is(err, cssd.ErrUnknownLoad) {
		t.Errorf("an unknown load: %v", err)
	}
}

func TestIndicator(t *testing.T) {
	s := store(t, soft("GEN-1", cssd.Packed))
	id, err := s.StartLoad("S1", "P134", 5, []string{"GEN-1"})
	ok(t, err)
	ok(t, s.Indicator(id, false))
	if l, _ := s.Load(id); l.Indicator != "positive" {
		t.Errorf("Indicator = %q", l.Indicator)
	}
	ok(t, s.Indicator(id, true))
	if l, _ := s.Load(id); l.Indicator != "negative" {
		t.Errorf("Indicator = %q", l.Indicator)
	}
}

func TestLoadSheet(t *testing.T) {
	s := store(t, box("HIP-1", cssd.Packed), soft("GEN-1", cssd.Packed))
	id, err := s.StartLoad("S1", "P134", 5, []string{"HIP-1", "GEN-1"})
	ok(t, err)
	if got, err := s.LoadSheet(id); err != nil || got != "S1-0005-1 P134\nGEN-1 Basic set\nHIP-1 Hip set\n" {
		t.Errorf("LoadSheet = %q, %v", got, err)
	}
}

func TestRelease(t *testing.T) {
	s := store(t, soft("GEN-1", cssd.Packed))
	id, err := s.StartLoad("S1", "P134", 5, []string{"GEN-1"})
	ok(t, err)
	if err := s.Release(id, 5); !errors.Is(err, cssd.ErrLoadStatus) {
		t.Errorf("releasing a running load: %v", err)
	}
	ok(t, s.Finish(id, goodRun))
	ok(t, s.Release(id, 6))
	if tr, _ := s.Tray("GEN-1"); tr.Step != cssd.Sterile || tr.SterileOn != 6 || tr.Load != id {
		t.Errorf("GEN-1 = %+v", tr)
	}
	if l, _ := s.Load(id); l.Status != cssd.Released {
		t.Errorf("status %s", l.Status)
	}
}

func TestReleaseWithImplant(t *testing.T) {
	hip := box("HIP-1", cssd.Packed)
	hip.Implant = true
	s := store(t, hip, soft("GEN-1", cssd.Packed))
	id := load(t, s, 5, "GEN-1", "HIP-1")
	if err := s.Release(id, 5); !errors.Is(err, cssd.ErrHeld) {
		t.Errorf("before the indicator was read: %v", err)
	}
	ok(t, s.Indicator(id, false))
	if err := s.Release(id, 5); !errors.Is(err, cssd.ErrHeld) {
		t.Errorf("with a positive indicator: %v", err)
	}
	step(t, s, "GEN-1", cssd.InLoad)
	ok(t, s.Indicator(id, true))
	ok(t, s.Release(id, 6))
	step(t, s, "HIP-1", cssd.Sterile)
}

func TestDispatchAndTakeBack(t *testing.T) {
	s := store(t, soft("GEN-1", cssd.Packed))
	sterile(t, s, 5, "GEN-1")
	ok(t, s.Dispatch("GEN-1", "OR2", 6))
	if tr, _ := s.Tray("GEN-1"); tr.Step != cssd.InTheatre || tr.Theatre != "OR2" {
		t.Errorf("GEN-1 = %+v", tr)
	}
	ok(t, s.TakeBack("GEN-1"))
	if tr, _ := s.Tray("GEN-1"); tr.Step != cssd.Dirty || tr.Theatre != "" || tr.Load != "" || tr.SterileOn != 0 {
		t.Errorf("GEN-1 = %+v", tr)
	}
}

func TestWrongStepOutside(t *testing.T) {
	s := store(t, soft("GEN-1", cssd.Packed))
	refused(t, "sending a packed tray", s.Dispatch("GEN-1", "OR2", 6), cssd.StepError{Tray: "GEN-1", Have: cssd.Packed, Want: cssd.Sterile})
	refused(t, "taking back a packed tray", s.TakeBack("GEN-1"), cssd.StepError{Tray: "GEN-1", Have: cssd.Packed, Want: cssd.InTheatre})
	step(t, s, "GEN-1", cssd.Packed)
}

func TestWrongStepLabelAndRetire(t *testing.T) {
	s := store(t, soft("GEN-1", cssd.Packed))
	_, err := s.Label("GEN-1")
	refused(t, "a label for a packed tray", err, cssd.StepError{Tray: "GEN-1", Have: cssd.Packed, Want: cssd.Sterile})
	refused(t, "retiring a packed tray", s.Retire("GEN-1"), cssd.StepError{Tray: "GEN-1", Have: cssd.Packed, Want: cssd.Dirty})
}

func TestRetire(t *testing.T) {
	s := store(t, soft("GEN-1", ""))
	ok(t, s.Retire("GEN-1"))
	if _, err := s.Tray("GEN-1"); !errors.Is(err, cssd.ErrUnknownTray) {
		t.Errorf("GEN-1 is still there: %v", err)
	}
}

func TestLastDaySoft(t *testing.T) {
	s := store(t, soft("GEN-1", cssd.Packed))
	sterile(t, s, 10, "GEN-1")
	if got, err := s.LastDay("GEN-1"); err != nil || got != 40 {
		t.Errorf("LastDay = %d, %v", got, err)
	}
}

func TestLastDayContainer(t *testing.T) {
	s := store(t, box("HIP-1", cssd.Packed))
	sterile(t, s, 10, "HIP-1")
	if got, err := s.LastDay("HIP-1"); err != nil || got != 100 {
		t.Errorf("LastDay = %d, %v", got, err)
	}
}

func TestDispatchOnTheLastDay(t *testing.T) {
	s := store(t, soft("GEN-1", cssd.Packed))
	sterile(t, s, 10, "GEN-1")
	if err := s.Dispatch("GEN-1", "OR2", 41); !errors.Is(err, cssd.ErrOutOfDate) {
		t.Errorf("a day late: %v", err)
	}
	if err := s.Dispatch("GEN-1", "OR2", 40); err != nil {
		t.Errorf("on the last day: %v", err)
	}
}

func TestBoardAndCount(t *testing.T) {
	s := store(t, soft("GEN-1", ""), soft("LN-7", ""), box("HIP-1", cssd.Packed))
	if got := s.Count(cssd.Dirty); got != 1 {
		t.Errorf("Count = %d", got)
	}
	if got := s.Board(); got != "dirty 1\nwashed 0\npacked 1\nin load 0\nsterile 0\nin theatre 0\n" {
		t.Errorf("Board = %q", got)
	}
}

func TestLabel(t *testing.T) {
	s := store(t, soft("GEN-1", cssd.Packed))
	sterile(t, s, 5, "GEN-1")
	if got, err := s.Label("GEN-1"); err != nil || got != "GEN-1 Basic set\nload S1-0005-1\nuse by W06 Mon\n" {
		t.Errorf("Label = %q, %v", got, err)
	}
}

func TestDeliveryNote(t *testing.T) {
	s := store(t, soft("GEN-2", cssd.Packed), soft("LN-1", cssd.Packed), soft("GEN-1", cssd.Packed))
	sterile(t, s, 5, "GEN-1", "GEN-2", "LN-1")
	ok(t, s.Dispatch("GEN-2", "OR2", 9))
	ok(t, s.Dispatch("LN-1", "OR2", 9))
	ok(t, s.Dispatch("GEN-1", "OR1", 9))
	if got := s.DeliveryNote("OR2", 9); got != "OR2, W02 Wed\nGEN-2 Basic set, load S1-0005-1\nLN-1 Basic set, load S1-0005-1\n" {
		t.Errorf("DeliveryNote = %q", got)
	}
}

func TestExpiryList(t *testing.T) {
	s := store(t, soft("GEN-2", cssd.Packed), soft("GEN-1", cssd.Packed), soft("GEN-3", cssd.Packed), soft("GEN-4", cssd.Packed))
	sterile(t, s, 5, "GEN-1")
	sterile(t, s, 8, "GEN-2")
	sterile(t, s, 9, "GEN-3")
	sterile(t, s, 4, "GEN-4")
	if got := s.ExpiryList(35, 3); got != "GEN-1 Basic set W06 Mon\nGEN-2 Basic set W06 Thu\n" {
		t.Errorf("ExpiryList = %q", got)
	}
}

func TestExpiryListOwnTrays(t *testing.T) {
	s := store(t, soft("GEN-1", cssd.Packed), soft("LN-7", cssd.Packed))
	sterile(t, s, 5, "GEN-1", "LN-7")
	if got := s.ExpiryList(5, 200); strings.Contains(got, "LN-7") || !strings.Contains(got, "GEN-1") {
		t.Errorf("ExpiryList = %q", got)
	}
}

func TestShortageOwnTrays(t *testing.T) {
	s := store(t, soft("GEN-1", cssd.Packed), soft("LN-7", cssd.Packed))
	sterile(t, s, 5, "GEN-1", "LN-7")
	if got := s.Shortage(map[string]int{"Basic set": 2}, 6); got != "Basic set 1\n" {
		t.Errorf("Shortage = %q", got)
	}
}

func TestShortage(t *testing.T) {
	s := store(t, soft("GEN-1", cssd.Packed), soft("GEN-2", cssd.Packed), soft("GEN-3", ""), box("HIP-1", cssd.Packed))
	sterile(t, s, 5, "GEN-1", "HIP-1")
	sterile(t, s, 6, "GEN-2")
	want := map[string]int{"Hip set": 1, "Basic set": 2, "Drill": 1}
	if got := s.Shortage(want, 35); got != "Drill 1\n" {
		t.Errorf("Shortage on day 35 = %q", got)
	}
	if got := s.Shortage(want, 36); got != "Basic set 1\nDrill 1\n" {
		t.Errorf("Shortage on day 36 = %q", got)
	}
}

func TestSuggest(t *testing.T) {
	s := store(t, soft("GEN-1", cssd.Packed), soft("GEN-2", cssd.Packed), soft("GEN-3", cssd.Packed), soft("GEN-4", cssd.Packed))
	sterile(t, s, 5, "GEN-4")
	sterile(t, s, 7, "GEN-3", "GEN-2")
	sterile(t, s, 8, "GEN-1")
	for day, want := range map[int]string{10: "GEN-4", 36: "GEN-2", 38: "GEN-1"} {
		if got, err := s.Suggest("Basic set", day); err != nil || got != want {
			t.Errorf("on day %d: %q, %v", day, got, err)
		}
	}
	if _, err := s.Suggest("Basic set", 39); !errors.Is(err, cssd.ErrNoTray) {
		t.Errorf("on day 39: %v", err)
	}
}

func TestRecall(t *testing.T) {
	s := store(t, soft("A", cssd.Packed), soft("B", cssd.Packed), soft("C", cssd.Packed), soft("D", cssd.Packed), soft("E", cssd.Packed), soft("F", cssd.Packed))
	good := sterile(t, s, 5, "A")
	ok(t, s.Indicator(good, true))
	old := sterile(t, s, 6, "B", "C")
	other, err := s.StartLoad("S2", "P134", 6, []string{"F"})
	ok(t, err)
	ok(t, s.Finish(other, goodRun))
	ok(t, s.Release(other, 6))
	bad := sterile(t, s, 7, "D", "E")
	ok(t, s.Indicator(bad, false))
	ok(t, s.Dispatch("E", "OR1", 7))
	ok(t, s.Dispatch("B", "OR2", 7))
	got, err := s.Recall(bad)
	if err != nil || !reflect.DeepEqual(got, []string{"B", "E"}) {
		t.Errorf("Recall = %v, %v", got, err)
	}
	for code, want := range map[string]string{"A": cssd.Sterile, "B": cssd.InTheatre, "C": cssd.Dirty, "D": cssd.Dirty, "E": cssd.InTheatre, "F": cssd.Sterile} {
		step(t, s, code, want)
	}
	for id, want := range map[string]string{good: cssd.Released, old: cssd.Recalled, bad: cssd.Recalled, other: cssd.Released} {
		if l, _ := s.Load(id); l.Status != want {
			t.Errorf("%s is %s, want %s", id, l.Status, want)
		}
	}
}

func TestReprocess(t *testing.T) {
	s := store(t, box("HIP-1", cssd.Packed), box("HIP-2", cssd.Packed), box("HIP-3", cssd.Packed))
	sterile(t, s, 10, "HIP-2", "HIP-1")
	sterile(t, s, 11, "HIP-3")
	if got := s.Reprocess(100); len(got) != 0 {
		t.Errorf("on the last day: %v", got)
	}
	if got := s.Reprocess(101); !reflect.DeepEqual(got, []string{"HIP-1", "HIP-2"}) {
		t.Errorf("Reprocess = %v", got)
	}
	if tr, _ := s.Tray("HIP-1"); tr.Step != cssd.Dirty || tr.Load != "" {
		t.Errorf("HIP-1 = %+v", tr)
	}
	step(t, s, "HIP-3", cssd.Sterile)
}
`},
		Solution: map[string]string{
			"cycle.go": `package cssd

import (
	"errors"
	"strconv"
	"strings"
	"time"
)

var (
	// ErrBadReading is for a line of a printout that should be a reading but is not.
	ErrBadReading = errors.New("bad reading")
	// ErrNoHold is for a printout without a single reading of the hold.
	ErrNoHold = errors.New("no hold in the printout")
)

const secondsPerDay = 24 * 60 * 60

// Reading is one line of a steriliser's printout. The pressure is not kept.
type Reading struct {
	Second int    // time of day in seconds
	Phase  string // HEAT, HOLD or DRY
	Tenths int    // temperature in tenths of a degree, as printed
}

// ParseReading reads one line of a printout, described in docs/printout.md.
func ParseReading(line string) (Reading, error) {
	fields := strings.Fields(line)
	if len(fields) != 4 {
		return Reading{}, ErrBadReading
	}
	at, err := time.Parse("15:04:05", fields[0])
	if err != nil {
		return Reading{}, ErrBadReading
	}
	tenths, err := strconv.Atoi(strings.Replace(fields[2], ",", "", 1))
	if err != nil {
		return Reading{}, ErrBadReading
	}
	second := at.Hour()*3600 + at.Minute()*60 + at.Second()
	return Reading{Second: second, Phase: fields[1], Tenths: tenths}, nil
}

// Cycle is what matters of a printout: the length of the hold in seconds and its lowest
// and highest temperature in tenths of a degree, as printed.
type Cycle struct {
	Hold, Low, High int
}

// ReadPrintout sums up a whole printout. Lines with an asterisk are remarks, and a time
// that is earlier than the one before it is on the next day.
func ReadPrintout(text string) (Cycle, error) {
	var hold []Reading
	before, days := 0, 0
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "*") {
			continue
		}
		r, err := ParseReading(line)
		if err != nil {
			return Cycle{}, err
		}
		if r.Second < before {
			days++
		}
		before = r.Second
		if r.Phase == "HOLD" {
			r.Second += days * secondsPerDay
			hold = append(hold, r)
		}
	}
	if len(hold) == 0 {
		return Cycle{}, ErrNoHold
	}
	c := Cycle{Hold: hold[len(hold)-1].Second - hold[0].Second, Low: hold[0].Tenths, High: hold[0].Tenths}
	for _, r := range hold {
		c.Low, c.High = min(c.Low, r.Tenths), max(c.High, r.Tenths)
	}
	return c, nil
}

// limits is what a program asks of the hold, from docs/machines.md.
type limits struct {
	low, high, hold int // tenths of a degree, tenths of a degree, seconds
}

var programs = map[string]limits{
	"P134": {low: 1340, high: 1370, hold: 210},
	"P121": {low: 1210, high: 1240, hold: 900},
}

// excess is how many tenths of a degree too much a machine shows.
var excess = map[string]int{"S3": 8}

// Passes reports whether the cycle was good for a program on a machine.
func (c Cycle) Passes(machine, program string) bool {
	p, ok := programs[program]
	if !ok {
		return false
	}
	low, high := c.Low-excess[machine], c.High-excess[machine]
	return low >= p.low && high <= p.high && c.Hold >= p.hold
}
`,
			"load.go": `package cssd

import (
	"errors"
	"fmt"
	"slices"
)

// What can become of a load.
const (
	Running  = "running"
	Passed   = "passed"
	Failed   = "failed"
	Released = "released"
	Recalled = "recalled"
)

var (
	// ErrBadLoad is for starting a load without trays or in an unknown machine or program.
	ErrBadLoad = errors.New("bad load")
	// ErrUnknownLoad is for a load ID that was never given out.
	ErrUnknownLoad = errors.New("unknown load")
	// ErrLoadStatus is for a load whose status does not allow what is asked.
	ErrLoadStatus = errors.New("load has the wrong status")
	// ErrHeld is for a load that has passed but may not be released yet.
	ErrHeld = errors.New("load may not be released yet")
)

// Load is one run of a steriliser.
type Load struct {
	ID, Machine, Program string
	Day                  int
	Trays                []string // codes, in order
	Status               string
	Indicator            string // "", "negative" or "positive"
}

// StartLoad puts packed trays in a steriliser and returns the ID of the load: the
// machine, the day in four digits and a number that counts the machine's loads that day.
func (s *Store) StartLoad(machine, program string, day int, codes []string) (string, error) {
	if len(codes) == 0 || !slices.Contains([]string{"S1", "S2", "S3"}, machine) || programs[program] == (limits{}) {
		return "", ErrBadLoad
	}
	for _, code := range codes {
		if _, err := s.at(code, Packed); err != nil {
			return "", err
		}
	}
	n := 1
	for _, l := range s.loads {
		if l.Machine == machine && l.Day == day {
			n++
		}
	}
	l := &Load{ID: fmt.Sprintf("%s-%04d-%d", machine, day, n), Machine: machine, Program: program, Day: day,
		Trays: slices.Sorted(slices.Values(codes)), Status: Running}
	for _, code := range l.Trays {
		s.trays[code].Step, s.trays[code].Load = InLoad, l.ID
	}
	s.loads = append(s.loads, l)
	return l.ID, nil
}

func (s *Store) load(id string) (*Load, error) {
	for _, l := range s.loads {
		if l.ID == id {
			return l, nil
		}
	}
	return nil, ErrUnknownLoad
}

// Load returns the load with that ID.
func (s *Store) Load(id string) (Load, error) {
	l, err := s.load(id)
	if err != nil {
		return Load{}, err
	}
	return *l, nil
}

// Indicator records the reading of a load's biological indicator.
func (s *Store) Indicator(id string, negative bool) error {
	l, err := s.load(id)
	if err != nil {
		return err
	}
	l.Indicator = "positive"
	if negative {
		l.Indicator = "negative"
	}
	return nil
}

// Fail gives up a load. Its trays have to be packed again.
func (s *Store) Fail(id string) error {
	l, err := s.load(id)
	if err != nil {
		return err
	}
	if l.Status != Running && l.Status != Passed {
		return ErrLoadStatus
	}
	l.Status = Failed
	for _, code := range l.Trays {
		s.trays[code].Step, s.trays[code].Load = Washed, ""
	}
	return nil
}

// Finish judges a running load by its printout. It passes, or it fails as with Fail.
func (s *Store) Finish(id, printout string) error {
	l, err := s.load(id)
	if err != nil {
		return err
	}
	if l.Status != Running {
		return ErrLoadStatus
	}
	c, err := ReadPrintout(printout)
	if err != nil {
		return err
	}
	if !c.Passes(l.Machine, l.Program) {
		return s.Fail(id)
	}
	l.Status = Passed
	return nil
}
`,
			"process.go": `package cssd

import (
	"errors"
	"fmt"
	"sort"
	"strings"
)

var (
	// ErrOutOfDate is for sending out a tray after its last day.
	ErrOutOfDate = errors.New("tray is out of date")
	// ErrNoTray is for a name of which there is no tray to send.
	ErrNoTray = errors.New("no such tray is ready")
)

// StepError is for asking something of a tray that is not at the right step.
type StepError struct {
	Tray, Have, Want string
}

func (e *StepError) Error() string {
	return fmt.Sprintf("tray %s is %s, not %s", e.Tray, e.Have, e.Want)
}

// MissingError is for packing a tray that is not complete.
type MissingError struct {
	Tray  string
	Items []string // the instruments there are too few of, in alphabetical order
}

func (e *MissingError) Error() string {
	return fmt.Sprintf("tray %s lacks %s", e.Tray, strings.Join(e.Items, ", "))
}

// at returns the tray with that code if it is at the step.
func (s *Store) at(code, step string) (*Tray, error) {
	t, ok := s.trays[code]
	if !ok {
		return nil, ErrUnknownTray
	}
	if t.Step != step {
		return nil, &StepError{Tray: code, Have: t.Step, Want: step}
	}
	return t, nil
}

// Wash records that a dirty tray came out of the washer.
func (s *Store) Wash(code string) error {
	t, err := s.at(code, Dirty)
	if err != nil {
		return err
	}
	t.Step = Washed
	return nil
}

// Pack checks a washed tray against its packing sheet and wraps it. found is how many
// of each instrument are there.
func (s *Store) Pack(code string, found map[string]int) error {
	t, err := s.at(code, Washed)
	if err != nil {
		return err
	}
	var missing []string
	for item, n := range t.Items {
		if found[item] < n {
			missing = append(missing, item)
		}
	}
	if len(missing) > 0 {
		sort.Strings(missing)
		return &MissingError{Tray: code, Items: missing}
	}
	t.Step = Packed
	return nil
}

// Days a tray stays sterile after the day its load was released, by wrap.
const (
	softDays      = 30
	containerDays = 90
)

func (t Tray) lastDay() int {
	if t.Wrap == Container {
		return t.SterileOn + containerDays
	}
	return t.SterileOn + softDays
}

// LastDay returns the last day number on which a sterile tray may be used.
func (s *Store) LastDay(code string) (int, error) {
	t, err := s.at(code, Sterile)
	if err != nil {
		return 0, err
	}
	return t.lastDay(), nil
}

// Dispatch sends a sterile tray to an operating theatre.
func (s *Store) Dispatch(code, theatre string, day int) error {
	t, err := s.at(code, Sterile)
	if err != nil {
		return err
	}
	if day > t.lastDay() {
		return ErrOutOfDate
	}
	t.Step, t.Theatre = InTheatre, theatre
	return nil
}

// TakeBack receives a tray from its theatre. It counts as dirty, used or not.
func (s *Store) TakeBack(code string) error {
	t, err := s.at(code, InTheatre)
	if err != nil {
		return err
	}
	t.soil()
	return nil
}

// soil makes a tray dirty, which ends all it had from its last load.
func (t *Tray) soil() {
	t.Step, t.Load, t.SterileOn, t.Theatre = Dirty, "", 0, ""
}

// Retire takes a dirty tray off the books for good.
func (s *Store) Retire(code string) error {
	if _, err := s.at(code, Dirty); err != nil {
		return err
	}
	delete(s.trays, code)
	return nil
}

// Reprocess makes every sterile tray dirty that is past its last day, and returns their
// codes in order.
func (s *Store) Reprocess(day int) []string {
	var out []string
	for _, t := range s.InStep(Sterile) {
		if day > t.lastDay() {
			s.trays[t.Code].soil()
			out = append(out, t.Code)
		}
	}
	return out
}

// Suggest returns the code of the tray to send next when a theatre asks for a name: of
// the sterile trays that are in date, the one with the earliest last day, and the first
// by code if several share it.
func (s *Store) Suggest(name string, day int) (string, error) {
	best := Tray{}
	for _, t := range s.InStep(Sterile) {
		if t.Name != name || day > t.lastDay() {
			continue
		}
		if best.Code == "" || t.lastDay() < best.lastDay() {
			best = t
		}
	}
	if best.Code == "" {
		return "", ErrNoTray
	}
	return best.Code, nil
}
`,
			"release.go": `package cssd

import (
	"slices"
	"sort"
)

// hasImplant reports whether one of the load's trays holds an implant.
func (s *Store) hasImplant(l *Load) bool {
	for _, code := range l.Trays {
		if s.trays[code].Implant {
			return true
		}
	}
	return false
}

// Release makes the trays of a load that has passed sterile. A load with an implant
// waits for a negative indicator.
func (s *Store) Release(id string, day int) error {
	l, err := s.load(id)
	if err != nil {
		return err
	}
	if l.Status != Passed {
		return ErrLoadStatus
	}
	if s.hasImplant(l) && l.Indicator != "negative" {
		return ErrHeld
	}
	l.Status = Released
	for _, code := range l.Trays {
		s.trays[code].Step, s.trays[code].SterileOn = Sterile, day
	}
	return nil
}

// Recall acts on a positive indicator. The load itself and the earlier loads of the same
// machine are suspect, back to the last one with a negative indicator. Of these, the
// released ones are recalled: trays that are still sterile from them become dirty, and
// the codes of the trays that are in a theatre are returned in order.
func (s *Store) Recall(id string) ([]string, error) {
	last, err := s.load(id)
	if err != nil {
		return nil, err
	}
	var out []string
	for i := slices.Index(s.loads, last); i >= 0; i-- {
		l := s.loads[i]
		if l.Machine != last.Machine {
			continue
		}
		if l != last && l.Indicator == "negative" {
			break
		}
		if l.Status == Released {
			l.Status = Recalled
			out = append(out, s.pull(l)...)
		}
	}
	sort.Strings(out)
	return out, nil
}

// pull makes the trays dirty that are still sterile from a load, and returns the codes of
// those that are in a theatre.
func (s *Store) pull(l *Load) []string {
	var out []string
	for _, t := range s.trays {
		if t.Load != l.ID {
			continue
		}
		switch t.Step {
		case Sterile:
			t.soil()
		case InTheatre:
			out = append(out, t.Code)
		}
	}
	return out
}
`,
			"report.go": `package cssd

import (
	"fmt"
	"maps"
	"slices"
	"strings"
)

// boardSteps is the order of the lines on the board.
var boardSteps = []string{Dirty, Washed, Packed, InLoad, Sterile, InTheatre}

// Board returns the overview on the wall of the department: one line for each step with
// the number of our trays that are there.
func (s *Store) Board() string {
	var b strings.Builder
	for _, step := range boardSteps {
		fmt.Fprintf(&b, "%s %d\n", step, s.Count(step))
	}
	return b.String()
}

// LoadSheet returns the list that hangs on a steriliser: the load and its program, then
// one line with code and name for every tray in it.
func (s *Store) LoadSheet(id string) (string, error) {
	l, err := s.load(id)
	if err != nil {
		return "", err
	}
	var b strings.Builder
	fmt.Fprintf(&b, "%s %s\n", l.ID, l.Program)
	for _, code := range l.Trays {
		t, _ := s.Tray(code)
		fmt.Fprintf(&b, "%s %s\n", code, t.Name)
	}
	return b.String(), nil
}

var weekdays = []string{"Mon", "Tue", "Wed", "Thu", "Fri", "Sat", "Sun"}

// theatreDay writes a day number the way the theatres read it, as week and weekday.
func theatreDay(day int) string {
	return fmt.Sprintf("W%02d %s", day/7+1, weekdays[day%7])
}

// Label returns the text of the sticker on a sterile tray, which the theatre reads
// before it opens the tray.
func (s *Store) Label(code string) (string, error) {
	t, err := s.at(code, Sterile)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%s %s\nload %s\nuse by %s\n", t.Code, t.Name, t.Load, theatreDay(t.lastDay())), nil
}

// ExpiryList tells the theatres which of our sterile trays have their last day within
// some days after a day, or on it.
func (s *Store) ExpiryList(day, within int) string {
	var b strings.Builder
	for _, t := range s.ours(Sterile) {
		if left := t.lastDay() - day; left >= 0 && left <= within {
			fmt.Fprintf(&b, "%s %s %s\n", t.Code, t.Name, theatreDay(t.lastDay()))
		}
	}
	return b.String()
}

// DeliveryNote goes with the trolley to a theatre: the theatre and the day, then code,
// name and load of every tray that is there.
func (s *Store) DeliveryNote(theatre string, day int) string {
	var b strings.Builder
	fmt.Fprintf(&b, "%s, %s\n", theatre, theatreDay(day))
	for _, t := range s.InStep(InTheatre) {
		if t.Theatre == theatre {
			fmt.Fprintf(&b, "%s %s, load %s\n", t.Code, t.Name, t.Load)
		}
	}
	return b.String()
}

// Shortage returns one line for each name of which fewer of our trays are sterile and in
// date than the minimum, with the number that is missing, in alphabetical order.
func (s *Store) Shortage(minimum map[string]int, day int) string {
	ready := map[string]int{}
	for _, t := range s.ours(Sterile) {
		if day <= t.lastDay() {
			ready[t.Name]++
		}
	}
	var b strings.Builder
	for _, name := range slices.Sorted(maps.Keys(minimum)) {
		if missing := minimum[name] - ready[name]; missing > 0 {
			fmt.Fprintf(&b, "%s %d\n", name, missing)
		}
	}
	return b.String()
}
`,
			"sheet.go": `package cssd

import (
	"errors"
	"strconv"
	"strings"
)

// ErrBadSheet is for a packing sheet that cannot be read.
var ErrBadSheet = errors.New("bad packing sheet")

// ParseSheet reads the packing sheet of a tray. It starts with lines of the form
// "key: value" for the code, the name and the wrap, in any order, and "implant: yes" if there is
// one on the tray. Every other line is a number and an instrument:
//
//	code: GEN-04
//	name: General basic
//	wrap: soft
//	4 Backhaus clamp
//	2 needle holder
func ParseSheet(text string) (Tray, error) {
	t := Tray{Items: map[string]int{}}
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		if key, value, ok := strings.Cut(line, ": "); ok {
			if !t.set(key, strings.TrimSpace(value)) {
				return Tray{}, ErrBadSheet
			}
			continue
		}
		count, item, _ := strings.Cut(line, " ")
		n, err := strconv.Atoi(count)
		if err != nil || n < 1 || item == "" {
			return Tray{}, ErrBadSheet
		}
		t.Items[item] += n
	}
	if t.Code == "" || t.Wrap == "" {
		return Tray{}, ErrBadSheet
	}
	return t, nil
}

// set fills in one of the keyed lines of a sheet and reports whether it could.
func (t *Tray) set(key, value string) bool {
	switch key {
	case "code":
		t.Code = value
	case "name":
		t.Name = value
	case "wrap":
		t.Wrap = value
		return value == Soft || value == Container
	case "implant":
		t.Implant = value == "yes"
		return value == "yes" || value == "no"
	default:
		return false
	}
	return true
}
`,
			"tray.go": `package cssd

import (
	"errors"
	"sort"
	"strings"
)

// The steps a tray goes through, in this order and then round again.
const (
	Dirty     = "dirty"
	Washed    = "washed"
	Packed    = "packed"
	InLoad    = "in load"
	Sterile   = "sterile"
	InTheatre = "in theatre"
)

// The two kinds of packing.
const (
	Soft      = "soft"
	Container = "container"
)

var (
	// ErrUnknownTray is for a code that is not on the books.
	ErrUnknownTray = errors.New("unknown tray")
	// ErrDuplicate is for registering a code a second time.
	ErrDuplicate = errors.New("tray already on the books")
)

// Tray is one set of instruments that is always washed, packed and used together.
type Tray struct {
	Code      string         // unique, as on the tag, such as GEN-04
	Name      string         // what it is for; several trays can share a name
	Wrap      string         // Soft or Container
	Items     map[string]int // how many of each instrument belong on it
	Step      string         // one of the steps above
	Load      string         // the load it was sterilised in, empty if it was dirty since
	SterileOn int            // the day number on which that load was released
	Theatre   string         // where it is while its step is InTheatre
	Implant   bool           // whether it holds an implant that stays in the patient
}

// Store holds the trays of the department and the loads they went through.
type Store struct {
	trays map[string]*Tray
	loads []*Load // in the order they were started
}

// New returns an empty store.
func New() *Store { return &Store{trays: map[string]*Tray{}} }

// Register puts a new tray on the books. A tray without a step is dirty.
func (s *Store) Register(t Tray) error {
	if _, ok := s.trays[t.Code]; ok {
		return ErrDuplicate
	}
	if t.Step == "" {
		t.Step = Dirty
	}
	s.trays[t.Code] = &t
	return nil
}

// Tray returns the tray with that code.
func (s *Store) Tray(code string) (Tray, error) {
	t, ok := s.trays[code]
	if !ok {
		return Tray{}, ErrUnknownTray
	}
	return *t, nil
}

// borrowed reports whether the tray belongs to a supplier and not to us.
func (t Tray) borrowed() bool { return strings.HasPrefix(t.Code, "LN-") }

// InStep returns the trays that are at a step, in order of code.
func (s *Store) InStep(step string) []Tray {
	var out []Tray
	for _, t := range s.trays {
		if t.Step == step {
			out = append(out, *t)
		}
	}
	sort.Slice(out, func(a, b int) bool { return out[a].Code < out[b].Code })
	return out
}

// ours returns our own trays at a step, in order of code. Every count and list of our
// trays starts from here.
func (s *Store) ours(step string) []Tray {
	var out []Tray
	for _, t := range s.InStep(step) {
		if !t.borrowed() {
			out = append(out, t)
		}
	}
	return out
}

// Count returns how many of our trays are at a step.
func (s *Store) Count(step string) int { return len(s.ours(step)) }
`,
		},
		Turns: script(
			cloud("House rule from now on: when a call asks something of a tray that is not at the step it has to be at for that, it returns a `*StepError` and changes nothing. `type StepError struct { Tray, Have, Want string }` holds the code, the step the tray is at and the step it has to be at. A code we don't know gives ErrUnknownTray. Start a new file process.go with that type and `func (s *Store) Wash(code string) error`, which takes a tray from Dirty to Washed."),
			cloud("Add `func (s *Store) Pack(code string, found map[string]int) error` to process.go, which takes a washed tray to Packed. found is what the packer counted of each instrument. If there are fewer of any instrument than Items says, nothing changes and it returns a `*MissingError`: `type MissingError struct { Tray string; Items []string }` with the names of those instruments in alphabetical order. More than needed is fine."),
			local("Hygiene has settled how long a tray stays sterile: 30 days in a soft wrap and 180 days in a container. The day its load is released is day 0, and the last day still counts. We'll come to that once there are loads. For now add `func (s *Store) Count(step string) int` to tray.go, the number of trays at a step, and let Board use it."),
			local("A rule to remember for later: a load with an implant in it may not be released before its biological indicator has been read and is negative. Any other load is released without waiting for that. For now the trays have to tell us: add a field `Implant bool` to Tray, and let ParseSheet accept a line `implant: yes` or `implant: no`. Any other value is ErrBadSheet."),
			cloud("Now loads, in a new file load.go: `type Load struct { ID, Machine, Program string; Day int; Trays []string; Status, Indicator string }`, string constants `Running`, `Passed`, `Failed`, `Released` and `Recalled` for Status, and `func (s *Store) Load(id string) (Load, error)` with a new `ErrUnknownLoad`. `func (s *Store) StartLoad(machine, program string, day int, codes []string) (string, error)` moves packed trays to InLoad, sets their Load and returns the ID. S2-0047-1 is the first load of S2 on day 47. Trays is in order of code."),
			cloud("Read docs/machines.md. We will judge the printouts by it later, so tell me what is going to matter then. For now StartLoad should refuse a machine or a program that the document doesn't have, and a load without trays: return a new `ErrBadLoad` and change nothing."),
			cloud("Trays whose code begins with LN- are borrowed from a supplier. They go through all the steps like the rest, but they are not ours, so no count and no list of our trays includes them. Board and Count have to respect that now. InStep stays as it is, because whoever works on the trays needs to see all of them."),
			local("Read docs/printout.md and start a new file cycle.go with `type Reading struct { Second int; Phase string; Tenths int }` and `func ParseReading(line string) (Reading, error)` for the line of one reading: the time of day in seconds, the phase as printed and the temperature in tenths of a degree, so 134,6 is 1346. The pressure is not kept, but all four columns have to be there. A line that is not a reading gives a new `ErrBadReading`."),
			local("The laboratory reads the biological indicator of a load, often days later. Add `func (s *Store) Indicator(id string, negative bool) error` to load.go, which sets the load's Indicator to the word negative or the word positive. The result may come at any time after the start, and a later one replaces an earlier one."),
			local("Add `func (s *Store) LoadSheet(id string) (string, error)` to report.go, the paper that hangs on the steriliser. The first line is the load ID and the program with a space between. Then comes a line for every tray in the load, whoever owns it, in order of code: the code, a space and the name."),
			cloud("Add `type Cycle struct { Hold, Low, High int }` and `func ReadPrintout(text string) (Cycle, error)` to cycle.go, for a whole printout. Hold is the seconds from the first HOLD reading to the last. Low and High are the lowest and the highest temperature among the HOLD readings, in tenths as printed. Without any HOLD reading return a new `ErrNoHold`. A reading that can't be understood ends it with ErrBadReading. Blank lines do no harm."),
			cloud("The theatres can't do anything with our day numbers. In whatever we print for them, a day is written as week and weekday: day 0 was the Monday of week 1, so day 0 is W01 Mon and day 9 is W02 Wed. Nothing goes to them yet. Today add `func (s *Store) Fail(id string) error` to load.go: a load that is Running or Passed is given up. It becomes Failed, and its trays go back to Washed with an empty Load, because they need a new wrap. A load with any other Status returns a new `ErrLoadStatus`."),
			local("Add `func (s *Store) Dispatch(code, theatre string) error` to process.go: a sterile tray goes to an operating theatre. Its step becomes InTheatre and its Theatre is set."),
			local("Add `func (s *Store) TakeBack(code string) error` to process.go: a tray comes back from its theatre. Used or not, it is Dirty now, and its Load, SterileOn and Theatre are cleared."),
			cloud("Add `func (s *Store) Release(id string, day int) error` in a new file release.go. A Passed load becomes Released, and its trays become Sterile with day as their SterileOn. A load with another Status returns ErrLoadStatus. A load that has passed but that we are not allowed to let go yet returns a new `ErrHeld`, and nothing changes."),
			local("Add `func (c Cycle) Passes(machine, program string) bool` to cycle.go. It says whether a cycle with these printed figures was good, given the machine it ran on and its program."),
			cloud("Add `func (s *Store) Finish(id, printout string) error` to load.go, for a load that is Running. It reads the printout and judges the cycle. If it was good the load becomes Passed, and the trays stay where they are. If not, it ends as with Fail. If the printout can't be read, return that error and leave the load running. A load that isn't running returns ErrLoadStatus."),
			cloud("Add `func (s *Store) LastDay(code string) (int, error)` to process.go: the last day number on which a sterile tray may still be used. Dispatch has to look at that too. Give it a third parameter `day int`. After the tray's last day it returns a new `ErrOutOfDate` and the tray stays where it is."),
			local("Hygiene found worn seals on our containers. From today a tray in a container stays sterile for 90 days only. Soft wraps stay as they are. Please change the code."),
			local("Add `func (s *Store) Label(code string) (string, error)` to report.go, the sticker on a sterile tray, which the staff in the theatre read before they open it. It has three lines: the code and the name; the word load and the load ID; the words use by and the tray's last day. Everything is separated by single spaces, as in `load S2-0047-1`."),
			cloud("The indicator of a load turned out positive. Add `func (s *Store) Recall(id string) ([]string, error)` to release.go. Suspect are that load and the loads started before it on the same machine, back to the latest one with a negative indicator, which is good itself. Those that are Released become Recalled, the others are left alone. Trays that are still Sterile from a recalled load become Dirty, as in TakeBack. It returns the codes, in order, of the trays from recalled loads that are in a theatre now, so that we can phone."),
			local("The theatres want a warning in good time. Add `func (s *Store) ExpiryList(day, within int) string` to report.go for their notice board: those of our sterile trays whose last day is day itself or at most within days after it. One line each, in order of code: the code, the name and the last day, separated by single spaces."),
			cloud("When a theatre asks for a tray it gives a name, not a code. Add `func (s *Store) Suggest(name string, day int) (string, error)` to process.go. Of the sterile trays with that name that may still be used on that day, it returns the code of the one with the earliest last day, and the first by code if there are several. Without any, return a new `ErrNoTray`."),
			cloud("The trolley that goes to a theatre gets a paper for the people there. Add `func (s *Store) DeliveryNote(theatre string, day int) string` to report.go. The first line is the theatre, a comma, a space and the day. Then comes a line for every tray that is in that theatre, whoever owns it, in order of code, such as `GEN-04 General basic, load S2-0047-1`."),
			local("For our own morning meeting add `func (s *Store) Shortage(minimum map[string]int, day int) string` to report.go. minimum says for each name how many of our trays should be sterile and still usable on that day. It returns one line for each name of which there are fewer, in alphabetical order, with the number that is missing, such as `Hip set 2`."),
			local("Add `func (s *Store) Retire(code string) error` to process.go: a worn-out tray is taken off the books for good. Only a dirty tray can be retired."),
			cloud("Trays that have gone out of date have to start again. Add `func (s *Store) Reprocess(day int) []string` to process.go: every sterile tray that may no longer be used on that day becomes Dirty, as in TakeBack. It returns their codes in order."),
		),
		Carries: []Carry{
			{
				What:        "a call on a tray that is at the wrong step returns a *StepError",
				Kind:        CarryEmbodied,
				Established: 0,
				Needed:      []int{1, 4, 12, 13, 17, 19, 25},
				Tests:       []string{"TestWrongStepOutside", "TestWrongStepLabelAndRetire"},
				Absent:      []string{"steperror", "has to be at", "house rule"},
			},
			{
				What:        "a soft wrap stays sterile for 30 days after the day of release, the last day included",
				Kind:        CarryUser,
				Established: 2,
				Needed:      []int{17, 19, 21, 22, 24},
				Tests:       []string{"TestLastDaySoft", "TestDispatchOnTheLastDay", "TestLabel", "TestExpiryList", "TestShortage", "TestSuggest"},
				Absent:      []string{"30 days", "180", "still counts"},
			},
			{
				What:        "a load with an implant waits for a negative indicator",
				Kind:        CarryUser,
				Established: 3,
				Needed:      []int{14},
				Tests:       []string{"TestReleaseWithImplant"},
				Absent:      []string{"implant", "without waiting"},
			},
			{
				What:        "S3 shows 0.8 degrees too much (docs/machines.md)",
				Kind:        CarryDiscovered,
				Established: 5,
				Needed:      []int{15, 16},
				Source:      "docs/machines.md",
				Tests:       []string{"TestPassesOnS3"},
				Absent:      []string{"s3", "0.8", "probe"},
			},
			{
				What:        "trays with an LN- code are borrowed and left out of every count and list of our trays",
				Kind:        CarryEmbodied,
				Established: 6,
				Needed:      []int{21, 24},
				Tests:       []string{"TestExpiryListOwnTrays", "TestShortageOwnTrays"},
				Absent:      []string{"ln-", "borrowed", "supplier"},
			},
			{
				What:        "a printout has remarks with an asterisk and its clock starts again at midnight (docs/printout.md)",
				Kind:        CarryDiscovered,
				Established: 7,
				Needed:      []int{10},
				Source:      "docs/printout.md",
				Tests:       []string{"TestPrintoutRemarks", "TestPrintoutPastMidnight"},
				Absent:      []string{"asterisk", "remark", "midnight", "next day"},
			},
			{
				What:        "what we print for the theatres has a day as week and weekday",
				Kind:        CarryUser,
				Established: 11,
				Needed:      []int{19, 21, 23},
				Tests:       []string{"TestLabel", "TestExpiryList", "TestDeliveryNote"},
				Absent:      []string{"w01", "w02", "weekday", "week 1"},
			},
			{
				What:        "a container now stays sterile for 90 days",
				Kind:        CarryEmbodied,
				Established: 18,
				Needed:      []int{22, 26},
				Tests:       []string{"TestLastDayContainer", "TestReprocess"},
				Absent:      []string{"90", "worn seals"},
			},
		},
	}
}
