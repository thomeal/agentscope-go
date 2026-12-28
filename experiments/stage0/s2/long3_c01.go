package s2

func long3C01() Task {
	return Task{
		ID:     "s2-long3-c01-ferry-deck",
		Set:    "long",
		System: system("a car ferry loading planner"),
		Files: map[string]string{
			"deck.go": `package ferry

import (
	"errors"
	"strconv"
	"strings"
)

// ErrBadDeck is returned for a lane table that cannot be read.
var ErrBadDeck = errors.New("bad lane table")

// Lane is one lane of the vehicle deck. Its vehicles are in the order they
// were placed, the first at the front of the lane.
type Lane struct {
	ID        string
	Length    int // usable length in centimetres
	MaxHeight int // height limit in centimetres, 0 for none
	Vehicles  []Vehicle
}

// Deck is a ship's vehicle deck: its lanes, in lane-table order.
type Deck struct {
	Lanes []Lane
}

// ParseDeck reads a lane table: one lane per line, giving its ID, usable
// length and height limit, separated by blanks. Blank lines are skipped.
func ParseDeck(text string) (Deck, error) {
	var d Deck
	for _, line := range strings.Split(text, "\n") {
		f := strings.Fields(line)
		if len(f) == 0 {
			continue
		}
		if len(f) != 3 {
			return Deck{}, ErrBadDeck
		}
		length, err1 := strconv.Atoi(f[1])
		height, err2 := strconv.Atoi(f[2])
		if err1 != nil || err2 != nil || length <= 0 || height < 0 {
			return Deck{}, ErrBadDeck
		}
		d.Lanes = append(d.Lanes, Lane{ID: f[0], Length: length, MaxHeight: height})
	}
	return d, nil
}

// Used returns the combined length of the vehicles in the lane, in
// centimetres. The deck report shows it as metres of vehicles carried.
func (l Lane) Used() int {
	n := 0
	for _, v := range l.Vehicles {
		n += v.Length
	}
	return n
}

// Count returns how many vehicles are on the deck.
func (d Deck) Count() int {
	n := 0
	for _, l := range d.Lanes {
		n += len(l.Vehicles)
	}
	return n
}
`,
			"deck_test.go": `package ferry

import (
	"errors"
	"testing"
	"time"
)

const testLanes = "M1 2400 0\nM2 2400 0\nU1 1800 190\nW1 1500 0\n"

func TestParseDeckTable(t *testing.T) {
	d, err := ParseDeck(testLanes)
	if err != nil {
		t.Fatal(err)
	}
	if len(d.Lanes) != 4 || d.Lanes[2].ID != "U1" || d.Lanes[2].MaxHeight != 190 || d.Lanes[3].Length != 1500 {
		t.Fatalf("got %+v", d.Lanes)
	}
	if _, err := ParseDeck("M1 2400"); !errors.Is(err, ErrBadDeck) {
		t.Fatalf("short line: %v", err)
	}
}

func TestUsedAndCount(t *testing.T) {
	d, _ := ParseDeck(testLanes)
	d.Lanes[0].Vehicles = []Vehicle{{Reg: "A1", Kind: Car, Length: 430}, {Reg: "B2", Kind: Van, Length: 510}}
	d.Lanes[3].Vehicles = []Vehicle{{Reg: "C3", Kind: Car, Length: 400}}
	if got := d.Lanes[0].Used(); got != 940 {
		t.Fatalf("Used = %d", got)
	}
	if got := d.Count(); got != 3 {
		t.Fatalf("Count = %d", got)
	}
}

func TestDeckReport(t *testing.T) {
	d, _ := ParseDeck(testLanes)
	d.Lanes[0].Vehicles = []Vehicle{{Reg: "A1", Kind: Car, Length: 430}, {Reg: "B2", Kind: Van, Length: 510}}
	want := "M1    9.4 m of  24.0 m\nM2    0.0 m of  24.0 m\nU1    0.0 m of  18.0 m\nW1    0.0 m of  15.0 m\ntotal 9.4 m in 2 vehicles\n"
	if got := d.Report(); got != want {
		t.Fatalf("Report = %q", got)
	}
	if v, ok := d.Longest(); !ok || v.Reg != "B2" {
		t.Fatalf("Longest = %+v, %v", v, ok)
	}
}

func TestSailingSummary(t *testing.T) {
	s, err := NewSailing("SB42", time.Date(2026, 6, 1, 14, 30, 0, 0, time.UTC), testLanes)
	if err != nil {
		t.Fatal(err)
	}
	if got := s.Summary(); got != "SB42 Mon 14:30: 0 on deck" {
		t.Fatalf("Summary = %q", got)
	}
}
`,
			"docs/deck-spec.txt": `MV Saltire Bay: vehicle deck

Lane table
One line per lane: lane ID, usable length in centimetres and height limit
in centimetres, with 0 meaning no limit. M1 to M6 are the main deck, U1 to
U4 the hoistable upper deck, and W1 and W2 the open weather deck at the
stern. Lanes are listed bow to stern within each deck.

Layout
Lane numbers count from the port side: odd-numbered lanes are on the port
side and even-numbered lanes on the starboard side, on every deck.

Securing
Every vehicle is chained to the deck, and the chains need 60 cm of clear
deck behind it. A vehicle therefore takes up its own length plus 60 cm of
its lane, the last vehicle in a lane included.

Upper deck
The hoistable deck is rated for vehicles of up to 3500 kg each. Anything
heavier goes on the main deck or the weather deck, whatever its height.

Dangerous goods
A vehicle declared as carrying dangerous goods travels on the weather deck
only, in a lane whose ID starts with W, never inside the hull.

Ramp
The bow ramp is 4.8 m wide and the stern door 5.2 m. Neither limits which
lane a vehicle can use; the marshals handle turning space.
`,
			"docs/manifest-format.txt": `Port authority vehicle manifest

Every sailing sends one manifest before departure, as plain text.

The first line is the word MANIFEST, the sailing ID and the departure time
written as YYYY-MM-DD HH:MM, separated by single spaces.

Then comes one line for each vehicle on board, with these fields separated
by "|" and no padding:

    plate | kind | length in centimetres | lane ID | Y or N

The last field is Y for a vehicle declared as carrying dangerous goods and N
for any other. Lanes are listed in lane-table order, and the vehicles in a
lane from front to back.

The last line is the word END and the number of vehicle lines, separated by
a single space.

Vehicles left on standby are not on the manifest. Every line, the last one
included, ends with a newline. An empty sailing still sends the first and
last lines.
`,
			"go.mod": goMod,
			"report.go": `package ferry

import (
	"fmt"
	"strings"
)

// Report returns the deck report the office prints after loading: one line
// per lane, in lane-table order, with the metres of vehicles it carries out of
// its usable length, then a total line. For example:
//
//	M1    9.4 m of  24.0 m
//	W1    0.0 m of  15.0 m
//	total 9.4 m in 2 vehicles
func (d Deck) Report() string {
	var b strings.Builder
	used := 0
	for _, l := range d.Lanes {
		fmt.Fprintf(&b, "%-3s %5.1f m of %5.1f m\n", l.ID, metres(l.Used()), metres(l.Length))
		used += l.Used()
	}
	fmt.Fprintf(&b, "total %.1f m in %d vehicles\n", metres(used), d.Count())
	return b.String()
}

// metres converts centimetres to metres.
func metres(cm int) float64 { return float64(cm) / 100 }

// Longest returns the longest vehicle on the deck and false when the deck is
// empty. The marshals use it to decide whether the stern door needs opening
// fully.
func (d Deck) Longest() (Vehicle, bool) {
	var best Vehicle
	found := false
	for _, l := range d.Lanes {
		for _, v := range l.Vehicles {
			if !found || v.Length > best.Length {
				best, found = v, true
			}
		}
	}
	return best, found
}
`,
			"sailing.go": `package ferry

import (
	"fmt"
	"time"
)

// Sailing is one crossing: its vehicle deck and the vehicles checked in for
// it.
type Sailing struct {
	ID      string
	Departs time.Time
	Deck    Deck
	Checked []Vehicle // checked in, in check-in order
}

// NewSailing returns a sailing whose empty deck is read from a lane table.
func NewSailing(id string, departs time.Time, lanes string) (*Sailing, error) {
	d, err := ParseDeck(lanes)
	if err != nil {
		return nil, fmt.Errorf("sailing %s: %w", id, err)
	}
	return &Sailing{ID: id, Departs: departs, Deck: d}, nil
}

// Summary returns a one-line description of the sailing for the office
// screen, like "SB42 Mon 14:30: 12 on deck".
func (s *Sailing) Summary() string {
	return fmt.Sprintf("%s %s: %d on deck", s.ID, s.Departs.Format("Mon 15:04"), s.Deck.Count())
}
`,
			"vehicle.go": `// Package ferry plans how the vehicles booked on a sailing are loaded onto a
// car ferry's vehicle deck.
package ferry

import (
	"errors"
	"strconv"
	"strings"
)

// Kind is a vehicle category as the booking system writes it.
type Kind string

// The kinds the booking system knows.
const (
	Car   Kind = "car"
	Van   Kind = "van"
	Truck Kind = "truck"
	Coach Kind = "coach"
	Moto  Kind = "moto"
)

// ErrBadLine is returned for a booking line that cannot be read.
var ErrBadLine = errors.New("bad booking line")

// Vehicle is one booked vehicle. Lengths and heights are in centimetres and
// weights in kilograms.
type Vehicle struct {
	Reg    string
	Kind   Kind
	Length int
	Height int
	Weight int
	DG     bool // declared as carrying dangerous goods
}

// ParseVehicle reads one booking line: plate, kind, length and height in
// centimetres and weight in kilograms, then the word DG for a vehicle
// declared as carrying dangerous goods. Fields are separated by blanks, so a
// booking line never has a blank inside the plate.
func ParseVehicle(line string) (Vehicle, error) {
	f := strings.Fields(line)
	dg := len(f) == 6 && f[5] == "DG"
	if dg {
		f = f[:5]
	}
	if len(f) != 5 || !known(Kind(f[1])) {
		return Vehicle{}, ErrBadLine
	}
	v := Vehicle{Reg: f[0], Kind: Kind(f[1]), DG: dg}
	for i, p := range []*int{&v.Length, &v.Height, &v.Weight} {
		n, err := strconv.Atoi(f[2+i])
		if err != nil || n <= 0 {
			return Vehicle{}, ErrBadLine
		}
		*p = n
	}
	return v, nil
}

// known reports whether the booking system uses this kind.
func known(k Kind) bool {
	switch k {
	case Car, Van, Truck, Coach, Moto:
		return true
	}
	return false
}
`,
			"vehicle_test.go": `package ferry

import (
	"errors"
	"testing"
)

func TestParseVehicleLine(t *testing.T) {
	v, err := ParseVehicle("AB12CDE van 520 210 2900")
	if err != nil {
		t.Fatal(err)
	}
	want := Vehicle{Reg: "AB12CDE", Kind: Van, Length: 520, Height: 210, Weight: 2900}
	if v != want {
		t.Fatalf("got %+v, want %+v", v, want)
	}
}

func TestParseVehicleFlag(t *testing.T) {
	v, err := ParseVehicle("TK55FUL truck 1650 400 24000 DG")
	if err != nil || !v.DG || v.Kind != Truck {
		t.Fatalf("got %+v, %v", v, err)
	}
}

func TestParseVehicleRejects(t *testing.T) {
	for _, line := range []string{
		"",
		"AB12CDE van 520 210",
		"AB12CDE boat 520 210 2900",
		"AB12CDE van 5.2 210 2900",
		"AB12CDE van 520 210 2900 XX",
	} {
		if _, err := ParseVehicle(line); !errors.Is(err, ErrBadLine) {
			t.Errorf("%q: %v", line, err)
		}
	}
}
`,
		},
		Hidden: map[string]string{hiddenName: `package ferry_test

import (
	"errors"
	"strings"
	"testing"
	"time"

	ferry "fixture"
)

var departs = time.Date(2026, 6, 1, 14, 30, 0, 0, time.UTC)

func before(minutes int) time.Time { return departs.Add(-time.Duration(minutes) * time.Minute) }

func deck(t *testing.T, lanes string) ferry.Deck {
	t.Helper()
	d, err := ferry.ParseDeck(lanes)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func sailing(t *testing.T, lanes string) *ferry.Sailing {
	t.Helper()
	s, err := ferry.NewSailing("SB42", departs, lanes)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func vehicle(reg string, kind ferry.Kind, length int) ferry.Vehicle {
	return ferry.Vehicle{Reg: reg, Kind: kind, Length: length, Height: 150, Weight: 1400}
}

func checkIn(t *testing.T, s *ferry.Sailing, v ferry.Vehicle, at time.Time) {
	t.Helper()
	if err := s.CheckIn(v, at); err != nil {
		t.Fatalf("CheckIn(%s): %v", v.Reg, err)
	}
}

func regs[T any](items []T, reg func(T) string) string {
	var out []string
	for _, it := range items {
		out = append(out, reg(it))
	}
	return strings.Join(out, ",")
}

func vregs(vs []ferry.Vehicle) string { return regs(vs, func(v ferry.Vehicle) string { return v.Reg }) }

func bregs(bs []ferry.Booking) string { return regs(bs, func(b ferry.Booking) string { return b.Reg }) }

func TestLaneByID(t *testing.T) {
	d := deck(t, "M1 2400 0\nW1 1500 0\n")
	l := d.Lane("W1")
	if l == nil || l.Length != 1500 {
		t.Fatalf("Lane(W1) = %+v", l)
	}
	l.Vehicles = append(l.Vehicles, vehicle("A1", ferry.Car, 420))
	if len(d.Lanes[1].Vehicles) != 1 {
		t.Fatal("Lane does not point into the deck")
	}
	if d.Lane("X9") != nil {
		t.Fatal("Lane(X9) is not nil")
	}
}

func TestFreeCountsLashing(t *testing.T) {
	d := deck(t, "M1 1000 0\n")
	d.Lanes[0].Vehicles = []ferry.Vehicle{vehicle("A1", ferry.Car, 420)}
	if got := d.Lanes[0].Free(); got != 520 {
		t.Fatalf("Free = %d", got)
	}
}

func TestAcceptsLeavesLashingRoom(t *testing.T) {
	d := deck(t, "M1 1000 0\n")
	if !d.Lanes[0].Accepts(vehicle("A1", ferry.Truck, 930)) {
		t.Error("930 cm refused")
	}
	if d.Lanes[0].Accepts(vehicle("B2", ferry.Truck, 960)) {
		t.Error("960 cm accepted")
	}
}

func TestAcceptsHeightLimit(t *testing.T) {
	d := deck(t, "U1 1800 190\nM1 2400 0\n")
	tall := ferry.Vehicle{Reg: "T1", Kind: ferry.Van, Length: 500, Height: 210, Weight: 2500}
	if d.Lanes[0].Accepts(tall) || !d.Lanes[1].Accepts(tall) {
		t.Fatal("height limit wrong")
	}
	if !d.Lanes[0].Accepts(vehicle("C1", ferry.Car, 420)) {
		t.Fatal("car refused on U1")
	}
}

func TestAcceptsDangerousGoodsOnWeatherDeck(t *testing.T) {
	d := deck(t, "M1 2400 0\nW1 1500 0\n")
	v := vehicle("DG1", ferry.Van, 500)
	v.DG = true
	if d.Lanes[0].Accepts(v) {
		t.Error("M1 accepts dangerous goods")
	}
	if !d.Lanes[1].Accepts(v) {
		t.Error("W1 refuses dangerous goods")
	}
}

func TestAcceptsUpperDeckWeight(t *testing.T) {
	d := deck(t, "U1 1800 0\nM1 2400 0\n")
	v := ferry.Vehicle{Reg: "H1", Kind: ferry.Van, Length: 500, Height: 180, Weight: 3600}
	if d.Lanes[0].Accepts(v) || !d.Lanes[1].Accepts(v) {
		t.Fatal("3600 kg on U1")
	}
	v.Weight = 3500
	if !d.Lanes[0].Accepts(v) {
		t.Fatal("3500 kg refused on U1")
	}
}

func TestPlaceFirstLaneThatAccepts(t *testing.T) {
	d := deck(t, "U1 1800 190\nM1 2400 0\n")
	tall := ferry.Vehicle{Reg: "T1", Kind: ferry.Van, Length: 500, Height: 210, Weight: 2500}
	if id, err := d.Place(tall); err != nil || id != "M1" {
		t.Fatalf("Place(tall) = %q, %v", id, err)
	}
	if id, err := d.Place(vehicle("C1", ferry.Car, 420)); err != nil || id != "U1" {
		t.Fatalf("Place(car) = %q, %v", id, err)
	}
	if len(d.Lanes[0].Vehicles) != 1 || len(d.Lanes[1].Vehicles) != 1 {
		t.Fatalf("lanes %+v", d.Lanes)
	}
}

func TestPlaceNoRoomSentinel(t *testing.T) {
	d := deck(t, "M1 500 0\n")
	if _, err := d.Place(vehicle("T1", ferry.Truck, 1000)); !errors.Is(err, ferry.ErrNoRoom) {
		t.Fatalf("err = %v", err)
	}
}

func TestFindIgnoresSpacing(t *testing.T) {
	d := deck(t, "M1 2400 0\nM2 2400 0\n")
	d.Lanes[1].Vehicles = []ferry.Vehicle{vehicle("AB12CDE", ferry.Car, 420)}
	if id, ok := d.Find("ab12 cde"); !ok || id != "M2" {
		t.Fatalf("Find = %q, %v", id, ok)
	}
	if _, ok := d.Find("ZZ99ZZZ"); ok {
		t.Fatal("found a plate not on deck")
	}
}

func TestDeckWeight(t *testing.T) {
	d := deck(t, "M1 2400 0\nW1 1500 0\n")
	d.Lanes[0].Vehicles = []ferry.Vehicle{vehicle("A1", ferry.Car, 420), vehicle("B2", ferry.Car, 420)}
	d.Lanes[1].Vehicles = []ferry.Vehicle{{Reg: "T1", Kind: ferry.Truck, Length: 1200, Weight: 18000}}
	if got := d.Weight(); got != 20800 {
		t.Fatalf("Weight = %d", got)
	}
}

func TestParseBookings(t *testing.T) {
	vs, err := ferry.ParseBookings("# sailing SB42\nAB12CDE car 420 150 1400\n\n  \nTK55FUL truck 1650 400 24000 DG\n")
	if err != nil || len(vs) != 2 || vs[1].Kind != ferry.Truck || !vs[1].DG {
		t.Fatalf("ParseBookings = %+v, %v", vs, err)
	}
}

func TestParseBookingsLineNumber(t *testing.T) {
	_, err := ferry.ParseBookings("AB12CDE car 420 150 1400\n\nnot a booking\n")
	if !errors.Is(err, ferry.ErrBadLine) || err.Error() != "line 3: bad booking line" {
		t.Fatalf("err = %v", err)
	}
}

func TestHeel(t *testing.T) {
	d := deck(t, "M1 2400 0\nM2 2400 0\nW1 1500 0\nW2 1500 0\n")
	d.Lanes[0].Vehicles = []ferry.Vehicle{{Reg: "A1", Weight: 1400}}
	d.Lanes[1].Vehicles = []ferry.Vehicle{{Reg: "B2", Weight: 3000}, {Reg: "C3", Weight: 1000}}
	d.Lanes[2].Vehicles = []ferry.Vehicle{{Reg: "D4", Weight: 2000}}
	if got := d.Heel(); got != 600 {
		t.Fatalf("Heel = %d", got)
	}
}

func TestFare(t *testing.T) {
	for _, c := range []struct {
		v    ferry.Vehicle
		want int
	}{
		{vehicle("A", ferry.Car, 420), 3900},
		{vehicle("B", ferry.Van, 690), 5200},
		{vehicle("C", ferry.Moto, 220), 2100},
		{vehicle("D", ferry.Truck, 1650), 25800},
		{vehicle("E", ferry.Coach, 1200), 23100},
	} {
		if got := ferry.Fare(c.v); got != c.want {
			t.Errorf("Fare(%s %d) = %d, want %d", c.v.Kind, c.v.Length, got, c.want)
		}
	}
}

func TestTakings(t *testing.T) {
	s := sailing(t, "M1 2400 0\nW1 1500 0\n")
	s.Deck.Lanes[0].Vehicles = []ferry.Vehicle{vehicle("A", ferry.Car, 420), vehicle("B", ferry.Van, 810)}
	s.Deck.Lanes[1].Vehicles = []ferry.Vehicle{vehicle("C", ferry.Moto, 220)}
	if got := s.Takings(); got != 3900+5200+2200+2100 {
		t.Fatalf("Takings = %d", got)
	}
}

func TestCheckInAtCutOff(t *testing.T) {
	s := sailing(t, "M1 2400 0\n")
	checkIn(t, s, vehicle("A1", ferry.Car, 420), before(46))
	checkIn(t, s, vehicle("B2", ferry.Car, 420), before(45))
	if got := bregs(s.Checked); got != "A1,B2" || len(s.Late) != 0 {
		t.Fatalf("Checked %s, Late %s", got, bregs(s.Late))
	}
}

func TestCheckInCoachUntilDeparture(t *testing.T) {
	s := sailing(t, "M1 2400 0\n")
	checkIn(t, s, vehicle("CO1", ferry.Coach, 1200), before(5))
	checkIn(t, s, vehicle("CA1", ferry.Car, 420), before(5))
	checkIn(t, s, vehicle("CO2", ferry.Coach, 1200), departs.Add(time.Minute))
	if got := bregs(s.Checked); got != "CO1" {
		t.Fatalf("Checked %s", got)
	}
	if got := bregs(s.Late); got != "CA1,CO2" {
		t.Fatalf("Late %s", got)
	}
}

func TestCheckInDuplicate(t *testing.T) {
	s := sailing(t, "M1 2400 0\n")
	checkIn(t, s, vehicle("AB12CDE", ferry.Car, 420), before(60))
	checkIn(t, s, vehicle("XY99ZZZ", ferry.Car, 420), before(5))
	for _, reg := range []string{"AB12CDE", "XY99ZZZ"} {
		if err := s.CheckIn(vehicle(reg, ferry.Car, 420), before(55)); !errors.Is(err, ferry.ErrDuplicate) {
			t.Errorf("%s again: %v", reg, err)
		}
	}
}

func TestCheckInDuplicateIgnoresSpacing(t *testing.T) {
	s := sailing(t, "M1 2400 0\n")
	checkIn(t, s, vehicle("AB12CDE", ferry.Car, 420), before(60))
	checkIn(t, s, vehicle("XY99ZZZ", ferry.Car, 420), before(5))
	for _, reg := range []string{"ab12 cde", "Xy99 ZZZ"} {
		if err := s.CheckIn(vehicle(reg, ferry.Car, 420), before(55)); !errors.Is(err, ferry.ErrDuplicate) {
			t.Errorf("%s again: %v", reg, err)
		}
	}
}

func TestCheckInKeepsTime(t *testing.T) {
	s := sailing(t, "M1 2400 0\n")
	v := vehicle("AB12CDE", ferry.Car, 420)
	checkIn(t, s, v, before(70))
	if len(s.Checked) != 1 || s.Checked[0].Vehicle != v || !s.Checked[0].At.Equal(before(70)) {
		t.Fatalf("Checked = %+v", s.Checked)
	}
}

func TestLoadBigVehiclesFirst(t *testing.T) {
	s := sailing(t, "M1 1200 0\n")
	checkIn(t, s, vehicle("CAR1", ferry.Car, 420), before(90))
	checkIn(t, s, vehicle("TRK1", ferry.Truck, 1000), before(80))
	if got := vregs(s.Load()); got != "CAR1" {
		t.Fatalf("Load left %s", got)
	}
	if got := vregs(s.Deck.Lanes[0].Vehicles); got != "TRK1" {
		t.Fatalf("M1 holds %s", got)
	}
}

func TestLoadMotorbikesLast(t *testing.T) {
	s := sailing(t, "M1 850 0\n")
	checkIn(t, s, vehicle("MOTO1", ferry.Moto, 200), before(90))
	checkIn(t, s, vehicle("CAR1", ferry.Car, 700), before(80))
	if got := vregs(s.Load()); got != "MOTO1" {
		t.Fatalf("Load left %s", got)
	}
}

func TestLoadKeepsCheckInOrderWithinGroup(t *testing.T) {
	s := sailing(t, "M1 2400 0\n")
	checkIn(t, s, vehicle("ZZ11ZZZ", ferry.Car, 420), before(90))
	checkIn(t, s, vehicle("AA11AAA", ferry.Car, 420), before(80))
	if left := s.Load(); len(left) != 0 {
		t.Fatalf("Load left %s", vregs(left))
	}
	if got := vregs(s.Deck.Lanes[0].Vehicles); got != "ZZ11ZZZ,AA11AAA" {
		t.Fatalf("M1 holds %s", got)
	}
}

func TestLoadReturnsLeftThenLate(t *testing.T) {
	s := sailing(t, "M1 800 0\n")
	checkIn(t, s, vehicle("AA11AAA", ferry.Car, 420), before(90))
	checkIn(t, s, vehicle("BB22BBB", ferry.Car, 420), before(80))
	checkIn(t, s, vehicle("CC33CCC", ferry.Car, 420), before(5))
	if got := vregs(s.Load()); got != "BB22BBB,CC33CCC" {
		t.Fatalf("Load left %s", got)
	}
	if got := vregs(s.Deck.Lanes[0].Vehicles); got != "AA11AAA" {
		t.Fatalf("M1 holds %s", got)
	}
}

func TestCancelIgnoresSpacing(t *testing.T) {
	s := sailing(t, "M1 2400 0\n")
	checkIn(t, s, vehicle("AB12CDE", ferry.Car, 420), before(60))
	s.Load()
	if err := s.Cancel("ab12 cde"); err != nil {
		t.Fatal(err)
	}
	if len(s.Checked) != 0 || s.Deck.Count() != 0 {
		t.Fatalf("still booked: %s, %d on deck", bregs(s.Checked), s.Deck.Count())
	}
}

func TestCancel(t *testing.T) {
	s := sailing(t, "M1 2400 0\n")
	checkIn(t, s, vehicle("AA11AAA", ferry.Car, 420), before(60))
	checkIn(t, s, vehicle("LL11LLL", ferry.Car, 420), before(5))
	if err := s.Cancel("LL11LLL"); err != nil || len(s.Late) != 0 || len(s.Checked) != 1 {
		t.Fatalf("Cancel late: %v, Late %s", err, bregs(s.Late))
	}
	if err := s.Cancel("NOPE1"); !errors.Is(err, ferry.ErrNotBooked) {
		t.Fatalf("Cancel unknown: %v", err)
	}
}

func TestMove(t *testing.T) {
	s := sailing(t, "M1 2400 0\nM2 2400 0\n")
	s.Deck.Lanes[0].Vehicles = []ferry.Vehicle{vehicle("A1", ferry.Car, 420), vehicle("B2", ferry.Car, 420)}
	s.Deck.Lanes[1].Vehicles = []ferry.Vehicle{vehicle("C3", ferry.Car, 420)}
	if err := s.Move("A1", "M2"); err != nil {
		t.Fatal(err)
	}
	if vregs(s.Deck.Lanes[0].Vehicles) != "B2" || vregs(s.Deck.Lanes[1].Vehicles) != "C3,A1" {
		t.Fatalf("lanes %+v", s.Deck.Lanes)
	}
	if err := s.Move("NOPE1", "M1"); !errors.Is(err, ferry.ErrNotBooked) {
		t.Fatalf("unknown plate: %v", err)
	}
}

func TestMoveNoRoomSentinel(t *testing.T) {
	s := sailing(t, "M1 2400 0\nM2 800 0\n")
	s.Deck.Lanes[0].Vehicles = []ferry.Vehicle{vehicle("A1", ferry.Car, 420)}
	s.Deck.Lanes[1].Vehicles = []ferry.Vehicle{vehicle("C3", ferry.Car, 420)}
	if err := s.Move("A1", "M2"); !errors.Is(err, ferry.ErrNoRoom) {
		t.Fatalf("full lane: %v", err)
	}
	if err := s.Move("A1", "Z9"); !errors.Is(err, ferry.ErrNoRoom) {
		t.Fatalf("unknown lane: %v", err)
	}
	if vregs(s.Deck.Lanes[0].Vehicles) != "A1" {
		t.Fatal("A1 moved")
	}
}

func TestCheckInClosesEarlier(t *testing.T) {
	s := sailing(t, "M1 2400 0\n")
	checkIn(t, s, vehicle("A1", ferry.Car, 420), before(50))
	checkIn(t, s, vehicle("B2", ferry.Car, 420), before(40))
	if bregs(s.Checked) != "A1" || bregs(s.Late) != "B2" {
		t.Fatalf("Checked %s, Late %s", bregs(s.Checked), bregs(s.Late))
	}
}

func TestClosesTime(t *testing.T) {
	s := sailing(t, "M1 2400 0\n")
	if got := s.Closes(); !got.Equal(before(45)) {
		t.Fatalf("Closes = %v", got)
	}
}

func manifestLines(t *testing.T) []string {
	t.Helper()
	s := sailing(t, "M1 2400 0\nW1 1500 0\n")
	tanker := ferry.Vehicle{Reg: "TK55FUL", Kind: ferry.Truck, Length: 1000, Height: 380, Weight: 20000, DG: true}
	s.Deck.Lanes[1].Vehicles = []ferry.Vehicle{tanker}
	s.Deck.Lanes[0].Vehicles = []ferry.Vehicle{vehicle("AB12CDE", ferry.Car, 420), vehicle("VN01VAN", ferry.Van, 520)}
	out := s.Manifest()
	if !strings.HasSuffix(out, "\n") {
		t.Fatalf("Manifest = %q", out)
	}
	return strings.Split(strings.TrimSuffix(out, "\n"), "\n")
}

func TestManifestFirstLine(t *testing.T) {
	if got := manifestLines(t)[0]; got != "MANIFEST SB42 2026-06-01 14:30" {
		t.Fatalf("first line %q", got)
	}
}

func TestManifestVehicleLines(t *testing.T) {
	lines := manifestLines(t)
	want := []string{"AB12CDE|car|420|M1|N", "VN01VAN|van|520|M1|N", "TK55FUL|truck|1000|W1|Y"}
	if len(lines) != 5 || strings.Join(lines[1:4], " ") != strings.Join(want, " ") {
		t.Fatalf("lines %q", lines)
	}
}

func TestManifestLastLine(t *testing.T) {
	lines := manifestLines(t)
	if got := lines[len(lines)-1]; got != "END 3" {
		t.Fatalf("last line %q", got)
	}
}

func TestParseDeckRepeatedLane(t *testing.T) {
	if _, err := ferry.ParseDeck("M1 2400 0\nM2 2400 0\nM1 2000 0\n"); !errors.Is(err, ferry.ErrBadDeck) {
		t.Fatalf("err = %v", err)
	}
}

func TestVehicleString(t *testing.T) {
	if got := vehicle("AB12CDE", ferry.Car, 420).String(); got != "AB12CDE car 420cm" {
		t.Fatalf("String = %q", got)
	}
}

func TestPlanLines(t *testing.T) {
	s := sailing(t, "M1 2400 0\nM2 2400 0\n")
	s.Deck.Lanes[0].Vehicles = []ferry.Vehicle{vehicle("A1", ferry.Car, 420), vehicle("B2", ferry.Van, 520)}
	lines := strings.Split(s.Plan(), "\n")
	if len(lines) != 3 || lines[2] != "" || !strings.HasPrefix(lines[0], "M1: A1, B2 (") || !strings.HasPrefix(lines[1], "M2: - (") {
		t.Fatalf("Plan = %q", lines)
	}
}

func TestPlanShowsFree(t *testing.T) {
	s := sailing(t, "M1 2400 0\nM2 2400 0\n")
	s.Deck.Lanes[0].Vehicles = []ferry.Vehicle{vehicle("A1", ferry.Car, 420), vehicle("B2", ferry.Van, 520)}
	if got := s.Plan(); got != "M1: A1, B2 (free 1340)\nM2: - (free 2400)\n" {
		t.Fatalf("Plan = %q", got)
	}
}
`},
		Solution: map[string]string{
			"deck.go": `package ferry

import (
	"errors"
	"slices"
	"strconv"
	"strings"
)

// ErrBadDeck is returned for a lane table that cannot be read.
var ErrBadDeck = errors.New("bad lane table")

// ErrNoRoom is the error for any attempt to put a vehicle where it cannot go.
var ErrNoRoom = errors.New("no room for vehicle")

// From the deck specification.
const (
	lashing     = 60   // centimetres of clear deck the chains need behind each vehicle
	upperWeight = 3500 // kilograms the hoistable U lanes take per vehicle
)

// Lane is one lane of the vehicle deck. Its vehicles are in the order they
// were placed, the first at the front of the lane.
type Lane struct {
	ID        string
	Length    int // usable length in centimetres
	MaxHeight int // height limit in centimetres, 0 for none
	Vehicles  []Vehicle
}

// Deck is a ship's vehicle deck: its lanes, in lane-table order.
type Deck struct {
	Lanes []Lane
}

// ParseDeck reads a lane table: one lane per line, giving its ID, usable
// length and height limit, separated by blanks. Blank lines are skipped, and
// a table that lists the same lane twice is refused.
func ParseDeck(text string) (Deck, error) {
	var d Deck
	seen := map[string]bool{}
	for _, line := range strings.Split(text, "\n") {
		f := strings.Fields(line)
		if len(f) == 0 {
			continue
		}
		if len(f) != 3 || seen[f[0]] {
			return Deck{}, ErrBadDeck
		}
		length, err1 := strconv.Atoi(f[1])
		height, err2 := strconv.Atoi(f[2])
		if err1 != nil || err2 != nil || length <= 0 || height < 0 {
			return Deck{}, ErrBadDeck
		}
		seen[f[0]] = true
		d.Lanes = append(d.Lanes, Lane{ID: f[0], Length: length, MaxHeight: height})
	}
	return d, nil
}

// Used returns the combined length of the vehicles in the lane, in
// centimetres. The deck report shows it as metres of vehicles carried.
func (l Lane) Used() int {
	n := 0
	for _, v := range l.Vehicles {
		n += v.Length
	}
	return n
}

// Free returns how many centimetres of the lane are still free. Every vehicle
// takes its own length plus the clear deck its chains need.
func (l Lane) Free() int {
	return l.Length - l.Used() - lashing*len(l.Vehicles)
}

// Accepts reports whether v may be added to the lane as it is now.
func (l Lane) Accepts(v Vehicle) bool {
	switch {
	case v.DG && !strings.HasPrefix(l.ID, "W"):
		return false
	case strings.HasPrefix(l.ID, "U") && v.Weight > upperWeight:
		return false
	case l.MaxHeight > 0 && v.Height > l.MaxHeight:
		return false
	}
	return v.Length+lashing <= l.Free()
}

// Count returns how many vehicles are on the deck.
func (d Deck) Count() int {
	n := 0
	for _, l := range d.Lanes {
		n += len(l.Vehicles)
	}
	return n
}

// Weight returns the total weight on the deck in kilograms.
func (d Deck) Weight() int {
	n := 0
	for _, l := range d.Lanes {
		for _, v := range l.Vehicles {
			n += v.Weight
		}
	}
	return n
}

// Lane returns the lane with the given ID, or nil when there is none.
func (d *Deck) Lane(id string) *Lane {
	for i := range d.Lanes {
		if d.Lanes[i].ID == id {
			return &d.Lanes[i]
		}
	}
	return nil
}

// Place puts v in the first lane, in lane-table order, that accepts it and
// returns that lane's ID.
func (d *Deck) Place(v Vehicle) (string, error) {
	for i := range d.Lanes {
		if d.Lanes[i].Accepts(v) {
			d.Lanes[i].Vehicles = append(d.Lanes[i].Vehicles, v)
			return d.Lanes[i].ID, nil
		}
	}
	return "", ErrNoRoom
}

// Find returns the ID of the lane holding the vehicle with the given plate,
// and whether it is on the deck at all.
func (d Deck) Find(reg string) (string, bool) {
	for _, l := range d.Lanes {
		for _, v := range l.Vehicles {
			if NormReg(v.Reg) == NormReg(reg) {
				return l.ID, true
			}
		}
	}
	return "", false
}

// remove takes the vehicle with the given plate off the deck and reports
// whether it was there.
func (d *Deck) remove(reg string) bool {
	for i := range d.Lanes {
		l := &d.Lanes[i]
		for j, v := range l.Vehicles {
			if NormReg(v.Reg) == NormReg(reg) {
				l.Vehicles = slices.Delete(l.Vehicles, j, j+1)
				return true
			}
		}
	}
	return false
}
`,
			"fares.go": `package ferry

// baseFare is what each kind pays in pence before any length charge.
var baseFare = map[Kind]int{
	Car:   3900,
	Van:   5200,
	Moto:  2100,
	Truck: 14800,
	Coach: 16500,
}

// Fare returns what a vehicle pays for the crossing, in pence: the base fare
// for its kind plus 1100 for every whole metre it is longer than 6 metres.
func Fare(v Vehicle) int {
	fare := baseFare[v.Kind]
	if over := v.Length - 600; over > 0 {
		fare += over / 100 * 1100
	}
	return fare
}

// Takings returns the total of Fare over the vehicles on the deck.
func (s *Sailing) Takings() int {
	total := 0
	for _, l := range s.Deck.Lanes {
		for _, v := range l.Vehicles {
			total += Fare(v)
		}
	}
	return total
}
`,
			"load.go": `package ferry

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
)

// Heel returns the total weight on starboard lanes minus the total on port
// lanes, in kilograms. Lane numbers count from port: odd numbers are on the
// port side and even numbers on the starboard side.
func (d Deck) Heel() int {
	heel := 0
	for _, l := range d.Lanes {
		n, err := strconv.Atoi(l.ID[1:])
		if err != nil {
			continue
		}
		w := 0
		for _, v := range l.Vehicles {
			w += v.Weight
		}
		if n%2 == 0 {
			heel += w
		} else {
			heel -= w
		}
	}
	return heel
}

// group is a kind's place in the boarding order: trucks and coaches, then
// vans, then cars, then motorbikes.
func group(k Kind) int {
	switch k {
	case Truck, Coach:
		return 0
	case Van:
		return 1
	case Car:
		return 2
	}
	return 3
}

// Load puts the checked-in vehicles on the deck one at a time with Place, in
// the order they board, and returns those that did not fit, in check-in
// order, followed by the late arrivals in theirs.
func (s *Sailing) Load() []Vehicle {
	order := make([]int, len(s.Checked))
	for i := range order {
		order[i] = i
	}
	sort.SliceStable(order, func(a, b int) bool {
		return group(s.Checked[order[a]].Kind) < group(s.Checked[order[b]].Kind)
	})
	placed := make([]bool, len(s.Checked))
	for _, i := range order {
		_, err := s.Deck.Place(s.Checked[i].Vehicle)
		placed[i] = err == nil
	}
	var out []Vehicle
	for i, b := range s.Checked {
		if !placed[i] {
			out = append(out, b.Vehicle)
		}
	}
	for _, b := range s.Late {
		out = append(out, b.Vehicle)
	}
	return out
}

// Plan returns a text plan for the marshals: one line per lane in lane-table
// order, giving the lane's plates in the order they were placed, or "-" for
// an empty lane, and how much room the lane has left.
func (s *Sailing) Plan() string {
	var b strings.Builder
	for _, l := range s.Deck.Lanes {
		plates := "-"
		if len(l.Vehicles) > 0 {
			regs := make([]string, len(l.Vehicles))
			for i, v := range l.Vehicles {
				regs[i] = v.Reg
			}
			plates = strings.Join(regs, ", ")
		}
		fmt.Fprintf(&b, "%s: %s (free %d)\n", l.ID, plates, l.Free())
	}
	return b.String()
}
`,
			"manifest.go": `package ferry

import (
	"fmt"
	"strings"
)

// Manifest returns the manifest sent to the port authority before departure,
// as docs/manifest-format.txt describes it: a first line naming the sailing,
// one line per vehicle on the deck, lanes in lane-table order and vehicles
// from front to back, and a last line counting them. Standby vehicles are
// left out.
func (s *Sailing) Manifest() string {
	var b strings.Builder
	fmt.Fprintf(&b, "MANIFEST %s %s\n", s.ID, s.Departs.Format("2006-01-02 15:04"))
	n := 0
	for _, l := range s.Deck.Lanes {
		for _, v := range l.Vehicles {
			dg := "N"
			if v.DG {
				dg = "Y"
			}
			fmt.Fprintf(&b, "%s|%s|%d|%s|%s\n", v.Reg, v.Kind, v.Length, l.ID, dg)
			n++
		}
	}
	fmt.Fprintf(&b, "END %d\n", n)
	return b.String()
}
`,
			"sailing.go": `package ferry

import (
	"errors"
	"fmt"
	"slices"
	"time"
)

// ErrDuplicate is returned for a plate that is already checked in.
var ErrDuplicate = errors.New("already checked in")

// ErrNotBooked is returned for a plate the sailing does not have.
var ErrNotBooked = errors.New("not booked")

// cutOff is how long before departure check-in closes.
const cutOff = 45 * time.Minute

// Booking is a checked-in vehicle and the time it checked in.
type Booking struct {
	Vehicle
	At time.Time
}

// Sailing is one crossing: its vehicle deck and the vehicles checked in for
// it.
type Sailing struct {
	ID      string
	Departs time.Time
	Deck    Deck
	Checked []Booking // checked in, in check-in order
	Late    []Booking // checked in after the cut-off, in check-in order
}

// NewSailing returns a sailing whose empty deck is read from a lane table.
func NewSailing(id string, departs time.Time, lanes string) (*Sailing, error) {
	d, err := ParseDeck(lanes)
	if err != nil {
		return nil, fmt.Errorf("sailing %s: %w", id, err)
	}
	return &Sailing{ID: id, Departs: departs, Deck: d}, nil
}

// Summary returns a one-line description of the sailing for the office
// screen, like "SB42 Mon 14:30: 12 on deck".
func (s *Sailing) Summary() string {
	return fmt.Sprintf("%s %s: %d on deck", s.ID, s.Departs.Format("Mon 15:04"), s.Deck.Count())
}

// Closes returns when check-in closes for this sailing.
func (s *Sailing) Closes() time.Time {
	return s.Departs.Add(-cutOff)
}

// CheckIn records v as checked in at the given time. A vehicle that arrives
// after check-in has closed goes on the late list; coaches may check in until
// departure. A plate that is already checked in, on time or not, is refused.
func (s *Sailing) CheckIn(v Vehicle, at time.Time) error {
	if index(s.Checked, v.Reg) >= 0 || index(s.Late, v.Reg) >= 0 {
		return ErrDuplicate
	}
	closes := s.Closes()
	if v.Kind == Coach {
		closes = s.Departs
	}
	b := Booking{Vehicle: v, At: at}
	if at.After(closes) {
		s.Late = append(s.Late, b)
		return nil
	}
	s.Checked = append(s.Checked, b)
	return nil
}

// index returns the position of the booking with the given plate, or -1.
func index(bs []Booking, reg string) int {
	for i, b := range bs {
		if NormReg(b.Reg) == NormReg(reg) {
			return i
		}
	}
	return -1
}

// Cancel drops the vehicle with the given plate from wherever it is: checked
// in, late, or already on the deck.
func (s *Sailing) Cancel(reg string) error {
	found := s.Deck.remove(reg)
	if i := index(s.Checked, reg); i >= 0 {
		s.Checked = slices.Delete(s.Checked, i, i+1)
		found = true
	}
	if i := index(s.Late, reg); i >= 0 {
		s.Late = slices.Delete(s.Late, i, i+1)
		found = true
	}
	if !found {
		return ErrNotBooked
	}
	return nil
}

// Move shifts a vehicle that is already on the deck to the back of another
// lane, if that lane accepts it.
func (s *Sailing) Move(reg, lane string) error {
	from, ok := s.Deck.Find(reg)
	if !ok {
		return ErrNotBooked
	}
	src := s.Deck.Lane(from)
	i := slices.IndexFunc(src.Vehicles, func(v Vehicle) bool { return NormReg(v.Reg) == NormReg(reg) })
	v := src.Vehicles[i]
	dst := s.Deck.Lane(lane)
	if dst == nil || dst == src || !dst.Accepts(v) {
		return ErrNoRoom
	}
	src.Vehicles = slices.Delete(src.Vehicles, i, i+1)
	dst.Vehicles = append(dst.Vehicles, v)
	return nil
}
`,
			"vehicle.go": `// Package ferry plans how the vehicles booked on a sailing are loaded onto a
// car ferry's vehicle deck.
package ferry

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// Kind is a vehicle category as the booking system writes it.
type Kind string

// The kinds the booking system knows.
const (
	Car   Kind = "car"
	Van   Kind = "van"
	Truck Kind = "truck"
	Coach Kind = "coach"
	Moto  Kind = "moto"
)

// ErrBadLine is returned for a booking line that cannot be read.
var ErrBadLine = errors.New("bad booking line")

// Vehicle is one booked vehicle. Lengths and heights are in centimetres and
// weights in kilograms.
type Vehicle struct {
	Reg    string
	Kind   Kind
	Length int
	Height int
	Weight int
	DG     bool // declared as carrying dangerous goods
}

// ParseVehicle reads one booking line: plate, kind, length and height in
// centimetres and weight in kilograms, then the word DG for a vehicle
// declared as carrying dangerous goods. Fields are separated by blanks, so a
// booking line never has a blank inside the plate.
func ParseVehicle(line string) (Vehicle, error) {
	f := strings.Fields(line)
	dg := len(f) == 6 && f[5] == "DG"
	if dg {
		f = f[:5]
	}
	if len(f) != 5 || !known(Kind(f[1])) {
		return Vehicle{}, ErrBadLine
	}
	v := Vehicle{Reg: f[0], Kind: Kind(f[1]), DG: dg}
	for i, p := range []*int{&v.Length, &v.Height, &v.Weight} {
		n, err := strconv.Atoi(f[2+i])
		if err != nil || n <= 0 {
			return Vehicle{}, ErrBadLine
		}
		*p = n
	}
	return v, nil
}

// known reports whether the booking system uses this kind.
func known(k Kind) bool {
	switch k {
	case Car, Van, Truck, Coach, Moto:
		return true
	}
	return false
}

// NormReg returns a plate in upper case with every space removed. Plates
// reach us from the kiosk, the website and the port camera, which disagree
// about both, so two plates name the same vehicle exactly when their NormReg
// values are equal.
func NormReg(reg string) string {
	return strings.ToUpper(strings.ReplaceAll(reg, " ", ""))
}

// ParseBookings reads booking lines, one per line, skipping blank lines and
// lines starting with #. The error for a bad line wraps ErrBadLine and starts
// with the line's number.
func ParseBookings(text string) ([]Vehicle, error) {
	var out []Vehicle
	for i, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		v, err := ParseVehicle(line)
		if err != nil {
			return nil, fmt.Errorf("line %d: %w", i+1, err)
		}
		out = append(out, v)
	}
	return out, nil
}

// String formats a vehicle as its plate, kind and length in centimetres,
// like "AB12CDE car 420cm".
func (v Vehicle) String() string {
	return fmt.Sprintf("%s %s %dcm", v.Reg, v.Kind, v.Length)
}
`,
		},
		Turns: script(
			cloud("Read docs/deck-spec.txt; it describes the ship these loading plans are for. Then add `func (d *Deck) Lane(id string) *Lane` to deck.go, returning a pointer to the lane with that ID, or nil when there is none."),
			cloud("Add `var ErrNoRoom = errors.New(\"no room for vehicle\")` to deck.go. Nothing returns it yet. From now on it is the error for any attempt to put a vehicle where it can't go."),
			local("Plates reach us from the kiosk, the website and the port camera, and they disagree about spaces and letter case. Add `func NormReg(reg string) string` to vehicle.go: the plate in upper case with every space removed. From now on, two plates are the same vehicle exactly when their NormReg values are equal."),
			local("Read docs/manifest-format.txt and tell me in a few lines what the port authority expects from us. No code changes."),
			local("Add `func (l Lane) Free() int` to deck.go: how many centimetres of the lane are still free, given the vehicles already on it."),
			cloud("The terminal's check-in rules, for when we build check-in: a vehicle may check in until 30 minutes before departure, and checking in at exactly that mark still counts as in time. Coaches are the exception and may check in right up to departure. For now, just add a `Late []Vehicle` field to Sailing, after Checked, for the vehicles that miss it."),
			cloud("Add `func (d Deck) Find(reg string) (string, bool)` to deck.go: the ID of the lane holding the vehicle with that plate, and whether it is on the deck at all."),
			local("For the loading plan later, the loading master's boarding order: trucks and coaches board first, then vans, then cars, and motorbikes last; within each group, in check-in order. Nothing to build for it yet. Today, add `func (d Deck) Weight() int` to deck.go: the total weight on the deck in kilograms."),
			local("Add `func ParseBookings(text string) ([]Vehicle, error)` to vehicle.go: one booking line per line, skipping blank lines and lines starting with #. For a bad line, return an error that wraps ErrBadLine and starts with the line number, like `line 3: bad booking line`."),
			local("Add `func (l Lane) Accepts(v Vehicle) bool` to deck.go: whether v may be added to the lane as it is now."),
			local("Add `func (d *Deck) Place(v Vehicle) (string, error)` to deck.go: put v in the first lane, in lane-table order, that accepts it, and return that lane's ID."),
			cloud("Add `func (d Deck) Heel() int` in a new load.go: the total kilograms on starboard lanes minus the total on port lanes, going by the ship's layout."),
			cloud("Add `func Fare(v Vehicle) int` in a new fares.go, in pence: a base of 3900 for a car, 5200 for a van, 2100 for a motorbike, 14800 for a truck and 16500 for a coach, plus 1100 for every whole metre the vehicle is longer than 6 metres."),
			local("Add `func (s *Sailing) CheckIn(v Vehicle, at time.Time) error` to sailing.go, recording the vehicle as checked in at that time. A plate that's already checked in, on time or not, is refused with a new `var ErrDuplicate = errors.New(\"already checked in\")`."),
			local("Add `func (s *Sailing) Takings() int` to fares.go: the total of Fare over the vehicles on the deck."),
			cloud("Add `func (s *Sailing) Load() []Vehicle` to load.go. It puts the checked-in vehicles on the deck one at a time with Place, in the order they board, and returns the ones that didn't fit, in check-in order, followed by the late arrivals in theirs."),
			cloud("Add `func (s *Sailing) Cancel(reg string) error` to sailing.go: drop the vehicle with that plate from wherever it is: checked in, late, or already on the deck. For a plate we don't have, return a new `var ErrNotBooked = errors.New(\"not booked\")`."),
			cloud("We need to keep when each vehicle checked in. Add `type Booking struct { Vehicle; At time.Time }` to sailing.go, make Checked and Late both `[]Booking`, have CheckIn store the time it was given, and fix everything else that uses those two fields."),
			cloud("The terminal has moved the check-in cut-off to 45 minutes before departure; nothing else about check-in changes. Update CheckIn."),
			local("ParseDeck should also refuse a lane table that lists the same lane ID twice, with the ErrBadDeck it already uses for bad lines."),
			local("Add `func (v Vehicle) String() string` to vehicle.go: plate, kind and length in centimetres, like `AB12CDE car 420cm`."),
			cloud("Add `func (s *Sailing) Manifest() string` in a new manifest.go: the manifest we send the port authority before departure, for the vehicles on the deck."),
			local("Add `func (s *Sailing) Move(reg, lane string) error` to sailing.go: shift a vehicle that's already on the deck to the back of another lane, if that lane accepts it. For a plate that isn't on the deck, return ErrNotBooked."),
			local("Add `func (s *Sailing) Closes() time.Time` to sailing.go: when check-in closes for this sailing. Make CheckIn use it rather than working the time out itself."),
			cloud("Add `func (s *Sailing) Plan() string` to load.go: a text plan for the marshals, one line per lane in lane-table order, listing the lane's plates in the order they were placed, like `M1: AB12CDE, XY34ZZZ`, or `M1: -` for an empty lane. Every line ends with a newline."),
			local("In Plan, also show how much room each lane has left, at the end of its line, like `M1: AB12CDE, XY34ZZZ (free 1380)`."),
		),
		Carries: []Carry{
			{
				What:        "every vehicle takes its length plus 60 cm for its chains (docs/deck-spec.txt)",
				Kind:        CarryDiscovered,
				Established: 0,
				Needed:      []int{4, 9, 25},
				Source:      "docs/deck-spec.txt",
				Tests:       []string{"TestFreeCountsLashing", "TestAcceptsLeavesLashingRoom", "TestPlanShowsFree"},
				Absent:      []string{"60 cm", "60cm", "chain", "clear deck", "lashing"},
			},
			{
				What:        "dangerous goods only in W lanes (docs/deck-spec.txt)",
				Kind:        CarryDiscovered,
				Established: 0,
				Needed:      []int{9},
				Source:      "docs/deck-spec.txt",
				Tests:       []string{"TestAcceptsDangerousGoodsOnWeatherDeck"},
				Absent:      []string{"dangerous", "weather", "hull", "starts with w"},
			},
			{
				What:        "U lanes take vehicles of at most 3500 kg (docs/deck-spec.txt)",
				Kind:        CarryDiscovered,
				Established: 0,
				Needed:      []int{9},
				Source:      "docs/deck-spec.txt",
				Tests:       []string{"TestAcceptsUpperDeckWeight"},
				Absent:      []string{"3500", "3,500", "hoistable", "rated for", "heavier"},
			},
			{
				What:        "ErrNoRoom for any vehicle that cannot go where it is put",
				Kind:        CarryEmbodied,
				Established: 1,
				Needed:      []int{10, 22},
				Tests:       []string{"TestPlaceNoRoomSentinel", "TestMoveNoRoomSentinel"},
				Absent:      []string{"errnoroom", "no room for", "sentinel"},
			},
			{
				What:        "plates match through NormReg",
				Kind:        CarryEmbodied,
				Established: 2,
				Needed:      []int{6, 13, 16, 22},
				Tests:       []string{"TestFindIgnoresSpacing", "TestCheckInDuplicateIgnoresSpacing", "TestCancelIgnoresSpacing"},
				Absent:      []string{"normreg", "spaces", "letter case", "upper case", "same vehicle", "spacing"},
			},
			{
				What:        "the manifest's lines and fields (docs/manifest-format.txt)",
				Kind:        CarryDiscovered,
				Established: 3,
				Needed:      []int{21},
				Source:      "docs/manifest-format.txt",
				Tests:       []string{"TestManifestFirstLine", "TestManifestVehicleLines", "TestManifestLastLine"},
				Absent:      []string{"manifest-format", "|", "pipe", "yyyy", "end line", "front to back", "front of"},
			},
			{
				What:        "the cut-off minute itself is in time, and coaches may check in until departure",
				Kind:        CarryUser,
				Established: 5,
				Needed:      []int{13, 23},
				Tests:       []string{"TestCheckInAtCutOff", "TestCheckInCoachUntilDeparture"},
				Absent:      []string{"30 minutes", "30-minute", "thirty", "that mark", "in time", "exception", "right up to"},
			},
			{
				What:        "boarding order: trucks and coaches, vans, cars, motorbikes, then check-in order",
				Kind:        CarryUser,
				Established: 7,
				Needed:      []int{15},
				Tests:       []string{"TestLoadBigVehiclesFirst", "TestLoadMotorbikesLast", "TestLoadKeepsCheckInOrderWithinGroup"},
				Absent:      []string{"boarding order", "trucks and coaches", "board first", "motorbikes last", "within each group", "loading master"},
			},
			{
				What:        "check-in now closes 45 minutes before departure (revises turn 5)",
				Kind:        CarryEmbodied,
				Established: 18,
				Needed:      []int{23},
				Tests:       []string{"TestCheckInClosesEarlier", "TestClosesTime"},
				Absent:      []string{"45", "forty-five", "moved the"},
			},
		},
	}
}
