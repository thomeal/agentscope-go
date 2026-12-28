package s2

func long4C02() Task {
	return Task{
		ID:     "s2-long4-c02-ski-hire",
		Set:    "long",
		System: system("the desk program of a ski hire shop"),
		Files: map[string]string{
			"docs/binding-chart.md": `# Binding chart

The release setting for a guest's bindings, in tenths: 25 on this chart is 2.5 on
the binding. Start at the row for the guest's weight.

    row   weight            setting
    1     up to 25 kg       10
    2     26 to 35 kg       15
    3     36 to 45 kg       20
    4     46 to 55 kg       25
    5     56 to 65 kg       35
    6     66 to 75 kg       45
    7     76 to 90 kg       55
    8     91 kg and more    70

Then move along the chart:

- A beginner stays on that row. A steady skier moves one row down the page, to
  the higher settings, and a fast skier two rows.
- A guest aged 9 or younger, or 50 or older, moves one row up the page.

Add up the moves before you make them. If they lead off the chart, use its first
or last row.

Without a weight there is no setting. Do not guess one.
`,
			"docs/till-roll.md": `# The till roll

The printer at the desk takes plain text, 32 characters to a line. This is a
receipt for two pieces of gear, hired for 4 days from day 12:

    ANA RUIZ
    --------------------------------
    S104 ski                     168
    B27 boot                     245
    --------------------------------
    BACK ON DAY                   15
    TO PAY                    137.00

- The guest's name is in capitals. A name longer than 32 characters is cut off
  there.
- The gear is in the order in which it was handed over: tag, a space, kind, and
  the size at the right.
- A line with something at the right is filled up with spaces to exactly 32
  characters. No other line has spaces at its end.
- The hire's first day counts, so 4 days from day 12 end on day 15.
- Money has a point and two decimals, and no currency.
- Every line ends with a newline, the last one too.
`,
			"docs/workshop.md": `# Notes from the workshop

What the bench wants from the people at the desk.

- Skis need wax and edges after 5 hires. When a pair of skis comes back from its
  fifth hire, or a later one, it goes to the bench and not to the rack.
- Boots come to us after 12 hires, for buckles and liners. Same thing: they go to
  the bench when they come back.
- Poles and helmets have no fixed service. However often they were hired, they go
  back on the rack.
- When we are done with a piece it goes on the rack again, and its count of
  hires starts over at 0.
- Do not send us anything that a guest still has. It happened twice last winter.
- Edges that a stone has torn out and a helmet that has had a real crash cannot be
  repaired. Scrap them. We keep the label so that nobody uses the number again.
- We look at the board in the morning and take the gear in the order it hangs
  there, so there is no need to phone us about a single pair.
`,
			"gear.go": `package skihire

// State is where a piece of gear is.
type State string

const (
	Rack  State = "rack"  // in the shop, ready to go
	Out   State = "out"   // with a guest
	Bench State = "bench" // in the workshop
)

// Item is one piece of gear. A pair of skis, boots or poles is one piece.
type Item struct {
	Tag   string // the label on the gear, such as S104
	Kind  string // ski, boot, pole or helmet
	Size  int    // boots in millimetres of foot, everything else in centimetres
	State State
	Trips int // times it was hired out since the workshop last had it
}

// Stock is all the gear the shop owns.
type Stock struct {
	items []Item
}

// NewStock returns a stock of the given gear, in that order.
func NewStock(items ...Item) *Stock {
	return &Stock{items: append([]Item(nil), items...)}
}

// find returns the piece with a tag, or nil.
func (s *Stock) find(tag string) *Item {
	for i := range s.items {
		if s.items[i].Tag == tag {
			return &s.items[i]
		}
	}
	return nil
}

// Get returns a copy of the piece with a tag and whether there is one.
func (s *Stock) Get(tag string) (Item, bool) {
	if it := s.find(tag); it != nil {
		return *it, true
	}
	return Item{}, false
}

// Items returns a copy of all the gear, in stock order.
func (s *Stock) Items() []Item {
	return append([]Item(nil), s.items...)
}
`,
			"go.mod": goMod,
			"guest.go": `package skihire

import (
	"fmt"
	"strconv"
	"strings"
)

// Guest is somebody who hires gear.
type Guest struct {
	Name   string
	Age    int
	Height int // cm
	Weight int // kg, 0 when the guest would rather not say
	Level  int // 1 beginner, 2 steady, 3 fast
	Foot   int // mm
	Head   int // cm, the size of the helmet
}

// ParseGuest reads a guest from the desk's form, which is one line with the
// fields of Guest in order and semicolons between them.
func ParseGuest(line string) (Guest, error) {
	f := strings.Split(line, ";")
	if len(f) != 7 {
		return Guest{}, fmt.Errorf("guest %q: want 7 fields, have %d", line, len(f))
	}
	g := Guest{Name: strings.TrimSpace(f[0])}
	for i, to := range []*int{&g.Age, &g.Height, &g.Weight, &g.Level, &g.Foot, &g.Head} {
		n, err := strconv.Atoi(strings.TrimSpace(f[i+1]))
		if err != nil || n < 0 {
			return Guest{}, fmt.Errorf("guest %q: bad number %q", line, f[i+1])
		}
		*to = n
	}
	if g.Level < 1 || g.Level > 3 {
		return Guest{}, fmt.Errorf("guest %q: no level %d", line, g.Level)
	}
	return g, nil
}
`,
			"load.go": `package skihire

import (
	"fmt"
	"strconv"
	"strings"
)

// ParseStock reads a stock list with one piece of gear per line: its tag, kind,
// size, state and trips. Blank lines and lines starting with # are skipped.
func ParseStock(text string) (*Stock, error) {
	s := NewStock()
	for _, line := range strings.Split(text, "\n") {
		f := strings.Fields(line)
		if len(f) == 0 || strings.HasPrefix(f[0], "#") {
			continue
		}
		if len(f) != 5 {
			return nil, fmt.Errorf("gear %q: want 5 fields, have %d", line, len(f))
		}
		size, err := strconv.Atoi(f[2])
		if err != nil {
			return nil, fmt.Errorf("gear %q: bad size", line)
		}
		trips, err := strconv.Atoi(f[4])
		if err != nil {
			return nil, fmt.Errorf("gear %q: bad trips", line)
		}
		if s.find(f[0]) != nil {
			return nil, fmt.Errorf("gear %q: the tag is on the list already", line)
		}
		s.items = append(s.items, Item{Tag: f[0], Kind: f[1], Size: size, State: State(f[3]), Trips: trips})
	}
	return s, nil
}
`,
			"price.go": `package skihire

// dayRate is what a kind of gear costs for a day, in cents.
var dayRate = map[string]int{
	"ski":    2400,
	"boot":   1200,
	"pole":   400,
	"helmet": 650,
}

// DayRate returns the cents a kind of gear costs for a day, 0 for a kind the shop
// does not have. All money in this module is in cents.
func DayRate(kind string) int { return dayRate[kind] }
`,
			"skihire_test.go": `package skihire

import "testing"

const stockList = "# tag kind size state trips\n" +
	"S104 ski 168 rack 3\n" +
	"S105 ski 160 bench 5\n" +
	"\n" +
	"B27 boot 245 out 1\n"

func TestParseStock(t *testing.T) {
	s, err := ParseStock(stockList)
	if err != nil {
		t.Fatal(err)
	}
	if got := s.Items(); len(got) != 3 || got[1].Tag != "S105" || got[1].State != Bench {
		t.Fatalf("Items = %+v", got)
	}
	it, ok := s.Get("B27")
	if !ok || it != (Item{Tag: "B27", Kind: "boot", Size: 245, State: Out, Trips: 1}) {
		t.Errorf("Get = %+v, %v", it, ok)
	}
	if _, ok := s.Get("B99"); ok {
		t.Error("found a piece that is not there")
	}
	if _, err := ParseStock("S1 ski 160 rack 0\nS1 ski 170 rack 0\n"); err == nil {
		t.Error("two pieces with one tag were taken")
	}
}

func TestItemsIsACopy(t *testing.T) {
	s := NewStock(Item{Tag: "P1", Kind: "pole", Size: 115, State: Rack})
	s.Items()[0].State = Out
	if it, _ := s.Get("P1"); it.State != Rack {
		t.Errorf("state %s", it.State)
	}
}

func TestParseGuest(t *testing.T) {
	g, err := ParseGuest("Ana Ruiz; 34; 168; 62; 2; 245; 56")
	if err != nil {
		t.Fatal(err)
	}
	if g != (Guest{Name: "Ana Ruiz", Age: 34, Height: 168, Weight: 62, Level: 2, Foot: 245, Head: 56}) {
		t.Errorf("got %+v", g)
	}
	if _, err := ParseGuest("Ana Ruiz; 34; 168; 62; 4; 245; 56"); err == nil {
		t.Error("level 4 was taken")
	}
}

func TestDayRate(t *testing.T) {
	if DayRate("ski") != 2400 || DayRate("sledge") != 0 {
		t.Errorf("rates %d, %d", DayRate("ski"), DayRate("sledge"))
	}
}
`,
		},
		Hidden: map[string]string{hiddenName: `package skihire_test

import (
	"errors"
	"reflect"
	"slices"
	"strings"
	"testing"

	skihire "fixture"
)

func item(tag, kind string, size int, state skihire.State, trips int) skihire.Item {
	return skihire.Item{Tag: tag, Kind: kind, Size: size, State: state, Trips: trips}
}

// shop has gear in every place and nothing close to its next service.
func shop() *skihire.Stock {
	return skihire.NewStock(
		item("S1", "ski", 160, skihire.Rack, 1), item("S2", "ski", 170, skihire.Rack, 0),
		item("S3", "ski", 170, skihire.Bench, 6), item("S4", "ski", 175, skihire.Out, 2),
		item("B1", "boot", 240, skihire.Rack, 2), item("B2", "boot", 260, skihire.Rack, 1),
		item("P1", "pole", 115, skihire.Rack, 4), item("H1", "helmet", 56, skihire.Rack, 0),
	)
}

func state(t *testing.T, s *skihire.Stock, tag string) skihire.State {
	t.Helper()
	it, ok := s.Get(tag)
	if !ok {
		t.Fatalf("no %s", tag)
	}
	return it.State
}

func ok(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

// untouched checks that a refused move has left no trace.
func untouched(t *testing.T, s *skihire.Stock, err error) {
	t.Helper()
	if err == nil {
		t.Error("the move was not refused")
	}
	if got := s.Items(); !reflect.DeepEqual(got, shop().Items()) {
		t.Errorf("the gear is now %+v", got)
	}
}

func adult() skihire.Guest {
	return skihire.Guest{Name: "Ana Ruiz", Age: 34, Height: 168, Weight: 62, Level: 1, Foot: 245, Head: 56}
}

func aged(age int) skihire.Guest {
	g := adult()
	g.Age = age
	return g
}

var (
	fullSet  = []string{"ski", "boot", "pole", "helmet"}
	noHelmet = []string{"ski", "boot", "pole"}
)

func TestHandOut(t *testing.T) {
	s := shop()
	ok(t, s.HandOut(1, "S1", "B1"))
	it, _ := s.Get("S1")
	if it.State != skihire.Out || it.Trips != 2 || state(t, s, "B1") != skihire.Out {
		t.Fatalf("Items = %+v", s.Items())
	}
}

func TestHandOutRefusals(t *testing.T) {
	if err := shop().HandOut(1, "X9"); !errors.Is(err, skihire.ErrNoTag) {
		t.Errorf("unknown tag: %v", err)
	}
	if err := shop().HandOut(1, "S3"); !errors.Is(err, skihire.ErrWrongPlace) {
		t.Errorf("on the bench: %v", err)
	}
}

func TestHandOutAllOrNothing(t *testing.T) {
	s := shop()
	untouched(t, s, s.HandOut(1, "S1", "B1", "S4"))
}

func TestTakeBack(t *testing.T) {
	s := shop()
	ok(t, s.TakeBack(1, "S4"))
	if it, _ := s.Get("S4"); it.State != skihire.Rack || it.Trips != 2 {
		t.Fatalf("S4 = %+v", it)
	}
	if err := s.TakeBack(1, "S1"); !errors.Is(err, skihire.ErrWrongPlace) {
		t.Errorf("from the rack: %v", err)
	}
}

func TestTakeBackAllOrNothing(t *testing.T) {
	s := shop()
	untouched(t, s, s.TakeBack(1, "S4", "X9"))
}

func TestJournal(t *testing.T) {
	s := shop()
	ok(t, s.HandOut(12, "S1", "B1"))
	ok(t, s.TakeBack(14, "B1"))
	want := []string{"12 S1 rack>out", "12 B1 rack>out", "14 B1 out>rack"}
	if got := s.Journal(); !reflect.DeepEqual(got, want) {
		t.Fatalf("Journal = %q", got)
	}
}

func TestWornSkisGoToTheBench(t *testing.T) {
	s := skihire.NewStock(item("S1", "ski", 160, skihire.Rack, 3), item("S2", "ski", 160, skihire.Rack, 4))
	ok(t, s.HandOut(1, "S1", "S2"))
	ok(t, s.TakeBack(2, "S1", "S2"))
	if state(t, s, "S1") != skihire.Rack || state(t, s, "S2") != skihire.Bench {
		t.Fatalf("Items = %+v", s.Items())
	}
}

func TestBootsGoToTheBenchLater(t *testing.T) {
	s := skihire.NewStock(item("B1", "boot", 240, skihire.Out, 11), item("B2", "boot", 240, skihire.Out, 12))
	ok(t, s.TakeBack(2, "B1", "B2"))
	if state(t, s, "B1") != skihire.Rack || state(t, s, "B2") != skihire.Bench {
		t.Fatalf("Items = %+v", s.Items())
	}
}

func TestPolesNeverGoToTheBench(t *testing.T) {
	s := skihire.NewStock(item("P1", "pole", 115, skihire.Out, 40), item("H1", "helmet", 56, skihire.Out, 40))
	ok(t, s.TakeBack(2, "P1", "H1"))
	if state(t, s, "P1") != skihire.Rack || state(t, s, "H1") != skihire.Rack {
		t.Fatalf("Items = %+v", s.Items())
	}
}

func TestServiced(t *testing.T) {
	s := shop()
	ok(t, s.Serviced(3, "S3"))
	if state(t, s, "S3") != skihire.Rack {
		t.Fatalf("Items = %+v", s.Items())
	}
}

func TestServicedCountsAgain(t *testing.T) {
	s := shop()
	ok(t, s.Serviced(3, "S3"))
	if it, _ := s.Get("S3"); it.Trips != 0 {
		t.Fatalf("S3 = %+v", it)
	}
}

func TestServicedRefusals(t *testing.T) {
	if err := shop().Serviced(3, "S4"); !errors.Is(err, skihire.ErrWrongPlace) {
		t.Errorf("with a guest: %v", err)
	}
	if err := shop().Serviced(3, "X9"); !errors.Is(err, skihire.ErrNoTag) {
		t.Errorf("unknown tag: %v", err)
	}
}

func TestServicedAllOrNothing(t *testing.T) {
	s := shop()
	untouched(t, s, s.Serviced(3, "S3", "S1"))
}

func TestServicedJournal(t *testing.T) {
	s := shop()
	ok(t, s.Serviced(3, "S3"))
	if got := s.Journal(); !reflect.DeepEqual(got, []string{"3 S3 bench>rack"}) {
		t.Fatalf("Journal = %q", got)
	}
}

func TestSwap(t *testing.T) {
	s := shop()
	ok(t, s.Swap(5, "S4", "S2"))
	it, _ := s.Get("S2")
	if state(t, s, "S4") != skihire.Rack || it.State != skihire.Out || it.Trips != 1 {
		t.Fatalf("Items = %+v", s.Items())
	}
}

func TestSwapWornSkis(t *testing.T) {
	s := skihire.NewStock(item("S1", "ski", 160, skihire.Out, 5), item("S2", "ski", 160, skihire.Rack, 0))
	ok(t, s.Swap(5, "S1", "S2"))
	if state(t, s, "S1") != skihire.Bench || state(t, s, "S2") != skihire.Out {
		t.Fatalf("Items = %+v", s.Items())
	}
}

func TestSwapAllOrNothing(t *testing.T) {
	s := shop()
	untouched(t, s, s.Swap(5, "S4", "S3"))
	untouched(t, s, s.Swap(5, "S1", "S2"))
}

func TestSwapJournal(t *testing.T) {
	s := shop()
	ok(t, s.Swap(5, "S4", "S2"))
	got := s.Journal()
	slices.Sort(got)
	if !reflect.DeepEqual(got, []string{"5 S2 rack>out", "5 S4 out>rack"}) {
		t.Fatalf("Journal = %q", got)
	}
}

func TestScrap(t *testing.T) {
	s := shop()
	ok(t, s.Scrap(6, "S1", "S3"))
	if state(t, s, "S1") != skihire.Gone || state(t, s, "S3") != skihire.Gone {
		t.Fatalf("Items = %+v", s.Items())
	}
}

func TestScrapRefusals(t *testing.T) {
	if err := shop().Scrap(6, "S4"); !errors.Is(err, skihire.ErrWrongPlace) {
		t.Errorf("with a guest: %v", err)
	}
	if err := shop().Scrap(6, "X9"); !errors.Is(err, skihire.ErrNoTag) {
		t.Errorf("unknown tag: %v", err)
	}
}

func TestScrapAllOrNothing(t *testing.T) {
	s := shop()
	untouched(t, s, s.Scrap(6, "S1", "S4"))
}

func TestScrapJournal(t *testing.T) {
	s := shop()
	ok(t, s.Scrap(6, "S1", "S3"))
	if got := s.Journal(); !reflect.DeepEqual(got, []string{"6 S1 rack>gone", "6 S3 bench>gone"}) {
		t.Fatalf("Journal = %q", got)
	}
}

func TestQuote(t *testing.T) {
	for days, want := range map[int]int{1: 4000, 3: 12000, 4: 15200, 7: 24800} {
		if got := skihire.Quote(adult(), noHelmet, days); got != want {
			t.Errorf("%d days: %d, want %d", days, got, want)
		}
	}
}

func TestQuoteRounds(t *testing.T) {
	if got := skihire.Quote(adult(), []string{"helmet"}, 4); got != 2500 {
		t.Errorf("a helmet for 4 days: %d", got)
	}
	if got := skihire.Quote(adult(), []string{"ski", "boot"}, 4); got != 13700 {
		t.Errorf("skis and boots for 4 days: %d", got)
	}
}

func TestQuoteChild(t *testing.T) {
	if got := skihire.Quote(aged(8), fullSet, 2); got != 4000 {
		t.Errorf("a child: %d", got)
	}
	if got := skihire.Quote(aged(15), fullSet, 2); got != 9300 {
		t.Errorf("a guest of 15: %d", got)
	}
}

func TestQuoteFourteen(t *testing.T) {
	if got := skihire.Quote(aged(14), fullSet, 2); got != 4000 {
		t.Errorf("a guest of 14: %d", got)
	}
}

func TestPartyQuote(t *testing.T) {
	if got := skihire.PartyQuote([]skihire.Guest{adult(), adult(), aged(8)}, noHelmet, 1); got != 10000 {
		t.Errorf("one child: %d", got)
	}
	if got := skihire.PartyQuote([]skihire.Guest{adult(), aged(7), aged(8)}, noHelmet, 1); got != 7200 {
		t.Errorf("two children: %d", got)
	}
}

func TestPartyQuoteFourteen(t *testing.T) {
	if got := skihire.PartyQuote([]skihire.Guest{adult(), aged(13), aged(14)}, noHelmet, 1); got != 7200 {
		t.Errorf("got %d", got)
	}
}

func TestPartyQuoteRoundsOnce(t *testing.T) {
	// 2470 cents each
	if got := skihire.PartyQuote([]skihire.Guest{adult(), adult()}, []string{"helmet"}, 4); got != 4950 {
		t.Errorf("got %d", got)
	}
}

func TestLateFee(t *testing.T) {
	for minutes, want := range map[int]int{30: 0, 31: 800, 60: 800, 61: 1600, 241: 4000, 900: 4000} {
		if got := skihire.LateFee(adult(), noHelmet, minutes); got != want {
			t.Errorf("%d minutes: %d, want %d", minutes, got, want)
		}
	}
}

func TestLateFeeRounds(t *testing.T) {
	for minutes, want := range map[int]int{45: 650, 90: 1250} {
		if got := skihire.LateFee(adult(), []string{"ski", "helmet"}, minutes); got != want {
			t.Errorf("%d minutes: %d, want %d", minutes, got, want)
		}
	}
}

func TestLateFeeChild(t *testing.T) {
	if got := skihire.LateFee(aged(8), fullSet, 90); got != 800 {
		t.Errorf("got %d", got)
	}
}

func TestLateFeeFourteen(t *testing.T) {
	if got := skihire.LateFee(aged(14), fullSet, 90); got != 800 {
		t.Errorf("got %d", got)
	}
}

func TestDamage(t *testing.T) {
	if got := skihire.Damage("ski", 10); got != 3800 {
		t.Errorf("skis: %d", got)
	}
	if got := skihire.Damage("helmet", 100); got != 6500 {
		t.Errorf("a helmet: %d", got)
	}
}

func TestDamageRounds(t *testing.T) {
	if got := skihire.Damage("pole", 15); got != 550 {
		t.Errorf("poles: %d", got)
	}
}

func TestLengths(t *testing.T) {
	g := adult()
	for level, want := range map[int]int{1: 153, 2: 163, 3: 168} {
		g.Level = level
		if got := skihire.SkiLength(g); got != want {
			t.Errorf("level %d: %d, want %d", level, got, want)
		}
	}
	if got := skihire.PoleLength(g); got != 115 {
		t.Errorf("poles: %d", got)
	}
}

func TestPick(t *testing.T) {
	s := skihire.NewStock(
		item("S1", "ski", 170, skihire.Rack, 3), item("S2", "ski", 160, skihire.Rack, 2),
		item("S3", "ski", 160, skihire.Rack, 1), item("S4", "ski", 165, skihire.Out, 0),
		item("P1", "pole", 165, skihire.Rack, 0),
	)
	for size, want := range map[int]string{165: "S3", 166: "S1", 100: "S3"} {
		if got, err := s.Pick("ski", size); err != nil || got.Tag != want {
			t.Errorf("size %d: %+v, %v, want %s", size, got, err, want)
		}
	}
	if _, err := s.Pick("boot", 240); !errors.Is(err, skihire.ErrNone) {
		t.Errorf("err = %v", err)
	}
}

func TestOutfit(t *testing.T) {
	got, err := shop().Outfit(adult())
	if err != nil || !reflect.DeepEqual(got, []string{"S1", "B2", "P1", "H1"}) {
		t.Fatalf("Outfit = %v, %v", got, err)
	}
	g := adult()
	g.Foot = 265
	if _, err := shop().Outfit(g); !errors.Is(err, skihire.ErrNone) {
		t.Errorf("no boots big enough: %v", err)
	}
}

func setting(t *testing.T, weight, level, age int) int {
	t.Helper()
	got, err := skihire.Release(skihire.Guest{Weight: weight, Level: level, Age: age})
	if err != nil {
		t.Fatal(err)
	}
	return got
}

func TestReleaseRows(t *testing.T) {
	for weight, want := range map[int]int{25: 10, 26: 15, 45: 20, 55: 25, 56: 35, 75: 45, 90: 55, 91: 70} {
		if got := setting(t, weight, 1, 30); got != want {
			t.Errorf("%d kg: %d, want %d", weight, got, want)
		}
	}
}

func TestReleaseMoves(t *testing.T) {
	for _, c := range [][4]int{{62, 2, 30, 45}, {62, 3, 49, 55}, {62, 1, 50, 25}, {40, 1, 9, 15}, {40, 1, 10, 20}, {62, 2, 60, 35}} {
		if got := setting(t, c[0], c[1], c[2]); got != c[3] {
			t.Errorf("%d kg, level %d, age %d: %d, want %d", c[0], c[1], c[2], got, c[3])
		}
	}
}

func TestReleaseOffTheChart(t *testing.T) {
	if got := setting(t, 80, 3, 30); got != 70 {
		t.Errorf("a heavy fast skier: %d", got)
	}
	if got := setting(t, 95, 3, 60); got != 70 {
		t.Errorf("an older one: %d", got)
	}
	if got := setting(t, 20, 2, 7); got != 10 {
		t.Errorf("a small child: %d", got)
	}
}

func TestReleaseNoWeight(t *testing.T) {
	if _, err := skihire.Release(skihire.Guest{Level: 2, Age: 30}); !errors.Is(err, skihire.ErrWeight) {
		t.Fatalf("err = %v", err)
	}
}

func receipt(t *testing.T, h skihire.Hire) string {
	t.Helper()
	got, err := skihire.Receipt(shop(), h)
	if err != nil {
		t.Fatal(err)
	}
	return got
}

func TestReceipt(t *testing.T) {
	want := "ANA RUIZ\n" + strings.Repeat("-", 32) + "\n" +
		"S1 ski                       160\n" +
		"B1 boot                      240\n" + strings.Repeat("-", 32) + "\n" +
		"BACK ON DAY                   14\n" +
		"TO PAY                    108.00\n"
	if got := receipt(t, skihire.Hire{Guest: adult(), Tags: []string{"S1", "B1"}, Day: 12, Days: 3}); got != want {
		t.Fatalf("Receipt =\n%s", got)
	}
}

func TestReceiptLongName(t *testing.T) {
	g := adult()
	g.Name = "Maria del Carmen Echeverria Goikoetxea"
	first, _, _ := strings.Cut(receipt(t, skihire.Hire{Guest: g, Tags: []string{"P1"}, Day: 1, Days: 1}), "\n")
	if first != "MARIA DEL CARMEN ECHEVERRIA GOIK" {
		t.Fatalf("first line %q", first)
	}
}

func TestReceiptUnknownTag(t *testing.T) {
	_, err := skihire.Receipt(shop(), skihire.Hire{Guest: adult(), Tags: []string{"X9"}, Day: 1, Days: 1})
	if !errors.Is(err, skihire.ErrNoTag) {
		t.Fatalf("err = %v", err)
	}
}

func TestRackBoard(t *testing.T) {
	want := "ski: 2 ready, 1 out, 1 on the bench\nboot: 2 ready, 0 out, 0 on the bench\n" +
		"pole: 1 ready, 0 out, 0 on the bench\nhelmet: 1 ready, 0 out, 0 on the bench\n"
	if got := skihire.RackBoard(shop()); got != want {
		t.Errorf("RackBoard = %q", got)
	}
	if got := skihire.RackBoard(skihire.NewStock(item("B1", "boot", 240, skihire.Out, 1))); got != "boot: 0 ready, 1 out, 0 on the bench\n" {
		t.Errorf("RackBoard = %q", got)
	}
}

func TestWhere(t *testing.T) {
	s := shop()
	ok(t, s.HandOut(3, "S1"))
	ok(t, s.TakeBack(5, "S1"))
	ok(t, s.HandOut(5, "S1"))
	for day, want := range map[int]skihire.State{2: skihire.Rack, 3: skihire.Out, 4: skihire.Out, 5: skihire.Out, 9: skihire.Out} {
		if got, err := s.Where("S1", day); err != nil || got != want {
			t.Errorf("day %d: %s, %v, want %s", day, got, err, want)
		}
	}
	ok(t, s.TakeBack(10, "S4"))
	if got, err := s.Where("S4", 9); err != nil || got != skihire.Out {
		t.Errorf("S4 before it came back: %s, %v", got, err)
	}
	if _, err := s.Where("X9", 1); !errors.Is(err, skihire.ErrNoTag) {
		t.Errorf("err = %v", err)
	}
}

func TestDayReport(t *testing.T) {
	s := shop()
	ok(t, s.HandOut(3, "S1", "B1", "P1"))
	ok(t, s.TakeBack(3, "B1"))
	ok(t, s.HandOut(4, "H1"))
	if got := skihire.DayReport(s, 3); got != "day 3: 3 out, 1 back\n" {
		t.Errorf("DayReport = %q", got)
	}
}

func TestLongOut(t *testing.T) {
	s := shop()
	ok(t, s.HandOut(3, "S1", "P1"))
	ok(t, s.HandOut(4, "S2"))
	ok(t, s.TakeBack(5, "S1"))
	ok(t, s.HandOut(5, "S1"))
	ok(t, s.HandOut(8, "B1"))
	if got := s.LongOut(9, 4); !reflect.DeepEqual(got, []string{"P1", "S2", "S1"}) {
		t.Errorf("LongOut = %v", got)
	}
	if got := s.LongOut(9, 5); !reflect.DeepEqual(got, []string{"P1", "S2"}) {
		t.Errorf("LongOut = %v", got)
	}
}

func TestOutfitParty(t *testing.T) {
	s := skihire.NewStock(
		item("S1", "ski", 153, skihire.Rack, 0), item("S2", "ski", 160, skihire.Rack, 0),
		item("B1", "boot", 250, skihire.Rack, 0), item("B2", "boot", 260, skihire.Rack, 0),
		item("P1", "pole", 115, skihire.Rack, 0), item("P2", "pole", 120, skihire.Rack, 0),
		item("H1", "helmet", 56, skihire.Rack, 0), item("H2", "helmet", 58, skihire.Rack, 0),
	)
	before := s.Items()
	got, err := s.OutfitParty([]skihire.Guest{adult(), adult()})
	if err != nil || !reflect.DeepEqual(got, [][]string{{"S1", "B1", "P1", "H1"}, {"S2", "B2", "P2", "H2"}}) {
		t.Errorf("OutfitParty = %v, %v", got, err)
	}
	if _, err := s.OutfitParty([]skihire.Guest{adult(), adult(), adult()}); !errors.Is(err, skihire.ErrNone) {
		t.Errorf("three guests: %v", err)
	}
	if !reflect.DeepEqual(s.Items(), before) || len(s.Journal()) != 0 {
		t.Errorf("the stock changed: %+v", s.Items())
	}
}

func TestBenchBoard(t *testing.T) {
	s := skihire.NewStock(
		item("S1", "ski", 160, skihire.Bench, 5), item("S2", "ski", 170, skihire.Rack, 0), item("B1", "boot", 240, skihire.Bench, 1),
	)
	if got := skihire.BenchBoard(s); got != "S1 ski 160, 5 hires\nB1 boot 240, 1 hire\n" {
		t.Errorf("BenchBoard = %q", got)
	}
	if got := skihire.BenchBoard(skihire.NewStock()); got != "nothing on the bench\n" {
		t.Errorf("BenchBoard = %q", got)
	}
}
`},
		Solution: map[string]string{
			"desk.go": `package skihire

import (
	"fmt"
	"strings"
)

// Hire is gear handed to one guest for a number of days.
type Hire struct {
	Guest Guest
	Tags  []string
	Day   int // the first day
	Days  int
}

const rollWidth = 32 // characters on a line of the till roll

// spread writes one text at the left and one at the right of a till roll line.
func spread(left, right string) string {
	return fmt.Sprintf("%s%*s\n", left, rollWidth-len([]rune(left)), right)
}

// Receipt returns a hire's receipt for the till roll, laid out as
// docs/till-roll.md says.
func Receipt(s *Stock, h Hire) (string, error) {
	name := []rune(strings.ToUpper(h.Guest.Name))
	rule := strings.Repeat("-", rollWidth) + "\n"
	var b strings.Builder
	b.WriteString(string(name[:min(len(name), rollWidth)]) + "\n" + rule)
	var kinds []string
	for _, tag := range h.Tags {
		it := s.find(tag)
		if it == nil {
			return "", ErrNoTag
		}
		kinds = append(kinds, it.Kind)
		b.WriteString(spread(it.Tag+" "+it.Kind, fmt.Sprint(it.Size)))
	}
	b.WriteString(rule)
	b.WriteString(spread("BACK ON DAY", fmt.Sprint(h.Day+h.Days-1)))
	pay := Quote(h.Guest, kinds, h.Days)
	b.WriteString(spread("TO PAY", fmt.Sprintf("%d.%02d", pay/100, pay%100)))
	return b.String(), nil
}

// RackBoard says for each kind of gear how much of it is where.
func RackBoard(s *Stock) string {
	var b strings.Builder
	for _, kind := range []string{"ski", "boot", "pole", "helmet"} {
		n := map[State]int{}
		for _, it := range s.items {
			if it.Kind == kind {
				n[it.State]++
			}
		}
		if n[Rack]+n[Out]+n[Bench] > 0 {
			fmt.Fprintf(&b, "%s: %d ready, %d out, %d on the bench\n", kind, n[Rack], n[Out], n[Bench])
		}
	}
	return b.String()
}

// DayReport says how many pieces guests took and brought back on a day.
func DayReport(s *Stock, day int) string {
	out, back := 0, 0
	for _, e := range s.journal {
		if e.day != day {
			continue
		}
		if e.to == Out {
			out++
		}
		if e.from == Out {
			back++
		}
	}
	return fmt.Sprintf("day %d: %d out, %d back\n", day, out, back)
}

// BenchBoard lists the gear in the workshop for the people who work there.
func BenchBoard(s *Stock) string {
	var b strings.Builder
	for _, it := range s.items {
		if it.State != Bench {
			continue
		}
		hires := "hires"
		if it.Trips == 1 {
			hires = "hire"
		}
		fmt.Fprintf(&b, "%s %s %d, %d %s\n", it.Tag, it.Kind, it.Size, it.Trips, hires)
	}
	if b.Len() == 0 {
		return "nothing on the bench\n"
	}
	return b.String()
}
`,
			"fit.go": `package skihire

import (
	"errors"
	"fmt"
)

var (
	// ErrNone is for a kind of gear of which nothing suitable is on the rack.
	ErrNone = errors.New("nothing suitable on the rack")
	// ErrWeight is for a guest whose weight the shop does not know.
	ErrWeight = errors.New("weight unknown")
)

// SkiLength returns the length of ski for a guest, in cm.
func SkiLength(g Guest) int {
	switch g.Level {
	case 1:
		return g.Height - 15
	case 2:
		return g.Height - 5
	}
	return g.Height
}

// PoleLength returns the length of pole for a guest: seven tenths of the height,
// down to a multiple of 5 cm.
func PoleLength(g Guest) int { return g.Height * 7 / 10 / 5 * 5 }

// Pick returns the piece on the rack that is closest to a size. Of two sizes that
// are equally close it takes the smaller one, and within a size the piece with
// the fewest trips.
func (s *Stock) Pick(kind string, size int) (Item, error) {
	return s.pick(kind, size, 0)
}

// pick is Pick for gear that is of a least size.
func (s *Stock) pick(kind string, size, least int) (Item, error) {
	var best Item
	for _, it := range s.items {
		if it.Kind != kind || it.State != Rack || it.Size < least {
			continue
		}
		if best.Tag == "" || closer(it, best, size) {
			best = it
		}
	}
	if best.Tag == "" {
		return Item{}, ErrNone
	}
	return best, nil
}

// closer reports whether a suits a size better than b.
func closer(a, b Item, size int) bool {
	da, db := max(a.Size-size, size-a.Size), max(b.Size-size, size-b.Size)
	if da != db {
		return da < db
	}
	if a.Size != b.Size {
		return a.Size < b.Size
	}
	return a.Trips < b.Trips
}

// Outfit picks skis, boots, poles and a helmet for a guest and returns their
// tags. The boots are never smaller than the guest's feet.
func (s *Stock) Outfit(g Guest) ([]string, error) {
	var tags []string
	for _, want := range []struct {
		kind        string
		size, least int
	}{
		{"ski", SkiLength(g), 0}, {"boot", g.Foot, g.Foot}, {"pole", PoleLength(g), 0}, {"helmet", g.Head, 0},
	} {
		it, err := s.pick(want.kind, want.size, want.least)
		if err != nil {
			return nil, err
		}
		tags = append(tags, it.Tag)
	}
	return tags, nil
}

// bindingChart is the chart in docs/binding-chart.md. The last row has no limit.
var bindingChart = []struct{ upTo, setting int }{
	{25, 10}, {35, 15}, {45, 20}, {55, 25}, {65, 35}, {75, 45}, {90, 55}, {0, 70},
}

// Release returns the setting for a guest's bindings, in tenths.
func Release(g Guest) (int, error) {
	if g.Weight <= 0 {
		return 0, ErrWeight
	}
	last := len(bindingChart) - 1
	row := 0
	for row < last && g.Weight > bindingChart[row].upTo {
		row++
	}
	row += g.Level - 1
	if g.Age <= 9 || g.Age >= 50 {
		row--
	}
	return bindingChart[max(0, min(row, last))].setting, nil
}

// OutfitParty picks an outfit for everybody in a party, in turn, without using a
// piece twice. The stock stays as it is.
func (s *Stock) OutfitParty(party []Guest) ([][]string, error) {
	left := NewStock(s.items...)
	var out [][]string
	for _, g := range party {
		tags, err := left.Outfit(g)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", g.Name, err)
		}
		for _, tag := range tags {
			left.find(tag).State = Out
		}
		out = append(out, tags)
	}
	return out, nil
}
`,
			"gear.go": `package skihire

// State is where a piece of gear is.
type State string

const (
	Rack  State = "rack"  // in the shop, ready to go
	Out   State = "out"   // with a guest
	Bench State = "bench" // in the workshop
	Gone  State = "gone"  // scrapped
)

// Item is one piece of gear. A pair of skis, boots or poles is one piece.
type Item struct {
	Tag   string // the label on the gear, such as S104
	Kind  string // ski, boot, pole or helmet
	Size  int    // boots in millimetres of foot, everything else in centimetres
	State State
	Trips int // times it was hired out since the workshop last had it
}

// Stock is all the gear the shop owns.
type Stock struct {
	items   []Item
	journal []entry // every move, oldest first
}

// NewStock returns a stock of the given gear, in that order.
func NewStock(items ...Item) *Stock {
	return &Stock{items: append([]Item(nil), items...)}
}

// find returns the piece with a tag, or nil.
func (s *Stock) find(tag string) *Item {
	for i := range s.items {
		if s.items[i].Tag == tag {
			return &s.items[i]
		}
	}
	return nil
}

// Get returns a copy of the piece with a tag and whether there is one.
func (s *Stock) Get(tag string) (Item, bool) {
	if it := s.find(tag); it != nil {
		return *it, true
	}
	return Item{}, false
}

// Items returns a copy of all the gear, in stock order.
func (s *Stock) Items() []Item {
	return append([]Item(nil), s.items...)
}
`,
			"moves.go": `package skihire

import (
	"errors"
	"fmt"
	"slices"
)

var (
	// ErrNoTag is for a tag that is on no piece of gear.
	ErrNoTag = errors.New("no gear with that tag")
	// ErrWrongPlace is for gear that is not where a move would take it from.
	ErrWrongPlace = errors.New("gear is not where it should be")
)

// entry is one piece's move in the journal.
type entry struct {
	day      int
	tag      string
	from, to State
}

// serviceAfter is the number of hires after which the workshop wants to see a
// kind of gear. The other kinds have no fixed service.
var serviceAfter = map[string]int{"ski": 5, "boot": 12}

// afterHire returns where a piece goes when a guest brings it back.
func afterHire(it *Item) State {
	if n, ok := serviceAfter[it.Kind]; ok && it.Trips >= n {
		return Bench
	}
	return Rack
}

// check reports whether every piece exists and is in one of the places a move may
// start from.
func (s *Stock) check(tags []string, from ...State) error {
	for _, tag := range tags {
		it := s.find(tag)
		if it == nil {
			return ErrNoTag
		}
		if !slices.Contains(from, it.State) {
			return ErrWrongPlace
		}
	}
	return nil
}

// move puts one piece somewhere else and writes it in the journal.
func (s *Stock) move(day int, it *Item, to State) {
	s.journal = append(s.journal, entry{day, it.Tag, it.State, to})
	it.State = to
}

// HandOut gives gear from the rack to a guest: all of it, or none if a piece
// cannot go.
func (s *Stock) HandOut(day int, tags ...string) error {
	if err := s.check(tags, Rack); err != nil {
		return err
	}
	for _, tag := range tags {
		it := s.find(tag)
		it.Trips++
		s.move(day, it, Out)
	}
	return nil
}

// TakeBack puts gear a guest returns on the rack, or on the bench when its
// service is due.
func (s *Stock) TakeBack(day int, tags ...string) error {
	if err := s.check(tags, Out); err != nil {
		return err
	}
	for _, tag := range tags {
		it := s.find(tag)
		s.move(day, it, afterHire(it))
	}
	return nil
}

// Serviced puts gear the workshop is done with back on the rack.
func (s *Stock) Serviced(day int, tags ...string) error {
	if err := s.check(tags, Bench); err != nil {
		return err
	}
	for _, tag := range tags {
		it := s.find(tag)
		it.Trips = 0
		s.move(day, it, Rack)
	}
	return nil
}

// Swap takes one piece back from a guest and hands out another in its place.
func (s *Stock) Swap(day int, old, new string) error {
	if err := s.check([]string{new}, Rack); err != nil {
		return err
	}
	if err := s.TakeBack(day, old); err != nil {
		return err
	}
	return s.HandOut(day, new)
}

// Scrap takes gear in the shop or the workshop out of use for good.
func (s *Stock) Scrap(day int, tags ...string) error {
	if err := s.check(tags, Rack, Bench); err != nil {
		return err
	}
	for _, tag := range tags {
		s.move(day, s.find(tag), Gone)
	}
	return nil
}

// Journal returns a line for every move of every piece, oldest first.
func (s *Stock) Journal() []string {
	var out []string
	for _, e := range s.journal {
		out = append(out, fmt.Sprintf("%d %s %s>%s", e.day, e.tag, e.from, e.to))
	}
	return out
}

// Where returns the place a piece was in at the end of a day.
func (s *Stock) Where(tag string, day int) (State, error) {
	it := s.find(tag)
	if it == nil {
		return "", ErrNoTag
	}
	for _, e := range s.journal {
		if e.tag == tag && e.day > day {
			return e.from, nil // its first move after that day
		}
	}
	return it.State, nil
}

// LongOut returns the tags of the gear a guest has had for at least a number of
// days, the longest first.
func (s *Stock) LongOut(day, days int) []string {
	last := map[string]int{}
	for i, e := range s.journal {
		last[e.tag] = i
	}
	var out []string
	for i, e := range s.journal {
		if last[e.tag] == i && e.to == Out && day-e.day >= days {
			out = append(out, e.tag)
		}
	}
	return out
}
`,
			"price.go": `package skihire

// dayRate is what a kind of gear costs for a day, in cents.
var dayRate = map[string]int{
	"ski":    2400,
	"boot":   1200,
	"pole":   400,
	"helmet": 650,
}

// newPrice is what the shop pays for a kind of gear, in cents.
var newPrice = map[string]int{
	"ski":    38000,
	"boot":   21000,
	"pole":   3500,
	"helmet": 6500,
}

// DayRate returns the cents a kind of gear costs for a day, 0 for a kind the shop
// does not have. All money in this module is in cents.
func DayRate(kind string) int { return dayRate[kind] }

// isChild reports whether a guest has children's prices.
func isChild(g Guest) bool { return g.Age < 15 }

// payable rounds an amount a guest has to pay up to the next 50 cents.
func payable(cents int) int { return (cents + 49) / 50 * 50 }

// cost is what gear costs a guest for a number of days, before rounding. From the
// fourth day on a day costs 80% of the rate. Children pay half and nothing for a
// helmet.
func cost(g Guest, kinds []string, days int) int {
	rates := 0
	for _, kind := range kinds {
		if isChild(g) && kind == "helmet" {
			continue
		}
		rates += dayRate[kind]
	}
	if isChild(g) {
		rates /= 2
	}
	return rates*min(days, 3) + rates*8/10*max(days-3, 0)
}

// Quote returns what a guest pays to hire gear for a number of days.
func Quote(g Guest, kinds []string, days int) int {
	return payable(cost(g, kinds, days))
}

// PartyQuote returns what a party pays when everybody hires the same kinds of
// gear. With two children or more it gets 10% off.
func PartyQuote(party []Guest, kinds []string, days int) int {
	total, children := 0, 0
	for _, g := range party {
		total += cost(g, kinds, days)
		if isChild(g) {
			children++
		}
	}
	if children >= 2 {
		total = total * 9 / 10
	}
	return payable(total)
}

// LateFee returns what a guest pays for bringing gear back late: a fifth of its
// price for one day for every hour begun, a whole day's price at most, and nothing
// for the first half hour.
func LateFee(g Guest, kinds []string, minutes int) int {
	if minutes <= 30 {
		return 0
	}
	hours := min((minutes+59)/60, 5)
	return payable(cost(g, kinds, 1) * hours / 5)
}

// Damage returns what a guest pays for breaking gear, as a share of its price new.
func Damage(kind string, percent int) int {
	return payable(newPrice[kind] * percent / 100)
}
`,
		},
		Turns: script(
			cloud("Start with handing gear out. In a new moves.go add `func (s *Stock) HandOut(day int, tags ...string) error`: every piece goes from Rack to Out and its Trips goes up by one. Add `var ErrNoTag = errors.New(\"no gear with that tag\")` and `var ErrWrongPlace = errors.New(\"gear is not where it should be\")`, for a piece that isn't on the rack. More functions that move gear will follow, and they all report those two problems with these two errors. The day isn't used yet."),
			cloud("We had a mess at the desk on Saturday: one wrong tag in a family's gear and half of it was booked out, half not. From now on a call that moves gear does the whole job or changes nothing at all. That goes for HandOut and for everything like it that we add later."),
			local("Read docs/workshop.md and tell me in a few lines what the bench expects from the desk. No code changes."),
			local("Now the way back. Add `func (s *Stock) TakeBack(day int, tags ...string) error` to moves.go: every piece goes from Out to Rack, and its Trips stays as it is."),
			local("We want to be able to trace a piece. Add `func (s *Stock) Journal() []string`, oldest line first, with lines like \"12 S104 rack>out\": the day, the tag, where it was and where it went. Whatever moves a piece, now or later, writes one such line for each piece it moves."),
			cloud("Prices, in price.go: `func Quote(g Guest, kinds []string, days int) int`, what the guest pays to hire one of each kind for that many days. The first three days cost the day rate, and from the fourth on a day costs 80% of it. For a child, that is anyone under 12, everything is half price and the helmet is free, whatever we charge for."),
			cloud("Nobody at the desk wants small coins. Any amount a guest has to pay us is rounded up to the next 50 cents, once, at the very end of the sum. Build that into Quote, and keep it in mind for every other charge we come up with."),
			local("Create fit.go with `func SkiLength(g Guest) int`: the guest's height less 15 cm for level 1, less 5 cm for level 2, and the full height for level 3. And `func PoleLength(g Guest) int`: seven tenths of the height, taken down to a multiple of 5 cm."),
			local("Read docs/binding-chart.md. Does our Guest have everything it needs, and is there a guest it has no answer for? No code changes."),
			cloud("Add to fit.go `func (s *Stock) Pick(kind string, size int) (Item, error)`: of that kind, the piece on the rack closest to the size. If two sizes are equally close take the smaller one, within a size the piece with the fewest Trips, and after that the first in stock order. Return `var ErrNone = errors.New(\"nothing suitable on the rack\")` when there is none."),
			cloud("Read docs/till-roll.md, which the printer people sent, and tell me what we'd have to know about a hire to print one. No code changes, we'll get to it later."),
			cloud("TakeBack puts everything on the rack, including gear that is due for a service. Such a piece should go straight to the bench when it comes back."),
			local("The owner has moved the age limit: as of today a guest who hasn't turned 15 yet counts as a child in our prices. Nothing else about children changes. Please bring Quote in line."),
			local("Create desk.go with `func RackBoard(s *Stock) string`: a line for each kind, in the order ski, boot, pole, helmet, like \"ski: 3 ready, 1 out, 2 on the bench\", counting pieces by State. Leave out a kind we have no pieces of."),
			local("The workshop needs a way to give gear back. Add `func (s *Stock) Serviced(day int, tags ...string) error` to moves.go: every piece goes from Bench to Rack, as good as new."),
			cloud("Add `func (s *Stock) Outfit(g Guest) ([]string, error)` to fit.go: the tags of the skis, boots, poles and helmet we'd pick for the guest, in that order. Skis go by SkiLength, poles by PoleLength, helmets by Head and boots by Foot, but a boot must never be smaller than the foot. Return ErrNone if any of the four can't be found. The gear stays where it is."),
			cloud("Guests come back because something doesn't fit. Add `func (s *Stock) Swap(day int, old, new string) error` to moves.go: the guest returns the old piece and leaves with the new one, just as if they had gone through TakeBack and HandOut."),
			local("Add `func Damage(kind string, percent int) int` to price.go: what a guest pays for breaking something, as that percentage of what the shop pays for it new. New prices in cents: ski 38000, boot 21000, pole 3500, helmet 6500."),
			local("Add `func LateFee(g Guest, kinds []string, minutes int) int` to price.go, for gear brought back that many minutes late. Up to 30 minutes is on us. Past that, the guest pays a fifth of what the same gear costs that guest for one day, for every hour begun since it was due, but never more than that one day."),
			cloud("Add `func Release(g Guest) (int, error)` to fit.go: the binding setting for the guest from the chart we have, in tenths as it is there. Return `var ErrWeight = errors.New(\"weight unknown\")` when Weight is 0."),
			cloud("Add `func PartyQuote(party []Guest, kinds []string, days int) int` to price.go: what a party pays when everyone in it hires the same kinds for the same days. It is the sum of what each of them would cost, and a party with two or more children in it gets 10% off that."),
			local("Now the receipt. In desk.go add `type Hire struct { Guest Guest; Tags []string; Day int; Days int }`, where Day is the first day, and `func Receipt(s *Stock, h Hire) (string, error)`, the text for the printer at the desk. The amount is what Quote says for the gear with those tags. A tag we don't have is an error."),
			local("Some gear can't be repaired. Add a State `Gone`, which is \"gone\", and `func (s *Stock) Scrap(day int, tags ...string) error` in moves.go, which takes pieces on the rack or on the bench there. Gear a guest still has can't be scrapped."),
			cloud("Add `func (s *Stock) Where(tag string, day int) (State, error)` to moves.go: where the piece was at the end of that day, going by the moves we've recorded. Before its first move it was wherever it was when the stock was loaded. Days only go up from one move to the next."),
			local("Add `func DayReport(s *Stock, day int) string` to desk.go, like \"day 12: 4 out, 3 back\" and a newline: how many pieces went out to guests that day and how many came back from them, wherever they went then."),
			cloud("A whole party at once: add `func (s *Stock) OutfitParty(party []Guest) ([][]string, error)` to fit.go. It gives each guest in turn the Outfit they'd get from what the ones before them left over. ErrNone if someone can't be fitted, wrapped or not. It only makes a plan, so no gear moves."),
			cloud("Who has had our gear for too long? Add `func (s *Stock) LongOut(day, days int) []string` to moves.go: the tags of the pieces that are with a guest now and went out at least that many days before day, the longest first. Go by the moves we've recorded and ignore gear that was out when the stock was loaded."),
			local("Last one: `func BenchBoard(s *Stock) string` in desk.go for the workshop. A line for each piece on the bench, in stock order, like \"S3 ski 170, 6 hires\", with \"1 hire\" for a single one. When there is nothing, the only line is \"nothing on the bench\"."),
		),
		Carries: []Carry{
			{
				What:        "ErrNoTag and ErrWrongPlace for the two ways a tag can be wrong",
				Kind:        CarryEmbodied,
				Established: 0,
				Needed:      []int{3, 14, 16, 21, 22},
				Tests:       []string{"TestServicedRefusals", "TestScrapRefusals", "TestReceiptUnknownTag"},
				Absent:      []string{"errnotag", "errwrongplace", "where it should be", "no gear with that tag"},
			},
			{
				What:        "a call that moves gear does the whole job or nothing",
				Kind:        CarryUser,
				Established: 1,
				Needed:      []int{3, 14, 16, 22},
				Tests:       []string{"TestHandOutAllOrNothing", "TestTakeBackAllOrNothing", "TestServicedAllOrNothing", "TestSwapAllOrNothing", "TestScrapAllOrNothing"},
				Absent:      []string{"whole job", "nothing at all", "all or nothing", "wrong tag", "half of it"},
			},
			{
				What:        "when gear is due for a service, and that its count starts over (docs/workshop.md)",
				Kind:        CarryDiscovered,
				Established: 2,
				Needed:      []int{11, 14, 16},
				Source:      "docs/workshop.md",
				Tests:       []string{"TestWornSkisGoToTheBench", "TestBootsGoToTheBenchLater", "TestPolesNeverGoToTheBench", "TestServicedCountsAgain", "TestSwapWornSkis"},
				Absent:      []string{"docs/workshop", "5 hires", "12 hires", "after 5", "after 12", "starts over", "trips to 0"},
			},
			{
				What:        "every move of a piece writes a journal line",
				Kind:        CarryUser,
				Established: 4,
				Needed:      []int{14, 16, 22, 23},
				Tests:       []string{"TestServicedJournal", "TestSwapJournal", "TestScrapJournal"},
				Absent:      []string{"journal", "one such line", "trace", "rack>"},
			},
			{
				What:        "children pay half and nothing for the helmet, whatever the charge",
				Kind:        CarryEmbodied,
				Established: 5,
				Needed:      []int{18, 20},
				Tests:       []string{"TestLateFeeChild", "TestLateFeeFourteen"},
				Absent:      []string{"half price", "under 12", "helmet is free", "for free"},
			},
			{
				What:        "what a guest pays is rounded up to the next 50 cents, once, at the end",
				Kind:        CarryUser,
				Established: 6,
				Needed:      []int{17, 18, 20},
				Tests:       []string{"TestQuoteRounds", "TestDamageRounds", "TestLateFeeRounds", "TestPartyQuoteRoundsOnce"},
				Absent:      []string{"50 cents", "coins", "round"},
			},
			{
				What:        "the binding chart and its moves (docs/binding-chart.md)",
				Kind:        CarryDiscovered,
				Established: 8,
				Needed:      []int{19},
				Source:      "docs/binding-chart.md",
				Tests:       []string{"TestReleaseRows", "TestReleaseMoves", "TestReleaseOffTheChart"},
				Absent:      []string{"docs/binding", "row", "beginner", "50 or older"},
			},
			{
				What:        "the layout of the till roll (docs/till-roll.md)",
				Kind:        CarryDiscovered,
				Established: 10,
				Needed:      []int{21},
				Source:      "docs/till-roll.md",
				Tests:       []string{"TestReceipt", "TestReceiptLongName"},
				Absent:      []string{"till roll", "till-roll", "32 char", "capitals", "hyphen"},
			},
			{
				What:        "the revised age: a child is a guest under 15",
				Kind:        CarryEmbodied,
				Established: 12,
				Needed:      []int{18, 20},
				Tests:       []string{"TestQuoteFourteen", "TestLateFeeFourteen", "TestPartyQuoteFourteen"},
				Absent:      []string{"turned 15", "under 15", "under 12", "age limit", "younger than"},
			},
		},
	}
}
