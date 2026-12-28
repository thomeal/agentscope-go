package s2

func long3C03() Task {
	return Task{
		ID:     "s2-long3-c03-toll-billing",
		Set:    "long",
		System: system("a toll road's billing system"),
		Turns: script(
			cloud("Add `var ErrUnknownGantry = errors.New(\"unknown gantry\")` to network.go. Nothing returns it yet. From now on it is the error for anything that names a gantry the network does not have."),
			local("Read docs/tariff.txt; this package will bill trips by it. Tell me in a few lines what decides what a trip costs. No code changes."),
			local("A rule for when we group reads into trips: a read of a vehicle more than 40 minutes after its previous read starts a new trip. Nothing groups reads yet. Today, add `func (n Network) Distance(from, to string) (int, error)` to network.go: the metres between two gantries, in either order."),
			local("Add `func (n Network) Gantries() []string` to network.go: the gantry IDs in order along the road."),
			cloud("A billing rule for later: when the gantries of one trip measure different classes, the trip is charged at the lowest of them, because the lasers count tow bars and roof boxes as length. Nothing charges yet. Today, add `func ParseFeed(text string) ([]Read, error)` to read.go: one read per line, skipping blank lines, sorted by time with ties kept in feed order. A bad line's error wraps the underlying one and starts with its line number, like `line 3: bad gantry read`."),
			cloud("Another rule for later: a trip that joins the road in a peak window pays a quarter more on the distance part of its charge, added before that part is rounded; fixed fees are not marked up. Nothing charges yet. Today, add `func (reg Register) Owner(r Read) (string, bool)` to account.go: the ID of the account a read belongs to. A read with a tag belongs only to the account holding that tag; one without, to the account holding its plate."),
			local("Add `func (r Read) Key() string` to read.go: how billing tells vehicles apart. It is the read's tag when it has one, and otherwise `plate:` followed by the plate."),
			local("Add `func Euros(cents int) string` in a new money.go: an amount of cents written as euros with two decimals, like `0.07`, `1.50` or `12.00`."),
			local("Read docs/statement.txt, the layout of the monthly statements we will send account holders, and tell me briefly what it asks for. No code changes."),
			cloud("Add `func Peak(at time.Time) bool` in a new charge.go: whether a moment falls in one of the tariff's peak windows."),
			cloud("Add `type Trip struct { Key string; Reads []Read }` and `func Trips(reads []Read) []Trip` in a new trip.go: the reads grouped into trips by Key and split the way I said, each trip's reads in time order, and the trips sorted by their first read's time, then by key."),
			local("Add `func (t Trip) Entry() Read`, `func (t Trip) Exit() Read` and `func (t Trip) Route() string` to trip.go: the trip's first read, its last read, and its entry and exit gantries joined by `>`, like `G01>G05`."),
			local("Add `func (t Trip) Class() int` to trip.go: the class the trip is charged at."),
			cloud("Add `func Charge(t Trip, n Network) (int, error)` to charge.go: what the trip costs in cents under the tariff, leaving out any peak premium for now. A trip whose first and last reads are at the same gantry costs nothing."),
			cloud("ParseRead keeps the feed's `-` as the tag of a read without one, while reads built in code leave Tag empty, so the code tests for both. Add `func (r Read) Tagged() bool` to read.go, make ParseRead store an empty Tag for `-`, and use Tagged everywhere the code asks whether a read has a tag."),
			local("Charge should now include the peak premium."),
			local("Add `func (n Network) Check(reads []Read) error` to network.go: nil when the network has the gantry of every read, otherwise the error for the first read whose gantry it lacks."),
			cloud("Add `func Bill(trips []Trip, n Network, reg Register) (map[string][]Trip, []Trip)` in a new bill.go: each account's trips, going by the owner of a trip's first read, and, in input order, the trips that cannot be billed because no account owns them or Charge refuses them. Trips that cost nothing go in neither."),
			cloud("Add `func (n Network) Passed(t Trip) ([]string, error)` in a new route.go: the gantries the trip went past, entry and exit included, in the order it went past them."),
			local("News from the operator: once statements go out, the peak premium rises to a half. Leave Charge as it is until then. Today, add `func (t Trip) Duration() time.Duration` to trip.go: the time from the trip's first read to its last."),
			local("Add `func (reg Register) Find(id string) (Account, bool)` to account.go: the account with that ID."),
			cloud("Add `func (n Network) Missed(t Trip) []string` to route.go: the gantries the trip went past without being read there, in the order it went past them, or nil when Passed returns an error."),
			local("Add `func Month(trips []Trip, month time.Time) []Trip` to trip.go: the trips whose first read falls in month's calendar month, keeping their order."),
			cloud("Add `func (n Network) Driven(t Trip) (int, error)` to route.go: the metres from each of the trip's reads to the next, added up. It exceeds Distance when a vehicle turned back at a service area."),
			local("Add `func (t Trip) Plates() []string` to trip.go: the distinct plates the trip's reads saw, in the order first seen."),
			cloud("Statements start going out with this change. Add `func Statement(id string, month time.Time, trips []Trip, n Network) (string, error)` in a new statement.go: account id's statement for month's calendar month, from trips already known to be that account's. Leave out trips that started in other months and trips that cost nothing."),
			local("In ParseRegister, refuse with ErrBadRegister an account line that has no tags and no plates."),
			cloud("Add `func Summary(accounts map[string][]Trip, n Network) (string, error)` to bill.go: one line per account, sorted by ID, giving the ID, its number of trips and the sum of their charges in euros, like `A-1001 3 12.40`, each line ending in a newline."),
		),
		Files: map[string]string{
			"account.go": `package tolls

import (
	"errors"
	"strings"
)

// ErrBadRegister is returned for an account register that cannot be read.
var ErrBadRegister = errors.New("bad account register")

// Account is one customer of the road, with the tags and plates registered to it.
type Account struct {
	ID     string
	Tags   []string
	Plates []string
}

// Register is every account the operator knows, in the order the register lists
// them.
type Register []Account

// ParseRegister reads the account register: one account per line, its ID and then
// its tags and plates, separated by blanks. A tag is written tag=ID and a plate
// plate=PLATE, like "A-1001 tag=T88213 plate=AB12CDE". Blank lines are skipped,
// and a line with any other item is refused.
func ParseRegister(text string) (Register, error) {
	var reg Register
	for _, line := range strings.Split(text, "\n") {
		f := strings.Fields(line)
		if len(f) == 0 {
			continue
		}
		acc := Account{ID: f[0]}
		for _, item := range f[1:] {
			kind, value, ok := strings.Cut(item, "=")
			switch {
			case !ok || value == "":
				return nil, ErrBadRegister
			case kind == "tag":
				acc.Tags = append(acc.Tags, value)
			case kind == "plate":
				acc.Plates = append(acc.Plates, value)
			default:
				return nil, ErrBadRegister
			}
		}
		reg = append(reg, acc)
	}
	return reg, nil
}

// String writes the account back as a register line.
func (a Account) String() string {
	items := []string{a.ID}
	for _, tag := range a.Tags {
		items = append(items, "tag="+tag)
	}
	for _, plate := range a.Plates {
		items = append(items, "plate="+plate)
	}
	return strings.Join(items, " ")
}
`,
			"account_test.go": `package tolls

import (
	"errors"
	"testing"
)

func TestParseRegisterLines(t *testing.T) {
	reg, err := ParseRegister("A-1001 tag=T88213 plate=AB12CDE\n\nA-1002 plate=KX70LMN plate=KX70LMP\n")
	if err != nil {
		t.Fatal(err)
	}
	if len(reg) != 2 || reg[0].ID != "A-1001" || len(reg[1].Plates) != 2 {
		t.Fatalf("got %+v", reg)
	}
	if got := reg[0].String(); got != "A-1001 tag=T88213 plate=AB12CDE" {
		t.Errorf("String = %q", got)
	}
}

func TestParseRegisterRefuses(t *testing.T) {
	for _, text := range []string{
		"A-1001 T88213",
		"A-1001 tag=",
		"A-1001 card=4400",
	} {
		if _, err := ParseRegister(text); !errors.Is(err, ErrBadRegister) {
			t.Errorf("%q: %v", text, err)
		}
	}
}
`,
			"docs/statement.txt": `Account statements

A statement lists the trips of one account for one month, as plain text.

The first line is the word STATEMENT, the account ID and the month written
as YYYY-MM, separated by single spaces.

Then comes one line per trip, in the order the trips started, with four
fields separated by single spaces:

    the day of the month and the time the trip started, as DD HH:MM
    the route, the entry and exit gantry IDs joined by ">", like G01>G05
    the distance in kilometres with one decimal, rounded to the nearest
    100 metres, with halves going up
    the charge in euros with two decimals, like 1.50

The last line is the word TOTAL and the sum of the charges, in euros with
two decimals, separated by a single space.

Every line ends with a newline.
`,
			"docs/tariff.txt": `A9 Express: tariff

Every trip is charged on its own, in euro cents. A trip's charge comes
from its distance and the class of its vehicle:

    class 1  motorcycle             6 cents per km
    class 2  car, small van        12 cents per km
    class 3  large van, minibus    18 cents per km
    class 4  lorry, coach          31 cents per km

The distance is measured along the road between the gantry where the trip
joined and the gantry where it left, in metres, and charged pro rata. A
fraction of a cent is rounded up to the next whole cent.

A trip known only by its plate, with no tag, pays 75 cents more for the
camera match.

Every charged trip pays at least 150 cents, camera match included.

Peak windows
Monday to Friday, from 07:00 to 09:30 and from 16:00 to 18:30. The start
of a window is inside it and its end is not.

Payment
Tag accounts are debited monthly. Plate-only trips are invoiced to the
registered keeper and have 14 days to pay.
`,
			"go.mod": goMod,
			"network.go": `package tolls

import (
	"errors"
	"strconv"
	"strings"
)

// ErrBadNetwork is returned for a gantry table that cannot be read.
var ErrBadNetwork = errors.New("bad gantry table")

// Network maps each gantry ID to its position along the road, in metres from
// the road's start. The road has one carriageway in each direction, and both
// share the gantry positions.
type Network map[string]int

// ParseNetwork reads a gantry table: one gantry per line, its ID and its
// position in metres, separated by blanks. Blank lines are skipped. A table
// that repeats an ID or puts two gantries at one position is refused.
func ParseNetwork(text string) (Network, error) {
	n := Network{}
	taken := map[int]bool{}
	for _, line := range strings.Split(text, "\n") {
		f := strings.Fields(line)
		if len(f) == 0 {
			continue
		}
		if len(f) != 2 {
			return nil, ErrBadNetwork
		}
		pos, err := strconv.Atoi(f[1])
		if _, dup := n[f[0]]; err != nil || pos < 0 || dup || taken[pos] {
			return nil, ErrBadNetwork
		}
		n[f[0]] = pos
		taken[pos] = true
	}
	return n, nil
}

// Length returns the distance from the first gantry to the last, in metres.
func (n Network) Length() int {
	lo, hi, first := 0, 0, true
	for _, pos := range n {
		if first || pos < lo {
			lo = pos
		}
		if first || pos > hi {
			hi = pos
		}
		first = false
	}
	return hi - lo
}
`,
			"network_test.go": `package tolls

import (
	"errors"
	"testing"
)

func TestParseNetworkTable(t *testing.T) {
	n, err := ParseNetwork("G01 0\n\nG02 12000\nG03 25000\n")
	if err != nil {
		t.Fatal(err)
	}
	if len(n) != 3 || n["G02"] != 12000 || n["G03"] != 25000 {
		t.Fatalf("got %v", n)
	}
	if got := n.Length(); got != 25000 {
		t.Errorf("Length = %d", got)
	}
}

func TestParseNetworkRefuses(t *testing.T) {
	for _, text := range []string{
		"G01",
		"G01 0 1",
		"G01 x",
		"G01 -5",
		"G01 0\nG01 100",
		"G01 0\nG02 0",
	} {
		if _, err := ParseNetwork(text); !errors.Is(err, ErrBadNetwork) {
			t.Errorf("%q: %v", text, err)
		}
	}
}
`,
			"read.go": `// Package tolls turns the reads of a toll road's gantries into trips,
// charges and account statements.
package tolls

import (
	"errors"
	"strconv"
	"strings"
	"time"
)

// ErrBadRead is returned for a feed line that cannot be read.
var ErrBadRead = errors.New("bad gantry read")

// readLayout is how the gantry feed writes the time of a read. Times are the
// road's local time and are kept as the feed gives them.
const readLayout = "2006-01-02 15:04:05"

// Read is one sighting of a vehicle by a gantry.
type Read struct {
	Gantry string
	At     time.Time
	Plate  string
	Tag    string // transponder ID
	Class  int    // vehicle class as the gantry's lasers measured it
}

// ParseRead reads one line of a gantry feed: gantry ID, date, time, plate,
// tag and class, separated by blanks, like
// "G04 2026-05-11 07:42:10 AB12CDE T88213 2". The feed writes - for a tag
// when the vehicle had none.
func ParseRead(line string) (Read, error) {
	f := strings.Fields(line)
	if len(f) != 6 {
		return Read{}, ErrBadRead
	}
	at, err := time.Parse(readLayout, f[1]+" "+f[2])
	if err != nil {
		return Read{}, ErrBadRead
	}
	class, err := strconv.Atoi(f[5])
	if err != nil || class < 1 {
		return Read{}, ErrBadRead
	}
	return Read{Gantry: f[0], At: at, Plate: f[3], Tag: f[4], Class: class}, nil
}

// String writes the read back as a feed line.
func (r Read) String() string {
	tag := r.Tag
	if tag == "" {
		tag = "-"
	}
	return strings.Join([]string{r.Gantry, r.At.Format(readLayout), r.Plate, tag, strconv.Itoa(r.Class)}, " ")
}
`,
			"read_test.go": `package tolls

import (
	"errors"
	"testing"
	"time"
)

func TestParseReadFields(t *testing.T) {
	r, err := ParseRead("G04 2026-05-11 07:42:10 AB12CDE T88213 2")
	if err != nil {
		t.Fatal(err)
	}
	want := time.Date(2026, 5, 11, 7, 42, 10, 0, time.UTC)
	if r.Gantry != "G04" || !r.At.Equal(want) || r.Plate != "AB12CDE" || r.Tag != "T88213" || r.Class != 2 {
		t.Fatalf("got %+v", r)
	}
	if got := r.String(); got != "G04 2026-05-11 07:42:10 AB12CDE T88213 2" {
		t.Errorf("String = %q", got)
	}
}

func TestParseReadRefuses(t *testing.T) {
	for _, line := range []string{
		"",
		"G04 2026-05-11 07:42:10 AB12CDE T88213",
		"G04 2026-05-11 7h42 AB12CDE T88213 2",
		"G04 2026-05-11 07:42:10 AB12CDE T88213 two",
		"G04 2026-05-11 07:42:10 AB12CDE T88213 0",
	} {
		if _, err := ParseRead(line); !errors.Is(err, ErrBadRead) {
			t.Errorf("%q: %v", line, err)
		}
	}
}

func TestReadStringWithoutTag(t *testing.T) {
	r := Read{Gantry: "G01", At: time.Date(2026, 5, 11, 6, 5, 0, 0, time.UTC), Plate: "KX70LMN", Class: 1}
	if got := r.String(); got != "G01 2026-05-11 06:05:00 KX70LMN - 1" {
		t.Errorf("String = %q", got)
	}
}
`,
		},
		Hidden: map[string]string{hiddenName: `package tolls_test

import (
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	tolls "fixture"
)

var road = tolls.Network{"G01": 0, "G02": 12000, "G03": 25000, "G04": 41000, "G05": 58000, "G06": 60130, "G07": 62000}

// may is a moment in May 2026: the 11th is a Monday, the 13th a Wednesday and
// the 16th a Saturday.
func may(day, h, m int) time.Time { return time.Date(2026, 5, day, h, m, 0, 0, time.UTC) }

// rd builds a read of the car AB12CDE; an empty tag means it had none.
func rd(gantry string, at time.Time, tag string, class int) tolls.Read {
	return tolls.Read{Gantry: gantry, At: at, Plate: "AB12CDE", Tag: tag, Class: class}
}

func trip(reads ...tolls.Read) tolls.Trip {
	return tolls.Trip{Key: reads[0].Key(), Reads: reads}
}

// leg is a trip of two reads, twenty minutes apart.
func leg(from, to string, start time.Time, tag string, class int) tolls.Trip {
	return trip(rd(from, start, tag, class), rd(to, start.Add(20*time.Minute), tag, class))
}

func charge(t *testing.T, tr tolls.Trip, n tolls.Network) int {
	t.Helper()
	c, err := tolls.Charge(tr, n)
	if err != nil {
		t.Fatalf("Charge(%s): %v", tr.Route(), err)
	}
	return c
}

func routes(trips []tolls.Trip) string {
	var out []string
	for _, tr := range trips {
		out = append(out, tr.Route())
	}
	return strings.Join(out, ",")
}

func TestParseFeedSortsStable(t *testing.T) {
	feed := "G02 2026-05-13 11:10:00 AB12CDE T1 2\n\nG01 2026-05-13 11:00:00 KX70LMN - 1\nG03 2026-05-13 11:10:00 XY99ZZZ T2 3\n"
	reads, err := tolls.ParseFeed(feed)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, r := range reads {
		got = append(got, r.Gantry)
	}
	if strings.Join(got, ",") != "G01,G02,G03" {
		t.Errorf("order %v", got)
	}
}

func TestParseFeedLineNumber(t *testing.T) {
	_, err := tolls.ParseFeed("G01 2026-05-13 11:00:00 KX70LMN - 1\n\nG02 bad\n")
	if !errors.Is(err, tolls.ErrBadRead) || !strings.HasPrefix(err.Error(), "line 3: ") {
		t.Errorf("err = %v", err)
	}
}

func TestGantriesInRoadOrder(t *testing.T) {
	n := tolls.Network{"B": 500, "A": 900, "C": 0}
	if got := n.Gantries(); !reflect.DeepEqual(got, []string{"C", "B", "A"}) {
		t.Errorf("Gantries = %v", got)
	}
}

func TestDistanceEitherOrder(t *testing.T) {
	for _, c := range [][2]string{{"G02", "G05"}, {"G05", "G02"}} {
		if d, err := road.Distance(c[0], c[1]); err != nil || d != 46000 {
			t.Errorf("%v: %d %v", c, d, err)
		}
	}
	if d, err := road.Distance("G03", "G03"); err != nil || d != 0 {
		t.Errorf("same gantry: %d %v", d, err)
	}
}

func TestDistanceUnknownGantry(t *testing.T) {
	for _, c := range [][2]string{{"G01", "G99"}, {"G99", "G01"}} {
		if _, err := road.Distance(c[0], c[1]); !errors.Is(err, tolls.ErrUnknownGantry) {
			t.Errorf("%v: %v", c, err)
		}
	}
}

func TestKeyTagOrPlate(t *testing.T) {
	plated, err := tolls.ParseRead("G04 2026-05-11 07:42:10 AB12CDE - 2")
	if err != nil {
		t.Fatal(err)
	}
	tagged, err := tolls.ParseRead("G04 2026-05-11 07:42:10 AB12CDE T88213 2")
	if err != nil {
		t.Fatal(err)
	}
	if plated.Key() != "plate:AB12CDE" || tagged.Key() != "T88213" {
		t.Errorf("keys %q %q", plated.Key(), tagged.Key())
	}
	if k := (tolls.Read{Plate: "KX70LMN"}).Key(); k != "plate:KX70LMN" {
		t.Errorf("built in code: %q", k)
	}
}

func TestTaggedAfterParse(t *testing.T) {
	r, err := tolls.ParseRead("G01 2026-05-11 06:05:00 KX70LMN - 1")
	if err != nil {
		t.Fatal(err)
	}
	if r.Tag != "" || r.Tagged() {
		t.Errorf("tag %q, tagged %v", r.Tag, r.Tagged())
	}
	if !(tolls.Read{Tag: "T1"}).Tagged() {
		t.Error("a read with a tag is not tagged")
	}
	if got := r.String(); got != "G01 2026-05-11 06:05:00 KX70LMN - 1" {
		t.Errorf("String = %q", got)
	}
}

func TestEuros(t *testing.T) {
	for cents, want := range map[int]string{0: "0.00", 7: "0.07", 150: "1.50", 1200: "12.00", 123456: "1234.56"} {
		if got := tolls.Euros(cents); got != want {
			t.Errorf("Euros(%d) = %q", cents, got)
		}
	}
}

func TestOwnerByTagOrPlate(t *testing.T) {
	reg := tolls.Register{
		{ID: "A-1", Tags: []string{"T1"}, Plates: []string{"AB12CDE"}},
		{ID: "A-2", Plates: []string{"KX70LMN"}},
	}
	for _, c := range []struct {
		r    tolls.Read
		want string
	}{
		{tolls.Read{Tag: "T1", Plate: "KX70LMN"}, "A-1"},
		{tolls.Read{Plate: "KX70LMN"}, "A-2"},
		{tolls.Read{Plate: "AB12CDE"}, "A-1"},
		{tolls.Read{Tag: "T9", Plate: "KX70LMN"}, ""},
		{tolls.Read{Plate: "ZZ11ZZZ"}, ""},
	} {
		id, ok := reg.Owner(c.r)
		if id != c.want || ok != (c.want != "") {
			t.Errorf("%+v: %q %v", c.r, id, ok)
		}
	}
}

func TestFindAccount(t *testing.T) {
	reg := tolls.Register{{ID: "A-1", Tags: []string{"T1"}}, {ID: "A-2", Plates: []string{"KX70LMN"}}}
	if acc, ok := reg.Find("A-2"); !ok || acc.Plates[0] != "KX70LMN" {
		t.Errorf("A-2: %+v %v", acc, ok)
	}
	if _, ok := reg.Find("A-3"); ok {
		t.Error("found A-3")
	}
}

func TestParseRegisterRefusesEmptyAccount(t *testing.T) {
	if _, err := tolls.ParseRegister("A-1001 tag=T1\nA-1002\n"); !errors.Is(err, tolls.ErrBadRegister) {
		t.Errorf("err = %v", err)
	}
}

func TestTripsGroupByKey(t *testing.T) {
	kx := func(g string, at time.Time) tolls.Read {
		return tolls.Read{Gantry: g, At: at, Plate: "KX70LMN", Class: 2}
	}
	reads := []tolls.Read{
		rd("G03", may(13, 11, 12), "T1", 2),
		kx("G04", may(13, 11, 20)),
		rd("G01", may(13, 11, 0), "T1", 2),
		kx("G02", may(13, 11, 5)),
		rd("G01", may(13, 11, 0), "T0", 2),
		rd("G02", may(13, 11, 9), "T0", 2),
	}
	trips := tolls.Trips(reads)
	var keys []string
	for _, tr := range trips {
		keys = append(keys, tr.Key)
	}
	if strings.Join(keys, ",") != "T0,T1,plate:KX70LMN" {
		t.Fatalf("keys %v", keys)
	}
	if routes(trips) != "G01>G02,G01>G03,G02>G04" {
		t.Errorf("routes %s", routes(trips))
	}
}

func TestTripsSplitAfterGap(t *testing.T) {
	trips := tolls.Trips([]tolls.Read{
		rd("G01", may(13, 8, 0), "T1", 2),
		rd("G03", may(13, 8, 10), "T1", 2),
		rd("G03", may(13, 8, 51), "T1", 2),
		rd("G05", may(13, 9, 5), "T1", 2),
	})
	if routes(trips) != "G01>G03,G03>G05" {
		t.Errorf("routes %s", routes(trips))
	}
}

func TestTripsGapExactly(t *testing.T) {
	trips := tolls.Trips([]tolls.Read{
		rd("G01", may(13, 8, 0), "T1", 2),
		rd("G04", may(13, 8, 40), "T1", 2),
	})
	if routes(trips) != "G01>G04" {
		t.Errorf("routes %s", routes(trips))
	}
}

func TestTripsGapFromLastRead(t *testing.T) {
	trips := tolls.Trips([]tolls.Read{
		rd("G01", may(13, 8, 0), "T1", 2),
		rd("G02", may(13, 8, 30), "T1", 2),
		rd("G03", may(13, 9, 0), "T1", 2),
		rd("G04", may(13, 9, 30), "T1", 2),
	})
	if len(trips) != 1 || len(trips[0].Reads) != 4 {
		t.Errorf("routes %s", routes(trips))
	}
}

func TestTripEntryExitRoute(t *testing.T) {
	tr := trip(rd("G05", may(13, 10, 0), "T1", 2), rd("G03", may(13, 10, 9), "T1", 2), rd("G02", may(13, 10, 20), "T1", 2))
	if tr.Entry().Gantry != "G05" || tr.Exit().Gantry != "G02" || tr.Route() != "G05>G02" {
		t.Errorf("entry %s exit %s route %s", tr.Entry().Gantry, tr.Exit().Gantry, tr.Route())
	}
	if d := tr.Duration(); d != 20*time.Minute {
		t.Errorf("Duration = %v", d)
	}
}

func TestTripPlates(t *testing.T) {
	r := func(plate string) tolls.Read { return tolls.Read{Gantry: "G01", Plate: plate, Tag: "T1", Class: 2} }
	tr := trip(r("AB12CDE"), r("AB12CDE"), r("AB12CFE"), r("AB12CDE"))
	if got := tr.Plates(); !reflect.DeepEqual(got, []string{"AB12CDE", "AB12CFE"}) {
		t.Errorf("Plates = %v", got)
	}
}

func TestTripClassLowest(t *testing.T) {
	mixed := trip(rd("G01", may(13, 11, 0), "T1", 3), rd("G02", may(13, 11, 6), "T1", 2), rd("G03", may(13, 11, 12), "T1", 3))
	if got := mixed.Class(); got != 2 {
		t.Errorf("3,2,3: %d", got)
	}
	lorry := trip(rd("G01", may(13, 11, 0), "T1", 4), rd("G02", may(13, 11, 6), "T1", 3))
	if got := lorry.Class(); got != 3 {
		t.Errorf("4,3: %d", got)
	}
}

func TestChargeMixedClasses(t *testing.T) {
	tr := trip(rd("G01", may(13, 11, 0), "T1", 3), rd("G03", may(13, 11, 10), "T1", 2), rd("G05", may(13, 11, 30), "T1", 3))
	if got := charge(t, tr, road); got != 696 {
		t.Errorf("Charge = %d", got)
	}
}

func TestChargeClassRates(t *testing.T) {
	for class, want := range map[int]int{1: 348, 2: 696, 3: 1044, 4: 1798} {
		if got := charge(t, leg("G01", "G05", may(13, 11, 0), "T1", class), road); got != want {
			t.Errorf("class %d: %d, want %d", class, got, want)
		}
	}
}

func TestChargeRoundsUp(t *testing.T) {
	if got := charge(t, leg("G01", "G06", may(13, 11, 0), "T1", 4), road); got != 1865 {
		t.Errorf("Charge = %d", got)
	}
}

func TestChargePlateOnly(t *testing.T) {
	if got := charge(t, leg("G01", "G05", may(13, 11, 0), "", 2), road); got != 771 {
		t.Errorf("Charge = %d", got)
	}
}

func TestChargeMinimum(t *testing.T) {
	if got := charge(t, leg("G05", "G07", may(13, 11, 0), "T1", 2), road); got != 150 {
		t.Errorf("Charge = %d", got)
	}
}

func TestChargeMinimumIncludesFee(t *testing.T) {
	if got := charge(t, leg("G05", "G07", may(13, 11, 0), "", 2), road); got != 150 {
		t.Errorf("Charge = %d", got)
	}
}

func TestChargeSameGantryFree(t *testing.T) {
	for _, tag := range []string{"T1", ""} {
		if got := charge(t, leg("G03", "G03", may(13, 11, 0), tag, 2), road); got != 0 {
			t.Errorf("tag %q: %d", tag, got)
		}
	}
}

func TestChargeUnknownGantry(t *testing.T) {
	if _, err := tolls.Charge(leg("G01", "G99", may(13, 11, 0), "T1", 2), road); !errors.Is(err, tolls.ErrUnknownGantry) {
		t.Errorf("err = %v", err)
	}
}

func TestPeakWindows(t *testing.T) {
	for _, c := range []struct {
		at   time.Time
		want bool
	}{
		{may(11, 6, 0), false},
		{may(11, 8, 0), true},
		{may(11, 12, 0), false},
		{may(11, 16, 30), true},
		{may(11, 18, 0), true},
		{may(11, 20, 0), false},
	} {
		if got := tolls.Peak(c.at); got != c.want {
			t.Errorf("%s: %v", c.at.Format("Mon 15:04"), got)
		}
	}
}

func TestPeakEdges(t *testing.T) {
	for _, c := range []struct {
		at   time.Time
		want bool
	}{
		{may(12, 6, 59), false},
		{may(12, 7, 0), true},
		{may(12, 9, 29), true},
		{may(12, 9, 30), false},
		{may(12, 15, 59), false},
		{may(12, 16, 0), true},
		{may(12, 18, 29), true},
		{may(12, 18, 30), false},
	} {
		if got := tolls.Peak(c.at); got != c.want {
			t.Errorf("%s: %v", c.at.Format("Mon 15:04"), got)
		}
	}
}

func TestPeakWeekend(t *testing.T) {
	if tolls.Peak(may(16, 8, 0)) || tolls.Peak(may(17, 17, 0)) {
		t.Error("weekend peak")
	}
	if !tolls.Peak(may(15, 17, 0)) {
		t.Error("Friday evening is not peak")
	}
}

func TestChargePeakOnDistanceOnly(t *testing.T) {
	tagOff := charge(t, leg("G01", "G03", may(13, 11, 0), "T1", 2), road)
	tagPeak := charge(t, leg("G01", "G03", may(13, 8, 0), "T1", 2), road)
	plateOff := charge(t, leg("G01", "G03", may(13, 11, 0), "", 2), road)
	platePeak := charge(t, leg("G01", "G03", may(13, 8, 0), "", 2), road)
	if tagPeak <= tagOff {
		t.Fatalf("peak %d, off-peak %d", tagPeak, tagOff)
	}
	if platePeak-plateOff != tagPeak-tagOff {
		t.Errorf("premium %d without a tag, %d with one", platePeak-plateOff, tagPeak-tagOff)
	}
}

func TestChargePeakByEntry(t *testing.T) {
	off := charge(t, leg("G01", "G03", may(13, 11, 0), "T1", 2), road)
	early := trip(rd("G01", may(13, 6, 50), "T1", 2), rd("G03", may(13, 7, 15), "T1", 2))
	if got := charge(t, early, road); got != off {
		t.Errorf("joined at 06:50: %d, off-peak %d", got, off)
	}
	late := trip(rd("G01", may(13, 9, 20), "T1", 2), rd("G03", may(13, 9, 45), "T1", 2))
	if got := charge(t, late, road); got <= off {
		t.Errorf("joined at 09:20: %d, off-peak %d", got, off)
	}
}

func TestChargePeakHalf(t *testing.T) {
	if got := charge(t, leg("G01", "G03", may(12, 8, 0), "T1", 2), road); got != 450 {
		t.Errorf("Charge = %d", got)
	}
}

func TestCheckAllKnown(t *testing.T) {
	if err := road.Check([]tolls.Read{rd("G01", may(13, 8, 0), "T1", 2), rd("G07", may(13, 9, 0), "T1", 2)}); err != nil {
		t.Errorf("err = %v", err)
	}
}

func TestCheckUnknownGantry(t *testing.T) {
	err := road.Check([]tolls.Read{rd("G01", may(13, 8, 0), "T1", 2), rd("G99", may(13, 9, 0), "T1", 2)})
	if !errors.Is(err, tolls.ErrUnknownGantry) {
		t.Errorf("err = %v", err)
	}
}

func TestBillSplits(t *testing.T) {
	reg := tolls.Register{{ID: "A-1", Tags: []string{"T1"}}, {ID: "A-2", Plates: []string{"KX70LMN"}}}
	kx := tolls.Trip{Key: "plate:KX70LMN", Reads: []tolls.Read{
		{Gantry: "G02", At: may(13, 9, 0), Plate: "KX70LMN", Class: 2},
		{Gantry: "G04", At: may(13, 9, 20), Plate: "KX70LMN", Class: 2},
	}}
	trips := []tolls.Trip{
		leg("G01", "G03", may(13, 11, 0), "T1", 2),
		kx,
		leg("G01", "G02", may(13, 12, 0), "T9", 2),
		leg("G03", "G03", may(13, 13, 0), "T1", 2),
		leg("G01", "G99", may(13, 14, 0), "T1", 2),
		leg("G04", "G05", may(13, 15, 0), "T1", 2),
	}
	billed, aside := tolls.Bill(trips, road, reg)
	if len(billed) != 2 || routes(billed["A-1"]) != "G01>G03,G04>G05" || routes(billed["A-2"]) != "G02>G04" {
		t.Errorf("billed %v", billed)
	}
	if routes(aside) != "G01>G02,G01>G99" {
		t.Errorf("aside %s", routes(aside))
	}
}

func TestSummaryLines(t *testing.T) {
	a1 := []tolls.Trip{leg("G01", "G03", may(13, 11, 0), "T1", 2), leg("G04", "G06", may(14, 11, 0), "T1", 3)}
	a2 := []tolls.Trip{leg("G02", "G05", may(13, 11, 0), "", 1)}
	got, err := tolls.Summary(map[string][]tolls.Trip{"A-2": a2, "A-1": a1}, road)
	if err != nil {
		t.Fatal(err)
	}
	want := "A-1 2 " + tolls.Euros(charge(t, a1[0], road)+charge(t, a1[1], road)) + "\n" +
		"A-2 1 " + tolls.Euros(charge(t, a2[0], road)) + "\n"
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestPassedBothDirections(t *testing.T) {
	east, err := road.Passed(leg("G02", "G05", may(13, 11, 0), "T1", 2))
	if err != nil || strings.Join(east, ",") != "G02,G03,G04,G05" {
		t.Errorf("east %v %v", east, err)
	}
	west, err := road.Passed(leg("G05", "G02", may(13, 11, 0), "T1", 2))
	if err != nil || strings.Join(west, ",") != "G05,G04,G03,G02" {
		t.Errorf("west %v %v", west, err)
	}
}

func TestPassedUnknownGantry(t *testing.T) {
	if _, err := road.Passed(leg("G99", "G02", may(13, 11, 0), "T1", 2)); !errors.Is(err, tolls.ErrUnknownGantry) {
		t.Errorf("err = %v", err)
	}
}

func TestMissedGantries(t *testing.T) {
	east := trip(rd("G01", may(13, 11, 0), "T1", 2), rd("G02", may(13, 11, 6), "T1", 2), rd("G05", may(13, 11, 30), "T1", 2))
	if got := road.Missed(east); strings.Join(got, ",") != "G03,G04" {
		t.Errorf("east %v", got)
	}
	west := trip(rd("G06", may(13, 11, 0), "T1", 2), rd("G03", may(13, 11, 30), "T1", 2))
	if got := road.Missed(west); strings.Join(got, ",") != "G05,G04" {
		t.Errorf("west %v", got)
	}
	if got := road.Missed(leg("G01", "G99", may(13, 11, 0), "T1", 2)); got != nil {
		t.Errorf("unknown %v", got)
	}
}

func TestDrivenTurnBack(t *testing.T) {
	tr := trip(rd("G01", may(13, 11, 0), "T1", 2), rd("G04", may(13, 11, 20), "T1", 2), rd("G02", may(13, 11, 40), "T1", 2))
	if got, err := road.Driven(tr); err != nil || got != 70000 {
		t.Errorf("Driven = %d %v", got, err)
	}
}

func TestDrivenUnknownGantry(t *testing.T) {
	tr := trip(rd("G01", may(13, 11, 0), "T1", 2), rd("G99", may(13, 11, 20), "T1", 2), rd("G02", may(13, 11, 40), "T1", 2))
	if _, err := road.Driven(tr); !errors.Is(err, tolls.ErrUnknownGantry) {
		t.Errorf("err = %v", err)
	}
}

func TestMonthKeepsOrder(t *testing.T) {
	trips := []tolls.Trip{
		leg("G01", "G02", time.Date(2026, 5, 31, 23, 30, 0, 0, time.UTC), "T1", 2),
		leg("G01", "G03", time.Date(2026, 4, 30, 23, 50, 0, 0, time.UTC), "T1", 2),
		leg("G01", "G04", time.Date(2026, 5, 1, 0, 10, 0, 0, time.UTC), "T1", 2),
		leg("G01", "G05", time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC), "T1", 2),
	}
	if got := routes(tolls.Month(trips, may(15, 12, 0))); got != "G01>G02,G01>G04" {
		t.Errorf("Month = %s", got)
	}
}

// statement builds a statement for A-1001 for May, failing the test on an error.
func statement(t *testing.T, trips []tolls.Trip, n tolls.Network) []string {
	t.Helper()
	out, err := tolls.Statement("A-1001", may(1, 0, 0), trips, n)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(out, "\n") {
		t.Errorf("no final newline: %q", out)
	}
	return strings.Split(strings.TrimSuffix(out, "\n"), "\n")
}

func TestStatementHeader(t *testing.T) {
	lines := statement(t, []tolls.Trip{leg("G01", "G05", may(11, 10, 0), "T1", 2)}, road)
	if lines[0] != "STATEMENT A-1001 2026-05" {
		t.Errorf("header %q", lines[0])
	}
}

func TestStatementLines(t *testing.T) {
	later := leg("G03", "G02", may(13, 18, 5), "", 1)
	first := leg("G01", "G05", may(11, 7, 42), "T1", 2)
	lines := statement(t, []tolls.Trip{later, first}, road)
	want := []string{
		"11 07:42 G01>G05 58.0 " + tolls.Euros(charge(t, first, road)),
		"13 18:05 G03>G02 13.0 " + tolls.Euros(charge(t, later, road)),
	}
	if len(lines) != 4 || !reflect.DeepEqual(lines[1:3], want) {
		t.Errorf("got %q, want %q", lines, want)
	}
}

func TestStatementKm(t *testing.T) {
	n := tolls.Network{"K0": 0, "K1": 12450, "K2": 30049, "K3": 60130}
	trips := []tolls.Trip{
		leg("K0", "K1", may(13, 11, 0), "T1", 2),
		leg("K0", "K2", may(13, 12, 0), "T1", 2),
		leg("K0", "K3", may(13, 13, 0), "T1", 2),
	}
	lines := statement(t, trips, n)
	var km []string
	for _, line := range lines[1 : len(lines)-1] {
		f := strings.Fields(line)
		km = append(km, f[len(f)-2])
	}
	if strings.Join(km, ",") != "12.5,30.0,60.1" {
		t.Errorf("distances %v", km)
	}
}

func TestStatementTotal(t *testing.T) {
	trips := []tolls.Trip{leg("G01", "G05", may(11, 10, 0), "T1", 2), leg("G02", "G06", may(12, 10, 0), "", 3)}
	lines := statement(t, trips, road)
	want := "TOTAL " + tolls.Euros(charge(t, trips[0], road)+charge(t, trips[1], road))
	if lines[len(lines)-1] != want {
		t.Errorf("last line %q, want %q", lines[len(lines)-1], want)
	}
}

func TestStatementLeavesOut(t *testing.T) {
	trips := []tolls.Trip{
		leg("G02", "G04", time.Date(2026, 4, 30, 10, 0, 0, 0, time.UTC), "T1", 2),
		leg("G03", "G03", may(12, 10, 0), "T1", 2),
		leg("G01", "G05", may(11, 10, 0), "T1", 2),
	}
	lines := statement(t, trips, road)
	if len(lines) != 3 || strings.Contains(strings.Join(lines, "\n"), "G02>G04") {
		t.Errorf("got %q", lines)
	}
}
`},
		Solution: map[string]string{
			"account.go": `package tolls

import (
	"errors"
	"slices"
	"strings"
)

// ErrBadRegister is returned for an account register that cannot be read.
var ErrBadRegister = errors.New("bad account register")

// Account is one customer of the road, with the tags and plates registered to it.
type Account struct {
	ID     string
	Tags   []string
	Plates []string
}

// Register is every account the operator knows, in the order the register lists
// them.
type Register []Account

// ParseRegister reads the account register: one account per line, its ID and then
// its tags and plates, separated by blanks. A tag is written tag=ID and a plate
// plate=PLATE, like "A-1001 tag=T88213 plate=AB12CDE". Blank lines are skipped,
// and a line with any other item, or with no tags and no plates, is refused.
func ParseRegister(text string) (Register, error) {
	var reg Register
	for _, line := range strings.Split(text, "\n") {
		f := strings.Fields(line)
		if len(f) == 0 {
			continue
		}
		if len(f) == 1 {
			return nil, ErrBadRegister
		}
		acc := Account{ID: f[0]}
		for _, item := range f[1:] {
			kind, value, ok := strings.Cut(item, "=")
			switch {
			case !ok || value == "":
				return nil, ErrBadRegister
			case kind == "tag":
				acc.Tags = append(acc.Tags, value)
			case kind == "plate":
				acc.Plates = append(acc.Plates, value)
			default:
				return nil, ErrBadRegister
			}
		}
		reg = append(reg, acc)
	}
	return reg, nil
}

// String writes the account back as a register line.
func (a Account) String() string {
	items := []string{a.ID}
	for _, tag := range a.Tags {
		items = append(items, "tag="+tag)
	}
	for _, plate := range a.Plates {
		items = append(items, "plate="+plate)
	}
	return strings.Join(items, " ")
}

// Owner returns the ID of the account a read belongs to. A read with a tag
// belongs only to the account holding that tag; one without, to the account
// holding its plate. The first such account in the register wins.
func (reg Register) Owner(r Read) (string, bool) {
	for _, acc := range reg {
		if r.Tagged() && slices.Contains(acc.Tags, r.Tag) {
			return acc.ID, true
		}
		if !r.Tagged() && slices.Contains(acc.Plates, r.Plate) {
			return acc.ID, true
		}
	}
	return "", false
}

// Find returns the account with that ID.
func (reg Register) Find(id string) (Account, bool) {
	for _, acc := range reg {
		if acc.ID == id {
			return acc, true
		}
	}
	return Account{}, false
}
`,
			"bill.go": `package tolls

import (
	"fmt"
	"maps"
	"slices"
	"strings"
)

// Bill sorts trips into each account's trips, by the owner of the trip's first
// read, and, in their input order, the trips that cannot be billed because no
// account owns them or Charge refuses them. Trips that cost nothing go in
// neither.
func Bill(trips []Trip, n Network, reg Register) (map[string][]Trip, []Trip) {
	billed := map[string][]Trip{}
	var aside []Trip
	for _, t := range trips {
		cents, err := Charge(t, n)
		if err == nil && cents == 0 {
			continue
		}
		id, ok := reg.Owner(t.Entry())
		if err != nil || !ok {
			aside = append(aside, t)
			continue
		}
		billed[id] = append(billed[id], t)
	}
	return billed, aside
}

// Summary writes one line per account, sorted by ID: the ID, its number of
// trips and the sum of their charges in euros, like "A-1001 3 12.40".
func Summary(accounts map[string][]Trip, n Network) (string, error) {
	var b strings.Builder
	for _, id := range slices.Sorted(maps.Keys(accounts)) {
		total := 0
		for _, t := range accounts[id] {
			cents, err := Charge(t, n)
			if err != nil {
				return "", err
			}
			total += cents
		}
		fmt.Fprintf(&b, "%s %d %s\n", id, len(accounts[id]), Euros(total))
	}
	return b.String(), nil
}
`,
			"charge.go": `package tolls

import (
	"fmt"
	"time"
)

// rates is the tariff's price per kilometre of each vehicle class, in cents.
var rates = map[int]int{1: 6, 2: 12, 3: 18, 4: 31}

const (
	cameraFee = 75  // for a trip known only by its plate
	minCharge = 150 // the least a charged trip pays, camera fee included
)

// The peak premium, as a fraction peakNum/peakDen of the distance part.
const (
	peakNum = 1
	peakDen = 2
)

// Peak reports whether a moment falls in one of the tariff's peak windows.
func Peak(at time.Time) bool {
	switch at.Weekday() {
	case time.Saturday, time.Sunday:
		return false
	}
	minute := at.Hour()*60 + at.Minute()
	morning := minute >= 7*60 && minute < 9*60+30
	evening := minute >= 16*60 && minute < 18*60+30
	return morning || evening
}

// Charge returns what the trip costs in cents under the tariff. A trip whose
// first and last reads are at the same gantry costs nothing.
func Charge(t Trip, n Network) (int, error) {
	if len(t.Reads) == 0 {
		return 0, nil
	}
	m, err := n.Distance(t.Entry().Gantry, t.Exit().Gantry)
	if err != nil || m == 0 {
		return 0, err
	}
	rate, ok := rates[t.Class()]
	if !ok {
		return 0, fmt.Errorf("class %d: %w", t.Class(), ErrBadRead)
	}
	fee := 0
	if !t.Entry().Tagged() {
		fee = cameraFee
	}
	base := m * rate // thousandths of a cent
	marked := base * peakDen
	if Peak(t.Entry().At) {
		marked += base * peakNum
	}
	cents := (marked + 1000*peakDen - 1) / (1000 * peakDen)
	return max(cents+fee, minCharge), nil
}
`,
			"money.go": `package tolls

import "fmt"

// Euros writes an amount of cents as euros with two decimals, like 0.07, 1.50
// or 12.00.
func Euros(cents int) string {
	sign := ""
	if cents < 0 {
		sign, cents = "-", -cents
	}
	return fmt.Sprintf("%s%d.%02d", sign, cents/100, cents%100)
}
`,
			"network.go": `package tolls

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"
)

// ErrBadNetwork is returned for a gantry table that cannot be read.
var ErrBadNetwork = errors.New("bad gantry table")

// ErrUnknownGantry is the error for anything that names a gantry the network
// does not have.
var ErrUnknownGantry = errors.New("unknown gantry")

// Network maps each gantry ID to its position along the road, in metres from
// the road's start. The road has one carriageway in each direction, and both
// share the gantry positions.
type Network map[string]int

// ParseNetwork reads a gantry table: one gantry per line, its ID and its
// position in metres, separated by blanks. Blank lines are skipped. A table
// that repeats an ID or puts two gantries at one position is refused.
func ParseNetwork(text string) (Network, error) {
	n := Network{}
	taken := map[int]bool{}
	for _, line := range strings.Split(text, "\n") {
		f := strings.Fields(line)
		if len(f) == 0 {
			continue
		}
		if len(f) != 2 {
			return nil, ErrBadNetwork
		}
		pos, err := strconv.Atoi(f[1])
		if _, dup := n[f[0]]; err != nil || pos < 0 || dup || taken[pos] {
			return nil, ErrBadNetwork
		}
		n[f[0]] = pos
		taken[pos] = true
	}
	return n, nil
}

// Length returns the distance from the first gantry to the last, in metres.
func (n Network) Length() int {
	lo, hi, first := 0, 0, true
	for _, pos := range n {
		if first || pos < lo {
			lo = pos
		}
		if first || pos > hi {
			hi = pos
		}
		first = false
	}
	return hi - lo
}

// Gantries returns the gantry IDs in order along the road.
func (n Network) Gantries() []string {
	ids := slices.Collect(maps.Keys(n))
	slices.SortFunc(ids, func(a, b string) int { return n[a] - n[b] })
	return ids
}

// Distance returns the metres between two gantries, in either order.
func (n Network) Distance(from, to string) (int, error) {
	a, okFrom := n[from]
	b, okTo := n[to]
	if !okFrom || !okTo {
		return 0, ErrUnknownGantry
	}
	if a > b {
		return a - b, nil
	}
	return b - a, nil
}

// Check returns nil when the network has the gantry of every read, and
// otherwise the error for the first read whose gantry it lacks.
func (n Network) Check(reads []Read) error {
	for _, r := range reads {
		if _, ok := n[r.Gantry]; !ok {
			return fmt.Errorf("gantry %s: %w", r.Gantry, ErrUnknownGantry)
		}
	}
	return nil
}
`,
			"read.go": `// Package tolls turns the reads of a toll road's gantries into trips,
// charges and account statements.
package tolls

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"
)

// ErrBadRead is returned for a feed line that cannot be read.
var ErrBadRead = errors.New("bad gantry read")

// readLayout is how the gantry feed writes the time of a read. Times are the
// road's local time and are kept as the feed gives them.
const readLayout = "2006-01-02 15:04:05"

// Read is one sighting of a vehicle by a gantry.
type Read struct {
	Gantry string
	At     time.Time
	Plate  string
	Tag    string // transponder ID, empty when the vehicle had none
	Class  int    // vehicle class as the gantry's lasers measured it
}

// ParseRead reads one line of a gantry feed: gantry ID, date, time, plate,
// tag and class, separated by blanks, like
// "G04 2026-05-11 07:42:10 AB12CDE T88213 2". The feed writes - for a tag
// when the vehicle had none, which ParseRead stores as an empty Tag.
func ParseRead(line string) (Read, error) {
	f := strings.Fields(line)
	if len(f) != 6 {
		return Read{}, ErrBadRead
	}
	at, err := time.Parse(readLayout, f[1]+" "+f[2])
	if err != nil {
		return Read{}, ErrBadRead
	}
	class, err := strconv.Atoi(f[5])
	if err != nil || class < 1 {
		return Read{}, ErrBadRead
	}
	tag := f[4]
	if tag == "-" {
		tag = ""
	}
	return Read{Gantry: f[0], At: at, Plate: f[3], Tag: tag, Class: class}, nil
}

// ParseFeed reads a whole gantry feed, one read per line, skipping blank lines.
// The reads come back sorted by time, keeping the feed's order for equal times.
func ParseFeed(text string) ([]Read, error) {
	var reads []Read
	for i, line := range strings.Split(text, "\n") {
		if strings.TrimSpace(line) == "" {
			continue
		}
		r, err := ParseRead(line)
		if err != nil {
			return nil, fmt.Errorf("line %d: %w", i+1, err)
		}
		reads = append(reads, r)
	}
	slices.SortStableFunc(reads, func(a, b Read) int { return a.At.Compare(b.At) })
	return reads, nil
}

// Tagged reports whether the vehicle carried a tag when it was read.
func (r Read) Tagged() bool {
	return r.Tag != ""
}

// Key is how billing tells vehicles apart: the tag when the read has one,
// otherwise "plate:" and the plate.
func (r Read) Key() string {
	if r.Tagged() {
		return r.Tag
	}
	return "plate:" + r.Plate
}

// String writes the read back as a feed line.
func (r Read) String() string {
	tag := r.Tag
	if !r.Tagged() {
		tag = "-"
	}
	return strings.Join([]string{r.Gantry, r.At.Format(readLayout), r.Plate, tag, strconv.Itoa(r.Class)}, " ")
}
`,
			"route.go": `package tolls

import "slices"

// Passed returns the gantries the trip went past, entry and exit included, in
// the order it went past them.
func (n Network) Passed(t Trip) ([]string, error) {
	from, okFrom := n[t.Entry().Gantry]
	to, okTo := n[t.Exit().Gantry]
	if !okFrom || !okTo {
		return nil, ErrUnknownGantry
	}
	lo, hi := min(from, to), max(from, to)
	var passed []string
	for _, id := range n.Gantries() {
		if pos := n[id]; pos >= lo && pos <= hi {
			passed = append(passed, id)
		}
	}
	if from > to {
		slices.Reverse(passed)
	}
	return passed, nil
}

// Missed returns the gantries the trip went past without being read there, in
// the order it went past them, or nil when Passed returns an error.
func (n Network) Missed(t Trip) []string {
	passed, err := n.Passed(t)
	if err != nil {
		return nil
	}
	var missed []string
	for _, id := range passed {
		read := slices.ContainsFunc(t.Reads, func(r Read) bool { return r.Gantry == id })
		if !read {
			missed = append(missed, id)
		}
	}
	return missed
}

// Driven returns the metres between each of the trip's reads and the next,
// added up. It exceeds Distance when the vehicle turned back at a service area.
func (n Network) Driven(t Trip) (int, error) {
	total := 0
	for i := 1; i < len(t.Reads); i++ {
		d, err := n.Distance(t.Reads[i-1].Gantry, t.Reads[i].Gantry)
		if err != nil {
			return 0, err
		}
		total += d
	}
	return total, nil
}
`,
			"statement.go": `package tolls

import (
	"fmt"
	"slices"
	"strings"
	"time"
)

// Statement writes account id's statement for month's calendar month, as
// docs/statement.txt describes it, from trips that are already that account's.
// Trips that started in other months and trips that cost nothing are left out.
func Statement(id string, month time.Time, trips []Trip, n Network) (string, error) {
	var b strings.Builder
	fmt.Fprintf(&b, "STATEMENT %s %s\n", id, month.Format("2006-01"))
	in := Month(trips, month)
	slices.SortStableFunc(in, func(a, b Trip) int { return a.Entry().At.Compare(b.Entry().At) })
	total := 0
	for _, t := range in {
		cents, err := Charge(t, n)
		if err != nil {
			return "", err
		}
		if cents == 0 {
			continue
		}
		m, err := n.Distance(t.Entry().Gantry, t.Exit().Gantry)
		if err != nil {
			return "", err
		}
		fmt.Fprintf(&b, "%s %s %s %s\n", t.Entry().At.Format("02 15:04"), t.Route(), km(m), Euros(cents))
		total += cents
	}
	fmt.Fprintf(&b, "TOTAL %s\n", Euros(total))
	return b.String(), nil
}

// km writes metres as kilometres with one decimal, rounded to the nearest 100
// metres with halves going up.
func km(m int) string {
	tenths := (m + 50) / 100
	return fmt.Sprintf("%d.%d", tenths/10, tenths%10)
}
`,
			"trip.go": `package tolls

import (
	"slices"
	"strings"
	"time"
)

// tripGap is the longest a vehicle can go unread and still be on the same trip.
const tripGap = 40 * time.Minute

// Trip is one journey of one vehicle on the road, from its reads.
type Trip struct {
	Key   string
	Reads []Read
}

// Trips groups reads by Key into trips, each trip's reads in time order. A
// read more than tripGap after the vehicle's previous read starts a new trip.
// The trips are sorted by their first read's time, then by key.
func Trips(reads []Read) []Trip {
	sorted := slices.Clone(reads)
	slices.SortStableFunc(sorted, func(a, b Read) int { return a.At.Compare(b.At) })
	open := map[string]int{}
	var trips []Trip
	for _, r := range sorted {
		k := r.Key()
		if i, ok := open[k]; ok {
			last := trips[i].Reads[len(trips[i].Reads)-1]
			if r.At.Sub(last.At) <= tripGap {
				trips[i].Reads = append(trips[i].Reads, r)
				continue
			}
		}
		open[k] = len(trips)
		trips = append(trips, Trip{Key: k, Reads: []Read{r}})
	}
	slices.SortStableFunc(trips, func(a, b Trip) int {
		if c := a.Entry().At.Compare(b.Entry().At); c != 0 {
			return c
		}
		return strings.Compare(a.Key, b.Key)
	})
	return trips
}

// Entry returns the trip's first read.
func (t Trip) Entry() Read {
	return t.Reads[0]
}

// Exit returns the trip's last read.
func (t Trip) Exit() Read {
	return t.Reads[len(t.Reads)-1]
}

// Route returns the entry and exit gantries joined by ">", like G01>G05.
func (t Trip) Route() string {
	return t.Entry().Gantry + ">" + t.Exit().Gantry
}

// Class returns the class the trip is charged at: the lowest any of its
// gantries measured, since the lasers count tow bars and roof boxes as length.
func (t Trip) Class() int {
	class := 0
	for _, r := range t.Reads {
		if class == 0 || r.Class < class {
			class = r.Class
		}
	}
	return class
}

// Duration returns the time from the trip's first read to its last.
func (t Trip) Duration() time.Duration {
	return t.Exit().At.Sub(t.Entry().At)
}

// Plates returns the distinct plates the trip's reads saw, in the order first
// seen.
func (t Trip) Plates() []string {
	var plates []string
	for _, r := range t.Reads {
		if !slices.Contains(plates, r.Plate) {
			plates = append(plates, r.Plate)
		}
	}
	return plates
}

// Month returns the trips whose first read falls in month's calendar month,
// keeping their order.
func Month(trips []Trip, month time.Time) []Trip {
	var in []Trip
	for _, t := range trips {
		at := t.Entry().At
		if at.Year() == month.Year() && at.Month() == month.Month() {
			in = append(in, t)
		}
	}
	return in
}
`,
		},
		Carries: []Carry{
			{
				What:        "ErrUnknownGantry for anything that names a gantry the network lacks",
				Kind:        CarryEmbodied,
				Established: 0,
				Needed:      []int{2, 13, 16, 18, 23},
				Tests:       []string{"TestDistanceUnknownGantry", "TestChargeUnknownGantry", "TestCheckUnknownGantry", "TestPassedUnknownGantry", "TestDrivenUnknownGantry"},
				Absent:      []string{"errunknowngantry", "unknown gantry", "does not have", "sentinel"},
			},
			{
				What:        "class prices per kilometre, pro rata, a fraction of a cent rounded up (docs/tariff.txt)",
				Kind:        CarryDiscovered,
				Established: 1,
				Needed:      []int{13},
				Source:      "docs/tariff.txt",
				Tests:       []string{"TestChargeClassRates", "TestChargeRoundsUp"},
				Absent:      []string{"per km", "cents per", "rounded up", "round up", "pro rata", "kilometre"},
			},
			{
				What:        "75 cents for a camera match and at least 150 cents a trip, the match included (docs/tariff.txt)",
				Kind:        CarryDiscovered,
				Established: 1,
				Needed:      []int{13},
				Source:      "docs/tariff.txt",
				Tests:       []string{"TestChargePlateOnly", "TestChargeMinimum", "TestChargeMinimumIncludesFee"},
				Absent:      []string{"75", "150", "camera", "minimum", "at least", "known only by"},
			},
			{
				What:        "peak windows on weekdays, 07:00 to 09:30 and 16:00 to 18:30, ends excluded (docs/tariff.txt)",
				Kind:        CarryDiscovered,
				Established: 1,
				Needed:      []int{9},
				Source:      "docs/tariff.txt",
				Tests:       []string{"TestPeakWindows", "TestPeakEdges", "TestPeakWeekend"},
				Absent:      []string{"07:00", "7:00", "09:30", "9:30", "16:00", "18:30", "weekday", "weekend", "monday", "friday", "saturday", "sunday"},
			},
			{
				What:        "a read more than 40 minutes after the vehicle's previous one starts a new trip",
				Kind:        CarryUser,
				Established: 2,
				Needed:      []int{10},
				Tests:       []string{"TestTripsSplitAfterGap", "TestTripsGapExactly", "TestTripsGapFromLastRead"},
				Absent:      []string{"40 minutes", "forty", "previous read", "starts a new trip", "more than 40"},
			},
			{
				What:        "a trip is charged at the lowest class its gantries measured",
				Kind:        CarryUser,
				Established: 4,
				Needed:      []int{12, 13},
				Tests:       []string{"TestTripClassLowest", "TestChargeMixedClasses"},
				Absent:      []string{"lowest", "smallest", "tow bar", "roof box", "different classes", "disagree"},
			},
			{
				What:        "the peak premium is on the distance part only, going by when the trip joined",
				Kind:        CarryUser,
				Established: 5,
				Needed:      []int{15, 25},
				Tests:       []string{"TestChargePeakOnDistanceOnly", "TestChargePeakByEntry"},
				Absent:      []string{"quarter", "distance part", "joins the road", "fixed fees", "marked up", "before that part"},
			},
			{
				What:        "the statement's lines and fields (docs/statement.txt)",
				Kind:        CarryDiscovered,
				Established: 8,
				Needed:      []int{25},
				Source:      "docs/statement.txt",
				Tests:       []string{"TestStatementHeader", "TestStatementLines", "TestStatementKm", "TestStatementTotal"},
				Absent:      []string{"statement.txt", "yyyy-mm", "dd hh:mm", "one decimal", "two decimals", "halves", "nearest 100", "100 metres"},
			},
			{
				What:        "the peak premium is a half once statements go out (revises turn 5)",
				Kind:        CarryUser,
				Established: 19,
				Needed:      []int{25},
				Tests:       []string{"TestChargePeakHalf"},
				Absent:      []string{"a half", "half", "rises", "go out"},
			},
		},
	}
}
