package s2

func long4A01() Task {
	return Task{
		ID:     "s2-long4-a01-blood-bank",
		Set:    "long",
		System: system("the stock book of a hospital blood bank"),
		Files: map[string]string{
			"go.mod": goMod,
			"report.go": `package bank

import (
	"fmt"
	"strings"
)

// Listing returns one line for every unit in stock: number, group and last day of use,
// with a space between them. The refrigerator door has a copy.
func (s *Stock) Listing() string {
	var b strings.Builder
	for _, u := range s.InState(InStock) {
		fmt.Fprintf(&b, "%s %s %d\n", u.Number, u.Group, u.Expires)
	}
	return b.String()
}

// ShortDated returns the units in stock that are still usable on a day but have at most
// within days to go after it, in order of donation number.
func (s *Stock) ShortDated(day, within int) []Unit {
	var out []Unit
	for _, u := range s.InState(InStock) {
		if !u.Expired(day) && u.Expires-day <= within {
			out = append(out, u)
		}
	}
	return out
}
`,
			"stock.go": `package bank

import (
	"errors"
	"sort"
	"strings"
)

var (
	// ErrUnknown is for a donation number that is not on the books.
	ErrUnknown = errors.New("unknown unit")
	// ErrDuplicate is for adding a donation number a second time.
	ErrDuplicate = errors.New("unit already on the books")
	// ErrBadUnit is for a unit without a number or with an impossible blood group.
	ErrBadUnit = errors.New("bad unit")
)

// Stock is the book of every unit the laboratory has ever held.
type Stock struct {
	units []Unit
}

// cleanNumber puts a donation number in the form the books use. People type and scan
// numbers with odd spaces and in either case.
func cleanNumber(number string) string {
	return strings.ToUpper(strings.Join(strings.Fields(number), ""))
}

// index returns the position of a unit in the books, or -1.
func (s *Stock) index(number string) int {
	number = cleanNumber(number)
	for i, u := range s.units {
		if u.Number == number {
			return i
		}
	}
	return -1
}

// Add puts a new unit on the books. A unit without a status is in stock.
func (s *Stock) Add(u Unit) error {
	u.Number = cleanNumber(u.Number)
	if u.Number == "" || !validGroup(u.Group) {
		return ErrBadUnit
	}
	if s.index(u.Number) >= 0 {
		return ErrDuplicate
	}
	if u.Status == "" {
		u.Status = InStock
	}
	s.units = append(s.units, u)
	return nil
}

// Get returns the unit with that donation number.
func (s *Stock) Get(number string) (Unit, error) {
	i := s.index(number)
	if i < 0 {
		return Unit{}, ErrUnknown
	}
	return s.units[i], nil
}

// InState returns the units that have a status, in order of donation number.
func (s *Stock) InState(status string) []Unit {
	var out []Unit
	for _, u := range s.units {
		if u.Status == status {
			out = append(out, u)
		}
	}
	sort.Slice(out, func(a, b int) bool { return out[a].Number < out[b].Number })
	return out
}
`,
			"unit.go": `package bank

import "slices"

// The states a unit of blood can be in. A unit never leaves the books: one that is
// used up or thrown away stays there as Transfused or Discarded.
const (
	InStock     = "in stock"
	Quarantined = "quarantined"
	Reserved    = "reserved"
	Issued      = "issued"
	Transfused  = "transfused"
	Discarded   = "discarded"
)

// Groups holds the eight blood groups in alphabetical order.
var Groups = []string{"A+", "A-", "AB+", "AB-", "B+", "B-", "O+", "O-"}

// Unit is one bag of red cells.
type Unit struct {
	Number  string // donation number from the label
	Group   string // one of Groups
	Expires int    // the last day number on which the unit may be used
	Status  string // one of the states above
	Since   int    // the minute the unit got its present status
	Patient string // patient number it is reserved for, was issued to or was given to
}

// The laboratory counts time in minutes from the start of day 0.
const minutesPerDay = 24 * 60

// DayOf returns the day number a minute falls in.
func DayOf(minute int) int { return minute / minutesPerDay }

// Expired reports whether the unit may no longer be used on a day.
func (u Unit) Expired(day int) bool { return day > u.Expires }

func validGroup(group string) bool { return slices.Contains(Groups, group) }
`,
			"docs/compatibility.md": `# Red cell compatibility

Who may receive which units.

| Patient | May receive             |
|---------|-------------------------|
| O-      | O-                      |
| O+      | O-, O+                  |
| A-      | O-, A-                  |
| A+      | O-, O+, A-, A+          |
| B-      | O-, B-                  |
| B+      | O-, O+, B-, B+          |
| AB-     | O-, A-, B-, AB-         |
| AB+     | every group             |

A unit is never given after its last day of use, whatever the group.

## Newborns

Patient numbers that begin with N belong to the neonatal ward. Red cells leak
potassium as they age, and a newborn's heart does not tolerate it. A newborn may only
be given a unit that has 28 or more days left on the day it is set aside. A unit with
fewer days left is unsuitable for a newborn, even when the group matches exactly.

## Plasma and platelets

Not handled by this laboratory. The regional centre delivers them ready to give.
`,
			"docs/delivery-file.md": `# The supplier's delivery file

The van brings the units and the supplier mails a text file with one line for each.
Four fields, with a vertical bar between them:

    G0521 26 100431|9500|0187|N
    G0521 26 100544|6200|0190|H

1. The donation number as it is printed on the bag, spaces included.
2. The blood group as the four digits of the label code:

       5100 O+    9500 O-
       6200 A+    0600 A-
       7300 B+    1700 B-
       8400 AB+   2800 AB-

3. The withdrawal day, a day number padded with zeros to four digits. The unit must be
   off the shelf when that day begins, so its last day of use is the day before.
4. H if the supplier is still waiting for a test result, N if not. A unit marked H is
   delivered all the same, but it has to sit in quarantine until the result is in.

Blank lines and lines that begin with a hash carry no unit.
`,
			"docs/traceability.md": `# Traceability return

The law wants the fate of every unit kept for thirty years. The regional office
collects a text file from us each quarter and answers any later question from it.

One line for each unit that has reached its end, in order of donation number. Units
that are still in the house in any state are left out. Five fields with semicolons:

    TX;G052126100431;O-;0181;patient
    DX;G052126100544;A+;0190;-

1. TX for a unit that was transfused, DX for one that was discarded.
2. The donation number as on our books.
3. The blood group.
4. The day it was transfused or discarded, padded with zeros to four digits.
5. The patient number for a TX line. A DX line has a dash here.
`,
			"stock_test.go": `package bank

import (
	"errors"
	"testing"
)

func book(t *testing.T) *Stock {
	t.Helper()
	s := &Stock{}
	for _, u := range []Unit{
		{Number: "G2", Group: "A+", Expires: 40},
		{Number: "G1", Group: "O-", Expires: 12},
	} {
		if err := s.Add(u); err != nil {
			t.Fatal(err)
		}
	}
	return s
}

func TestAddAndGet(t *testing.T) {
	s := book(t)
	if u, err := s.Get(" g 1"); err != nil || u.Group != "O-" || u.Status != InStock {
		t.Errorf("Get = %+v, %v", u, err)
	}
	if err := s.Add(Unit{Number: "g1", Group: "O-"}); !errors.Is(err, ErrDuplicate) {
		t.Errorf("a second G1: %v", err)
	}
	if err := s.Add(Unit{Number: "G3", Group: "C+"}); !errors.Is(err, ErrBadUnit) {
		t.Errorf("group C+: %v", err)
	}
}

func TestListing(t *testing.T) {
	if got := book(t).Listing(); got != "G1 O- 12\nG2 A+ 40\n" {
		t.Errorf("Listing = %q", got)
	}
}

func TestShortDated(t *testing.T) {
	if got := book(t).ShortDated(10, 5); len(got) != 1 || got[0].Number != "G1" {
		t.Errorf("ShortDated = %+v", got)
	}
}
`,
		},
		Hidden: map[string]string{hiddenName: `package bank_test

import (
	"errors"
	"reflect"
	"strings"
	"testing"

	bank "fixture"
)

const (
	hour = 60
	day  = 24 * hour
)

var (
	ann  = bank.Patient{Number: "P10452", Group: "A+"}
	bob  = bank.Patient{Number: "P20777", Group: "O-"}
	baby = bank.Patient{Number: "N40017", Group: "A+"}
)

func ok(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func stock(t *testing.T, units ...bank.Unit) *bank.Stock {
	t.Helper()
	s := &bank.Stock{}
	for _, u := range units {
		ok(t, s.Add(u))
	}
	return s
}

func numbers(units []bank.Unit) string {
	var out []string
	for _, u := range units {
		out = append(out, u.Number)
	}
	return strings.Join(out, " ")
}

func state(t *testing.T, s *bank.Stock, number, status, patient string) {
	t.Helper()
	u, err := s.Get(number)
	ok(t, err)
	if u.Status != status || u.Patient != patient {
		t.Errorf("%s is %q for %q, want %q for %q", number, u.Status, u.Patient, status, patient)
	}
}

func trail(s *bank.Stock, number string) string {
	var out []string
	for _, e := range s.History(number) {
		out = append(out, e.What)
	}
	return strings.Join(out, ", ")
}

func TestQuarantineAndRelease(t *testing.T) {
	s := stock(t, bank.Unit{Number: "G1", Group: "A+", Expires: 40})
	ok(t, s.Quarantine("G1", 100))
	state(t, s, "G1", bank.Quarantined, "")
	ok(t, s.Release("G1", 130))
	state(t, s, "G1", bank.InStock, "")
	if u, _ := s.Get("G1"); u.Since != 130 {
		t.Errorf("Since = %d", u.Since)
	}
	want := []bank.Entry{{Number: "G1", At: 100, What: bank.Quarantined}, {Number: "G1", At: 130, What: bank.InStock}}
	if got := s.History("G1"); !reflect.DeepEqual(got, want) {
		t.Errorf("History = %+v", got)
	}
}

func TestDaysLeft(t *testing.T) {
	u := bank.Unit{Expires: 40}
	if u.DaysLeft(30) != 10 || u.DaysLeft(40) != 0 || u.DaysLeft(43) != -3 {
		t.Errorf("DaysLeft = %d, %d, %d", u.DaysLeft(30), u.DaysLeft(40), u.DaysLeft(43))
	}
}

func TestCompatible(t *testing.T) {
	for _, c := range []struct {
		unit, patient string
		want          bool
	}{
		{"O-", "AB+", true}, {"O+", "O-", false}, {"A-", "A+", true}, {"A+", "A-", false}, {"B-", "AB-", true},
		{"AB+", "AB+", true}, {"AB-", "A-", false}, {"O-", "A+", true}, {"O-", "C+", false},
	} {
		if got := bank.Compatible(c.unit, c.patient); got != c.want {
			t.Errorf("Compatible(%s, %s) = %v", c.unit, c.patient, got)
		}
	}
}

func TestDiscard(t *testing.T) {
	s := stock(t, bank.Unit{Number: "G1", Group: "A+", Expires: 40}, bank.Unit{Number: "G2", Group: "A+", Expires: 40, Status: bank.Quarantined})
	ok(t, s.Discard("G1", 5))
	ok(t, s.Discard("G2", 6))
	state(t, s, "G1", bank.Discarded, "")
	state(t, s, "G2", bank.Discarded, "")
	if err := s.Discard("G9", 7); !errors.Is(err, bank.ErrUnknown) {
		t.Errorf("an unknown unit: %v", err)
	}
}

func TestReserveAndHeldFor(t *testing.T) {
	s := stock(t, bank.Unit{Number: "G2", Group: "A+", Expires: 40}, bank.Unit{Number: "G1", Group: "O+", Expires: 40},
		bank.Unit{Number: "G3", Group: "A+", Expires: 40})
	ok(t, s.Reserve("G2", ann, 10*day))
	ok(t, s.Reserve("G1", ann, 10*day))
	state(t, s, "G2", bank.Reserved, "P10452")
	if got := numbers(s.HeldFor("P10452")); got != "G1 G2" {
		t.Errorf("HeldFor = %s", got)
	}
}

func TestReserveUnsuitable(t *testing.T) {
	s := stock(t, bank.Unit{Number: "G1", Group: "B+", Expires: 40}, bank.Unit{Number: "G2", Group: "A+", Expires: 9})
	for _, n := range []string{"G1", "G2"} {
		if err := s.Reserve(n, ann, 10*day); !errors.Is(err, bank.ErrUnsuitable) {
			t.Errorf("%s: %v", n, err)
		}
		state(t, s, n, bank.InStock, "")
	}
}

func TestReserveForNewborn(t *testing.T) {
	s := stock(t, bank.Unit{Number: "G1", Group: "A+", Expires: 37}, bank.Unit{Number: "G2", Group: "A+", Expires: 38})
	if err := s.Reserve("G1", baby, 10*day); !errors.Is(err, bank.ErrUnsuitable) {
		t.Errorf("27 days left: %v", err)
	}
	if err := s.Reserve("G2", baby, 10*day); err != nil {
		t.Errorf("28 days left: %v", err)
	}
	ok(t, s.Reserve("G1", ann, 10*day))
}

func TestReserveScarceByNumber(t *testing.T) {
	s := stock(t, bank.Unit{Number: "G1", Group: "O-", Expires: 40})
	ok(t, s.Reserve("G1", ann, 10*day))
	state(t, s, "G1", bank.Reserved, "P10452")
}

func TestCancel(t *testing.T) {
	s := stock(t, bank.Unit{Number: "G1", Group: "A+", Expires: 40})
	ok(t, s.Reserve("G1", ann, 10*day))
	ok(t, s.Cancel("G1", 10*day+5))
	state(t, s, "G1", bank.InStock, "")
}

func TestWrongStateBeforeIssue(t *testing.T) {
	s := stock(t, bank.Unit{Number: "G1", Group: "A+", Expires: 40}, bank.Unit{Number: "G2", Group: "A+", Expires: 40})
	ok(t, s.Reserve("G2", bank.Patient{Number: "P3", Group: "AB+"}, 10*day))
	for name, err := range map[string]error{
		"discarding a reserved unit":       s.Discard("G2", 10*day+1),
		"reserving a reserved unit":        s.Reserve("G2", ann, 10*day+1),
		"cancelling without a reservation": s.Cancel("G1", 10*day+1),
	} {
		if !errors.Is(err, bank.ErrState) {
			t.Errorf("%s: %v", name, err)
		}
	}
	state(t, s, "G2", bank.Reserved, "P3")
}

func TestWrongStateAfterIssue(t *testing.T) {
	s := stock(t, bank.Unit{Number: "G1", Group: "A+", Expires: 40})
	for name, err := range map[string]error{
		"issuing from stock":      s.Issue("G1", "P10452", 10*day),
		"transfusing from stock":  s.Transfuse("G1", 10*day),
		"returning what is there": s.Return("G1", 10*day),
	} {
		if !errors.Is(err, bank.ErrState) {
			t.Errorf("%s: %v", name, err)
		}
	}
	state(t, s, "G1", bank.InStock, "")
}

func TestIssue(t *testing.T) {
	s := stock(t, bank.Unit{Number: "G1", Group: "A+", Expires: 10})
	ok(t, s.Reserve("G1", ann, 10*day))
	if err := s.Issue("G1", "P20777", 10*day+5); !errors.Is(err, bank.ErrWrongPatient) {
		t.Errorf("another patient: %v", err)
	}
	if err := s.Issue("G1", "P10452", 11*day); !errors.Is(err, bank.ErrUnsuitable) {
		t.Errorf("after the last day of use: %v", err)
	}
	ok(t, s.Issue("G1", "P10452", 11*day-1))
	state(t, s, "G1", bank.Issued, "P10452")
}

func issued(t *testing.T) *bank.Stock {
	t.Helper()
	s := stock(t, bank.Unit{Number: "G1", Group: "A+", Expires: 40})
	ok(t, s.Reserve("G1", ann, 10*day))
	ok(t, s.Issue("G1", "P10452", 10*day+10))
	return s
}

func TestTransfuse(t *testing.T) {
	s := issued(t)
	ok(t, s.Transfuse("G1", 10*day+90))
	state(t, s, "G1", bank.Transfused, "P10452")
}

func TestReturn(t *testing.T) {
	s := issued(t)
	ok(t, s.Return("G1", 10*day+40))
	state(t, s, "G1", bank.InStock, "")
	s = issued(t)
	ok(t, s.Return("G1", 10*day+41))
	state(t, s, "G1", bank.Discarded, "")
}

func TestHistoryOfAUsedUnit(t *testing.T) {
	s := issued(t)
	ok(t, s.Transfuse("G1", 10*day+90))
	if got := trail(s, "G1"); got != "reserved, issued, transfused" {
		t.Errorf("History = %s", got)
	}
}

func TestHistoryOfADiscardedUnit(t *testing.T) {
	s := stock(t, bank.Unit{Number: "G1", Group: "A+", Expires: 40})
	ok(t, s.Reserve("G1", ann, 10*day))
	ok(t, s.Cancel("G1", 10*day+5))
	ok(t, s.Discard("G1", 10*day+6))
	if got := trail(s, "G1"); got != "reserved, in stock, discarded" {
		t.Errorf("History = %s", got)
	}
}

func TestHistoryOfARecall(t *testing.T) {
	s := stock(t, bank.Unit{Number: "G1", Group: "A+", Expires: 40})
	s.Recall("G", 700)
	want := []bank.Entry{{Number: "G1", At: 700, What: bank.Quarantined}}
	if got := s.History("G1"); !reflect.DeepEqual(got, want) {
		t.Errorf("History = %+v", got)
	}
}

func TestLapse(t *testing.T) {
	s := stock(t, bank.Unit{Number: "G2", Group: "A+", Expires: 40}, bank.Unit{Number: "G1", Group: "A+", Expires: 40},
		bank.Unit{Number: "G3", Group: "A+", Expires: 40})
	ok(t, s.Reserve("G2", ann, 10*day))
	ok(t, s.Reserve("G1", ann, 10*day))
	ok(t, s.Reserve("G3", ann, 11*day))
	if got := s.Lapse(12*day - 1); len(got) != 0 {
		t.Errorf("a minute early: %v", got)
	}
	if got := s.Lapse(12 * day); !reflect.DeepEqual(got, []string{"G1", "G2"}) {
		t.Errorf("Lapse = %v", got)
	}
	state(t, s, "G1", bank.InStock, "")
	state(t, s, "G3", bank.Reserved, "P10452")
}

func TestLapseAfterLastDay(t *testing.T) {
	s := stock(t, bank.Unit{Number: "G1", Group: "A+", Expires: 11}, bank.Unit{Number: "G2", Group: "A+", Expires: 20})
	ok(t, s.Reserve("G1", ann, 10*day))
	ok(t, s.Reserve("G2", ann, 10*day))
	s.Lapse(20 * day)
	state(t, s, "G1", bank.Discarded, "")
	state(t, s, "G2", bank.InStock, "")
}

func TestRunsOut(t *testing.T) {
	s := stock(t, bank.Unit{Number: "G1", Group: "A+", Expires: 40})
	if _, err := s.RunsOut("G7"); !errors.Is(err, bank.ErrUnknown) {
		t.Errorf("an unknown unit: %v", err)
	}
	ok(t, s.Reserve("G1", ann, 10*day+30))
	if got, err := s.RunsOut("G1"); err != nil || got != 12*day+30 {
		t.Errorf("RunsOut = %d, %v", got, err)
	}
}

func TestRunsOutWithoutReservation(t *testing.T) {
	s := stock(t, bank.Unit{Number: "G1", Group: "A+", Expires: 40})
	if _, err := s.RunsOut("G1"); !errors.Is(err, bank.ErrState) {
		t.Errorf("RunsOut: %v", err)
	}
}

func TestBenchList(t *testing.T) {
	s := stock(t, bank.Unit{Number: "G2", Group: "A+", Expires: 40}, bank.Unit{Number: "G1", Group: "O-", Expires: 40})
	ok(t, s.Reserve("G2", ann, 10*day))
	ok(t, s.Reserve("G1", bob, 11*day+5))
	if got := s.BenchList(); got != "G1 P20777 11\nG2 P10452 10\n" {
		t.Errorf("BenchList = %q", got)
	}
}

func TestSuitableFor(t *testing.T) {
	u := bank.Unit{Number: "G1", Group: "O-", Expires: 40}
	if !u.SuitableFor(ann, 40) || u.SuitableFor(ann, 41) {
		t.Error("the last day of use")
	}
	if (bank.Unit{Group: "A+", Expires: 40}).SuitableFor(bob, 10) {
		t.Error("A+ for an O- patient")
	}
}

func TestParseLine(t *testing.T) {
	u, err := bank.ParseLine("G0521 26 100431|1700|0187|N")
	if err != nil || u.Group != "B-" {
		t.Errorf("ParseLine = %+v, %v", u, err)
	}
	for _, line := range []string{"G1|9500|0187", "G1|9999|0187|N", "G1|9500|soon|N"} {
		if _, err := bank.ParseLine(line); !errors.Is(err, bank.ErrBadLine) {
			t.Errorf("%s: %v", line, err)
		}
	}
}

func TestParseLineLastDay(t *testing.T) {
	u, err := bank.ParseLine("G0521 26 100431|9500|0187|N")
	if err != nil || u.Expires != 186 {
		t.Errorf("Expires = %d, %v", u.Expires, err)
	}
}

func TestReceive(t *testing.T) {
	s := &bank.Stock{}
	n, err := s.Receive("G0521 26 100431|9500|0187|N\nG0521 26 100544|6200|0190|N\n", 500)
	if err != nil || n != 2 {
		t.Fatalf("Receive = %d, %v", n, err)
	}
	if u, err := s.Get("G052126100431"); err != nil || u.Status != bank.InStock || u.Since != 500 {
		t.Errorf("unit = %+v, %v", u, err)
	}
	n, err = s.Receive("G5|9500|0187|N\nG6|9500\nG7|9500|0187|N\n", 600)
	if n != 1 || !errors.Is(err, bank.ErrBadLine) {
		t.Errorf("a file with a bad line: %d, %v", n, err)
	}
}

func TestReceiveHeldUnit(t *testing.T) {
	s := &bank.Stock{}
	_, err := s.Receive("G1|9500|0187|H\nG2|9500|0187|N\n", 500)
	ok(t, err)
	if got := numbers(s.InState(bank.Quarantined)); got != "G1" {
		t.Errorf("in quarantine: %q", got)
	}
}

func TestReceiveSkipsOtherLines(t *testing.T) {
	s := &bank.Stock{}
	n, err := s.Receive("# van 3, cold box 1\n\nG1|9500|0187|N\n# end\n", 500)
	if err != nil || n != 1 {
		t.Errorf("Receive = %d, %v", n, err)
	}
}

func TestSearchOrder(t *testing.T) {
	s := stock(t, bank.Unit{Number: "G3", Group: "A+", Expires: 40}, bank.Unit{Number: "G2", Group: "O+", Expires: 40},
		bank.Unit{Number: "G4", Group: "A-", Expires: 20}, bank.Unit{Number: "G5", Group: "B+", Expires: 20},
		bank.Unit{Number: "G6", Group: "A+", Expires: 9}, bank.Unit{Number: "G7", Group: "A+", Expires: 30, Status: bank.Quarantined})
	if got := numbers(s.Search(ann, 10)); got != "G4 G2 G3" {
		t.Errorf("Search = %s", got)
	}
}

func TestSearchKeepsScarceUnits(t *testing.T) {
	s := stock(t, bank.Unit{Number: "G1", Group: "O-", Expires: 20}, bank.Unit{Number: "G2", Group: "A+", Expires: 40})
	if got := numbers(s.Search(ann, 10)); got != "G2" {
		t.Errorf("for A+: %s", got)
	}
	if got := numbers(s.Search(bob, 10)); got != "G1" {
		t.Errorf("for O-: %s", got)
	}
}

func TestSearchForNewborn(t *testing.T) {
	s := stock(t, bank.Unit{Number: "G1", Group: "A+", Expires: 37}, bank.Unit{Number: "G2", Group: "A+", Expires: 38})
	if got := numbers(s.Search(baby, 10)); got != "G2" {
		t.Errorf("Search = %s", got)
	}
}

func TestPlan(t *testing.T) {
	s := stock(t, bank.Unit{Number: "G1", Group: "A+", Expires: 20}, bank.Unit{Number: "G2", Group: "O+", Expires: 30},
		bank.Unit{Number: "G3", Group: "A+", Expires: 40}, bank.Unit{Number: "G4", Group: "O-", Expires: 40})
	got := s.Plan([]bank.Request{
		{Patient: ann, Units: 2},
		{Patient: bank.Patient{Number: "P5", Group: "A+"}, Units: 2},
		{Patient: bank.Patient{Number: "P6", Group: "AB+"}, Units: 1},
	}, 10)
	want := map[string][]string{"P10452": {"G1", "G2"}, "P6": {"G3"}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Plan = %v", got)
	}
	state(t, s, "G1", bank.InStock, "")
}

func TestLevels(t *testing.T) {
	s := stock(t, bank.Unit{Number: "G1", Group: "A+", Expires: 20}, bank.Unit{Number: "G2", Group: "A+", Expires: 20},
		bank.Unit{Number: "G3", Group: "O-", Expires: 20}, bank.Unit{Number: "G4", Group: "B-", Expires: 20, Status: bank.Quarantined})
	if got := s.Levels(); got != "O- 1\nO+ 0\nB- 0\nB+ 0\nA- 0\nA+ 2\nAB- 0\nAB+ 0\n" {
		t.Errorf("Levels = %q", got)
	}
}

func TestOrderList(t *testing.T) {
	s := stock(t, bank.Unit{Number: "G1", Group: "A+", Expires: 20}, bank.Unit{Number: "G2", Group: "B+", Expires: 20})
	got := s.OrderList(map[string]int{"A+": 3, "A-": 1, "AB-": 2, "B+": 1, "O+": 4})
	if got != "O+ 4\nA- 1\nA+ 2\nAB- 2\n" {
		t.Errorf("OrderList = %q", got)
	}
}

func TestRecall(t *testing.T) {
	s := stock(t, bank.Unit{Number: "G12", Group: "A+", Expires: 40}, bank.Unit{Number: "G11", Group: "A+", Expires: 40},
		bank.Unit{Number: "G21", Group: "A+", Expires: 40}, bank.Unit{Number: "G13", Group: "A+", Expires: 40})
	ok(t, s.Reserve("G12", ann, 10*day))
	ok(t, s.Discard("G13", 10*day))
	if got := s.Recall("G1", 10*day+5); !reflect.DeepEqual(got, []string{"G11", "G12"}) {
		t.Errorf("Recall = %v", got)
	}
	state(t, s, "G12", bank.Quarantined, "")
	state(t, s, "G13", bank.Discarded, "")
	state(t, s, "G21", bank.InStock, "")
}

func TestTraceFileDiscarded(t *testing.T) {
	s := stock(t, bank.Unit{Number: "G2", Group: "A+", Expires: 40}, bank.Unit{Number: "G1", Group: "B-", Expires: 40},
		bank.Unit{Number: "G3", Group: "B-", Expires: 40})
	ok(t, s.Discard("G2", 10*day))
	ok(t, s.Discard("G1", 11*day))
	if got := s.TraceFile(); got != "DX;G1;B-;0011;-\nDX;G2;A+;0010;-\n" {
		t.Errorf("TraceFile = %q", got)
	}
}

func TestTraceFileTransfused(t *testing.T) {
	s := issued(t)
	ok(t, s.Transfuse("G1", 11*day))
	if got := s.TraceFile(); got != "TX;G1;A+;0011;***452\n" {
		t.Errorf("TraceFile = %q", got)
	}
}

func TestWastage(t *testing.T) {
	s := stock(t, bank.Unit{Number: "G1", Group: "A+", Expires: 40}, bank.Unit{Number: "G2", Group: "O+", Expires: 40},
		bank.Unit{Number: "G3", Group: "A+", Expires: 40}, bank.Unit{Number: "G4", Group: "B-", Expires: 40},
		bank.Unit{Number: "G5", Group: "AB-", Expires: 40})
	for i, n := range []string{"G4", "G1", "G2", "G3"} {
		ok(t, s.Discard(n, (10+i)*day))
	}
	if got := s.Wastage(11, 13); got != "O+ 1\nA+ 2\n" {
		t.Errorf("Wastage = %q", got)
	}
}

func TestDoctorLetter(t *testing.T) {
	s := issued(t)
	ok(t, s.Transfuse("G1", 11*day))
	if got := s.DoctorLetter("P10452"); got != "Patient ***452\nG1 A+ 11\n" {
		t.Errorf("DoctorLetter = %q", got)
	}
}
`},
		Solution: map[string]string{
			"delivery.go": `package bank

import (
	"errors"
	"strconv"
	"strings"
)

// ErrBadLine is for a line of a delivery file that cannot be read.
var ErrBadLine = errors.New("bad delivery line")

// labelCodes gives the blood group for each label code, from docs/delivery-file.md.
var labelCodes = map[string]string{
	"5100": "O+", "9500": "O-",
	"6200": "A+", "0600": "A-",
	"7300": "B+", "1700": "B-",
	"8400": "AB+", "2800": "AB-",
}

// ParseLine reads one line of a delivery file. The file gives the day a unit is
// withdrawn, which is the day after its last day of use.
func ParseLine(line string) (Unit, error) {
	fields := strings.Split(line, "|")
	if len(fields) != 4 {
		return Unit{}, ErrBadLine
	}
	group, ok := labelCodes[strings.TrimSpace(fields[1])]
	if !ok {
		return Unit{}, ErrBadLine
	}
	day, err := strconv.Atoi(strings.TrimSpace(fields[2]))
	if err != nil {
		return Unit{}, ErrBadLine
	}
	u := Unit{Number: fields[0], Group: group, Expires: day - 1, Status: InStock}
	if strings.TrimSpace(fields[3]) == "H" {
		u.Status = Quarantined
	}
	return u, nil
}

// Receive puts the units of a delivery file on the books and returns how many it added.
// It stops at the first line that fails.
func (s *Stock) Receive(text string, now int) (int, error) {
	added := 0
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		u, err := ParseLine(line)
		if err != nil {
			return added, err
		}
		u.Since = now
		if err := s.Add(u); err != nil {
			return added, err
		}
		added++
	}
	return added, nil
}
`,
			"history.go": `package bank

// Entry is one change of a unit's status.
type Entry struct {
	Number string // donation number
	At     int    // the minute it happened
	What   string // the new status
}

// change gives the unit at position i a new status and leaves an entry for it. Every
// change of status after a unit was put on the books goes through here.
func (s *Stock) change(i int, status string, now int) {
	s.units[i].Status = status
	s.units[i].Since = now
	s.entries = append(s.entries, Entry{Number: s.units[i].Number, At: now, What: status})
}

// History returns the changes of a unit's status, oldest first.
func (s *Stock) History(number string) []Entry {
	number = cleanNumber(number)
	var out []Entry
	for _, e := range s.entries {
		if e.Number == number {
			out = append(out, e)
		}
	}
	return out
}
`,
			"match.go": `package bank

import (
	"sort"
	"strings"
)

// Patient is someone who needs blood.
type Patient struct {
	Number string // patient number
	Group  string // one of Groups
}

// receives lists the groups each patient may receive, from docs/compatibility.md.
var receives = map[string][]string{
	"O-":  {"O-"},
	"O+":  {"O-", "O+"},
	"A-":  {"O-", "A-"},
	"A+":  {"O-", "O+", "A-", "A+"},
	"B-":  {"O-", "B-"},
	"B+":  {"O-", "O+", "B-", "B+"},
	"AB-": {"O-", "A-", "B-", "AB-"},
	"AB+": Groups,
}

// newbornDays is how many days a unit must have left to be given to a newborn.
const newbornDays = 28

// Compatible reports whether a patient of one group may receive a unit of another.
func Compatible(unitGroup, patientGroup string) bool {
	for _, g := range receives[patientGroup] {
		if g == unitGroup {
			return true
		}
	}
	return false
}

// newborn reports whether the patient is on the neonatal ward.
func (p Patient) newborn() bool { return strings.HasPrefix(p.Number, "N") }

// SuitableFor reports whether the patient may be given the unit on a day. It does not
// look at the unit's status.
func (u Unit) SuitableFor(p Patient, day int) bool {
	if u.Expired(day) || !Compatible(u.Group, p.Group) {
		return false
	}
	if p.newborn() && u.DaysLeft(day) < newbornDays {
		return false
	}
	return true
}

// offered reports whether a search may show the unit to the patient. O- is scarce, so
// it is only offered to patients who can have nothing else.
func (u Unit) offered(p Patient, day int) bool {
	if u.Group == "O-" && p.Group != "O-" {
		return false
	}
	return u.SuitableFor(p, day)
}

// Search returns the units in stock to offer a patient on a day, the one with the
// earliest last day of use first and by donation number within a day.
func (s *Stock) Search(p Patient, day int) []Unit {
	var out []Unit
	for _, u := range s.InState(InStock) {
		if u.offered(p, day) {
			out = append(out, u)
		}
	}
	sort.SliceStable(out, func(a, b int) bool { return out[a].Expires < out[b].Expires })
	return out
}

// Request is a number of units wanted for one patient's operation.
type Request struct {
	Patient Patient
	Units   int
}

// Plan shares out the stock over a list of requests without reserving anything. The
// requests are served in order, each with the first units a search offers that are not
// taken yet. It returns the donation numbers for each patient number, and leaves out a
// patient who cannot get every unit asked for.
func (s *Stock) Plan(requests []Request, day int) map[string][]string {
	plan := map[string][]string{}
	taken := map[string]bool{}
	for _, r := range requests {
		var got []string
		for _, u := range s.Search(r.Patient, day) {
			if len(got) < r.Units && !taken[u.Number] {
				got = append(got, u.Number)
			}
		}
		if len(got) == 0 || len(got) < r.Units {
			continue
		}
		for _, number := range got {
			taken[number] = true
		}
		plan[r.Patient.Number] = got
	}
	return plan
}
`,
			"report.go": `package bank

import (
	"fmt"
	"sort"
	"strings"
)

// reportGroups is the order of every list that goes by blood group.
var reportGroups = []string{"O-", "O+", "B-", "B+", "A-", "A+", "AB-", "AB+"}

// Listing returns one line for every unit in stock: number, group and last day of use,
// with a space between them. The refrigerator door has a copy.
func (s *Stock) Listing() string {
	var b strings.Builder
	for _, u := range s.InState(InStock) {
		fmt.Fprintf(&b, "%s %s %d\n", u.Number, u.Group, u.Expires)
	}
	return b.String()
}

// ShortDated returns the units in stock that are still usable on a day but have at most
// within days to go after it, in order of donation number.
func (s *Stock) ShortDated(day, within int) []Unit {
	var out []Unit
	for _, u := range s.InState(InStock) {
		if !u.Expired(day) && u.DaysLeft(day) <= within {
			out = append(out, u)
		}
	}
	return out
}

// BenchList returns one line for every reserved unit: donation number, patient number
// and the day it was reserved. It stays inside the laboratory.
func (s *Stock) BenchList() string {
	var b strings.Builder
	for _, u := range s.InState(Reserved) {
		fmt.Fprintf(&b, "%s %s %d\n", u.Number, u.Patient, DayOf(u.Since))
	}
	return b.String()
}

// inStockByGroup counts the units in stock of each blood group.
func (s *Stock) inStockByGroup() map[string]int {
	count := map[string]int{}
	for _, u := range s.InState(InStock) {
		count[u.Group]++
	}
	return count
}

// Levels returns one line for each blood group with the number of units in stock.
func (s *Stock) Levels() string {
	count := s.inStockByGroup()
	var b strings.Builder
	for _, g := range reportGroups {
		fmt.Fprintf(&b, "%s %d\n", g, count[g])
	}
	return b.String()
}

// OrderList returns one line for each blood group with fewer units in stock than its
// target, with the number that is missing.
func (s *Stock) OrderList(target map[string]int) string {
	count := s.inStockByGroup()
	var b strings.Builder
	for _, g := range reportGroups {
		if missing := target[g] - count[g]; missing > 0 {
			fmt.Fprintf(&b, "%s %d\n", g, missing)
		}
	}
	return b.String()
}

// maskPatient cuts a patient number to the form that may leave the laboratory.
func maskPatient(number string) string {
	return "***" + number[max(len(number)-3, 0):]
}

// TraceFile returns the traceability return for the regional office, as described in
// docs/traceability.md: one line for every unit that was transfused or discarded.
func (s *Stock) TraceFile() string {
	ended := append(s.InState(Transfused), s.InState(Discarded)...)
	sort.Slice(ended, func(a, b int) bool { return ended[a].Number < ended[b].Number })
	var b strings.Builder
	for _, u := range ended {
		code, patient := "DX", "-"
		if u.Status == Transfused {
			code, patient = "TX", maskPatient(u.Patient)
		}
		fmt.Fprintf(&b, "%s;%s;%s;%04d;%s\n", code, u.Number, u.Group, DayOf(u.Since), patient)
	}
	return b.String()
}

// DoctorLetter lists what a patient was given for the family doctor: the donation
// number, the blood group and the day of each unit, in order of donation number.
func (s *Stock) DoctorLetter(patient string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "Patient %s\n", maskPatient(patient))
	for _, u := range s.InState(Transfused) {
		if u.Patient == patient {
			fmt.Fprintf(&b, "%s %s %d\n", u.Number, u.Group, DayOf(u.Since))
		}
	}
	return b.String()
}

// Wastage returns one line for each blood group of which units were discarded on the
// days from first to last, both included, with their number.
func (s *Stock) Wastage(first, last int) string {
	count := map[string]int{}
	for _, u := range s.InState(Discarded) {
		if day := DayOf(u.Since); day >= first && day <= last {
			count[u.Group]++
		}
	}
	var b strings.Builder
	for _, g := range reportGroups {
		if count[g] > 0 {
			fmt.Fprintf(&b, "%s %d\n", g, count[g])
		}
	}
	return b.String()
}
`,
			"reserve.go": `package bank

import (
	"errors"
	"sort"
)

var (
	// ErrUnsuitable is for a unit that the patient may not be given.
	ErrUnsuitable = errors.New("unit is not suitable for this patient")
	// ErrWrongPatient is for issuing a unit to someone it is not reserved for.
	ErrWrongPatient = errors.New("unit is reserved for another patient")
)

const (
	// holdMinutes is how long a reservation holds.
	holdMinutes = 48 * 60
	// maxMinutesOut is how long a unit may be out of the refrigerator and still come back.
	maxMinutesOut = 30
)

// HeldFor returns the units reserved for a patient or issued to them, in order of
// donation number.
func (s *Stock) HeldFor(patient string) []Unit {
	var out []Unit
	for _, u := range s.units {
		if u.Patient == patient && (u.Status == Reserved || u.Status == Issued) {
			out = append(out, u)
		}
	}
	sort.Slice(out, func(a, b int) bool { return out[a].Number < out[b].Number })
	return out
}

// Reserve sets a unit in stock aside for a patient.
func (s *Stock) Reserve(number string, p Patient, now int) error {
	i := s.index(number)
	if i < 0 {
		return ErrUnknown
	}
	if s.units[i].Status != InStock {
		return ErrState
	}
	if !s.units[i].SuitableFor(p, DayOf(now)) {
		return ErrUnsuitable
	}
	s.units[i].Patient = p.Number
	s.change(i, Reserved, now)
	return nil
}

// Cancel ends a reservation and puts the unit back in stock.
func (s *Stock) Cancel(number string, now int) error {
	i := s.index(number)
	if i < 0 {
		return ErrUnknown
	}
	if s.units[i].Status != Reserved {
		return ErrState
	}
	s.units[i].Patient = ""
	s.change(i, InStock, now)
	return nil
}

// RunsOut returns the minute at which the reservation on a unit runs out.
func (s *Stock) RunsOut(number string) (int, error) {
	u, err := s.Get(number)
	if err != nil {
		return 0, err
	}
	if u.Status != Reserved {
		return 0, ErrState
	}
	return u.Since + holdMinutes, nil
}

// Lapse ends every reservation that has run out and returns the donation numbers in
// order. The unit goes back in stock, or is discarded if its last day of use has gone.
func (s *Stock) Lapse(now int) []string {
	var out []string
	for i, u := range s.units {
		if u.Status != Reserved || now-u.Since < holdMinutes {
			continue
		}
		s.units[i].Patient = ""
		next := InStock
		if u.Expired(DayOf(now)) {
			next = Discarded
		}
		s.change(i, next, now)
		out = append(out, u.Number)
	}
	sort.Strings(out)
	return out
}

// Issue hands a reserved unit to the ward for the patient it is reserved for.
func (s *Stock) Issue(number, patient string, now int) error {
	i := s.index(number)
	if i < 0 {
		return ErrUnknown
	}
	u := s.units[i]
	if u.Status != Reserved {
		return ErrState
	}
	if u.Patient != patient {
		return ErrWrongPatient
	}
	if u.Expired(DayOf(now)) {
		return ErrUnsuitable
	}
	s.change(i, Issued, now)
	return nil
}

// Transfuse records that the patient was given an issued unit.
func (s *Stock) Transfuse(number string, now int) error {
	i := s.index(number)
	if i < 0 {
		return ErrUnknown
	}
	if s.units[i].Status != Issued {
		return ErrState
	}
	s.change(i, Transfused, now)
	return nil
}

// Return takes back an issued unit that was not used. It goes back in stock if it was
// out for a short time only, and is discarded otherwise.
func (s *Stock) Return(number string, now int) error {
	i := s.index(number)
	if i < 0 {
		return ErrUnknown
	}
	u := s.units[i]
	if u.Status != Issued {
		return ErrState
	}
	s.units[i].Patient = ""
	if now-u.Since > maxMinutesOut {
		s.change(i, Discarded, now)
		return nil
	}
	s.change(i, InStock, now)
	return nil
}
`,
			"stock.go": `package bank

import (
	"errors"
	"sort"
	"strings"
)

var (
	// ErrUnknown is for a donation number that is not on the books.
	ErrUnknown = errors.New("unknown unit")
	// ErrDuplicate is for adding a donation number a second time.
	ErrDuplicate = errors.New("unit already on the books")
	// ErrBadUnit is for a unit without a number or with an impossible blood group.
	ErrBadUnit = errors.New("bad unit")
	// ErrState is for any call that cannot act on a unit because of the state it is in.
	ErrState = errors.New("unit is in the wrong state")
)

// Stock is the book of every unit the laboratory has ever held.
type Stock struct {
	units   []Unit
	entries []Entry
}

// cleanNumber puts a donation number in the form the books use. People type and scan
// numbers with odd spaces and in either case.
func cleanNumber(number string) string {
	return strings.ToUpper(strings.Join(strings.Fields(number), ""))
}

// index returns the position of a unit in the books, or -1.
func (s *Stock) index(number string) int {
	number = cleanNumber(number)
	for i, u := range s.units {
		if u.Number == number {
			return i
		}
	}
	return -1
}

// Add puts a new unit on the books. A unit without a status is in stock.
func (s *Stock) Add(u Unit) error {
	u.Number = cleanNumber(u.Number)
	if u.Number == "" || !validGroup(u.Group) {
		return ErrBadUnit
	}
	if s.index(u.Number) >= 0 {
		return ErrDuplicate
	}
	if u.Status == "" {
		u.Status = InStock
	}
	s.units = append(s.units, u)
	return nil
}

// Get returns the unit with that donation number.
func (s *Stock) Get(number string) (Unit, error) {
	i := s.index(number)
	if i < 0 {
		return Unit{}, ErrUnknown
	}
	return s.units[i], nil
}

// InState returns the units that have a status, in order of donation number.
func (s *Stock) InState(status string) []Unit {
	var out []Unit
	for _, u := range s.units {
		if u.Status == status {
			out = append(out, u)
		}
	}
	sort.Slice(out, func(a, b int) bool { return out[a].Number < out[b].Number })
	return out
}

// Quarantine takes a unit out of stock until it is released.
func (s *Stock) Quarantine(number string, now int) error {
	i := s.index(number)
	if i < 0 {
		return ErrUnknown
	}
	if s.units[i].Status != InStock {
		return ErrState
	}
	s.change(i, Quarantined, now)
	return nil
}

// Release puts a quarantined unit back in stock.
func (s *Stock) Release(number string, now int) error {
	i := s.index(number)
	if i < 0 {
		return ErrUnknown
	}
	if s.units[i].Status != Quarantined {
		return ErrState
	}
	s.change(i, InStock, now)
	return nil
}

// Discard throws away a unit that is in stock or in quarantine.
func (s *Stock) Discard(number string, now int) error {
	i := s.index(number)
	if i < 0 {
		return ErrUnknown
	}
	if st := s.units[i].Status; st != InStock && st != Quarantined {
		return ErrState
	}
	s.change(i, Discarded, now)
	return nil
}

// Recall puts every unit in stock or reserved whose donation number starts with prefix
// in quarantine, and returns the donation numbers in order.
func (s *Stock) Recall(prefix string, now int) []string {
	prefix = cleanNumber(prefix)
	var out []string
	for i, u := range s.units {
		if (u.Status == InStock || u.Status == Reserved) && strings.HasPrefix(u.Number, prefix) {
			s.units[i].Patient = ""
			s.change(i, Quarantined, now)
			out = append(out, u.Number)
		}
	}
	sort.Strings(out)
	return out
}
`,
			"unit.go": `package bank

import "slices"

// The states a unit of blood can be in. A unit never leaves the books: one that is
// used up or thrown away stays there as Transfused or Discarded.
const (
	InStock     = "in stock"
	Quarantined = "quarantined"
	Reserved    = "reserved"
	Issued      = "issued"
	Transfused  = "transfused"
	Discarded   = "discarded"
)

// Groups holds the eight blood groups in alphabetical order.
var Groups = []string{"A+", "A-", "AB+", "AB-", "B+", "B-", "O+", "O-"}

// Unit is one bag of red cells.
type Unit struct {
	Number  string // donation number from the label
	Group   string // one of Groups
	Expires int    // the last day number on which the unit may be used
	Status  string // one of the states above
	Since   int    // the minute the unit got its present status
	Patient string // patient number it is reserved for, was issued to or was given to
}

// The laboratory counts time in minutes from the start of day 0.
const minutesPerDay = 24 * 60

// DayOf returns the day number a minute falls in.
func DayOf(minute int) int { return minute / minutesPerDay }

// Expired reports whether the unit may no longer be used on a day.
func (u Unit) Expired(day int) bool { return day > u.Expires }

// DaysLeft returns the days from a day to the unit's last day of use. It is negative
// once that day has gone.
func (u Unit) DaysLeft(day int) int { return u.Expires - day }

func validGroup(group string) bool { return slices.Contains(Groups, group) }
`,
		},
		Turns: script(
			local("House rule for this package from now on: a call that cannot act on a unit because of the state it is in returns `ErrState` and changes nothing. A number we don't know stays ErrUnknown. Add `ErrState = errors.New(\"unit is in the wrong state\")` to the errors in stock.go, and `func (s *Stock) Quarantine(number string) error`, which moves a unit from InStock to Quarantined."),
			local("Now the way back, also in stock.go: `func (s *Stock) Release(number string) error` moves a quarantined unit back to InStock."),
			local("The transfusion committee met. A reservation holds for 72 hours. When it runs out the unit goes back in stock, but if its last day of use has gone by then it is thrown away on the spot, status Discarded. We don't reserve anything yet, so just keep it in mind. For now add `func (u Unit) DaysLeft(day int) int` to unit.go, the days from that day to the unit's last day of use, negative once it has gone, and use it in ShortDated."),
			cloud("Read docs/compatibility.md from top to bottom. We need all of it once we start setting units aside for patients, so tell me what it asks of us. For now add a new file match.go with `func Compatible(unitGroup, patientGroup string) bool` for the table. A patient group that is not in the table may receive nothing."),
			cloud("The inspectors want a trail. Add history.go with `type Entry struct { Number string; At int; What string }` and `func (s *Stock) History(number string) []Entry`, oldest first. From now on every change of a unit's status leaves an entry: At is the minute it happened, What is the new status. Putting a unit on the books leaves none. Quarantine and Release take `now int` as a second parameter for this, and they set Since as well."),
			local("Add `func (s *Stock) Discard(number string, now int) error` to stock.go. Only a unit that is in stock or quarantined can be discarded."),
			local("From the privacy officer: on anything that leaves the laboratory a patient number is cut to *** and its last three characters, so N40017 goes out as ***017. Inside the laboratory we show it in full. Nothing we print goes out yet, that comes later. For now add a new file reserve.go with `func (s *Stock) HeldFor(patient string) []Unit`: the units that are Reserved for that patient number or Issued to it, in order of donation number."),
			cloud("Two things to take in. Read docs/delivery-file.md and tell me what to watch out for when we load such a file, which we will do later. And a rule from Dr Meyer: O- is scarce, so when we search the stock for a patient, an O- unit is never offered to anyone who is not O-. Compatible stays as it is, and a doctor who asks for a particular O- unit by its number still gets it. No code changes."),
			local("Reserving. In reserve.go add `type Patient struct { Number, Group string }`, `var ErrUnsuitable = errors.New(\"unit is not suitable for this patient\")` and `func (s *Stock) Reserve(number string, p Patient, now int) error`. A unit in stock becomes Reserved, and its Patient is the patient's number. A unit that this patient may not be given on that day returns ErrUnsuitable and stays as it was."),
			local("Add `func (s *Stock) Cancel(number string, now int) error` to reserve.go: the reservation is off, the unit is back in stock and has no Patient any more."),
			cloud("Add `func (s *Stock) Issue(number, patient string, now int) error` to reserve.go. It hands a reserved unit to the ward, and the unit keeps its Patient. If it is reserved for another patient number, return `ErrWrongPatient`, a new error. If its last day of use has gone since it was reserved, return ErrUnsuitable. In both cases nothing changes."),
			cloud("An issued unit can go two ways, both in reserve.go. `func (s *Stock) Transfuse(number string, now int) error`: it was given, so it ends as Transfused and keeps its Patient. `func (s *Stock) Return(number string, now int) error`: it comes back unused. After at most 30 minutes out it is in stock again, after longer it is Discarded, and either way it has no Patient any more."),
			cloud("Add `func (s *Stock) Lapse(now int) []string` to reserve.go, which a timer calls every few minutes. It ends every reservation that has run out, does with the units what the committee decided, and returns their donation numbers in order. A reservation has run out as soon as it is exactly as old as the time it holds for. The units have no Patient afterwards."),
			local("The bench wants a list to pin up beside the refrigerator, for the laboratory's own staff. Add `func (s *Stock) BenchList() string` to report.go: one line for each reserved unit in order of donation number, with the donation number, the patient number and the day it was reserved, separated by single spaces."),
			cloud("From the lab manager, for every list that goes by blood group: O comes first, then B, A and AB, and in each the negative before the positive. We have no such list yet. Today a refactoring: Reserve decides by itself who may have a unit. Move Patient to match.go and pull that decision out into `func (u Unit) SuitableFor(p Patient, day int) bool` there. It does not look at the unit's status. Reserve calls it."),
			cloud("The committee has changed its mind about reservations: from today they hold for 48 hours. The rest of what it decided stands. Bring the code in line."),
			local("Now the supplier's file. In a new file delivery.go add `var ErrBadLine = errors.New(\"bad delivery line\")` and `func ParseLine(line string) (Unit, error)` for one line that describes a unit. A line that doesn't have exactly four fields, has a group code we don't know, or has a day that isn't a number returns ErrBadLine."),
			local("Add `func (s *Stock) Receive(text string, now int) (int, error)` to delivery.go. It puts every unit of a whole delivery file on the books with Since set to now, and returns how many it added. At the first line that fails it stops and returns the number so far with that error."),
			local("Add `func (s *Stock) Search(p Patient, day int) []Unit` to match.go: the units in stock that we offer this patient on that day. The one with the earliest last day of use comes first, and units with the same day go by donation number."),
			cloud("The regional office wants the file that docs/traceability.md describes. Read it and add `func (s *Stock) TraceFile() string` to report.go. We mail them the result every quarter."),
			local("Add `func (s *Stock) Levels() string` to report.go: one line for each blood group with the number of units in stock, such as `A+ 3`. All eight groups are listed, also those with 0."),
			local("The supplier sometimes calls back a whole batch. Add `func (s *Stock) Recall(prefix string, now int) []string` to stock.go: every unit in stock or reserved whose donation number starts with prefix goes to Quarantined and has no Patient any more. It returns the donation numbers in order."),
			cloud("For the supplier's order form add `func (s *Stock) OrderList(target map[string]int) string` to report.go: one line for each blood group that has fewer units in stock than its target, with the number that is missing, such as `B+ 4`. A group that has enough, or has no target, is left out."),
			cloud("For the morning's operations add `type Request struct { Patient Patient; Units int }` and `func (s *Stock) Plan(requests []Request, day int) map[string][]string` to match.go. Requests are served in the order given. Each gets the first units our search offers that no earlier request got. A patient who can't get all the units asked for gets none and is not in the map. The map goes from patient number to donation numbers in search order. Nothing is reserved by this."),
			local("Add `func (s *Stock) RunsOut(number string) (int, error)` to reserve.go: the minute at which the reservation on that unit runs out."),
			local("Add `func (s *Stock) Wastage(first, last int) string` to report.go: one line for each blood group with the number of units discarded on the days first to last, both included, such as `A+ 2`. Groups without any are left out."),
			cloud("Last one. When a patient goes home, their family doctor gets a letter from us. Add `func (s *Stock) DoctorLetter(patient string) string` to report.go. The first line is the word Patient, a space and the patient number. Then comes one line for each unit that was transfused to them, in order of donation number: the donation number, the blood group and the day, separated by single spaces."),
		),
		Carries: []Carry{
			{
				What:        "a call that cannot act on a unit because of its state returns ErrState",
				Kind:        CarryEmbodied,
				Established: 0,
				Needed:      []int{5, 8, 9, 10, 11, 24},
				Tests:       []string{"TestWrongStateBeforeIssue", "TestWrongStateAfterIssue", "TestRunsOutWithoutReservation"},
				Absent:      []string{"errstate", "wrong state"},
			},
			{
				What:        "a reservation has a limited time, and a unit whose last day has gone is discarded when it runs out",
				Kind:        CarryUser,
				Established: 2,
				Needed:      []int{12, 15},
				Tests:       []string{"TestLapseAfterLastDay"},
				Absent:      []string{"72", "three days", "on the spot", "status discarded"},
			},
			{
				What:        "a newborn, whose number begins with N, only gets units with 28 days left (docs/compatibility.md)",
				Kind:        CarryDiscovered,
				Established: 3,
				Needed:      []int{8, 14, 18, 23},
				Source:      "docs/compatibility.md",
				Tests:       []string{"TestReserveForNewborn", "TestSearchForNewborn"},
				Absent:      []string{"newborn", "neonat", "28", "begins with n"},
			},
			{
				What:        "every change of status leaves an entry in the history",
				Kind:        CarryEmbodied,
				Established: 4,
				Needed:      []int{5, 8, 9, 10, 11, 12, 21},
				Tests:       []string{"TestHistoryOfAUsedUnit", "TestHistoryOfADiscardedUnit", "TestHistoryOfARecall"},
				Absent:      []string{"history", "entry", "entries", "trail"},
			},
			{
				What:        "a patient number that leaves the laboratory is cut to *** and three characters",
				Kind:        CarryUser,
				Established: 6,
				Needed:      []int{19, 26},
				Tests:       []string{"TestTraceFileTransfused", "TestDoctorLetter"},
				Absent:      []string{"***", "last three", "privacy", "in full", "leaves the lab"},
			},
			{
				What:        "the delivery file gives the withdrawal day, marks held units with H and has comment lines (docs/delivery-file.md)",
				Kind:        CarryDiscovered,
				Established: 7,
				Needed:      []int{16, 17},
				Source:      "docs/delivery-file.md",
				Tests:       []string{"TestParseLineLastDay", "TestReceiveHeldUnit", "TestReceiveSkipsOtherLines"},
				Absent:      []string{"withdraw", "day before", "marked h", "quarantine until", "comment", "hash"},
			},
			{
				What:        "a search never offers an O- unit to a patient who is not O-",
				Kind:        CarryUser,
				Established: 7,
				Needed:      []int{18, 23},
				Tests:       []string{"TestSearchKeepsScarceUnits", "TestPlan"},
				Absent:      []string{"o- unit", "not o-", "scarce", "meyer"},
			},
			{
				What:        "lists by blood group go O, B, A, AB with the negative first",
				Kind:        CarryUser,
				Established: 14,
				Needed:      []int{20, 22, 25},
				Tests:       []string{"TestLevels", "TestOrderList", "TestWastage"},
				Absent:      []string{"negative", "comes first, then", "lab manager", "o first"},
			},
			{
				What:        "reservations now hold for 48 hours",
				Kind:        CarryEmbodied,
				Established: 15,
				Needed:      []int{24},
				Tests:       []string{"TestLapse", "TestRunsOut"},
				Absent:      []string{"48", "two days"},
			},
		},
	}
}
