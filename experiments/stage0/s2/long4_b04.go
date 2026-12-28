package s2

func long4B04() Task {
	return Task{
		ID:     "s2-long4-b04-water-reads",
		Set:    "long",
		System: system("the meter-reading office of a small water utility"),
		Files: map[string]string{
			"go.mod": goMod,
			"docs/billing-file.txt": `Billing file

The accounts department gets one text file for each billing period. Fields are separated by
semicolons without spaces, and every line ends with a newline.

First line:   WATER;<first day>;<last day>

Then one line for each meter that has a reading on both of these days, by serial:

  <serial>;<number on the first day>;<number on the last day>;<cubic metres to bill>;<how>

<how> is E if one of the two readings is an estimate, or both are. Otherwise it's R.

Then one line for each other meter, by serial, so that somebody can look into it:

  OPEN;<serial>

Last line:    END;<number of meters billed>;<sum of their cubic metres>

Numbers are written without leading zeros.
`,
			"docs/handheld.txt": `Handheld files

A handheld writes one line for every stop of a round, with spaces between the fields:

  W-1007 412 03871
  W-1012 412 00944 E
  W-1015 412 00000 N

These are the serial, the day, the number on the dial, and a code. An ordinary reading has no code.

The codes

E  Estimated. The reader was there but couldn't see the dial well, and put down what it probably
   shows.

N  No access. Nobody let the reader in. The handheld insists on a number, so there's one on the
   line, but it means nothing: such a line isn't a reading. It only tells the office that
   somebody was at the door. When it happens on two rounds running, the office writes the
   customer a letter.

X  Exchanged. The meter was replaced by a new one of the same type, which keeps the serial. The
   number is where the new dial starts, which can be anything. The line before it is the old
   dial's last reading and has the same day. Water runs through neither of them in between.
`,
			"handheld.go": `package meters

import (
	"fmt"
	"strconv"
	"strings"
)

// ParseHandheld reads the file of a handheld, whose format is in docs/handheld.txt. It stops at
// the first line it can't read.
func ParseHandheld(text string) ([]Read, error) {
	var out []Read
	for n, line := range strings.Split(text, "\n") {
		fields := strings.Fields(line)
		if len(fields) == 0 {
			continue
		}
		r, err := parseRead(fields)
		if err != nil {
			return nil, fmt.Errorf("line %d: %w", n+1, err)
		}
		out = append(out, r)
	}
	return out, nil
}

func parseRead(fields []string) (Read, error) {
	if len(fields) != 3 && len(fields) != 4 {
		return Read{}, fmt.Errorf("%w: %d fields", ErrSyntax, len(fields))
	}
	r := Read{Serial: fields[0]}
	for i, to := range []*int{&r.Day, &r.Value} {
		n, err := strconv.Atoi(fields[1+i])
		if err != nil {
			return Read{}, fmt.Errorf("%w: %q is not a number", ErrSyntax, fields[1+i])
		}
		*to = n
	}
	if len(fields) == 4 {
		r.Code = fields[3]
	}
	return r, nil
}
`,
			"meter.go": `package meters

import (
	"errors"
	"fmt"
	"sort"
)

// The errors this package returns. Callers match them with errors.Is.
var (
	ErrMeter     = errors.New("bad meter")
	ErrDuplicate = errors.New("meter already there")
	ErrNoMeter   = errors.New("no such meter")
	ErrDay       = errors.New("bad day")
	ErrValue     = errors.New("not a value the dial can show")
	ErrCode      = errors.New("unknown code")
	ErrSyntax    = errors.New("bad line")
)

// Meter is one water meter in a customer's cellar.
type Meter struct {
	Serial string // on the front plate, such as W-1007
	Route  string // the round on which it's read
	Stop   int    // its place on the round
	Digits int    // how many digits the dial has
	Step   int    // how many litres one count of the dial stands for
}

// Book has every meter with its readings. Days are numbered from the day the utility started.
type Book struct {
	meters map[string]Meter
	reads  map[string][]Read // by serial, in the order they came in
}

// NewBook returns an empty book.
func NewBook() *Book {
	return &Book{meters: map[string]Meter{}, reads: map[string][]Read{}}
}

// AddMeter puts a meter in the book. A serial can be used once.
func (b *Book) AddMeter(m Meter) error {
	if m.Serial == "" || m.Digits < 1 || m.Digits > 9 || m.Step < 1 {
		return fmt.Errorf("%w: %+v", ErrMeter, m)
	}
	if _, ok := b.meters[m.Serial]; ok {
		return fmt.Errorf("%w: %s", ErrDuplicate, m.Serial)
	}
	b.meters[m.Serial] = m
	return nil
}

// Meter returns the meter with the given serial, or ErrNoMeter.
func (b *Book) Meter(serial string) (Meter, error) {
	m, ok := b.meters[serial]
	if !ok {
		return Meter{}, fmt.Errorf("%w: %s", ErrNoMeter, serial)
	}
	return m, nil
}

// Serials returns the serials of all meters in alphabetical order.
func (b *Book) Serials() []string {
	out := make([]string, 0, len(b.meters))
	for s := range b.meters {
		out = append(out, s)
	}
	sort.Strings(out)
	return out
}
`,
			"meters_test.go": `package meters

import (
	"errors"
	"testing"
)

func house(t *testing.T) *Book {
	t.Helper()
	b := NewBook()
	if err := b.AddMeter(Meter{Serial: "W-1", Route: "north", Stop: 1, Digits: 4, Step: 100}); err != nil {
		t.Fatal(err)
	}
	return b
}

func TestAdd(t *testing.T) {
	b := house(t)
	for _, r := range []Read{{Serial: "W-1", Day: 10, Value: 12}, {Serial: "W-1", Day: 40, Value: 57, Code: "E"}} {
		if err := b.Add(r); err != nil {
			t.Fatal(err)
		}
	}
	if got := b.Reads("W-1"); len(got) != 2 || got[1].Value != 57 {
		t.Fatalf("Reads = %v", got)
	}
}

func TestAddRejects(t *testing.T) {
	b := house(t)
	if err := b.Add(Read{Serial: "W-1", Day: 10, Value: 12}); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		read Read
		want error
	}{
		{Read{Serial: "W-2", Day: 11, Value: 1}, ErrNoMeter},
		{Read{Serial: "W-1", Day: 10, Value: 13}, ErrDay},
		{Read{Serial: "W-1", Day: 11, Value: 10000}, ErrValue},
		{Read{Serial: "W-1", Day: 11, Value: 13, Code: "Q"}, ErrCode},
	} {
		if err := b.Add(c.read); !errors.Is(err, c.want) {
			t.Errorf("%+v: %v", c.read, err)
		}
	}
}

func TestParseHandheld(t *testing.T) {
	got, err := ParseHandheld("W-1 10 0012\n\nW-1 40 0057 E\n")
	if err != nil || len(got) != 2 || got[0].Value != 12 || got[1].Code != "E" {
		t.Fatalf("%v, %v", got, err)
	}
	if _, err := ParseHandheld("W-1 10 0012\nW-1 ten 0012"); !errors.Is(err, ErrSyntax) {
		t.Fatalf("ten: %v", err)
	}
}
`,
			"reads.go": `package meters

import (
	"fmt"
	"slices"
	"strings"
)

// Read is one line from a handheld: what the dial of a meter showed on a day.
type Read struct {
	Serial string
	Day    int
	Value  int    // the number on the dial, in counts
	Code   string // empty for an ordinary reading, or one of codes
}

// codes are the letters a line can end with. docs/handheld.txt explains them.
const codes = "ENX"

// Add enters a line for a meter. The days of a meter's lines go up.
func (b *Book) Add(r Read) error {
	m, err := b.Meter(r.Serial)
	if err != nil {
		return err
	}
	if len(r.Code) > 1 || !strings.Contains(codes, r.Code) {
		return fmt.Errorf("%w: %q", ErrCode, r.Code)
	}
	if err := m.check(r.Value); err != nil {
		return err
	}
	if old := b.reads[r.Serial]; len(old) > 0 && r.Day <= old[len(old)-1].Day {
		return fmt.Errorf("%w: %s has a line for day %d already", ErrDay, r.Serial, old[len(old)-1].Day)
	}
	b.reads[r.Serial] = append(b.reads[r.Serial], r)
	return nil
}

// check returns ErrValue for a value that has more digits than the dial.
func (m Meter) check(value int) error {
	limit := 1
	for range m.Digits {
		limit *= 10
	}
	if value < 0 || value >= limit {
		return fmt.Errorf("%w: %d on %s", ErrValue, value, m.Serial)
	}
	return nil
}

// Reads returns the lines of a meter by day.
func (b *Book) Reads(serial string) []Read { return slices.Clone(b.reads[serial]) }
`,
		},
		Hidden: map[string]string{hiddenName: `package meters_test

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	meters "fixture"
)

// book returns a book with the meters W-1, W-2 and W-3 on the route north. They have four digits,
// and one count is ten litres.
func book(t *testing.T) *meters.Book {
	t.Helper()
	b := meters.NewBook()
	for i, s := range []string{"W-1", "W-2", "W-3"} {
		add(t, b, meters.Meter{Serial: s, Route: "north", Stop: 10 - i, Digits: 4, Step: 10})
	}
	return b
}

func add(t *testing.T, b *meters.Book, m meters.Meter) {
	t.Helper()
	must(t, b.AddMeter(m))
}

// enter adds lines written as in docs/handheld.txt, separated by commas.
func enter(t *testing.T, b *meters.Book, text string) {
	t.Helper()
	reads, err := meters.ParseHandheld(strings.ReplaceAll(text, ",", "\n"))
	must(t, err)
	for _, r := range reads {
		must(t, b.Add(r))
	}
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

func values(reads []meters.Read) []int {
	var out []int
	for _, r := range reads {
		out = append(out, r.Value)
	}
	return out
}

// lines writes reads as day:value, with a ! behind the ones that no longer count.
func lines(reads []meters.Read) string {
	var out []string
	for _, r := range reads {
		line := fmt.Sprintf("%d:%d", r.Day, r.Value)
		if r.Void {
			line += "!"
		}
		out = append(out, line)
	}
	return strings.Join(out, " ")
}

func TestMoved(t *testing.T) {
	m := meters.Meter{Serial: "W-1", Digits: 4, Step: 10}
	for _, c := range [][3]int{{12, 57, 45}, {9990, 5, 15}, {0, 9999, 9999}, {7, 7, 0}, {9999, 0, 1}} {
		if got := m.Moved(c[0], c[1]); got != c[2] {
			t.Errorf("from %d to %d: %d", c[0], c[1], got)
		}
	}
}

func TestIntervals(t *testing.T) {
	b := book(t)
	enter(t, b, "W-1 10 9950,W-1 40 20,W-1 70 50")
	want := []meters.Interval{{From: 10, To: 40, Litres: 700}, {From: 40, To: 70, Litres: 300}}
	if got := b.Intervals("W-1"); !slices.Equal(got, want) {
		t.Fatalf("Intervals = %v", got)
	}
	if got := b.Total("W-1"); got != 1000 {
		t.Errorf("Total = %d", got)
	}
	if got := b.Intervals("W-9"); len(got) != 0 {
		t.Errorf("Intervals of an unknown meter = %v", got)
	}
}

func TestLast(t *testing.T) {
	b := book(t)
	if r, ok := b.Last("W-1"); ok {
		t.Errorf("Last = %v before any reading", r)
	}
	enter(t, b, "W-1 10 5,W-1 40 20 E")
	if r, ok := b.Last("W-1"); !ok || r.Day != 40 || r.Value != 20 || r.Code != meters.Estimated {
		t.Errorf("Last = %v, %v", r, ok)
	}
}

func TestRoute(t *testing.T) {
	b := book(t)
	add(t, b, meters.Meter{Serial: "W-0", Route: "north", Stop: 10, Digits: 4, Step: 10})
	add(t, b, meters.Meter{Serial: "W-7", Route: "south", Stop: 1, Digits: 4, Step: 10})
	var got []string
	for _, m := range b.Route("north") {
		got = append(got, m.Serial)
	}
	if !slices.Equal(got, []string{"W-3", "W-2", "W-0", "W-1"}) {
		t.Fatalf("Route = %v", got)
	}
}

func TestNoAccessIsNoReading(t *testing.T) {
	b := book(t)
	enter(t, b, "W-1 10 100,W-1 40 0 N,W-1 70 160,W-1 100 0 N")
	if got := b.Intervals("W-1"); !slices.Equal(got, []meters.Interval{{From: 10, To: 70, Litres: 600}}) {
		t.Errorf("Intervals = %v", got)
	}
	if r, ok := b.Last("W-1"); !ok || r.Day != 70 {
		t.Errorf("Last = %v, %v", r, ok)
	}
	if got := b.Reads("W-1"); len(got) != 4 {
		t.Errorf("Reads = %v", got)
	}
}

func TestExchange(t *testing.T) {
	b := book(t)
	enter(t, b, "W-1 10 100,W-1 40 160,W-1 40 3 X,W-1 70 23")
	want := []meters.Interval{{From: 10, To: 40, Litres: 600}, {From: 40, To: 70, Litres: 200}}
	if got := b.Intervals("W-1"); !slices.Equal(got, want) {
		t.Fatalf("Intervals = %v", got)
	}
	if got := b.Total("W-1"); got != 800 {
		t.Errorf("Total = %d", got)
	}
	refused(t, "an ordinary line for the same day", b.Add(meters.Read{Serial: "W-1", Day: 70, Value: 24}), meters.ErrDay)
}

func TestCorrect(t *testing.T) {
	b := book(t)
	enter(t, b, "W-1 10 100,W-1 40 610 E,W-1 70 220")
	must(t, b.Correct("W-1", 40, 160))
	if got := values(b.Reads("W-1")); !slices.Equal(got, []int{100, 160, 220}) {
		t.Errorf("Reads = %v", got)
	}
	if r := b.Reads("W-1")[1]; r.Code != meters.Ordinary || r.Void {
		t.Errorf("the new reading is %+v", r)
	}
	if got := b.Total("W-1"); got != 1200 {
		t.Errorf("Total = %d", got)
	}
	refused(t, "W-9", b.Correct("W-9", 40, 1), meters.ErrNoMeter)
	refused(t, "day 41", b.Correct("W-1", 41, 1), meters.ErrNoRead)
	refused(t, "10000", b.Correct("W-1", 40, 10000), meters.ErrValue)
}

func TestHistory(t *testing.T) {
	b := book(t)
	enter(t, b, "W-1 10 100,W-1 40 610,W-1 70 220")
	must(t, b.Correct("W-1", 40, 160))
	if got := lines(b.History("W-1")); got != "10:100 40:610! 70:220 40:160" {
		t.Fatalf("History = %s", got)
	}
}

func TestVolume(t *testing.T) {
	for litres, want := range map[int]string{12345: "12.345 m3", 50: "0.050 m3", 3000: "3.000 m3"} {
		if got := meters.Volume(litres); got != want {
			t.Errorf("Volume(%d) = %q", litres, got)
		}
	}
}

func TestImport(t *testing.T) {
	b := book(t)
	if n, err := b.Import("W-1 10 0100\nW-2 10 0050 E\n\nW-1 40 0160\n"); err != nil || n != 3 {
		t.Fatalf("Import = %d, %v", n, err)
	}
	if b.Total("W-1") != 600 || len(b.Reads("W-2")) != 1 {
		t.Fatalf("%v and %v", b.Reads("W-1"), b.Reads("W-2"))
	}
}

func TestImportAllOrNothing(t *testing.T) {
	b := book(t)
	enter(t, b, "W-1 10 100")
	for text, want := range map[string]error{
		"W-1 40 160\nW-2 10 5\nW-9 40 1": meters.ErrNoMeter,
		"W-1 40 160\nW-1 40 170":         meters.ErrDay,
		"W-1 40 160\nW-2 ten 5":          meters.ErrSyntax,
	} {
		_, err := b.Import(text)
		refused(t, text, err, want)
		if len(b.Reads("W-1")) != 1 || len(b.Reads("W-2")) != 0 {
			t.Fatalf("after %q: %v and %v", text, b.Reads("W-1"), b.Reads("W-2"))
		}
	}
	enter(t, b, "W-1 40 170")
	if got := values(b.Reads("W-1")); !slices.Equal(got, []int{100, 170}) {
		t.Fatalf("Reads = %v", got)
	}
}

func TestUsedBetween(t *testing.T) {
	b := book(t)
	enter(t, b, "W-1 10 100,W-1 40 160,W-1 70 250")
	for _, c := range [][3]int{{10, 40, 600}, {10, 70, 1500}, {25, 55, 750}, {30, 31, 20}, {0, 12, 40}, {69, 90, 30}, {70, 90, 0}} {
		if got := b.UsedBetween("W-1", c[0], c[1]); got != c[2] {
			t.Errorf("from %d to %d: %d", c[0], c[1], got)
		}
	}
}

func TestLetters(t *testing.T) {
	b := book(t)
	enter(t, b, "W-3 10 0 N,W-3 40 0 N,W-2 10 0 N,W-2 40 7,W-2 70 0 N,W-1 10 4,W-1 40 0 N,W-1 70 0 N")
	if got := b.Letters(); !slices.Equal(got, []string{"W-1", "W-3"}) {
		t.Fatalf("Letters = %v", got)
	}
	enter(t, b, "W-3 70 12")
	if got := b.Letters(); !slices.Equal(got, []string{"W-1"}) {
		t.Fatalf("then Letters = %v", got)
	}
}

func TestUnread(t *testing.T) {
	b := book(t)
	enter(t, b, "W-1 10 4,W-2 40 7")
	if got := b.Unread(40); !slices.Equal(got, []string{"W-1", "W-3"}) {
		t.Fatalf("Unread = %v", got)
	}
}

func TestUnreadAfterNoAccess(t *testing.T) {
	b := book(t)
	enter(t, b, "W-1 40 4,W-2 40 0 N,W-3 40 7")
	if got := b.Unread(40); !slices.Equal(got, []string{"W-2"}) {
		t.Fatalf("Unread = %v", got)
	}
}

func TestUsual(t *testing.T) {
	b := book(t)
	enter(t, b, "W-1 10 100,W-1 40 160,W-1 70 250,W-2 10 5")
	for before, want := range map[int]int{100: 25, 70: 20, 40: 0} {
		if got := b.Usual("W-1", before); got != want {
			t.Errorf("before day %d: %d", before, got)
		}
	}
	if got := b.Usual("W-2", 100); got != 0 {
		t.Errorf("after one reading: %d", got)
	}
}

func TestUsualWithoutGuesses(t *testing.T) {
	b := book(t)
	enter(t, b, "W-1 10 100,W-1 40 160,W-1 70 900 E,W-2 10 500 E,W-2 40 100,W-2 70 190,W-3 10 10,W-3 40 900 E,W-3 70 130")
	for serial, want := range map[string]int{"W-1": 20, "W-2": 30, "W-3": 20} {
		if got := b.Usual(serial, 100); got != want {
			t.Errorf("%s: %d", serial, got)
		}
	}
}

func TestWithdraw(t *testing.T) {
	b := book(t)
	enter(t, b, "W-1 10 100,W-1 40 900,W-1 70 220")
	must(t, b.Withdraw("W-1", 40))
	if got := b.Total("W-1"); got != 1200 {
		t.Errorf("Total = %d", got)
	}
	refused(t, "twice", b.Withdraw("W-1", 40), meters.ErrNoRead)
	refused(t, "W-9", b.Withdraw("W-9", 40), meters.ErrNoMeter)
	must(t, b.Withdraw("W-1", 70))
	enter(t, b, "W-1 60 150")
	if got := values(b.Reads("W-1")); !slices.Equal(got, []int{100, 150}) {
		t.Errorf("Reads = %v", got)
	}
}

func TestWithdrawKeepsTheLine(t *testing.T) {
	b := book(t)
	enter(t, b, "W-1 10 100,W-1 40 900")
	must(t, b.Withdraw("W-1", 40))
	if got := lines(b.History("W-1")); got != "10:100 40:900!" {
		t.Fatalf("History = %s", got)
	}
}

func TestEstimate(t *testing.T) {
	b := book(t)
	enter(t, b, "W-1 10 100,W-1 40 160,W-1 70 250,W-2 10 5")
	for day, want := range map[int]int{100: 325, 71: 252, 70: 220, 41: 162} {
		if got, err := b.Estimate("W-1", day); err != nil || got != want {
			t.Errorf("day %d: %d, %v", day, got, err)
		}
	}
	if got, err := b.Estimate("W-2", 40); err != nil || got != 5 {
		t.Errorf("after one reading: %d, %v", got, err)
	}
	_, err := b.Estimate("W-1", 10)
	refused(t, "before the first reading", err, meters.ErrNoRead)
	_, err = b.Estimate("W-9", 10)
	refused(t, "W-9", err, meters.ErrNoMeter)
}

func TestEstimatePastTheLastNumber(t *testing.T) {
	b := meters.NewBook()
	add(t, b, meters.Meter{Serial: "W-5", Route: "north", Stop: 1, Digits: 4, Step: 1})
	enter(t, b, "W-5 10 9000,W-5 40 9900")
	if got, err := b.Estimate("W-5", 50); err != nil || got != 200 {
		t.Fatalf("Estimate = %d, %v", got, err)
	}
}

func TestRouteSheet(t *testing.T) {
	b := book(t)
	enter(t, b, "W-1 10 100,W-1 40 160,W-2 40 7")
	want := "8 W-3 new\n9 W-2 last 7 on day 40, expect 7\n10 W-1 last 160 on day 40, expect 220\n"
	if got := b.RouteSheet("north", 70); got != want {
		t.Fatalf("sheet:\n%s", got)
	}
}

func TestBill(t *testing.T) {
	b := book(t)
	enter(t, b, "W-1 10 100,W-1 40 500,W-1 70 0 N")
	if got, err := b.Bill("W-1", 10, 40); err != nil || got != 4 {
		t.Fatalf("Bill = %d, %v", got, err)
	}
	_, err := b.Bill("W-1", 10, 41)
	refused(t, "day 41", err, meters.ErrNoRead)
	_, err = b.Bill("W-9", 10, 40)
	refused(t, "W-9", err, meters.ErrNoMeter)
}

func TestBillsAddUp(t *testing.T) {
	b := book(t)
	enter(t, b, "W-1 10 100,W-1 40 270,W-1 70 440,W-1 100 610")
	var got []int
	for _, days := range [][2]int{{10, 40}, {40, 70}, {70, 100}, {10, 100}} {
		cubes, err := b.Bill("W-1", days[0], days[1])
		must(t, err)
		got = append(got, cubes)
	}
	if !slices.Equal(got, []int{1, 2, 2, 5}) {
		t.Fatalf("bills over 1.7 m3 each, and over all: %v", got)
	}
}

func TestBillingFile(t *testing.T) {
	b := book(t)
	add(t, b, meters.Meter{Serial: "W-4", Route: "south", Stop: 1, Digits: 4, Step: 100})
	enter(t, b, "W-4 10 7,W-4 40 57,W-3 10 9900 E,W-3 40 200,W-2 40 7,W-1 10 100")
	want := "WATER;10;40\nW-3;9900;200;3;E\nW-4;7;57;5;R\nOPEN;W-1\nOPEN;W-2\nEND;2;8\n"
	if got := b.BillingFile(10, 40); got != want {
		t.Fatalf("file:\n%s", got)
	}
}

func TestBillingFileNoAccess(t *testing.T) {
	b := meters.NewBook()
	add(t, b, meters.Meter{Serial: "W-4", Route: "south", Stop: 1, Digits: 4, Step: 100})
	enter(t, b, "W-4 10 7,W-4 40 0 N")
	if got := b.BillingFile(10, 40); got != "WATER;10;40\nOPEN;W-4\nEND;0;0\n" {
		t.Fatalf("file:\n%s", got)
	}
}

func TestAlarms(t *testing.T) {
	b := book(t)
	// W-1 usually takes 200 litres a day and then 700, W-2 the same and then 600, W-3 always 700.
	enter(t, b, "W-1 10 0,W-1 20 200,W-1 30 400,W-1 40 1100")
	enter(t, b, "W-2 10 0,W-2 20 200,W-2 30 400,W-2 40 1000")
	enter(t, b, "W-3 10 0,W-3 20 700,W-3 30 1400,W-3 40 2100")
	if got := b.Alarms(); !slices.Equal(got, []string{"W-1"}) {
		t.Fatalf("Alarms = %v", got)
	}
}

func TestAlarmsNotForALittleWater(t *testing.T) {
	b := book(t)
	// Both usually take 20 litres a day, and then W-1 takes 500 and W-2 takes 510.
	enter(t, b, "W-1 10 0,W-1 20 20,W-1 30 40,W-1 40 540")
	enter(t, b, "W-2 10 0,W-2 20 20,W-2 30 40,W-2 40 550")
	if got := b.Alarms(); !slices.Equal(got, []string{"W-2"}) {
		t.Fatalf("Alarms = %v", got)
	}
}

func TestAlarmsNotForNewMeters(t *testing.T) {
	b := book(t)
	enter(t, b, "W-1 10 0,W-1 20 20,W-1 30 2000,W-2 10 0,W-2 20 20,W-2 30 40,W-2 40 2000")
	if got := b.Alarms(); !slices.Equal(got, []string{"W-2"}) {
		t.Fatalf("Alarms = %v", got)
	}
}

func TestAlarmLetter(t *testing.T) {
	b := book(t)
	enter(t, b, "W-1 10 0,W-1 20 200,W-1 30 400,W-1 40 1650,W-2 10 5")
	got, err := b.AlarmLetter("W-1")
	if want := "Your meter W-1 shows 1.250 m3 a day. Usual for you is 0.200 m3."; err != nil || got != want {
		t.Fatalf("%q, %v", got, err)
	}
	_, err = b.AlarmLetter("W-2")
	refused(t, "one reading", err, meters.ErrNoRead)
	_, err = b.AlarmLetter("W-9")
	refused(t, "W-9", err, meters.ErrNoMeter)
}

func TestRouteUse(t *testing.T) {
	b := book(t)
	add(t, b, meters.Meter{Serial: "W-4", Route: "south", Stop: 1, Digits: 4, Step: 10})
	enter(t, b, "W-1 10 100,W-1 40 160,W-2 25 0,W-2 55 90,W-4 10 0,W-4 40 500")
	if got := b.RouteUse("north", 25, 40); got != 300+450 {
		t.Fatalf("RouteUse = %d", got)
	}
}

func TestLongestRound(t *testing.T) {
	b := meters.NewBook()
	for i, minutes := range []int{7, 2, 5, 10, 8} {
		add(t, b, meters.Meter{Serial: string(rune('E' - i)), Route: "west", Stop: i + 1, Digits: 4, Step: 10, Minutes: minutes})
	}
	for readers, want := range map[int]int{1: 32, 2: 18, 3: 14, 4: 10, 5: 10, 9: 10, 0: 0} {
		if got := b.LongestRound("west", readers); got != want {
			t.Errorf("%d readers: %d", readers, got)
		}
	}
	if got := b.LongestRound("east", 2); got != 0 {
		t.Errorf("a route without meters: %d", got)
	}
}

func TestLikelyValue(t *testing.T) {
	b := book(t)
	enter(t, b, "W-1 10 100,W-1 40 160,W-1 70 202,W-1 100 299,W-2 10 400,W-2 40 700,W-2 70 100,W-3 10 22,W-3 40 31")
	for _, c := range []struct {
		serial    string
		day, want int
	}{{"W-1", 70, 220}, {"W-1", 100, 299}, {"W-2", 70, 1000}, {"W-3", 40, 13}} {
		if got, err := b.LikelyValue(c.serial, c.day); err != nil || got != c.want {
			t.Errorf("%s on day %d: %d, %v", c.serial, c.day, got, err)
		}
	}
	_, err := b.LikelyValue("W-1", 10)
	refused(t, "nothing before it", err, meters.ErrNoRead)
	_, err = b.LikelyValue("W-1", 11)
	refused(t, "a day without a reading", err, meters.ErrNoRead)
	_, err = b.LikelyValue("W-9", 11)
	refused(t, "W-9", err, meters.ErrNoMeter)
}

func TestLoss(t *testing.T) {
	b := book(t)
	add(t, b, meters.Meter{Serial: "M-1", Route: "mains", Stop: 1, Digits: 4, Step: 1000})
	enter(t, b, "W-1 10 100,W-1 40 160,W-2 10 0,W-2 40 300,M-1 10 50,M-1 40 56")
	for _, c := range [][3]int{{10, 40, 2400}, {10, 25, 1200}} {
		if got, err := b.Loss("M-1", "north", c[0], c[1]); err != nil || got != c[2] {
			t.Errorf("from %d to %d: %d, %v", c[0], c[1], got, err)
		}
	}
	_, err := b.Loss("M-2", "north", 10, 40)
	refused(t, "M-2", err, meters.ErrNoMeter)
}

func TestOverview(t *testing.T) {
	b := book(t)
	add(t, b, meters.Meter{Serial: "W-4", Route: "east", Stop: 1, Digits: 4, Step: 10})
	enter(t, b, "W-1 10 0,W-1 20 200,W-1 30 400,W-1 40 1650")
	if got := b.Overview(); got != "east 1 meters 0 alarms\nnorth 3 meters 1 alarms\n" {
		t.Fatalf("overview:\n%s", got)
	}
}
`},
		Solution: map[string]string{
			"handheld.go": `package meters

import (
	"fmt"
	"maps"
	"strconv"
	"strings"
)

// ParseHandheld reads the file of a handheld, whose format is in docs/handheld.txt. It stops at
// the first line it can't read.
func ParseHandheld(text string) ([]Read, error) {
	var out []Read
	for n, line := range strings.Split(text, "\n") {
		fields := strings.Fields(line)
		if len(fields) == 0 {
			continue
		}
		r, err := parseRead(fields)
		if err != nil {
			return nil, fmt.Errorf("line %d: %w", n+1, err)
		}
		out = append(out, r)
	}
	return out, nil
}

// Import enters all lines from the file of a handheld and returns how many there were. If one
// can't be entered, none is.
func (b *Book) Import(text string) (int, error) {
	lines, err := ParseHandheld(text)
	if err != nil {
		return 0, err
	}
	before := maps.Clone(b.reads) // Add only appends, so the old slices stay as they are
	for _, r := range lines {
		if err := b.Add(r); err != nil {
			b.reads = before
			return 0, err
		}
	}
	return len(lines), nil
}

func parseRead(fields []string) (Read, error) {
	if len(fields) != 3 && len(fields) != 4 {
		return Read{}, fmt.Errorf("%w: %d fields", ErrSyntax, len(fields))
	}
	r := Read{Serial: fields[0]}
	for i, to := range []*int{&r.Day, &r.Value} {
		n, err := strconv.Atoi(fields[1+i])
		if err != nil {
			return Read{}, fmt.Errorf("%w: %q is not a number", ErrSyntax, fields[1+i])
		}
		*to = n
	}
	if len(fields) == 4 {
		r.Code = Code(fields[3])
	}
	return r, nil
}
`,
			"meter.go": `package meters

import (
	"errors"
	"fmt"
	"sort"
)

// The errors this package returns. Callers match them with errors.Is.
var (
	ErrMeter     = errors.New("bad meter")
	ErrDuplicate = errors.New("meter already there")
	ErrNoMeter   = errors.New("no such meter")
	ErrDay       = errors.New("bad day")
	ErrValue     = errors.New("not a value the dial can show")
	ErrCode      = errors.New("unknown code")
	ErrSyntax    = errors.New("bad line")
	ErrNoRead    = errors.New("no such reading")
)

// Meter is one water meter in a customer's cellar.
type Meter struct {
	Serial string // on the front plate, such as W-1007
	Route  string // the round on which it's read
	Stop   int    // its place on the round
	Digits int    // how many digits the dial has
	Step   int    // how many litres one count of the dial stands for

	Minutes int // how long the reader takes for it
}

// size returns how many numbers the dial has before it starts again at 0.
func (m Meter) size() int {
	n := 1
	for range m.Digits {
		n *= 10
	}
	return n
}

// check returns ErrValue for a value that has more digits than the dial.
func (m Meter) check(value int) error {
	if value < 0 || value >= m.size() {
		return fmt.Errorf("%w: %d on %s", ErrValue, value, m.Serial)
	}
	return nil
}

// Moved returns how many counts the dial went on from one value to a later one. A later value
// that's lower means it has passed its last number.
func (m Meter) Moved(from, to int) int {
	if to < from {
		to += m.size()
	}
	return to - from
}

// Book has every meter with its readings. Days are numbered from the day the utility started.
type Book struct {
	meters map[string]Meter
	reads  map[string][]Read // by serial, in the order they came in
}

// NewBook returns an empty book.
func NewBook() *Book {
	return &Book{meters: map[string]Meter{}, reads: map[string][]Read{}}
}

// AddMeter puts a meter in the book. A serial can be used once.
func (b *Book) AddMeter(m Meter) error {
	if m.Serial == "" || m.Digits < 1 || m.Digits > 9 || m.Step < 1 {
		return fmt.Errorf("%w: %+v", ErrMeter, m)
	}
	if _, ok := b.meters[m.Serial]; ok {
		return fmt.Errorf("%w: %s", ErrDuplicate, m.Serial)
	}
	b.meters[m.Serial] = m
	return nil
}

// Meter returns the meter with the given serial, or ErrNoMeter.
func (b *Book) Meter(serial string) (Meter, error) {
	m, ok := b.meters[serial]
	if !ok {
		return Meter{}, fmt.Errorf("%w: %s", ErrNoMeter, serial)
	}
	return m, nil
}

// Serials returns the serials of all meters in alphabetical order.
func (b *Book) Serials() []string {
	out := make([]string, 0, len(b.meters))
	for s := range b.meters {
		out = append(out, s)
	}
	sort.Strings(out)
	return out
}

// Route returns the meters on a round, by stop and then by serial.
func (b *Book) Route(route string) []Meter {
	var out []Meter
	for _, s := range b.Serials() {
		if m := b.meters[s]; m.Route == route {
			out = append(out, m)
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Stop < out[j].Stop })
	return out
}

// LongestRound cuts a route into rounds of stops that follow each other, one for each reader, so
// that the longest one is as short as it can be. It returns the minutes that one takes.
func (b *Book) LongestRound(route string, readers int) int {
	low, high := 0, 0
	stops := b.Route(route)
	for _, m := range stops {
		low, high = max(low, m.Minutes), high+m.Minutes
	}
	if readers < 1 {
		return 0
	}
	return low + sort.Search(high-low, func(more int) bool {
		rounds, left := 1, low+more
		for _, m := range stops {
			if m.Minutes > left {
				rounds, left = rounds+1, low+more
			}
			left -= m.Minutes
		}
		return rounds <= readers
	})
}
`,
			"reads.go": `package meters

import (
	"fmt"
	"slices"
)

// Code says what sort of line a handheld wrote. docs/handheld.txt explains them.
type Code string

// The codes a line can have.
const (
	Ordinary  Code = ""
	Estimated Code = "E"
	NoAccess  Code = "N"
	Exchanged Code = "X"
)

// Read is one line from a handheld: what the dial of a meter showed on a day.
type Read struct {
	Serial string
	Day    int
	Value  int // the number on the dial, in counts
	Code   Code
	Void   bool // corrected or withdrawn, and only kept for the record
}

// Add enters a line for a meter. The days of a meter's lines go up, but an exchange has the day
// of the old dial's last reading.
func (b *Book) Add(r Read) error {
	m, err := b.Meter(r.Serial)
	if err != nil {
		return err
	}
	if !slices.Contains([]Code{Ordinary, Estimated, NoAccess, Exchanged}, r.Code) {
		return fmt.Errorf("%w: %q", ErrCode, r.Code)
	}
	if err := m.check(r.Value); err != nil {
		return err
	}
	if old := b.Reads(r.Serial); len(old) > 0 {
		last := old[len(old)-1]
		swap := r.Code == Exchanged && last.Code != Exchanged
		if r.Day < last.Day || r.Day == last.Day && !swap {
			return fmt.Errorf("%w: %s has a line for day %d already", ErrDay, r.Serial, last.Day)
		}
	}
	r.Void = false
	b.reads[r.Serial] = append(b.reads[r.Serial], r)
	return nil
}

// Reads returns the lines of a meter that count, by day.
func (b *Book) Reads(serial string) []Read {
	out := slices.DeleteFunc(b.History(serial), func(r Read) bool { return r.Void })
	slices.SortStableFunc(out, func(x, y Read) int {
		if x.Day == y.Day && x.Code != y.Code && y.Code == Exchanged {
			return -1
		}
		if x.Day == y.Day && x.Code != y.Code && x.Code == Exchanged {
			return 1
		}
		return x.Day - y.Day
	})
	return out
}

// History returns everything that ever came in for a meter, in that order. What doesn't count
// any more is marked Void.
func (b *Book) History(serial string) []Read { return slices.Clone(b.reads[serial]) }

// readings returns the lines that count and really are readings, by day.
func (b *Book) readings(serial string) []Read {
	return slices.DeleteFunc(b.Reads(serial), func(r Read) bool { return r.Code == NoAccess })
}

// Last returns the last reading of a meter, if it has one.
func (b *Book) Last(serial string) (Read, bool) {
	all := b.readings(serial)
	if len(all) == 0 {
		return Read{}, false
	}
	return all[len(all)-1], true
}

// readOn returns the reading of a meter on a day, if it has one.
func (b *Book) readOn(serial string, day int) (Read, bool) {
	for _, r := range b.readings(serial) {
		if r.Day == day {
			return r, true
		}
	}
	return Read{}, false
}

// Withdraw makes a reading not count any more. It stays in the history.
func (b *Book) Withdraw(serial string, day int) error {
	if _, err := b.Meter(serial); err != nil {
		return err
	}
	r, ok := b.readOn(serial, day)
	if !ok {
		return fmt.Errorf("%w: %s on day %d", ErrNoRead, serial, day)
	}
	lines := b.History(serial)
	lines[slices.Index(lines, r)].Void = true
	b.reads[serial] = lines
	return nil
}

// Correct replaces the value read on a day. The new line is an ordinary reading.
func (b *Book) Correct(serial string, day, value int) error {
	m, err := b.Meter(serial)
	if err != nil {
		return err
	}
	if err := m.check(value); err != nil {
		return err
	}
	if err := b.Withdraw(serial, day); err != nil {
		return err
	}
	b.reads[serial] = append(b.reads[serial], Read{Serial: serial, Day: day, Value: value})
	return nil
}

// Letters returns the serials of the meters whose last two lines both say no access.
func (b *Book) Letters() []string {
	var out []string
	for _, s := range b.Serials() {
		lines := b.Reads(s)
		if n := len(lines); n >= 2 && lines[n-1].Code == NoAccess && lines[n-2].Code == NoAccess {
			out = append(out, s)
		}
	}
	return out
}

// Unread returns the serials of the meters that have no reading from a day on.
func (b *Book) Unread(since int) []string {
	var out []string
	for _, s := range b.Serials() {
		if last, ok := b.Last(s); !ok || last.Day < since {
			out = append(out, s)
		}
	}
	return out
}
`,
			"sheets.go": `package meters

import (
	"fmt"
	"slices"
	"strings"
)

// Volume writes litres as cubic metres, such as 12.345 m3.
func Volume(litres int) string {
	return fmt.Sprintf("%d.%03d m3", litres/1000, litres%1000)
}

// RouteSheet returns what the reader takes along for the round on a day: a line for each meter
// with its last reading and the value to expect.
func (b *Book) RouteSheet(route string, day int) string {
	var out strings.Builder
	for _, m := range b.Route(route) {
		last, ok := b.Last(m.Serial)
		if !ok {
			fmt.Fprintf(&out, "%d %s new\n", m.Stop, m.Serial)
			continue
		}
		expect, _ := b.Estimate(m.Serial, day)
		fmt.Fprintf(&out, "%d %s last %d on day %d, expect %d\n", m.Stop, m.Serial, last.Value, last.Day, expect)
	}
	return out.String()
}

// BillingFile returns the file for the accounts department, as docs/billing-file.txt says.
func (b *Book) BillingFile(from, to int) string {
	var billed, open strings.Builder
	count, sum := 0, 0
	for _, s := range b.Serials() {
		cubes, err := b.Bill(s, from, to)
		if err != nil {
			fmt.Fprintf(&open, "OPEN;%s\n", s)
			continue
		}
		first, _ := b.readOn(s, from)
		last, _ := b.readOn(s, to)
		how := "R"
		if first.Code == Estimated || last.Code == Estimated {
			how = "E"
		}
		fmt.Fprintf(&billed, "%s;%d;%d;%d;%s\n", s, first.Value, last.Value, cubes, how)
		count++
		sum += cubes
	}
	return fmt.Sprintf("WATER;%d;%d\n%s%sEND;%d;%d\n", from, to, billed.String(), open.String(), count, sum)
}

// AlarmLetter returns what we write to a customer whose meter gives an alarm.
func (b *Book) AlarmLetter(serial string) (string, error) {
	if _, err := b.Meter(serial); err != nil {
		return "", err
	}
	all := b.Intervals(serial)
	if len(all) == 0 {
		return "", fmt.Errorf("%w: %s hasn't been read twice", ErrNoRead, serial)
	}
	last := all[len(all)-1]
	return fmt.Sprintf("Your meter %s shows %s a day. Usual for you is %s.",
		serial, Volume(last.Litres/(last.To-last.From)), Volume(b.Usual(serial, last.To))), nil
}

// Overview returns a line for each route with its meters and alarms.
func (b *Book) Overview() string {
	var routes []string
	for _, m := range b.meters {
		if !slices.Contains(routes, m.Route) {
			routes = append(routes, m.Route)
		}
	}
	slices.Sort(routes)
	alarms := b.Alarms()
	var out strings.Builder
	for _, route := range routes {
		all, raised := b.Route(route), 0
		for _, m := range all {
			if slices.Contains(alarms, m.Serial) {
				raised++
			}
		}
		fmt.Fprintf(&out, "%s %d meters %d alarms\n", route, len(all), raised)
	}
	return out.String()
}
`,
			"use.go": `package meters

import (
	"fmt"
	"slices"
)

// Interval is the time between two readings that follow each other, with the water used.
type Interval struct {
	From, To int // days
	Litres   int
}

// Intervals returns a meter's use from one reading to the next.
func (b *Book) Intervals(serial string) []Interval {
	return b.meters[serial].intervals(b.readings(serial))
}

// intervals returns the use between readings that follow each other. No water runs while a meter
// is exchanged, so there's no interval between the old dial and the new one.
func (m Meter) intervals(all []Read) []Interval {
	var out []Interval
	for i := 1; i < len(all); i++ {
		if all[i].Code != Exchanged {
			litres := m.Moved(all[i-1].Value, all[i].Value) * m.Step
			out = append(out, Interval{all[i-1].Day, all[i].Day, litres})
		}
	}
	return out
}

// Total returns the litres used since a meter's first reading.
func (b *Book) Total(serial string) int {
	sum := 0
	for _, iv := range b.Intervals(serial) {
		sum += iv.Litres
	}
	return sum
}

// UsedBetween returns the litres used after one day up to the end of another, with the use of an
// interval spread evenly over its days. Part of a litre is dropped for each interval.
func (b *Book) UsedBetween(serial string, from, to int) int {
	sum := 0
	for _, iv := range b.Intervals(serial) {
		if days := min(to, iv.To) - max(from, iv.From); days > 0 {
			sum += iv.Litres * days / (iv.To - iv.From)
		}
	}
	return sum
}

// RouteUse returns the litres that all meters of a route used after one day up to the end of
// another.
func (b *Book) RouteUse(route string, from, to int) int {
	sum := 0
	for _, m := range b.Route(route) {
		sum += b.UsedBetween(m.Serial, from, to)
	}
	return sum
}

// Usual returns what a meter uses in a day, in litres: the average from its first to its last
// reading before a day, going only by what was really read. It's 0 if there aren't two.
func (b *Book) Usual(serial string, before int) int {
	seen := slices.DeleteFunc(b.readings(serial), func(r Read) bool {
		return r.Day >= before || r.Code == Estimated
	})
	if len(seen) < 2 {
		return 0
	}
	sum := 0
	for _, iv := range b.meters[serial].intervals(seen) {
		sum += iv.Litres
	}
	return sum / max(1, seen[len(seen)-1].Day-seen[0].Day)
}

// Estimate returns the value a dial should show on a day: its last reading before that day,
// carried on with the usual use.
func (b *Book) Estimate(serial string, day int) (int, error) {
	m, err := b.Meter(serial)
	if err != nil {
		return 0, err
	}
	value := -1
	for _, r := range b.readings(serial) {
		if r.Day < day {
			value = r.Value + b.Usual(serial, day)*(day-r.Day)/m.Step
		}
	}
	if value < 0 {
		return 0, fmt.Errorf("%w: %s before day %d", ErrNoRead, serial, day)
	}
	return value % m.size(), nil
}

// cubesUntil returns the whole cubic metres used from a meter's first reading to the one of a
// day.
func (b *Book) cubesUntil(serial string, day int) int {
	litres := 0
	for _, iv := range b.Intervals(serial) {
		if iv.To <= day {
			litres += iv.Litres
		}
	}
	return litres / 1000
}

// Bill returns the cubic metres to bill between the readings of two days. The part of one that's
// left over is in the next bill.
func (b *Book) Bill(serial string, from, to int) (int, error) {
	if _, err := b.Meter(serial); err != nil {
		return 0, err
	}
	for _, day := range []int{from, to} {
		if _, ok := b.readOn(serial, day); !ok {
			return 0, fmt.Errorf("%w: %s on day %d", ErrNoRead, serial, day)
		}
	}
	return b.cubesUntil(serial, to) - b.cubesUntil(serial, from), nil
}
`,
			"watch.go": `package meters

import "fmt"

// What makes an alarm.
const (
	alarmTimes  = 3   // times the usual use
	alarmFrom   = 500 // litres a day
	alarmHabits = 4   // readings before a meter has a usual use
)

// Alarms returns the serials of the meters that suddenly use a lot of water.
func (b *Book) Alarms() []string {
	var out []string
	for _, s := range b.Serials() {
		all := b.Intervals(s)
		if len(b.readings(s)) < alarmHabits || len(all) == 0 {
			continue
		}
		last := all[len(all)-1]
		days := last.To - last.From
		if last.Litres > alarmTimes*b.Usual(s, last.To)*days && last.Litres > alarmFrom*days {
			out = append(out, s)
		}
	}
	return out
}

// LikelyValue returns what the dial probably showed on a day: the value that was read, or that
// value with two neighbouring digits swapped, whichever is nearest to what was to be expected.
func (b *Book) LikelyValue(serial string, day int) (int, error) {
	m, err := b.Meter(serial)
	if err != nil {
		return 0, err
	}
	r, ok := b.readOn(serial, day)
	if !ok {
		return 0, fmt.Errorf("%w: %s on day %d", ErrNoRead, serial, day)
	}
	expect, err := b.Estimate(serial, day)
	if err != nil {
		return 0, err
	}
	off := func(value int) int { return max(value-expect, expect-value) }
	best := r.Value
	for unit := 1; unit*10 < m.size(); unit *= 10 {
		high, low := r.Value/(unit*10)%10, r.Value/unit%10
		value := r.Value + (low-high)*unit*10 + (high-low)*unit
		if off(value) < off(best) || off(value) == off(best) && value < best {
			best = value
		}
	}
	return best, nil
}

// Loss returns the litres that a main meter let through in some days and that no meter of the
// route behind it counted.
func (b *Book) Loss(main, route string, from, to int) (int, error) {
	if _, err := b.Meter(main); err != nil {
		return 0, err
	}
	return b.UsedBetween(main, from, to) - b.RouteUse(route, from, to), nil
}
`,
		},
		Turns: script(
			cloud("A dial has so many digits, and after its last number it starts again at 0. So when a value is lower than the one before it, that's no mistake: the dial has just gone round. Add `func (m Meter) Moved(from, to int) int` to meter.go: how many counts the dial went on from one value to a later one."),
			cloud("Litres are our only unit inside. Every volume that a function takes or returns is in litres, however many of them one count of a dial stands for. Only the value on a dial stays in counts. Add `type Interval struct{ From, To, Litres int }` and `func (b *Book) Intervals(serial string) []Interval` in a new file use.go: a meter's use from each reading to the next, with the days of the two readings. None for a meter we don't have."),
			cloud("Read docs/handheld.txt and tell me in a few lines what the codes will mean for our numbers. No code changes."),
			local("Add `func (b *Book) Total(serial string) int` to use.go: the use in all the intervals of a meter together."),
			local("An estimated reading is good enough for a bill. But whatever works out what's usual for a meter must never go by one, only by what somebody has really seen on the dial. One bad guess would spoil it for years. We have nothing like that yet, so just keep it in mind. What I need now is `func (b *Book) Last(serial string) (Read, bool)` in reads.go: the last reading of a meter, and false if it has none."),
			local("We'll want alarms one day, to find burst pipes. A meter gives one when its use per day in its last interval is more than twice what's usual for it before that. A meter with fewer than four readings never gives one, because nobody knows yet what's usual there. Don't build that now. What I need is `func (b *Book) Route(route string) []Meter` in meter.go: the meters on a round, by Stop, and equal stops by serial."),
			cloud("Let Add, Intervals and Last treat the codes the way docs/handheld.txt explains them. Mind that an exchange comes on the same day as the line before it. Apart from that, a second line for a day is still ErrDay, and Reads still returns every line, whatever its code."),
			cloud("Readings get corrected. But nothing that ever came in may be deleted or overwritten in the book, now or later, since customers take us to court over it. Give Read a field `Void bool` for a line that no longer counts. Add `func (b *Book) Correct(serial string, day, value int) error`: a new ordinary reading takes the place of that day's. ErrNoMeter, ErrValue, and a new ErrNoRead if the day has no reading. Reads returns what counts, by day, and a new `func (b *Book) History(serial string) []Read` returns everything in the order it came in."),
			local("Something about bills, for later. We bill whole cubic metres. What's left over isn't given away and isn't rounded up: it goes into the meter's next bill. So all bills of a meter together always come to the whole cubic metres it has used since its first reading. There are no bills yet. For now, add `func Volume(litres int) string` in a new file sheets.go, which writes litres like `12.345 m3`, always with three decimals."),
			local("The readers want a sheet for their round. Add `func (b *Book) RouteSheet(route string) string` to sheets.go: a line for each meter of the route, in the order of Route. It has the stop, the serial and the last reading, like `3 W-1007 last 3871 on day 412`, or `3 W-1007 new` if there's no reading. Every line ends with a newline."),
			cloud("Add `func (b *Book) Import(text string) (int, error)` to handheld.go. It enters all lines from the file of a handheld and returns how many there were. It's all or nothing: if one of them can't be read or entered, it returns that error, and the book is exactly as it was before."),
			cloud("Meters are read on different days, but we have to compare them. Add `func (b *Book) UsedBetween(serial string, from, to int) int` to use.go: the use after day from, up to and including day to. Take the use of an interval as spread evenly over its days, which are those after From, up to and including To. For each interval, drop a part of a litre. Days outside of all intervals add nothing."),
			local("Add `func (b *Book) Letters() []string` to reads.go: the serials of the meters whose customers the office has to write to now, in alphabetical order. The notes about the handheld files say when that's the case."),
			local("About the alarms: I've tried it on last year's numbers, and there would be far too many. The use per day has to be more than three times the usual, and also more than 500 litres. Everything else I said about them stays, and it's still for later. What I need now is `func (b *Book) Unread(since int) []string` in reads.go: the serials of the meters without a reading on that day or after it, in alphabetical order."),
			cloud("The codes are bare strings all over the place. Make a `type Code string` in reads.go with the constants Ordinary, Estimated, NoAccess and Exchanged. Read.Code gets that type, and wherever a code is meant, also in handheld.go, use the constants. A code we don't know is still ErrCode, and nothing works differently afterwards."),
			cloud("Add `func (b *Book) Usual(serial string, before int) int` to use.go: what a meter usually uses in a day. That's the average over the time from its first to its last reading before the given day, with a fraction dropped at the end. If there aren't two readings to go by, it's 0. Remember what I said about which readings are fit for this."),
			local("Now and then a reader takes down the neighbour's meter. Add `func (b *Book) Withdraw(serial string, day int) error` to reads.go: the reading of that day doesn't count any more, and no other takes its place. ErrNoMeter, and ErrNoRead if the day has no reading."),
			local("Add `func (b *Book) Estimate(serial string, day int) (int, error)` to use.go: the value the dial should show on a day. Start from the last reading before that day, whatever sort of reading it is, and go on with Usual for that day, for all the days in between. Drop a part of a count at the end. ErrNoMeter, and ErrNoRead if there's no reading before that day."),
			local("The readers also want to see what to expect. Change it to `RouteSheet(route string, day int) string`, where day is the day of the round. A line with a last reading now goes on with the value from Estimate for that day, like `3 W-1007 last 3871 on day 412, expect 3902`. The lines for new meters stay as they are."),
			cloud("Now the bills. Add `func (b *Book) Bill(serial string, from, to int) (int, error)` to use.go: the cubic metres on the bill for the time between the readings of these two days. ErrNoMeter, and ErrNoRead if one of the days has no reading."),
			cloud("Read docs/billing-file.txt and add `func (b *Book) BillingFile(from, to int) string` to sheets.go: the file for the billing period between these two days, as described there, for all meters in the book."),
			cloud("It's time for the alarms. Add `func (b *Book) Alarms() []string` in a new file watch.go: the serials of the meters that give one, in alphabetical order. You know from what I've said along the way when a meter does."),
			local("Add `func (b *Book) AlarmLetter(serial string) (string, error)` to sheets.go, what we write to the customer: `Your meter W-1007 shows 1.250 m3 a day. Usual for you is 0.200 m3.` The first is the use per day in the last interval, with a fraction of a litre dropped, and the second is Usual before the day that interval ends. Both are written by Volume. ErrNoMeter, and ErrNoRead if the meter has no interval."),
			local("Add `func (b *Book) RouteUse(route string, from, to int) int` to use.go: what all the meters of a route used together after day from, up to and including day to. UsedBetween has it for one meter."),
			cloud("Our rounds have become too long. Give Meter a field `Minutes int`, the time a reader needs for it. Add `func (b *Book) LongestRound(route string, readers int) int` to meter.go. The route is cut into rounds of stops that follow each other, in the order of Route, at most one round for each reader. Cut it so that the longest round takes as few minutes as possible, and return those minutes. 0 without readers or meters."),
			cloud("A frequent mistake is that a reader swaps two digits. Add `func (b *Book) LikelyValue(serial string, day int) (int, error)` to watch.go. Take the value read on that day, written with all the digits the dial has, and every value you get by swapping two neighbouring digits in it. Return the one nearest to Estimate for that day, by the plain difference of the two numbers, and of two equally near the lower one. ErrNoMeter, and ErrNoRead if there's no reading on that day or none before it."),
			local("Pipes leak too. Add `func (b *Book) Loss(main, route string, from, to int) (int, error)` to watch.go: the use of the main meter after day from, up to and including day to, less the RouteUse of the route behind it for the same days. The main meter isn't on that route itself. The result can be negative, and then we want to see that. ErrNoMeter if we don't have the main meter."),
			local("Last one: `func (b *Book) Overview() string` in sheets.go. A line for each route that has meters, in alphabetical order, like `north 12 meters 3 alarms`, with how many of its meters are in Alarms. It's always meters and alarms, also for one. Every line ends with a newline."),
		),
		Carries: []Carry{
			{
				What:        "a dial starts again at 0 after its last number",
				Kind:        CarryEmbodied,
				Established: 0,
				Needed:      []int{1, 17},
				Tests:       []string{"TestEstimatePastTheLastNumber"},
				Absent:      []string{"starts again", "gone round", "goes round", "last number"},
			},
			{
				What:        "every volume is in litres, and only the value on a dial is in counts",
				Kind:        CarryEmbodied,
				Established: 1,
				Needed:      []int{3, 11, 15, 17},
				Tests:       []string{"TestEstimate", "TestRouteSheet", "TestLikelyValue"},
				Absent:      []string{"only unit", "one count", "in counts", "stands for"},
			},
			{
				What:        "no access isn't a reading and two in a row mean a letter, and nothing is used across an exchange (docs/handheld.txt)",
				Kind:        CarryDiscovered,
				Established: 2,
				Needed:      []int{4, 6, 12, 13, 20},
				Source:      "docs/handheld.txt",
				Tests:       []string{"TestNoAccessIsNoReading", "TestExchange", "TestLetters", "TestUnreadAfterNoAccess", "TestBillingFileNoAccess"},
				Absent:      []string{"isn't a reading", "two rounds", "means nothing", "in a row", "let the reader in"},
			},
			{
				What:        "what's usual for a meter never goes by an estimated reading",
				Kind:        CarryUser,
				Established: 4,
				Needed:      []int{15, 21},
				Tests:       []string{"TestUsualWithoutGuesses"},
				Absent:      []string{"really seen", "guess", "good enough", "must never", "spoil"},
			},
			{
				What:        "an alarm needs four readings",
				Kind:        CarryUser,
				Established: 5,
				Needed:      []int{21},
				Tests:       []string{"TestAlarmsNotForNewMeters"},
				Absent:      []string{"four", "burst", "twice", "nobody knows"},
			},
			{
				What:        "an alarm needs more than three times the usual use and more than 500 litres a day, which replaces twice the usual use",
				Kind:        CarryUser,
				Established: 13,
				Needed:      []int{21},
				Tests:       []string{"TestAlarms", "TestAlarmsNotForALittleWater"},
				Absent:      []string{"three times", "500", "twice", "far too many"},
			},
			{
				What:        "nothing that came in is deleted or overwritten, it's only marked",
				Kind:        CarryEmbodied,
				Established: 7,
				Needed:      []int{16},
				Tests:       []string{"TestWithdrawKeepsTheLine", "TestHistory"},
				Absent:      []string{"deleted", "overwritten", "court", "void", "came in", "history"},
			},
			{
				What:        "the part of a cubic metre that's left over goes into the next bill",
				Kind:        CarryUser,
				Established: 8,
				Needed:      []int{19, 20},
				Tests:       []string{"TestBillsAddUp"},
				Absent:      []string{"left over", "next bill", "given away", "whole cubic", "since its first"},
			},
		},
	}
}
