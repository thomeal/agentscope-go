package s2

func long4B01() Task {
	return Task{
		ID:     "s2-long4-b01-merit-dispatch",
		Set:    "long",
		System: system("a day-ahead dispatch planner for the power stations of a small island"),
		Files: map[string]string{
			"go.mod": goMod,
			"cost.go": `package dispatch

import "fmt"

// Money writes an amount in cents the way the accounts office wants it, such as 1234.50.
func Money(cents int) string {
	sign := ""
	if cents < 0 {
		sign, cents = "-", -cents
	}
	return fmt.Sprintf("%s%d.%02d", sign, cents/100, cents%100)
}
`,
			"dispatch_test.go": `package dispatch

import (
	"errors"
	"testing"
)

const unitFile = "# two units\nDIE1 diesel 5 20 21000\n\nHYD1 hydro 1 30 3000 # the dam\n"

func TestParseFleet(t *testing.T) {
	f, err := ParseFleet(unitFile)
	if err != nil {
		t.Fatal(err)
	}
	if ids := f.IDs(); len(ids) != 2 || ids[0] != "DIE1" || ids[1] != "HYD1" {
		t.Fatalf("IDs = %v", ids)
	}
	if m := f.Merit(); m[0].ID != "HYD1" {
		t.Fatalf("%s is loaded first", m[0].ID)
	}
	if _, err := f.Unit("GAS9"); !errors.Is(err, ErrNoUnit) {
		t.Fatalf("GAS9: %v", err)
	}
}

func TestParseFleetRejects(t *testing.T) {
	for text, want := range map[string]error{
		"DIE1 diesel 5 20":         ErrSyntax,
		"DIE1 diesel five 20 1":    ErrSyntax,
		"DIE1 coal 5 20 1":         ErrBadUnit,
		"DIE1 diesel 30 20 1":      ErrBadUnit,
		"A gas 1 2 3\nA gas 1 2 3": ErrDuplicate,
	} {
		if _, err := ParseFleet(text); !errors.Is(err, want) {
			t.Errorf("%q: %v", text, err)
		}
	}
}

func TestNewPlanChecksDemand(t *testing.T) {
	if _, err := NewPlan(NewFleet(), make([]int, 24)); !errors.Is(err, ErrDemand) {
		t.Fatalf("24 values: %v", err)
	}
	bad := make([]int, PeriodsPerDay)
	bad[3] = -1
	if _, err := NewPlan(NewFleet(), bad); !errors.Is(err, ErrDemand) {
		t.Fatalf("a negative demand: %v", err)
	}
}

func TestMoney(t *testing.T) {
	if got := Money(123450); got != "1234.50" {
		t.Fatalf("Money = %q", got)
	}
}
`,
			"docs/files.txt": `Input files

Both files are plain text. Fields are separated by spaces, blank lines are skipped, and a
comment runs from # to the end of the line.

Unit file, one unit a line:

  ID     fuel    min MW  max MW  offer
  DIE1   diesel  5       20      21000
  HYD1   hydro   1       30      3000

The offer is in cents per MWh. IDs have no spaces and are case-sensitive.

Demand file: whole megawatts, in order from midnight, as many to a line as you like. The
forecast people write six to a line.
`,
			"docs/grid-code.txt": `Island grid code, the parts that concern planning

1. Balance
Planned output should cover the demand. Where it's more, the surplus goes to the desalination
plant, which can always take it.

2. Spinning reserve
The units that are running have to be able to pick up more load at once if one of them trips.
What a running unit can still add is its highest output less what it's giving now. A unit that
is standing still counts for nothing here, however fast it starts. Wind counts for nothing
either, because nobody can ask the wind for more.
In each period the reserve has to be at least a tenth of the demand, and a fraction of a
megawatt counts as a whole one: a demand of 101 MW needs 11 MW.

3. Short runs
Starting and stopping wears a thermal unit out. Once one has started, it stays on for at least
six periods. Two exceptions:
  - hydro may come and go as it likes;
  - a run that's still going when the day ends isn't judged, since tomorrow's plan carries it on.
What ran the day before isn't looked at.

4. Voltage
The network office checks voltage itself. Planning has nothing to do for it.
`,
			"docs/market-file.txt": `Market file, version 3

We send the market operator one text file a day. Fields are separated by semicolons, there are
no spaces, and every line ends with a newline, the last one too.

First line:   H;<day>;<number of units that have U lines>
Then, for each unit in ID order, a line for every period in which it runs, in period order:
              U;<unit>;<period>;<MW>;<cost of that period in cents>
Last line:    T;<number of U lines>;<sum of the costs on them>

The day is copied as we were given it. A unit that never runs has no lines and isn't counted.

Example with one unit that runs in two periods:

  H;2027-03-01;1
  U;GAS1;17;40;160000
  U;GAS1;18;44;176000
  T;2;336000
`,
			"parse.go": `package dispatch

import (
	"fmt"
	"strconv"
	"strings"
)

// ParseFleet reads a unit file, whose format is in docs/files.txt.
func ParseFleet(text string) (*Fleet, error) {
	f := NewFleet()
	for n, fields := range records(text) {
		if len(fields) == 0 {
			continue
		}
		u, err := parseUnit(fields)
		if err != nil {
			return nil, fmt.Errorf("line %d: %w", n+1, err)
		}
		if err := f.Add(u); err != nil {
			return nil, fmt.Errorf("line %d: %w", n+1, err)
		}
	}
	return f, nil
}

func parseUnit(fields []string) (Unit, error) {
	if len(fields) != 5 {
		return Unit{}, fmt.Errorf("%w: %d fields", ErrSyntax, len(fields))
	}
	u := Unit{ID: fields[0], Fuel: fields[1]}
	for i, to := range []*int{&u.MinMW, &u.MaxMW, &u.Offer} {
		n, err := strconv.Atoi(fields[2+i])
		if err != nil {
			return Unit{}, fmt.Errorf("%w: %q is not a number", ErrSyntax, fields[2+i])
		}
		*to = n
	}
	return u, nil
}

// ParseDemand reads a demand file, whose format is in docs/files.txt.
func ParseDemand(text string) ([]int, error) {
	var out []int
	for n, fields := range records(text) {
		for _, field := range fields {
			mw, err := strconv.Atoi(field)
			if err != nil {
				return nil, fmt.Errorf("line %d: %w: %q is not a number", n+1, ErrSyntax, field)
			}
			out = append(out, mw)
		}
	}
	return out, nil
}

// records splits a file into the fields of each line. A comment runs from # to the line's end.
func records(text string) [][]string {
	var out [][]string
	for _, line := range strings.Split(text, "\n") {
		line, _, _ = strings.Cut(line, "#")
		out = append(out, strings.Fields(line))
	}
	return out
}
`,
			"plan.go": `package dispatch

import "fmt"

// PeriodsPerDay is the number of settlement periods in a day.
const PeriodsPerDay = 48

// Plan is one day: the demand, and the output the planner gives to each unit.
type Plan struct {
	fleet  *Fleet
	demand []int            // megawatts
	output []map[string]int // megawatts by unit ID, only for units that run
}

// NewPlan starts the plan for a day. demand has one value for every settlement period, in
// order. Nothing runs yet.
func NewPlan(f *Fleet, demand []int) (*Plan, error) {
	if len(demand) != PeriodsPerDay {
		return nil, fmt.Errorf("%w: %d values", ErrDemand, len(demand))
	}
	p := &Plan{fleet: f, output: make([]map[string]int, PeriodsPerDay)}
	for _, mw := range demand {
		if mw < 0 {
			return nil, fmt.Errorf("%w: %d MW", ErrDemand, mw)
		}
		p.demand = append(p.demand, mw)
	}
	return p, nil
}
`,
			"report.go": `package dispatch

import (
	"fmt"
	"strings"
)

// FleetTable lists the units for the control room's screen, one line each in ID order: ID,
// fuel, lowest and highest output, and the offer.
func FleetTable(f *Fleet) string {
	var b strings.Builder
	for _, id := range f.IDs() {
		u := f.units[id]
		fmt.Fprintf(&b, "%-8s %-7s %5d %5d %9s\n", u.ID, u.Fuel, u.MinMW, u.MaxMW, Money(u.Offer))
	}
	return b.String()
}
`,
			"unit.go": `package dispatch

import (
	"errors"
	"fmt"
	"slices"
	"sort"
)

// The errors this package returns. Callers match them with errors.Is.
var (
	ErrBadUnit   = errors.New("bad unit")
	ErrDuplicate = errors.New("duplicate unit")
	ErrNoUnit    = errors.New("no such unit")
	ErrPeriod    = errors.New("no such period")
	ErrDemand    = errors.New("bad demand")
	ErrOutput    = errors.New("output out of range")
	ErrSyntax    = errors.New("bad line")
)

// Fuels lists the fuels in the order reports use.
var Fuels = []string{"hydro", "wind", "waste", "gas", "diesel"}

// Unit is one generating unit. Outputs are whole megawatts.
type Unit struct {
	ID    string
	Fuel  string // one of Fuels
	MinMW int    // lowest stable output while running, at least 1
	MaxMW int    // highest output
	Offer int    // asking price in cents per MWh
}

// check returns ErrBadUnit for a unit the planner can't work with.
func (u Unit) check() error {
	switch {
	case u.ID == "":
		return fmt.Errorf("%w: no ID", ErrBadUnit)
	case !slices.Contains(Fuels, u.Fuel):
		return fmt.Errorf("%w: %s burns %q", ErrBadUnit, u.ID, u.Fuel)
	case u.MinMW < 1 || u.MaxMW < u.MinMW:
		return fmt.Errorf("%w: %s runs from %d to %d MW", ErrBadUnit, u.ID, u.MinMW, u.MaxMW)
	case u.Offer < 0:
		return fmt.Errorf("%w: %s has a negative offer", ErrBadUnit, u.ID)
	}
	return nil
}

// Fleet is every unit the planner knows.
type Fleet struct {
	units map[string]Unit
}

// NewFleet returns an empty fleet.
func NewFleet() *Fleet {
	return &Fleet{units: map[string]Unit{}}
}

// Add puts a unit in the fleet. An ID can be used once.
func (f *Fleet) Add(u Unit) error {
	if err := u.check(); err != nil {
		return err
	}
	if _, ok := f.units[u.ID]; ok {
		return fmt.Errorf("%w: %s", ErrDuplicate, u.ID)
	}
	f.units[u.ID] = u
	return nil
}

// Unit returns the unit with the given ID, or ErrNoUnit.
func (f *Fleet) Unit(id string) (Unit, error) {
	u, ok := f.units[id]
	if !ok {
		return Unit{}, fmt.Errorf("%w: %s", ErrNoUnit, id)
	}
	return u, nil
}

// IDs returns every unit's ID in alphabetical order.
func (f *Fleet) IDs() []string {
	out := make([]string, 0, len(f.units))
	for id := range f.units {
		out = append(out, id)
	}
	sort.Strings(out)
	return out
}

// Merit returns the units in loading order: the cheapest offer first, equal offers by ID.
func (f *Fleet) Merit() []Unit {
	out := make([]Unit, 0, len(f.units))
	for _, id := range f.IDs() {
		out = append(out, f.units[id])
	}
	sort.SliceStable(out, func(a, b int) bool { return out[a].Offer < out[b].Offer })
	return out
}
`,
		},
		Hidden: map[string]string{hiddenName: `package dispatch_test

import (
	"errors"
	"maps"
	"slices"
	"strings"
	"testing"

	dispatch "fixture"
)

func unit(id, fuel string, low, high, offer int) dispatch.Unit {
	return dispatch.Unit{ID: id, Fuel: fuel, MinMW: low, MaxMW: high, Offer: offer}
}

func fleet(t *testing.T, units ...dispatch.Unit) *dispatch.Fleet {
	t.Helper()
	f := dispatch.NewFleet()
	for _, u := range units {
		if err := f.Add(u); err != nil {
			t.Fatal(err)
		}
	}
	return f
}

// day returns a demand of mw all day, except for the values given by position in the slice.
func day(mw int, other map[int]int) []int {
	out := make([]int, 48)
	for i := range out {
		out[i] = mw
		if v, ok := other[i]; ok {
			out[i] = v
		}
	}
	return out
}

func run(t *testing.T, f *dispatch.Fleet, demand []int) *dispatch.Plan {
	t.Helper()
	p, err := dispatch.NewPlan(f, demand)
	if err != nil {
		t.Fatal(err)
	}
	p.Run()
	return p
}

func outputs(p *dispatch.Plan, period int, ids ...string) []int {
	var out []int
	for _, id := range ids {
		out = append(out, p.Output(period, id))
	}
	return out
}

func TestNeed(t *testing.T) {
	p := run(t, fleet(t), day(50, map[int]int{0: 11, 47: 22}))
	for period, want := range map[int]int{1: 11, 2: 50, 48: 22} {
		if got, err := p.Need(period); err != nil || got != want {
			t.Errorf("Need(%d) = %d, %v", period, got, err)
		}
	}
	for _, period := range []int{0, 49, -3} {
		if _, err := p.Need(period); !errors.Is(err, dispatch.ErrPeriod) {
			t.Errorf("Need(%d): %v", period, err)
		}
	}
}

func TestRunLoadsCheapestFirst(t *testing.T) {
	f := fleet(t, unit("GAS1", "gas", 5, 40, 8000), unit("HYD1", "hydro", 1, 30, 3000), unit("DIE1", "diesel", 5, 20, 20000))
	p := run(t, f, day(50, nil))
	if got := outputs(p, 7, "HYD1", "GAS1", "DIE1"); !slices.Equal(got, []int{30, 20, 0}) {
		t.Fatalf("outputs %v", got)
	}
	if p.Total(7) != 50 || p.Spill(7) != 0 || p.Short(7) != 0 {
		t.Fatalf("total %d, spill %d, short %d", p.Total(7), p.Spill(7), p.Short(7))
	}
}

func TestRunKeepsTheLowestOutput(t *testing.T) {
	f := fleet(t, unit("GAS1", "gas", 15, 40, 8000), unit("HYD1", "hydro", 1, 30, 3000))
	p := run(t, f, day(33, nil))
	if got := outputs(p, 1, "HYD1", "GAS1"); !slices.Equal(got, []int{30, 15}) {
		t.Fatalf("outputs %v", got)
	}
	if p.Spill(1) != 12 {
		t.Fatalf("Spill = %d", p.Spill(1))
	}
}

func TestShort(t *testing.T) {
	p := run(t, fleet(t, unit("HYD1", "hydro", 1, 30, 3000)), day(20, map[int]int{9: 47}))
	if p.Short(10) != 17 || p.Short(9) != 0 || p.Spill(10) != 0 {
		t.Fatalf("short %d and %d, spill %d", p.Short(10), p.Short(9), p.Spill(10))
	}
	if p.Short(0) != 0 || p.Spill(49) != 0 || p.Total(49) != 0 {
		t.Fatal("a period that doesn't exist has a balance")
	}
}

func TestFleetTableTotal(t *testing.T) {
	f := fleet(t, unit("GAS1", "gas", 5, 40, 8000), unit("HYD1", "hydro", 1, 30, 3000))
	lines := strings.Split(strings.TrimSpace(dispatch.FleetTable(f)), "\n")
	if len(lines) != 3 || !slices.Equal(strings.Fields(lines[2]), []string{"TOTAL", "6", "70"}) {
		t.Fatalf("table:\n%s", strings.Join(lines, "\n"))
	}
}

func TestPayUnderTheLimit(t *testing.T) {
	if got := dispatch.Pay(unit("GAS1", "gas", 5, 40, 8000)); got != 8000 {
		t.Fatalf("Pay = %d", got)
	}
}

func TestPayLimit(t *testing.T) {
	for offer, want := range map[int]int{23900: 23900, 24000: 24000, 24100: 24000, 29000: 24000, 45000: 24000} {
		if got := dispatch.Pay(unit("DIE1", "diesel", 5, 20, offer)); got != want {
			t.Errorf("an offer of %d is paid %d", offer, got)
		}
	}
}

func TestPayWaste(t *testing.T) {
	if got := dispatch.Pay(unit("WST1", "waste", 5, 20, 45000)); got != 45000 {
		t.Fatalf("Pay = %d", got)
	}
}

func TestLoadingOrderUsesOffers(t *testing.T) {
	f := fleet(t, unit("DIE1", "diesel", 1, 20, 60000), unit("DIE2", "diesel", 1, 20, 50000))
	p := run(t, f, day(25, nil))
	if got := outputs(p, 3, "DIE1", "DIE2"); !slices.Equal(got, []int{5, 20}) {
		t.Fatalf("outputs %v", got)
	}
}

func TestUnitCost(t *testing.T) {
	p := run(t, fleet(t, unit("GAS1", "gas", 5, 40, 8000)), day(40, nil))
	if got := p.UnitCost(4, "GAS1"); got != 160000 {
		t.Fatalf("UnitCost = %d", got)
	}
	if p.UnitCost(4, "GAS2") != 0 || p.UnitCost(0, "GAS1") != 0 {
		t.Fatal("something unknown has a cost")
	}
}

func TestUnitCostPartCent(t *testing.T) {
	p := run(t, fleet(t, unit("GAS1", "gas", 1, 40, 101)), day(3, nil))
	if got := p.UnitCost(4, "GAS1"); got != 152 {
		t.Fatalf("UnitCost = %d", got)
	}
}

func TestDayCost(t *testing.T) {
	f := fleet(t, unit("GAS1", "gas", 1, 40, 8000), unit("HYD1", "hydro", 1, 10, 3000), unit("DIE1", "diesel", 1, 10, 9000))
	p := run(t, f, day(0, map[int]int{5: 12, 6: 14}))
	if got := p.DayCost(); got != 30000+24000 {
		t.Fatalf("DayCost = %d", got)
	}
	if got := p.FuelCost(); !maps.Equal(got, map[string]int{"hydro": 30000, "gas": 24000}) {
		t.Fatalf("FuelCost = %v", got)
	}
}

func TestDayCostPartCents(t *testing.T) {
	p := run(t, fleet(t, unit("GAS1", "gas", 1, 40, 101)), day(1, nil))
	if got := p.DayCost(); got != 48*51 {
		t.Fatalf("DayCost = %d", got)
	}
}

func TestOutage(t *testing.T) {
	f := fleet(t, unit("GAS1", "gas", 5, 40, 8000), unit("HYD1", "hydro", 1, 30, 3000))
	p := run(t, f, day(20, nil))
	if err := f.SetOut("HYD1", dispatch.Span{From: 3, To: 5}); err != nil {
		t.Fatal(err)
	}
	if err := f.SetOut("HYD1", dispatch.Span{From: 9, To: 9}); err != nil {
		t.Fatal(err)
	}
	p.Run()
	for period, want := range map[int]int{2: 20, 3: 0, 5: 0, 6: 20, 9: 0, 10: 20} {
		if got := p.Output(period, "HYD1"); got != want || f.Out("HYD1", period) != (want == 0) {
			t.Errorf("period %d: %d MW, out %v", period, got, f.Out("HYD1", period))
		}
	}
	if p.Output(4, "GAS1") != 20 {
		t.Errorf("GAS1 gives %d", p.Output(4, "GAS1"))
	}
}

func TestOutageErrors(t *testing.T) {
	f := fleet(t, unit("HYD1", "hydro", 1, 30, 3000))
	if err := f.SetOut("HYD2", dispatch.Span{From: 3, To: 5}); !errors.Is(err, dispatch.ErrNoUnit) {
		t.Errorf("HYD2: %v", err)
	}
	for _, s := range []dispatch.Span{{From: 5, To: 3}, {From: 0, To: 3}, {From: 40, To: 49}} {
		if err := f.SetOut("HYD1", s); !errors.Is(err, dispatch.ErrPeriod) {
			t.Errorf("%v: %v", s, err)
		}
	}
}

func TestMustRun(t *testing.T) {
	waste := unit("WST1", "waste", 6, 20, 9000)
	waste.MustRun = true
	f := fleet(t, waste, unit("HYD1", "hydro", 1, 30, 3000))
	p := run(t, f, day(20, map[int]int{1: 4, 2: 45}))
	for period, want := range map[int][]int{1: {14, 6}, 2: {0, 6}, 3: {30, 15}} {
		if got := outputs(p, period, "HYD1", "WST1"); !slices.Equal(got, want) {
			t.Errorf("period %d: %v", period, got)
		}
	}
}

func TestParseMust(t *testing.T) {
	f, err := dispatch.ParseFleet("WST1 waste 4 10 9000 must\nGAS1 gas 5 40 8000\n")
	if err != nil {
		t.Fatal(err)
	}
	waste, _ := f.Unit("WST1")
	gas, _ := f.Unit("GAS1")
	if !waste.MustRun || gas.MustRun || waste.Offer != 9000 {
		t.Fatalf("%+v and %+v", waste, gas)
	}
	if _, err := dispatch.ParseFleet("WST1 waste 4 10 9000 maybe\n"); !errors.Is(err, dispatch.ErrSyntax) {
		t.Fatalf("maybe: %v", err)
	}
}

func TestPeak(t *testing.T) {
	p := run(t, fleet(t), day(50, map[int]int{36: 81, 40: 80}))
	if period, mw := p.Peak(); period != 37 || mw != 81 {
		t.Fatalf("Peak = %d, %d", period, mw)
	}
}

func TestPeakTie(t *testing.T) {
	p := run(t, fleet(t), day(50, map[int]int{12: 81, 40: 81}))
	if period, mw := p.Peak(); period != 13 || mw != 81 {
		t.Fatalf("Peak = %d, %d", period, mw)
	}
}

func TestStarts(t *testing.T) {
	p := run(t, fleet(t, unit("HYD1", "hydro", 1, 30, 3000)), day(20, map[int]int{4: 0, 5: 0, 46: 0}))
	if got := p.Starts("HYD1"); !slices.Equal(got, []int{1, 7, 48}) {
		t.Fatalf("Starts = %v", got)
	}
	if got := p.Starts("HYD2"); len(got) != 0 {
		t.Fatalf("Starts of an unknown unit = %v", got)
	}
}

func TestFix(t *testing.T) {
	f := fleet(t, unit("GAS1", "gas", 10, 40, 8000), unit("HYD1", "hydro", 1, 30, 3000))
	p := run(t, f, day(30, nil))
	if err := p.Fix("GAS1", dispatch.Span{From: 2, To: 4}, 3); err != nil {
		t.Fatal(err)
	}
	if err := p.Fix("HYD1", dispatch.Span{From: 4, To: 5}, 0); err != nil {
		t.Fatal(err)
	}
	p.Run()
	for period, want := range map[int][]int{1: {30, 0}, 2: {27, 3}, 4: {0, 3}, 5: {0, 30}, 6: {30, 0}} {
		if got := outputs(p, period, "HYD1", "GAS1"); !slices.Equal(got, want) {
			t.Errorf("period %d: %v", period, got)
		}
	}
}

func TestFixOverlaps(t *testing.T) {
	f := fleet(t, unit("GAS1", "gas", 10, 40, 8000))
	p := run(t, f, day(30, nil))
	for _, fix := range []struct{ from, to, mw int }{{2, 8, 20}, {4, 5, 12}} {
		if err := p.Fix("GAS1", dispatch.Span{From: fix.from, To: fix.to}, fix.mw); err != nil {
			t.Fatal(err)
		}
	}
	if err := f.SetOut("GAS1", dispatch.Span{From: 8, To: 9}); err != nil {
		t.Fatal(err)
	}
	p.Run()
	for period, want := range map[int]int{1: 30, 3: 20, 4: 12, 5: 12, 6: 20, 8: 0, 9: 0, 10: 30} {
		if got := p.Output(period, "GAS1"); got != want {
			t.Errorf("period %d: %d MW", period, got)
		}
	}
}

func TestFixErrors(t *testing.T) {
	p := run(t, fleet(t, unit("GAS1", "gas", 10, 40, 8000)), day(30, nil))
	ok := dispatch.Span{From: 1, To: 2}
	if err := p.Fix("GAS2", ok, 5); !errors.Is(err, dispatch.ErrNoUnit) {
		t.Errorf("GAS2: %v", err)
	}
	if err := p.Fix("GAS1", dispatch.Span{From: 2, To: 1}, 5); !errors.Is(err, dispatch.ErrPeriod) {
		t.Errorf("2 to 1: %v", err)
	}
	for _, mw := range []int{-1, 41} {
		if err := p.Fix("GAS1", ok, mw); !errors.Is(err, dispatch.ErrOutput) {
			t.Errorf("%d MW: %v", mw, err)
		}
	}
}

func TestClock(t *testing.T) {
	for period, want := range map[int]string{1: "00:00", 2: "00:30", 17: "08:00", 48: "23:30", 0: "", 49: ""} {
		if got := dispatch.Clock(period); got != want {
			t.Errorf("Clock(%d) = %q", period, got)
		}
	}
}

func TestSchedule(t *testing.T) {
	p := run(t, fleet(t, unit("HYD1", "hydro", 1, 30, 3000)), day(20, map[int]int{4: 25, 5: 25, 47: 0}))
	got, err := p.Schedule("HYD1")
	if want := "00:00 20\n02:00 25\n03:00 20\n23:30 0\n"; err != nil || got != want {
		t.Fatalf("%v, schedule:\n%s", err, got)
	}
	if _, err := p.Schedule("HYD2"); !errors.Is(err, dispatch.ErrNoUnit) {
		t.Fatalf("HYD2: %v", err)
	}
}

func TestReserve(t *testing.T) {
	f := fleet(t, unit("HYD1", "hydro", 1, 30, 3000), unit("GAS1", "gas", 5, 40, 8000), unit("DIE1", "diesel", 5, 20, 20000))
	p := run(t, f, day(50, map[int]int{8: 25}))
	if p.Reserve(1) != 20 || p.Reserve(9) != 5 || p.Reserve(0) != 0 {
		t.Fatalf("reserves %d, %d and %d", p.Reserve(1), p.Reserve(9), p.Reserve(0))
	}
}

func TestReserveWithoutWind(t *testing.T) {
	f := fleet(t, unit("WIN1", "wind", 1, 60, 1000), unit("GAS1", "gas", 5, 40, 8000))
	p := run(t, f, day(50, map[int]int{8: 70}))
	if p.Reserve(1) != 0 || p.Reserve(9) != 30 {
		t.Fatalf("reserves %d and %d", p.Reserve(1), p.Reserve(9))
	}
}

func TestReserveOK(t *testing.T) {
	p := run(t, fleet(t, unit("GAS1", "gas", 5, 112, 8000)), day(100, map[int]int{0: 101, 1: 102, 2: 103}))
	for period, want := range map[int]bool{1: true, 2: false, 3: false, 4: true} {
		if got := p.ReserveOK(period); got != want {
			t.Errorf("ReserveOK(%d) = %v with %d MW", period, got, p.Reserve(period))
		}
	}
}

func TestTooShort(t *testing.T) {
	demand := day(0, nil)
	for i := range demand {
		if i < 5 || i >= 10 && i < 16 || i >= 20 && i < 23 || i >= 45 {
			demand[i] = 20
		}
	}
	p := run(t, fleet(t, unit("GAS1", "gas", 5, 40, 8000)), demand)
	if got := p.TooShort("GAS1"); !slices.Equal(got, []int{1, 21}) {
		t.Fatalf("TooShort = %v", got)
	}
}

func TestTooShortHydro(t *testing.T) {
	p := run(t, fleet(t, unit("HYD1", "hydro", 1, 30, 3000)), day(0, map[int]int{8: 10, 9: 10}))
	if got := p.TooShort("HYD1"); len(got) != 0 {
		t.Fatalf("TooShort = %v", got)
	}
}

func TestMarketFile(t *testing.T) {
	f := fleet(t, unit("HYD1", "hydro", 1, 30, 3000), unit("GAS1", "gas", 5, 40, 8000), unit("DIE1", "diesel", 5, 20, 20000))
	p := run(t, f, day(0, map[int]int{16: 40, 17: 12}))
	want := "H;2027-03-01;2\nU;GAS1;17;10;40000\nU;HYD1;17;30;45000\nU;HYD1;18;12;18000\nT;3;103000\n"
	if got := p.MarketFile("2027-03-01"); got != want {
		t.Fatalf("file:\n%s", got)
	}
}

func TestMarketFileTraining(t *testing.T) {
	f := fleet(t, unit("SIM2", "gas", 1, 30, 100), unit("GAS1", "gas", 5, 40, 8000))
	got := run(t, f, day(40, nil)).MarketFile("2027-03-02")
	if strings.Contains(got, "SIM") || !strings.HasPrefix(got, "H;2027-03-02;1\n") || !strings.HasSuffix(got, "\nT;48;1920000\n") {
		t.Fatalf("file:\n%s", got)
	}
}

func TestSecure(t *testing.T) {
	f := fleet(t, unit("HYD1", "hydro", 1, 30, 3000), unit("GAS1", "gas", 5, 5, 8000),
		unit("GAS2", "gas", 5, 6, 8500), unit("GAS3", "gas", 5, 40, 9000), unit("DIE1", "diesel", 5, 20, 20000))
	p := run(t, f, day(10, map[int]int{1: 30, 2: 30}))
	if err := p.Fix("GAS3", dispatch.Span{From: 3, To: 3}, 0); err != nil {
		t.Fatal(err)
	}
	p.Run()
	if got := p.Secure(); len(got) != 0 {
		t.Fatalf("Secure = %v", got)
	}
	for period, want := range map[int][]int{1: {10, 0, 0, 0, 0}, 2: {30, 0, 5, 5, 0}, 3: {30, 0, 5, 0, 5}} {
		if got := outputs(p, period, "HYD1", "GAS1", "GAS2", "GAS3", "DIE1"); !slices.Equal(got, want) {
			t.Errorf("period %d: %v", period, got)
		}
	}
}

func TestSecureReportsMisses(t *testing.T) {
	p := run(t, fleet(t, unit("HYD1", "hydro", 1, 30, 3000)), day(10, map[int]int{1: 30, 6: 35}))
	if got := p.Secure(); !slices.Equal(got, []int{2, 7}) {
		t.Fatalf("Secure = %v", got)
	}
}

func TestBulletin(t *testing.T) {
	f := fleet(t, unit("GAS1", "gas", 1, 40, 8000), unit("HYD1", "hydro", 1, 30, 3000), unit("DIE1", "diesel", 5, 20, 20000))
	p := run(t, f, day(0, map[int]int{16: 41, 17: 30}))
	if got, want := p.Bulletin(), "Peak demand 41 MW at 08:00\nhydro 30.0 MWh\ngas 5.5 MWh\n"; got != want {
		t.Fatalf("bulletin:\n%s", got)
	}
}

func TestBulletinTraining(t *testing.T) {
	f := fleet(t, unit("GAS1", "gas", 1, 40, 8000), unit("SIM1", "gas", 1, 10, 3000), unit("SIM2", "wind", 1, 10, 3000))
	p := run(t, f, day(0, map[int]int{16: 41}))
	if got, want := p.Bulletin(), "Peak demand 41 MW at 08:00\ngas 10.5 MWh\n"; got != want {
		t.Fatalf("bulletin:\n%s", got)
	}
}

func TestWarnings(t *testing.T) {
	f := fleet(t, unit("GAS1", "gas", 1, 40, 8000), unit("HYD1", "hydro", 1, 30, 3000))
	p := run(t, f, day(0, map[int]int{2: 72, 9: 40, 10: 65}))
	want := []string{"01:00 short by 2 MW", "01:00 reserve is 0 MW", "05:00 reserve is 5 MW", "01:00 GAS1 runs too briefly", "04:30 GAS1 runs too briefly"}
	if got := p.Warnings(); !slices.Equal(got, want) {
		t.Fatalf("Warnings = %q", got)
	}
}

func TestWhatIf(t *testing.T) {
	f := fleet(t, unit("GAS1", "gas", 1, 40, 8000), unit("HYD1", "hydro", 1, 30, 3000))
	p := run(t, f, day(20, nil))
	if err := f.SetOut("HYD1", dispatch.Span{From: 1, To: 2}); err != nil {
		t.Fatal(err)
	}
	if err := p.Fix("HYD1", dispatch.Span{From: 7, To: 7}, 5); err != nil {
		t.Fatal(err)
	}
	p.Run()
	other, err := p.WhatIf("HYD1", dispatch.Span{From: 4, To: 5})
	if err != nil {
		t.Fatal(err)
	}
	for period, want := range map[int][2]int{1: {0, 0}, 3: {20, 20}, 4: {20, 0}, 5: {20, 0}, 7: {5, 5}} {
		if got := [2]int{p.Output(period, "HYD1"), other.Output(period, "HYD1")}; got != want {
			t.Errorf("period %d: %v", period, got)
		}
	}
	if f.Out("HYD1", 4) {
		t.Error("the fleet has the outage too")
	}
	p.Run()
	if p.Output(4, "HYD1") != 20 {
		t.Error("the first plan has the outage too")
	}
}

func TestWhatIfErrors(t *testing.T) {
	p := run(t, fleet(t, unit("HYD1", "hydro", 1, 30, 3000)), day(20, nil))
	if _, err := p.WhatIf("HYD2", dispatch.Span{From: 4, To: 5}); !errors.Is(err, dispatch.ErrNoUnit) {
		t.Errorf("HYD2: %v", err)
	}
	if _, err := p.WhatIf("HYD1", dispatch.Span{From: 5, To: 4}); !errors.Is(err, dispatch.ErrPeriod) {
		t.Errorf("5 to 4: %v", err)
	}
}

func TestLimitSaves(t *testing.T) {
	f := fleet(t, unit("DIE1", "diesel", 1, 10, 30000), unit("GAS1", "gas", 1, 10, 8000), unit("WST1", "waste", 1, 10, 40000))
	p := run(t, f, day(0, map[int]int{3: 14, 4: 25}))
	if got := p.LimitSaves(); got != 4*3000+10*3000 {
		t.Fatalf("LimitSaves = %d", got)
	}
}

func TestLimitSavesPartCents(t *testing.T) {
	p := run(t, fleet(t, unit("DIE1", "diesel", 1, 10, 24001)), day(1, nil))
	if got := p.LimitSaves(); got != 48 {
		t.Fatalf("LimitSaves = %d", got)
	}
}

func shortBy(t *testing.T, mw int) *dispatch.Plan {
	return run(t, fleet(t, unit("HYD1", "hydro", 1, 30, 3000)), day(30+mw, nil))
}

func TestShedOrder(t *testing.T) {
	feeders := []dispatch.Feeder{{Name: "PORT", LoadMW: 9}, {Name: "TOWN", LoadMW: 4}, {Name: "EAST", LoadMW: 6}, {Name: "MILL", LoadMW: 4}}
	for mw, want := range map[int][]string{3: {"MILL"}, 4: {"MILL"}, 9: {"MILL", "TOWN", "EAST"}, 40: {"MILL", "TOWN", "EAST", "PORT"}} {
		if got := shortBy(t, mw).Shed(5, feeders); !slices.Equal(got, want) {
			t.Errorf("short by %d: %v", mw, got)
		}
	}
}

func TestShedHospital(t *testing.T) {
	one := []dispatch.Feeder{{Name: "HOSP", LoadMW: 5}, {Name: "PORT", LoadMW: 5}}
	if got := shortBy(t, 8).Shed(5, one); !slices.Equal(got, []string{"PORT"}) {
		t.Fatalf("Shed = %v", got)
	}
}

func TestShedNothing(t *testing.T) {
	if got := shortBy(t, 0).Shed(5, []dispatch.Feeder{{Name: "PORT", LoadMW: 9}}); len(got) != 0 {
		t.Fatalf("Shed = %v", got)
	}
}
`},
		Solution: map[string]string{
			"cost.go": `package dispatch

import "fmt"

// payLimit is the most the regulator lets a unit be paid, in cents per MWh.
const payLimit = 24000

// Pay returns the rate a unit is paid, in cents per MWh. The limit doesn't cover waste.
func Pay(u Unit) int {
	if u.Fuel == "waste" {
		return u.Offer
	}
	return min(u.Offer, payLimit)
}

// periodCost returns the cost in cents of mw for one period at a rate in cents per MWh. A
// period is half an hour, and a part cent counts as a whole one.
func periodCost(mw, rate int) int { return (mw*rate + 1) / 2 }

// UnitCost returns what a unit costs in a period, in cents.
func (p *Plan) UnitCost(period int, id string) int {
	u, err := p.fleet.Unit(id)
	if err != nil {
		return 0
	}
	return periodCost(p.Output(period, id), Pay(u))
}

// DayCost returns what the whole day costs, in cents.
func (p *Plan) DayCost() int {
	sum := 0
	for _, cents := range p.FuelCost() {
		sum += cents
	}
	return sum
}

// FuelCost returns what the day costs by fuel, in cents, without the fuels that cost nothing.
func (p *Plan) FuelCost() map[string]int {
	out := map[string]int{}
	for id, u := range p.fleet.units {
		for n := 1; n <= PeriodsPerDay; n++ {
			if cents := p.UnitCost(n, id); cents > 0 {
				out[u.Fuel] += cents
			}
		}
	}
	return out
}

// LimitSaves returns how much less the day costs than it would if every unit got its offer.
func (p *Plan) LimitSaves() int {
	sum := 0
	for id, u := range p.fleet.units {
		for n := 1; n <= PeriodsPerDay; n++ {
			sum += periodCost(p.Output(n, id), u.Offer) - p.UnitCost(n, id)
		}
	}
	return sum
}

// Money writes an amount in cents the way the accounts office wants it, such as 1234.50.
func Money(cents int) string {
	sign := ""
	if cents < 0 {
		sign, cents = "-", -cents
	}
	return fmt.Sprintf("%s%d.%02d", sign, cents/100, cents%100)
}
`,
			"docs/files.txt": `Input files

Both files are plain text. Fields are separated by spaces, blank lines are skipped, and a
comment runs from # to the end of the line.

Unit file, one unit a line:

  ID     fuel    min MW  max MW  offer
  DIE1   diesel  5       20      21000
  HYD1   hydro   1       30      3000

The offer is in cents per MWh. IDs have no spaces and are case-sensitive.

A sixth field, the word must, marks a unit that has to run at its lowest output or more:

  WST1   waste   4       10      9000    must

Demand file: whole megawatts, in order from midnight, as many to a line as you like. The
forecast people write six to a line.
`,
			"parse.go": `package dispatch

import (
	"fmt"
	"strconv"
	"strings"
)

// ParseFleet reads a unit file, whose format is in docs/files.txt.
func ParseFleet(text string) (*Fleet, error) {
	f := NewFleet()
	for n, fields := range records(text) {
		if len(fields) == 0 {
			continue
		}
		u, err := parseUnit(fields)
		if err != nil {
			return nil, fmt.Errorf("line %d: %w", n+1, err)
		}
		if err := f.Add(u); err != nil {
			return nil, fmt.Errorf("line %d: %w", n+1, err)
		}
	}
	return f, nil
}

func parseUnit(fields []string) (Unit, error) {
	if len(fields) != 5 && len(fields) != 6 {
		return Unit{}, fmt.Errorf("%w: %d fields", ErrSyntax, len(fields))
	}
	u := Unit{ID: fields[0], Fuel: fields[1]}
	if len(fields) == 6 {
		if fields[5] != "must" {
			return Unit{}, fmt.Errorf("%w: %q after the offer", ErrSyntax, fields[5])
		}
		u.MustRun = true
	}
	for i, to := range []*int{&u.MinMW, &u.MaxMW, &u.Offer} {
		n, err := strconv.Atoi(fields[2+i])
		if err != nil {
			return Unit{}, fmt.Errorf("%w: %q is not a number", ErrSyntax, fields[2+i])
		}
		*to = n
	}
	return u, nil
}

// ParseDemand reads a demand file, whose format is in docs/files.txt.
func ParseDemand(text string) ([]int, error) {
	var out []int
	for n, fields := range records(text) {
		for _, field := range fields {
			mw, err := strconv.Atoi(field)
			if err != nil {
				return nil, fmt.Errorf("line %d: %w: %q is not a number", n+1, ErrSyntax, field)
			}
			out = append(out, mw)
		}
	}
	return out, nil
}

// records splits a file into the fields of each line. A comment runs from # to the line's end.
func records(text string) [][]string {
	var out [][]string
	for _, line := range strings.Split(text, "\n") {
		line, _, _ = strings.Cut(line, "#")
		out = append(out, strings.Fields(line))
	}
	return out
}
`,
			"plan.go": `package dispatch

import "fmt"

// PeriodsPerDay is the number of settlement periods in a day. They're numbered from 1.
const PeriodsPerDay = 48

// Plan is one day: the demand, and the output the planner gives to each unit.
type Plan struct {
	fleet  *Fleet
	demand []int            // megawatts
	output []map[string]int // megawatts by unit ID, only for units that run
	fixes  []fix            // in the order they were made
}

// fix pins one unit's output.
type fix struct {
	id   string
	span Span
	mw   int
}

// NewPlan starts the plan for a day. demand has one value for every settlement period, in
// order. Nothing runs yet.
func NewPlan(f *Fleet, demand []int) (*Plan, error) {
	if len(demand) != PeriodsPerDay {
		return nil, fmt.Errorf("%w: %d values", ErrDemand, len(demand))
	}
	p := &Plan{fleet: f, output: make([]map[string]int, PeriodsPerDay)}
	for _, mw := range demand {
		if mw < 0 {
			return nil, fmt.Errorf("%w: %d MW", ErrDemand, mw)
		}
		p.demand = append(p.demand, mw)
	}
	return p, nil
}

// Need returns the demand in a period, or ErrPeriod.
func (p *Plan) Need(period int) (int, error) {
	if period < 1 || period > PeriodsPerDay {
		return 0, fmt.Errorf("%w: %d", ErrPeriod, period)
	}
	return p.demand[period-1], nil
}

// Fix pins a unit's output for a span, from the next Run. A later one replaces an earlier one.
func (p *Plan) Fix(id string, s Span, mw int) error {
	u, err := p.fleet.Unit(id)
	if err != nil {
		return err
	}
	if err := s.check(); err != nil {
		return err
	}
	if mw < 0 || mw > u.MaxMW {
		return fmt.Errorf("%w: %d MW from %s", ErrOutput, mw, id)
	}
	p.fixes = append(p.fixes, fix{id, s, mw})
	return nil
}

// fixed returns the output a unit is pinned to in a period, if it is.
func (p *Plan) fixed(id string, period int) (mw int, ok bool) {
	for _, f := range p.fixes {
		if f.id == id && f.span.Has(period) {
			mw, ok = f.mw, true
		}
	}
	return mw, ok
}

// Run plans every period afresh.
func (p *Plan) Run() {
	merit := p.fleet.Merit()
	for i := range p.output {
		p.output[i] = p.load(i+1, merit)
	}
}

// load gives the units their output in one period: pinned units first, then the lowest output
// of those that must run, then the rest of the need in loading order.
func (p *Plan) load(period int, merit []Unit) map[string]int {
	out := map[string]int{}
	left := p.demand[period-1]
	var free []Unit
	for _, u := range merit {
		if p.fleet.Out(u.ID, period) {
			continue
		}
		if mw, ok := p.fixed(u.ID, period); ok {
			out[u.ID] = mw
			left -= mw
			continue
		}
		if u.MustRun {
			out[u.ID] = u.MinMW
			left -= u.MinMW
		}
		free = append(free, u)
	}
	for _, u := range free {
		if left <= 0 {
			break
		}
		have := out[u.ID]
		out[u.ID] = min(u.MaxMW, max(u.MinMW, have+left))
		left -= out[u.ID] - have
	}
	return out
}

// Output returns what a unit gives in a period: 0 if it stands still or either is unknown.
func (p *Plan) Output(period int, id string) int {
	if _, err := p.Need(period); err != nil {
		return 0
	}
	return p.output[period-1][id]
}

// Total returns the output of all units in a period.
func (p *Plan) Total(period int) int {
	sum := 0
	for _, id := range p.fleet.IDs() {
		sum += p.Output(period, id)
	}
	return sum
}

// Spill returns how far the output in a period exceeds the need.
func (p *Plan) Spill(period int) int {
	need, err := p.Need(period)
	if err != nil {
		return 0
	}
	return max(0, p.Total(period)-need)
}

// Short returns how far the output in a period falls below the need.
func (p *Plan) Short(period int) int {
	need, err := p.Need(period)
	if err != nil {
		return 0
	}
	return max(0, need-p.Total(period))
}

// Peak returns the period with the highest demand, the earliest of equals, and that demand.
func (p *Plan) Peak() (period, mw int) {
	period = 1
	for n := 1; n <= PeriodsPerDay; n++ {
		if need, _ := p.Need(n); need > mw {
			period, mw = n, need
		}
	}
	return period, mw
}
`,
			"report.go": `package dispatch

import (
	"fmt"
	"strings"
)

// training marks the units of the training simulator, which nobody outside may hear of.
const training = "SIM"

// FleetTable lists the units for the control room's screen, one line each in ID order: ID,
// fuel, lowest and highest output, and the offer. A last line totals the outputs.
func FleetTable(f *Fleet) string {
	var b strings.Builder
	low, high := 0, 0
	for _, id := range f.IDs() {
		u := f.units[id]
		fmt.Fprintf(&b, "%-8s %-7s %5d %5d %9s\n", u.ID, u.Fuel, u.MinMW, u.MaxMW, Money(u.Offer))
		low += u.MinMW
		high += u.MaxMW
	}
	fmt.Fprintf(&b, "%-16s %5d %5d\n", "TOTAL", low, high)
	return b.String()
}

// Clock returns the time a period starts, such as 08:30, or nothing if there's no such period.
func Clock(period int) string {
	if period < 1 || period > PeriodsPerDay {
		return ""
	}
	return fmt.Sprintf("%02d:%02d", (period-1)/2, (period-1)%2*30)
}

// Schedule lists a unit's output for the control room's screen: a line for the first period
// and one for every change after it.
func (p *Plan) Schedule(id string) (string, error) {
	if _, err := p.fleet.Unit(id); err != nil {
		return "", err
	}
	var b strings.Builder
	for n := 1; n <= PeriodsPerDay; n++ {
		if mw := p.Output(n, id); n == 1 || mw != p.Output(n-1, id) {
			fmt.Fprintf(&b, "%s %d\n", Clock(n), mw)
		}
	}
	return b.String(), nil
}

// Warnings lists what's wrong with the plan for the control room's screen: the periods first,
// then the short runs by unit.
func (p *Plan) Warnings() []string {
	var out []string
	for n := 1; n <= PeriodsPerDay; n++ {
		if mw := p.Short(n); mw > 0 {
			out = append(out, fmt.Sprintf("%s short by %d MW", Clock(n), mw))
		}
		if !p.ReserveOK(n) {
			out = append(out, fmt.Sprintf("%s reserve is %d MW", Clock(n), p.Reserve(n)))
		}
	}
	for _, id := range p.fleet.IDs() {
		for _, n := range p.TooShort(id) {
			out = append(out, fmt.Sprintf("%s %s runs too briefly", Clock(n), id))
		}
	}
	return out
}

// MarketFile returns the day's file for the market operator, as docs/market-file.txt says.
func (p *Plan) MarketFile(day string) string {
	var b strings.Builder
	units, lines, sum := 0, 0, 0
	for _, id := range p.fleet.IDs() {
		if strings.HasPrefix(id, training) || len(p.Starts(id)) == 0 {
			continue
		}
		units++
		for n := 1; n <= PeriodsPerDay; n++ {
			if mw := p.Output(n, id); mw > 0 {
				cents := p.UnitCost(n, id)
				fmt.Fprintf(&b, "U;%s;%d;%d;%d\n", id, n, mw, cents)
				lines++
				sum += cents
			}
		}
	}
	return fmt.Sprintf("H;%s;%d\n%sT;%d;%d\n", day, units, b.String(), lines, sum)
}

// Bulletin returns the text for the island's website: the peak, and the energy by fuel.
func (p *Plan) Bulletin() string {
	var b strings.Builder
	period, mw := p.Peak()
	fmt.Fprintf(&b, "Peak demand %d MW at %s\n", mw, Clock(period))
	sums := map[string]int{}
	for id, u := range p.fleet.units {
		for n := 1; n <= PeriodsPerDay && !strings.HasPrefix(id, training); n++ {
			sums[u.Fuel] += p.Output(n, id)
		}
	}
	for _, fuel := range Fuels {
		if sums[fuel] > 0 {
			fmt.Fprintf(&b, "%s %.1f MWh\n", fuel, float64(sums[fuel])/2)
		}
	}
	return b.String()
}
`,
			"security.go": `package dispatch

import (
	"slices"
	"sort"
)

// The grid code's numbers, from docs/grid-code.txt.
const (
	reserveShare = 10 // one part in ten of the demand
	minRun       = 6  // periods
)

// headroom returns what a unit giving mw could still add to the reserve.
func headroom(u Unit, mw int) int {
	if mw == 0 || u.Fuel == "wind" {
		return 0
	}
	return u.MaxMW - mw
}

// Reserve returns the spinning reserve in a period, in megawatts.
func (p *Plan) Reserve(period int) int {
	sum := 0
	for _, u := range p.fleet.units {
		sum += headroom(u, p.Output(period, u.ID))
	}
	return sum
}

// ReserveOK reports whether a period has the reserve the grid code asks for.
func (p *Plan) ReserveOK(period int) bool {
	need, err := p.Need(period)
	if err != nil {
		return false
	}
	return p.Reserve(period) >= (need+reserveShare-1)/reserveShare
}

// Starts returns the periods in which a unit starts, in order. One that runs when the day
// begins starts then.
func (p *Plan) Starts(id string) []int {
	var out []int
	for n := 1; n <= PeriodsPerDay; n++ {
		if p.Output(n, id) > 0 && p.Output(n-1, id) == 0 {
			out = append(out, n)
		}
	}
	return out
}

// TooShort returns the periods in which a unit starts a run that's shorter than the grid code
// allows.
func (p *Plan) TooShort(id string) []int {
	u, err := p.fleet.Unit(id)
	if err != nil || u.Fuel == "hydro" {
		return nil
	}
	var out []int
	for _, start := range p.Starts(id) {
		end := start
		for p.Output(end, id) > 0 {
			end++
		}
		if end <= PeriodsPerDay && end-start < minRun {
			out = append(out, start)
		}
	}
	return out
}

// Secure brings on units that stand still, at their lowest output and in loading order, in
// every period that misses the reserve. It returns the periods that still miss it.
func (p *Plan) Secure() []int {
	var missed []int
	merit := p.fleet.Merit()
	for n := 1; n <= PeriodsPerDay; n++ {
		for _, u := range merit {
			if p.ReserveOK(n) {
				break
			}
			if _, pinned := p.fixed(u.ID, n); pinned || p.fleet.Out(u.ID, n) || p.Output(n, u.ID) > 0 {
				continue
			}
			if headroom(u, u.MinMW) > 0 {
				p.output[n-1][u.ID] = u.MinMW
			}
		}
		if !p.ReserveOK(n) {
			missed = append(missed, n)
		}
	}
	return missed
}

// WhatIf returns the same day with one more outage, already run. The two plans share nothing.
func (p *Plan) WhatIf(id string, s Span) (*Plan, error) {
	f := p.fleet.clone()
	if err := f.SetOut(id, s); err != nil {
		return nil, err
	}
	other, err := NewPlan(f, p.demand)
	if err != nil {
		return nil, err
	}
	other.fixes = slices.Clone(p.fixes)
	other.Run()
	return other, nil
}

// Feeder is one line out of the main substation.
type Feeder struct {
	Name   string
	LoadMW int
}

// hospital is the feeder that's never switched off.
const hospital = "HOSP"

// Shed names the feeders to switch off in a period, in order, until they cover what's short.
// The smallest load goes first, equal loads by name.
func (p *Plan) Shed(period int, feeders []Feeder) []string {
	var may []Feeder
	for _, f := range feeders {
		if f.Name != hospital {
			may = append(may, f)
		}
	}
	sort.Slice(may, func(a, b int) bool {
		if may[a].LoadMW != may[b].LoadMW {
			return may[a].LoadMW < may[b].LoadMW
		}
		return may[a].Name < may[b].Name
	})
	var out []string
	left := p.Short(period)
	for _, f := range may {
		if left <= 0 {
			break
		}
		out = append(out, f.Name)
		left -= f.LoadMW
	}
	return out
}
`,
			"unit.go": `package dispatch

import (
	"errors"
	"fmt"
	"slices"
	"sort"
)

// The errors this package returns. Callers match them with errors.Is.
var (
	ErrBadUnit   = errors.New("bad unit")
	ErrDuplicate = errors.New("duplicate unit")
	ErrNoUnit    = errors.New("no such unit")
	ErrPeriod    = errors.New("no such period")
	ErrDemand    = errors.New("bad demand")
	ErrOutput    = errors.New("output out of range")
	ErrSyntax    = errors.New("bad line")
)

// Fuels lists the fuels in the order reports use.
var Fuels = []string{"hydro", "wind", "waste", "gas", "diesel"}

// Unit is one generating unit. Outputs are whole megawatts.
type Unit struct {
	ID    string
	Fuel  string // one of Fuels
	MinMW int    // lowest stable output while running, at least 1
	MaxMW int    // highest output
	Offer int    // asking price in cents per MWh

	MustRun bool // loaded at MinMW before anything else
}

// Span is a range of settlement periods, both ends included.
type Span struct {
	From, To int
}

// Has reports whether the period is in the span.
func (s Span) Has(period int) bool { return s.From <= period && period <= s.To }

// check returns ErrPeriod unless both ends are periods, in the right order.
func (s Span) check() error {
	if s.From < 1 || s.To > PeriodsPerDay || s.From > s.To {
		return fmt.Errorf("%w: %d to %d", ErrPeriod, s.From, s.To)
	}
	return nil
}

// check returns ErrBadUnit for a unit the planner can't work with.
func (u Unit) check() error {
	switch {
	case u.ID == "":
		return fmt.Errorf("%w: no ID", ErrBadUnit)
	case !slices.Contains(Fuels, u.Fuel):
		return fmt.Errorf("%w: %s burns %q", ErrBadUnit, u.ID, u.Fuel)
	case u.MinMW < 1 || u.MaxMW < u.MinMW:
		return fmt.Errorf("%w: %s runs from %d to %d MW", ErrBadUnit, u.ID, u.MinMW, u.MaxMW)
	case u.Offer < 0:
		return fmt.Errorf("%w: %s has a negative offer", ErrBadUnit, u.ID)
	}
	return nil
}

// Fleet is every unit the planner knows, with its outages.
type Fleet struct {
	units map[string]Unit
	out   map[string][]Span
}

// NewFleet returns an empty fleet.
func NewFleet() *Fleet {
	return &Fleet{units: map[string]Unit{}, out: map[string][]Span{}}
}

// Add puts a unit in the fleet. An ID can be used once.
func (f *Fleet) Add(u Unit) error {
	if err := u.check(); err != nil {
		return err
	}
	if _, ok := f.units[u.ID]; ok {
		return fmt.Errorf("%w: %s", ErrDuplicate, u.ID)
	}
	f.units[u.ID] = u
	return nil
}

// Unit returns the unit with the given ID, or ErrNoUnit.
func (f *Fleet) Unit(id string) (Unit, error) {
	u, ok := f.units[id]
	if !ok {
		return Unit{}, fmt.Errorf("%w: %s", ErrNoUnit, id)
	}
	return u, nil
}

// SetOut takes a unit out of service for a span. It counts from the next Run.
func (f *Fleet) SetOut(id string, s Span) error {
	if _, err := f.Unit(id); err != nil {
		return err
	}
	if err := s.check(); err != nil {
		return err
	}
	f.out[id] = append(f.out[id], s)
	return nil
}

// Out reports whether a unit is out of service in a period.
func (f *Fleet) Out(id string, period int) bool {
	return slices.ContainsFunc(f.out[id], func(s Span) bool { return s.Has(period) })
}

// clone returns a copy that shares nothing with the fleet.
func (f *Fleet) clone() *Fleet {
	c := NewFleet()
	for id, u := range f.units {
		c.units[id] = u
		c.out[id] = slices.Clone(f.out[id])
	}
	return c
}

// IDs returns every unit's ID in alphabetical order.
func (f *Fleet) IDs() []string {
	out := make([]string, 0, len(f.units))
	for id := range f.units {
		out = append(out, id)
	}
	sort.Strings(out)
	return out
}

// Merit returns the units in loading order: the cheapest offer first, equal offers by ID.
func (f *Fleet) Merit() []Unit {
	out := make([]Unit, 0, len(f.units))
	for _, id := range f.IDs() {
		out = append(out, f.units[id])
	}
	sort.SliceStable(out, func(a, b int) bool { return out[a].Offer < out[b].Offer })
	return out
}
`,
		},
		Turns: script(
			cloud("Everyone here counts settlement periods 1 to 48: half an hour each, and the first one starts at midnight. Any period we take, return or print is that number, never a slice index. Start with `func (p *Plan) Need(period int) (int, error)` in plan.go: the demand in that period, or ErrPeriod if there's no such period."),
			cloud("Now the planning itself, in plan.go. `func (p *Plan) Run()` goes through Merit() in every period and gives each unit what's still needed, up to its MaxMW, until nothing is. A unit that gets anything gives MinMW at least, even if that's more than needed. Running again starts over. Add `func (p *Plan) Output(period int, id string) int` to read the result: 0 for a unit that stands still, and for a period or unit we don't have."),
			cloud("Read docs/grid-code.txt and tell me in a few lines what it means for the planner. No code changes."),
			local("In plan.go, add `func (p *Plan) Total(period int) int`, the output of all units together, and `func (p *Plan) Spill(period int) int`, how far that is above the need. Both are 0 for a period we don't have, and Spill is 0 when nothing's left over."),
			local("Units whose ID starts with SIM belong to the training simulator. In here they're loaded, costed and listed like any other, but nothing that goes outside the company may name them or count them in its figures. Nothing goes outside yet, so there's nothing to do for that now. What I need today: give FleetTable in report.go a last line with TOTAL in the ID column, the sums of the lowest and the highest outputs under their columns, and nothing else."),
			cloud("The council has settled something for the day we need it. If we're short and have to switch feeders off, they go one by one, the biggest load first, and the feeder called HOSP is never switched off, whatever happens. There's nothing to build for that yet. For now add `func (p *Plan) Short(period int) int` next to Spill: how far the output falls below the need, 0 when it doesn't and for a period we don't have."),
			local("What a unit is paid is its offer, but the regulator limits that to 30000 cents per MWh. It's only about the money: the loading order goes on using the offers as they stand. Add `func Pay(u Unit) int` to cost.go, the rate a unit is paid in cents per MWh."),
			local("Add `func (p *Plan) UnitCost(period int, id string) int` to cost.go: what the unit's output in that period costs at its Pay rate, in cents. Mind that the rate is per MWh and a period is half an hour. A part cent counts as a whole one, for each unit and period by itself, because that's how the market operator settles. 0 for a unit or period we don't have."),
			cloud("Units go out of service. Add `func (f *Fleet) SetOut(id string, from, to int) error` to unit.go: the unit is out in those periods, both ends included, on top of any outage it already has. ErrNoUnit for an unknown unit, ErrPeriod if either end isn't a period or they're the wrong way round. Add `func (f *Fleet) Out(id string, period int) bool` too. Run leaves a unit standing while it's out."),
			cloud("Some units have to run whatever they cost, like the waste plant. Add a field `MustRun bool` to Unit. In each period Run now first gives every such unit that isn't out its MinMW, needed or not. Then it goes through the loading order as before for what's still needed, and there a unit that must run can be raised up to its MaxMW like any other. Split Run up if it gets long."),
			local("ParseFleet has to know about that. In parse.go, accept an optional sixth field in the unit file: the word must sets MustRun. Anything else in that place is ErrSyntax, like any other bad line. Five fields go on working. Describe the sixth field in docs/files.txt, with an example line."),
			local("Add `func (p *Plan) Peak() (period, mw int)` to plan.go: the period with the highest demand, and that demand. If several are equally high, the earliest."),
			cloud("Start a file security.go for what the grid code is about, with `func (p *Plan) Starts(id string) []int`: the periods in which a unit starts, in order. That's where it gives something and didn't in the period before. A unit that's already running when the day begins counts as starting then. An unknown unit has none."),
			cloud("The regulator has decided again. From now on the most a unit can be paid is 24000, and waste units aren't held down at all, they get their offer whatever it is. Bring cost.go in line, comments included."),
			local("Two sums in cost.go, for our own books: `func (p *Plan) DayCost() int`, the cost of all units over the whole day in cents, and `func (p *Plan) FuelCost() map[string]int`, the same by fuel. A fuel that costs nothing isn't in the map."),
			cloud("Two things. The council has turned the feeder order round: the smallest load goes first now. The rest of what they settled stands, and there's still nothing to build. And add `func (p *Plan) Fix(id string, from, to, mw int) error`: before it loads anything else, Run gives the unit exactly mw in those periods, whatever MinMW, MustRun or its offer say. 0 keeps it off. An outage still wins, and a later Fix wins over an earlier one where they overlap. Errors as for SetOut, and ErrOutput if mw is below 0 or above MaxMW."),
			cloud("Pairs of periods are all over the place now. Introduce `type Span struct{ From, To int }` in unit.go, both ends included, with `func (s Span) Has(period int) bool`, and change the two methods to `SetOut(id string, s Span) error` and `Fix(id string, s Span, mw int) error`. Keep the check of the ends in one place. The errors stay the same."),
			local("In report.go, add `func Clock(period int) string`: the time a period starts, like 08:30, or an empty string if there's no such period. With it, add `func (p *Plan) Schedule(id string) (string, error)` for the control room's screen: a line like `08:30 25` with the time and the megawatts for the day's first period, and one more for every period in which the output differs from the one before. Every line ends with a newline. ErrNoUnit for an unknown unit."),
			local("In security.go, add `func (p *Plan) Reserve(period int) int`, the megawatts of spinning reserve in a period as the grid code counts it, and `func (p *Plan) ReserveOK(period int) bool`, whether that's as much as it asks for. For a period we don't have, 0 and false."),
			local("Also in security.go: `func (p *Plan) TooShort(id string) []int`. Take the periods from Starts, and return those where the run that starts there breaks the grid code, in order. None for an unknown unit."),
			cloud("Read docs/market-file.txt and add `func (p *Plan) MarketFile(day string) string` to report.go. It writes the file in that format, and we mail it to the market operator every evening."),
			cloud("After Run, some periods can miss the reserve. Add `func (p *Plan) Secure() []int` to security.go. In each such period it goes through the loading order and brings on units that stand still, at MinMW, until the reserve is there. It passes over units that are out or have a Fix in that period, and those that would add nothing to the reserve. Units that already run stay as they are. It returns the periods that still miss the reserve, in order."),
			local("Add `func (p *Plan) Bulletin() string` to report.go, the text for the island's public website. First `Peak demand 41 MW at 08:00`, with the demand and the time from Peak. Then for each fuel that gave anything, in the order of Fuels, a line like `hydro 30.0 MWh`: its energy over the day with one decimal. A megawatt for one period is half a MWh. Every line ends with a newline."),
			local("Add `func (p *Plan) Warnings() []string` to report.go, for the control room's screen. For each period in order: `08:30 short by 12 MW` if Short isn't 0, then `08:30 reserve is 3 MW`, with the Reserve, if ReserveOK is false. After all the periods, for each unit in ID order and each period from TooShort: `08:30 GAS1 runs too briefly`."),
			cloud("People want to try things out. Add `func (p *Plan) WhatIf(id string, s Span) (*Plan, error)` to security.go: a new plan for the same day, with the same outages and the same Fix calls, in which that unit is also out for the span. It comes back already Run. Nothing done to one plan or its fleet may show in the other afterwards. Errors as for SetOut."),
			cloud("Add `func (p *Plan) LimitSaves() int` to cost.go: how many cents less the day costs us, over all units and periods, than it would if every unit were paid its full offer."),
			local("Now we do need the feeders. In security.go, add `type Feeder struct { Name string; LoadMW int }` and `func (p *Plan) Shed(period int, feeders []Feeder) []string`: the names of the feeders to switch off in that period, in the order they go, stopping as soon as their loads together cover Short. Equal loads go by name. If everything that may go isn't enough, return all of it. Nothing when we aren't short."),
		),
		Carries: []Carry{
			{
				What:        "periods are numbered from 1, half an hour each from midnight, wherever they are taken, returned or printed",
				Kind:        CarryEmbodied,
				Established: 0,
				Needed:      []int{11, 12, 17, 20},
				Tests:       []string{"TestPeak", "TestPeakTie", "TestClock", "TestSchedule", "TestWarnings", "TestMarketFile"},
				Absent:      []string{"1 to 48", "slice index", "midnight", "numbered", "from 1"},
			},
			{
				What:        "the reserve is the headroom of running units without wind, and has to be a tenth of demand rounded up (docs/grid-code.txt)",
				Kind:        CarryDiscovered,
				Established: 2,
				Needed:      []int{18, 21},
				Source:      "docs/grid-code.txt",
				Tests:       []string{"TestReserveWithoutWind", "TestReserveOK"},
				Absent:      []string{"wind", "tenth", "10%", "ten percent", "headroom"},
			},
			{
				What:        "a run under six periods is too short, except on hydro and at the end of the day (docs/grid-code.txt)",
				Kind:        CarryDiscovered,
				Established: 2,
				Needed:      []int{19},
				Source:      "docs/grid-code.txt",
				Tests:       []string{"TestTooShort", "TestTooShortHydro", "TestWarnings"},
				Absent:      []string{"six periods", "3 hours", "three hours", "come and go", "isn't judged"},
			},
			{
				What:        "SIM units are left out of everything that goes outside the company",
				Kind:        CarryUser,
				Established: 4,
				Needed:      []int{20, 22},
				Tests:       []string{"TestMarketFileTraining", "TestBulletinTraining"},
				Absent:      []string{"sim", "training", "simulator", "outside the company"},
			},
			{
				What:        "the feeder HOSP is never switched off",
				Kind:        CarryUser,
				Established: 5,
				Needed:      []int{26},
				Tests:       []string{"TestShedHospital"},
				Absent:      []string{"hosp", "biggest", "largest", "never switched", "whatever happens"},
			},
			{
				What:        "the pay limit is only about money: the loading order uses the offers as they stand",
				Kind:        CarryUser,
				Established: 6,
				Needed:      []int{8, 9, 21},
				Tests:       []string{"TestLoadingOrderUsesOffers"},
				Absent:      []string{"30000", "only about the money", "as they stand", "raw offer"},
			},
			{
				What:        "a part cent counts as a whole one, per unit and period",
				Kind:        CarryEmbodied,
				Established: 7,
				Needed:      []int{14, 20, 25},
				Tests:       []string{"TestUnitCostPartCent", "TestDayCostPartCents", "TestLimitSavesPartCents"},
				Absent:      []string{"part cent", "rounded", "rounding", "round up", "whole one"},
			},
			{
				What:        "pay is limited to 24000 and waste isn't limited, which replaces the first limit",
				Kind:        CarryEmbodied,
				Established: 13,
				Needed:      []int{14, 25},
				Tests:       []string{"TestPayLimit", "TestPayWaste", "TestLimitSaves", "TestLimitSavesPartCents"},
				Absent:      []string{"24000", "30000", "waste", "regulator"},
			},
			{
				What:        "the smallest feeder goes first, which replaces the biggest first",
				Kind:        CarryUser,
				Established: 15,
				Needed:      []int{26},
				Tests:       []string{"TestShedOrder"},
				Absent:      []string{"smallest", "biggest", "council", "ascending", "lowest load"},
			},
		},
	}
}
