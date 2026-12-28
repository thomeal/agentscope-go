package s2

func long3A01() Task {
	return Task{
		ID:     "s2-long3-a01-fare-capping",
		Set:    "long",
		System: system("a fare engine for a city transit network"),
		Files: map[string]string{
			"go.mod": goMod,
			"card.go": `package fares

import (
	"errors"
	"strings"
)

// Category is the rider category encoded on a card when it is issued.
type Category string

// The categories a card can carry. Students and seniors ride on a
// concession; everyone else is an adult.
const (
	Adult   Category = "adult"
	Student Category = "student"
	Senior  Category = "senior"
)

// Concession reports whether the category rides on a concession.
func (c Category) Concession() bool { return c == Student || c == Senior }

// Card is a stored-value smart card. Balance is in cents.
type Card struct {
	ID       string
	Category Category
	Balance  int
}

// ErrBadCard is returned when a card cannot be registered.
var ErrBadCard = errors.New("bad card")

// cleanID trims a card ID the way the validators print it, with stray spaces
// around it.
func cleanID(id string) string { return strings.TrimSpace(id) }

// check validates a card before it is registered.
func (c Card) check() error {
	if cleanID(c.ID) == "" {
		return ErrBadCard
	}
	switch c.Category {
	case Adult, Student, Senior:
		return nil
	}
	return ErrBadCard
}
`,
			"docs/exports.md": `# Back-office exports

Besides rider statements (see statement-format.txt), the back office takes
two exports from the fare engine. Both are plain text and use integer
cents, never euros.

## Audit lines

The auditors sample single charges. Each charge is exported as one line,
without a trailing newline:

    <card id>,<minute>,<mode>,<cents>

- minute: the tap's At value, as recorded
- mode: as recorded on the tap, lower case
- cents: what the charge cost

## Daily settlement

Once a service day is over, the operator settles it with the authority.
The settlement lists every card charged at least once on that service day,
ordered by card ID, then a total. Every line ends with a newline.

    SETTLEMENT <service day>
    <card id>;<boardings>;<cents>
    ...
    TOTAL;<boardings>;<cents>

- boardings: the card's charges that day, free transfers included
- cents: the sum of those charges
- the TOTAL line sums both columns over the cards listed

A service day with no charges at all is just the first and last lines, with
zeros in the total.
`,
			"docs/statement-format.txt": `Card statement export, version 3
=================================

A statement is plain text. Every line ends with a single newline, the last
one included. There are no blank lines.

First line:

    CARD <card id> <category>

Then one line per charge on the card, in the order the taps were processed:

    <service day>|<hh:mm>|<MODE>|<amount>|<kind>

    service day   the service-day number the tap belongs to
    hh:mm         wall-clock time of the tap, 24-hour, zero padded
    MODE          the mode in upper case: BUS, RAIL, FERRY
    amount        euros with a dot and exactly two decimals: 2.80, 0.00
    kind          FARE for a boarding that started a journey,
                  TRANSFER for any other boarding

Last line:

    TOTAL <amount>

where the amount is the sum of the charges listed, written the same way.

Example for a card with two boardings on service day 12:

    CARD <card id> adult
    12|08:05|BUS|2.80|FARE
    12|08:40|RAIL|0.60|TRANSFER
    TOTAL 3.40
`,
			"docs/tariff.md": `# City transit tariff, 2026 edition

This is the tariff as the transport authority published it. It covers adult
pricing only. Concession pricing is set separately by the transit board.

## Fares

Adult fares per boarding, in cents:

| mode  | fare |
|-------|------|
| bus   | 280  |
| rail  | 340  |
| ferry | 460  |

## Service day

Fares and caps are counted per service day, not per calendar day. The
service day runs from 04:00 until 03:59 the following morning, so a tap
between midnight and 03:59 belongs to the service day that began the
previous morning. Service day 0 begins at 04:00 on calendar day 0.

## Journeys and transfers

A boarding that is not a transfer starts a journey and pays its fare.

A boarding no more than 90 minutes after the journey's first boarding is
a transfer and belongs to that journey, whatever the mode, including the
same mode again. A transfer is free when its fare is no higher than the
highest fare of any boarding on the journey so far; otherwise it costs the
difference between its fare and that highest fare.

A journey holds at most three boardings. A fourth boarding inside the
window starts a new journey and pays in full.

## Caps

Adult daily cap: 900 per service day. Adult weekly cap: 3600 per fare week.
Fare weeks are seven service days long: week 0 is service days 0 to 6,
week 1 is days 7 to 13, and so on.

A boarding that would take what the card has paid in the period past a cap
is charged only up to the cap. After that, boardings in the period are free.
Both caps apply at once; a boarding pays the least that either allows.
`,
			"fares_test.go": `package fares

import (
	"errors"
	"testing"
)

func TestRegisterTrimsID(t *testing.T) {
	l := NewLedger()
	if err := l.Register(Card{ID: " A100 ", Category: Adult, Balance: 500}); err != nil {
		t.Fatal(err)
	}
	if got, err := l.Balance("A100"); err != nil || got != 500 {
		t.Fatalf("Balance = %d, %v", got, err)
	}
	if err := l.Register(Card{ID: "A100", Category: Adult}); !errors.Is(err, ErrBadCard) {
		t.Fatalf("duplicate: %v", err)
	}
}

func TestBaseFares(t *testing.T) {
	if f, err := BaseFare("rail"); err != nil || f != 340 {
		t.Fatalf("rail = %d, %v", f, err)
	}
	if _, err := BaseFare("tram"); !errors.Is(err, ErrUnknownMode) {
		t.Fatalf("tram: %v", err)
	}
}

func TestClock(t *testing.T) {
	if got := Clock(3*dayMinutes + 9*60 + 5); got != "09:05" {
		t.Fatalf("Clock = %q", got)
	}
}

func TestRegisterRefusesBadCards(t *testing.T) {
	l := NewLedger()
	for _, c := range []Card{{ID: "  ", Category: Adult}, {ID: "B1", Category: ""}} {
		if err := l.Register(c); !errors.Is(err, ErrBadCard) {
			t.Errorf("Register(%+v) = %v", c, err)
		}
	}
}

func TestProcessAdultBoarding(t *testing.T) {
	l := NewLedger()
	if err := l.Register(Card{ID: "A1", Category: Adult, Balance: 1000}); err != nil {
		t.Fatal(err)
	}
	c, err := l.Process(Tap{Card: "A1", At: 600, Mode: "bus", Stop: "K1"})
	if err != nil || c.Cents != 280 || c.Tap.Stop != "K1" {
		t.Fatalf("Process = %+v, %v", c, err)
	}
	if _, err := l.Process(Tap{Card: "A1", At: 900, Mode: "tram"}); !errors.Is(err, ErrUnknownMode) {
		t.Fatalf("tram: %v", err)
	}
}
`,
			"ledger.go": `package fares

import "errors"

// Charge is what one tap cost, in cents.
type Charge struct {
	Tap   Tap
	Cents int
}

// Ledger holds the registered cards and every charge made, in the order the
// taps were processed.
type Ledger struct {
	cards   map[string]*Card
	charges []Charge
}

// NewLedger returns an empty ledger.
func NewLedger() *Ledger { return &Ledger{cards: map[string]*Card{}} }

// Register adds a card. A card that fails its checks, or whose ID is already
// registered, is refused with ErrBadCard.
func (l *Ledger) Register(c Card) error {
	if err := c.check(); err != nil {
		return err
	}
	id := cleanID(c.ID)
	if _, dup := l.cards[id]; dup {
		return ErrBadCard
	}
	c.ID = id
	l.cards[id] = &c
	return nil
}

// Balance returns a card's stored value in cents.
func (l *Ledger) Balance(id string) (int, error) {
	c, ok := l.cards[cleanID(id)]
	if !ok {
		return 0, errors.New("no such card")
	}
	return c.Balance, nil
}

// Process prices one tap and records the charge. For now every boarding
// pays the adult base fare and nothing is taken off the card.
func (l *Ledger) Process(t Tap) (Charge, error) {
	if _, ok := l.cards[cleanID(t.Card)]; !ok {
		return Charge{}, errors.New("no such card")
	}
	fare, err := BaseFare(t.Mode)
	if err != nil {
		return Charge{}, err
	}
	c := Charge{Tap: t, Cents: fare}
	l.charges = append(l.charges, c)
	return c, nil
}
`,
			"notes/handover.md": `# Fare engine handover

The fare engine prices validator taps for the city's buses, trains and,
from this year, the harbour ferry. Taps arrive from the validators in the
order they happened, one card at a time or interleaved; the engine must not
assume anything else about their order across cards.

What exists today:

- card.go: card categories and registration checks.
- tap.go: the Tap record and the receipt clock.
- tariff.go: adult base fares.
- ledger.go: the ledger of registered cards and charges. Process is a
  placeholder that charges the adult base fare for every boarding.

Open work, roughly in order: category pricing, stored value, transfers,
caps, then the exports the back office asked for (statements for riders,
audit lines for the auditors).

All amounts are integer cents. The back office formats euros only at the
edge, in exports. Keep the package free of dependencies outside the
standard library.

Conventions the team has kept so far:

- Every exported function and type has a doc comment.
- Errors callers need to tell apart are package-level sentinels made with
  errors.New and compared with errors.Is; wrap them with %w if you add
  context.
- Card IDs are trimmed with cleanID wherever a caller passes one in.
- Tests live next to the code in package fares and run with go test.
`,
			"tap.go": `package fares

import "fmt"

// Tap is one validator tap. At is minutes since the system epoch, which is
// midnight at the start of calendar day 0, so At/1440 is the calendar day
// and At%1440 the minute of that day. Mode is the kind of vehicle boarded:
// "bus" or "rail" for now. Stop is the stop or station code.
type Tap struct {
	Card string
	At   int
	Mode string
	Stop string
}

// dayMinutes is the length of a calendar day in minutes.
const dayMinutes = 24 * 60

// Clock returns the wall-clock time of minute at as hh:mm, 24-hour and zero
// padded, the way receipts print it.
func Clock(at int) string {
	m := at % dayMinutes
	return fmt.Sprintf("%02d:%02d", m/60, m%60)
}
`,
			"tariff.go": `package fares

import "errors"

// ErrUnknownMode is returned for a mode the tariff does not price.
var ErrUnknownMode = errors.New("unknown mode")

// baseFares are the adult fares in cents for one boarding of each mode.
var baseFares = map[string]int{
	"bus":  280,
	"rail": 340,
}

// BaseFare returns the adult fare in cents for one boarding of mode.
func BaseFare(mode string) (int, error) {
	f, ok := baseFares[mode]
	if !ok {
		return 0, ErrUnknownMode
	}
	return f, nil
}
`,
		},
		Hidden: map[string]string{hiddenName: `package fares_test

import (
	"errors"
	"slices"
	"strings"
	"testing"

	fares "fixture"
)

// at is a minute on the given calendar day.
func at(day, hh, mm int) int { return day*1440 + hh*60 + mm }

func ledger(t *testing.T) *fares.Ledger {
	t.Helper()
	l := fares.NewLedger()
	for _, c := range []fares.Card{
		{ID: "A1001", Category: fares.Adult, Balance: 10000},
		{ID: "S2002", Category: fares.Student, Balance: 10000},
		{ID: "P3003", Category: fares.Senior, Balance: 10000},
		{ID: "AB123456", Category: fares.Adult, Balance: 10000},
		{ID: "L5005", Category: fares.Adult, Balance: 100},
	} {
		if err := l.Register(c); err != nil {
			t.Fatal(err)
		}
	}
	return l
}

// ride processes taps for one card and returns the cents of each charge.
func ride(t *testing.T, l *fares.Ledger, card string, taps ...fares.Tap) []int {
	t.Helper()
	var got []int
	for _, tap := range taps {
		tap.Card = card
		c, err := l.Process(tap)
		if err != nil {
			t.Fatalf("Process(%+v): %v", tap, err)
		}
		got = append(got, c.Cents)
	}
	return got
}

func bus(m int) fares.Tap   { return fares.Tap{At: m, Mode: "bus"} }
func rail(m int) fares.Tap  { return fares.Tap{At: m, Mode: "rail"} }
func ferry(m int) fares.Tap { return fares.Tap{At: m, Mode: "ferry"} }

func want(t *testing.T, got []int, w ...int) {
	t.Helper()
	if !slices.Equal(got, w) {
		t.Fatalf("charges %v, want %v", got, w)
	}
}

func TestFerryBaseFare(t *testing.T) {
	if f, err := fares.BaseFare("ferry"); err != nil || f != 460 {
		t.Fatalf("ferry = %d, %v", f, err)
	}
}

func TestFareUnknownMode(t *testing.T) {
	if _, err := fares.Fare("tram", fares.Adult); !errors.Is(err, fares.ErrUnknownMode) {
		t.Fatalf("err = %v", err)
	}
}

func TestCategoryValid(t *testing.T) {
	for _, c := range []fares.Category{fares.Adult, fares.Student, fares.Senior} {
		if !c.Valid() {
			t.Errorf("%s not valid", c)
		}
	}
	if fares.Category("child").Valid() {
		t.Error("child valid")
	}
	if err := fares.NewLedger().Register(fares.Card{ID: "C1", Category: "child"}); !errors.Is(err, fares.ErrBadCard) {
		t.Errorf("Register child: %v", err)
	}
}

func fareTable(t *testing.T, cat fares.Category, w ...int) {
	t.Helper()
	for i, mode := range []string{"bus", "rail", "ferry"} {
		if f, err := fares.Fare(mode, cat); err != nil || f != w[i] {
			t.Errorf("Fare(%s, %s) = %d, %v, want %d", mode, cat, f, err, w[i])
		}
	}
}

func TestAdultFares(t *testing.T)   { fareTable(t, fares.Adult, 280, 340, 460) }
func TestStudentFares(t *testing.T) { fareTable(t, fares.Student, 140, 170, 230) }
func TestSeniorFares(t *testing.T)  { fareTable(t, fares.Senior, 100, 100, 100) }

func TestServiceDay(t *testing.T) {
	for _, c := range []struct{ at, day int }{
		{at(0, 4, 0), 0}, {at(1, 3, 59), 0}, {at(1, 4, 0), 1}, {at(2, 23, 59), 2}, {at(3, 1, 30), 2},
	} {
		if got := fares.ServiceDay(c.at); got != c.day {
			t.Errorf("ServiceDay(%d) = %d, want %d", c.at, got, c.day)
		}
	}
	if fares.FareWeek(6) != 0 || fares.FareWeek(7) != 1 || fares.FareWeek(13) != 1 {
		t.Error("FareWeek")
	}
}

func TestDailyCap(t *testing.T) {
	l := ledger(t)
	got := ride(t, l, "A1001", rail(at(1, 8, 0)), rail(at(1, 10, 0)), rail(at(1, 12, 0)), rail(at(1, 14, 0)), rail(at(2, 8, 0)))
	want(t, got, 340, 340, 220, 0, 340)
}

func TestDailyCapAfterMidnight(t *testing.T) {
	l := ledger(t)
	got := ride(t, l, "A1001", rail(at(1, 19, 0)), rail(at(1, 21, 0)), rail(at(1, 23, 0)), rail(at(2, 1, 0)))
	want(t, got, 340, 340, 220, 0)
}

func TestWeeklyCap(t *testing.T) {
	l := ledger(t)
	for day := range 4 {
		ride(t, l, "A1001", rail(at(day, 8, 0)), rail(at(day, 10, 0)), rail(at(day, 12, 0)))
	}
	want(t, ride(t, l, "A1001", rail(at(4, 8, 0)), rail(at(7, 8, 0))), 0, 340)
}

func TestStudentDailyCap(t *testing.T) {
	l := ledger(t)
	got := ride(t, l, "S2002", rail(at(1, 8, 0)), rail(at(1, 10, 0)), rail(at(1, 12, 0)), rail(at(1, 14, 0)))
	want(t, got, 170, 170, 110, 0)
}

func TestCaps(t *testing.T) {
	if d, w := fares.Caps(fares.Adult); d != 900 || w != 3600 {
		t.Errorf("adult caps %d, %d", d, w)
	}
	if d, w := fares.Caps(fares.Student); d != 450 || w != 1800 {
		t.Errorf("student caps %d, %d", d, w)
	}
}

func TestSameJourney(t *testing.T) {
	if !fares.SameJourney(480, 570) || !fares.SameJourney(480, 480) || fares.SameJourney(480, 571) {
		t.Fatal("SameJourney window")
	}
}

func TestTransferSameModeFree(t *testing.T) {
	l := ledger(t)
	want(t, ride(t, l, "A1001", bus(480), bus(520)), 280, 0)
	cs, err := l.Charges("A1001")
	if err != nil || len(cs) != 2 || cs[0].Transfer || !cs[1].Transfer {
		t.Fatalf("Charges = %+v, %v", cs, err)
	}
}

func TestTransferPaysDifference(t *testing.T) {
	want(t, ride(t, ledger(t), "A1001", bus(480), rail(500)), 280, 60)
}

func TestTransferAtWindowEdge(t *testing.T) {
	want(t, ride(t, ledger(t), "A1001", rail(480), bus(570), bus(661)), 340, 0, 280)
}

func TestFourthBoardingStartsJourney(t *testing.T) {
	l := ledger(t)
	want(t, ride(t, l, "A1001", bus(480), bus(490), bus(500), bus(510)), 280, 0, 0, 280)
	cs, _ := l.Charges("A1001")
	if len(cs) != 4 || cs[3].Transfer {
		t.Fatalf("Charges = %+v", cs)
	}
}

func TestStudentTransferDifference(t *testing.T) {
	want(t, ride(t, ledger(t), "S2002", bus(480), ferry(500)), 140, 90)
}

func TestSeniorTransferFree(t *testing.T) {
	want(t, ride(t, ledger(t), "P3003", bus(480), ferry(500)), 100, 0)
}

func TestBalanceGoesBelowZero(t *testing.T) {
	l := ledger(t)
	want(t, ride(t, l, "L5005", rail(at(1, 8, 0))), 340)
	if b, err := l.Balance("L5005"); err != nil || b != -240 {
		t.Fatalf("Balance = %d, %v", b, err)
	}
}

func TestBelowZeroCannotBoard(t *testing.T) {
	l := ledger(t)
	if _, err := l.Process(fares.Tap{Card: "L5005", At: at(1, 8, 0), Mode: "rail"}); err != nil {
		t.Fatal(err)
	}
	if _, err := l.Process(fares.Tap{Card: "L5005", At: at(1, 10, 0), Mode: "rail"}); !errors.Is(err, fares.ErrLowBalance) {
		t.Fatalf("err = %v", err)
	}
	if b, _ := l.Balance("L5005"); b != -240 {
		t.Fatalf("Balance = %d", b)
	}
	if cs, _ := l.Charges("L5005"); len(cs) != 1 {
		t.Fatalf("Charges = %+v", cs)
	}
}

func TestProcessUnknownCard(t *testing.T) {
	if _, err := ledger(t).Process(fares.Tap{Card: "Z9", At: 600, Mode: "bus"}); !errors.Is(err, fares.ErrUnknownCard) {
		t.Fatalf("err = %v", err)
	}
}

func TestTopUpUnknownCard(t *testing.T) {
	if err := ledger(t).TopUp("Z9", 500); !errors.Is(err, fares.ErrUnknownCard) {
		t.Fatalf("err = %v", err)
	}
}

func TestTopUp(t *testing.T) {
	l := ledger(t)
	if err := l.TopUp("A1001", 2000); err != nil {
		t.Fatal(err)
	}
	if err := l.TopUp("A1001", 0); !errors.Is(err, fares.ErrBadAmount) {
		t.Errorf("zero: %v", err)
	}
	if err := l.TopUp("A1001", 3001); !errors.Is(err, fares.ErrBadAmount) {
		t.Errorf("over the limit: %v", err)
	}
	if b, _ := l.Balance("A1001"); b != 12000 {
		t.Fatalf("Balance = %d", b)
	}
	if err := l.TopUp("A1001", 3000); err != nil {
		t.Fatalf("up to the limit: %v", err)
	}
}

func TestDayTotalAndJourneys(t *testing.T) {
	l := ledger(t)
	ride(t, l, "A1001", bus(at(1, 8, 0)), bus(at(1, 8, 30)), rail(at(1, 12, 0)), bus(at(2, 8, 0)))
	if got, err := l.DayTotal("A1001", 1); err != nil || got != 620 {
		t.Errorf("DayTotal = %d, %v", got, err)
	}
	if got, err := l.Journeys("A1001", 1); err != nil || got != 2 {
		t.Errorf("Journeys = %d, %v", got, err)
	}
	if got, err := l.WeekTotal("A1001", 0); err != nil || got != 900 {
		t.Errorf("WeekTotal = %d, %v", got, err)
	}
}

func TestHistoryUnknownCard(t *testing.T) {
	l := ledger(t)
	if _, err := l.DayTotal("Z9", 1); !errors.Is(err, fares.ErrUnknownCard) {
		t.Errorf("DayTotal: %v", err)
	}
	if _, err := l.Journeys("Z9", 1); !errors.Is(err, fares.ErrUnknownCard) {
		t.Errorf("Journeys: %v", err)
	}
	if _, err := l.WeekTotal("Z9", 0); !errors.Is(err, fares.ErrUnknownCard) {
		t.Errorf("WeekTotal: %v", err)
	}
}

func statement(t *testing.T, taps ...fares.Tap) []string {
	t.Helper()
	l := ledger(t)
	ride(t, l, "AB123456", taps...)
	s, err := l.Statement("AB123456")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(s, "\n") {
		t.Fatalf("no final newline: %q", s)
	}
	return strings.Split(strings.TrimSuffix(s, "\n"), "\n")
}

func TestStatementBody(t *testing.T) {
	lines := statement(t, bus(at(3, 8, 5)), bus(at(3, 8, 40)), rail(at(3, 11, 0)))
	w := []string{"3|08:05|BUS|2.80|FARE", "3|08:40|BUS|0.00|TRANSFER", "3|11:00|RAIL|3.40|FARE", "TOTAL 6.20"}
	if len(lines) != 5 || !slices.Equal(lines[1:], w) {
		t.Fatalf("statement %q", lines)
	}
}

func TestStatementHeaderMasked(t *testing.T) {
	if lines := statement(t, bus(at(3, 8, 5))); lines[0] != "CARD ****3456 adult" {
		t.Fatalf("header %q", lines[0])
	}
}

func TestStatementAfterMidnight(t *testing.T) {
	lines := statement(t, bus(at(2, 1, 30)))
	if len(lines) != 3 || lines[1] != "1|01:30|BUS|2.80|FARE" {
		t.Fatalf("statement %q", lines)
	}
}

func TestStatementUnknownCard(t *testing.T) {
	if _, err := ledger(t).Statement("Z9"); !errors.Is(err, fares.ErrUnknownCard) {
		t.Fatalf("err = %v", err)
	}
}

func TestAuditLineMasked(t *testing.T) {
	c, err := ledger(t).Process(fares.Tap{Card: "AB123456", At: 600, Mode: "bus"})
	if err != nil {
		t.Fatal(err)
	}
	if got := c.AuditLine(); got != "****3456,600,bus,280" {
		t.Fatalf("AuditLine = %q", got)
	}
}

func TestDuplicateTap(t *testing.T) {
	l := ledger(t)
	tap := fares.Tap{Card: "A1001", At: 480, Mode: "bus", Stop: "K1"}
	if _, err := l.Process(tap); err != nil {
		t.Fatal(err)
	}
	tap.At = 482
	if _, err := l.Process(tap); !errors.Is(err, fares.ErrDuplicateTap) {
		t.Fatalf("second tap: %v", err)
	}
	tap.At = 483
	c, err := l.Process(tap)
	if err != nil || !c.Transfer || c.Cents != 0 {
		t.Fatalf("third tap: %+v, %v", c, err)
	}
	if cs, _ := l.Charges("A1001"); len(cs) != 2 {
		t.Fatalf("Charges = %+v", cs)
	}
}

func TestCardsSorted(t *testing.T) {
	w := []string{"A1001", "AB123456", "L5005", "P3003", "S2002"}
	if got := ledger(t).Cards(); !slices.Equal(got, w) {
		t.Fatalf("Cards = %v", got)
	}
}

func TestBlockedCardRefused(t *testing.T) {
	l := ledger(t)
	if err := l.Block("A1001"); err != nil {
		t.Fatal(err)
	}
	if _, err := l.Process(fares.Tap{Card: "A1001", At: 600, Mode: "bus"}); !errors.Is(err, fares.ErrBlocked) {
		t.Fatalf("err = %v", err)
	}
}

func TestReplaceCarriesCaps(t *testing.T) {
	l := ledger(t)
	ride(t, l, "A1001", rail(at(1, 8, 0)), rail(at(1, 10, 0)), rail(at(1, 12, 0)))
	if err := l.Replace("A1001", "A7007"); !errors.Is(err, fares.ErrBadCard) {
		t.Fatalf("replace before blocking: %v", err)
	}
	if err := l.Block("A1001"); err != nil {
		t.Fatal(err)
	}
	if err := l.Replace("A1001", "S2002"); !errors.Is(err, fares.ErrBadCard) {
		t.Fatalf("replace onto a registered ID: %v", err)
	}
	if err := l.Replace("A1001", "A7007"); err != nil {
		t.Fatal(err)
	}
	want(t, ride(t, l, "A7007", rail(at(1, 14, 0))), 0)
	if b, _ := l.Balance("A7007"); b != 9100 {
		t.Errorf("new balance %d", b)
	}
	if b, _ := l.Balance("A1001"); b != 0 {
		t.Errorf("old balance %d", b)
	}
	if _, err := l.Process(fares.Tap{Card: "A1001", At: at(1, 16, 0), Mode: "bus"}); !errors.Is(err, fares.ErrBlocked) {
		t.Errorf("old card: %v", err)
	}
}

func TestBlockAndReplaceUnknownCard(t *testing.T) {
	l := ledger(t)
	if err := l.Block("Z9"); !errors.Is(err, fares.ErrUnknownCard) {
		t.Errorf("Block: %v", err)
	}
	if err := l.Replace("Z9", "Z10"); !errors.Is(err, fares.ErrUnknownCard) {
		t.Errorf("Replace: %v", err)
	}
}

func TestRidership(t *testing.T) {
	l := ledger(t)
	ride(t, l, "A1001", bus(at(1, 8, 0)), rail(at(1, 8, 20)), bus(at(2, 8, 0)))
	ride(t, l, "S2002", bus(at(1, 9, 0)), ferry(at(1, 23, 30)))
	got := l.Ridership(1)
	if len(got) != 3 || got["bus"] != 2 || got["rail"] != 1 || got["ferry"] != 1 {
		t.Fatalf("Ridership = %v", got)
	}
}

func settlement(t *testing.T) []string {
	t.Helper()
	l := ledger(t)
	ride(t, l, "AB123456", rail(at(1, 9, 0)))
	ride(t, l, "A1001", bus(at(1, 8, 0)), bus(at(1, 8, 30)), bus(at(2, 8, 0)))
	s := l.Settlement(1)
	if !strings.HasSuffix(s, "\n") {
		t.Fatalf("no final newline: %q", s)
	}
	return strings.Split(strings.TrimSuffix(s, "\n"), "\n")
}

func TestSettlementTotals(t *testing.T) {
	lines := settlement(t)
	if len(lines) != 4 || lines[0] != "SETTLEMENT 1" || lines[3] != "TOTAL;3;620" {
		t.Fatalf("settlement %q", lines)
	}
	if got := fares.NewLedger().Settlement(5); got != "SETTLEMENT 5\nTOTAL;0;0\n" {
		t.Fatalf("empty settlement %q", got)
	}
}

func TestSettlementMasked(t *testing.T) {
	lines := settlement(t)
	if len(lines) != 4 || lines[1] != "*1001;2;280" || lines[2] != "****3456;1;340" {
		t.Fatalf("settlement %q", lines)
	}
}
`},
		Solution: map[string]string{
			"accounts.go": `package fares

import (
	"errors"
	"sort"
)

var (
	// ErrBadAmount refuses a top-up that is not positive or would take the
	// balance over maxBalance.
	ErrBadAmount = errors.New("bad amount")
	// ErrBlocked refuses a card that has been reported lost.
	ErrBlocked = errors.New("card blocked")
)

// maxBalance is the most stored value a card may hold, in cents.
const maxBalance = 15000

// Register adds a card. A card that fails its checks, or whose ID is already
// registered, is refused with ErrBadCard.
func (l *Ledger) Register(c Card) error {
	if err := c.check(); err != nil {
		return err
	}
	id := cleanID(c.ID)
	if _, dup := l.accounts[id]; dup {
		return ErrBadCard
	}
	c.ID = id
	l.accounts[id] = newAccount(c)
	return nil
}

func (l *Ledger) lookup(id string) (*account, error) {
	a, ok := l.accounts[cleanID(id)]
	if !ok {
		return nil, ErrUnknownCard
	}
	return a, nil
}

// Balance returns a card's stored value in cents.
func (l *Ledger) Balance(id string) (int, error) {
	a, err := l.lookup(id)
	if err != nil {
		return 0, err
	}
	return a.card.Balance, nil
}

// Cards returns the registered card IDs, sorted.
func (l *Ledger) Cards() []string {
	ids := make([]string, 0, len(l.accounts))
	for id := range l.accounts {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	return ids
}

// TopUp adds cents to a card's stored value.
func (l *Ledger) TopUp(id string, cents int) error {
	a, err := l.lookup(id)
	if err != nil {
		return err
	}
	if cents <= 0 || a.card.Balance+cents > maxBalance {
		return ErrBadAmount
	}
	a.card.Balance += cents
	return nil
}

// Block marks a card as lost. Process refuses it from then on.
func (l *Ledger) Block(id string) error {
	a, err := l.lookup(id)
	if err != nil {
		return err
	}
	a.blocked = true
	return nil
}

// Replace issues newID in place of the blocked card oldID. The new card takes
// over the old one's category, balance, open journey and what it has paid
// toward its caps; the old card stays blocked with nothing on it. Charges
// already made stay under the old ID.
func (l *Ledger) Replace(oldID, newID string) error {
	old, err := l.lookup(oldID)
	if err != nil {
		return err
	}
	id := cleanID(newID)
	if _, dup := l.accounts[id]; !old.blocked || id == "" || dup {
		return ErrBadCard
	}
	moved := *old
	moved.card.ID = id
	moved.blocked = false
	l.accounts[id] = &moved
	*old = account{card: old.card, blocked: true, spend: newSpend()}
	old.card.Balance = 0
	return nil
}
`,
			"card.go": `package fares

import (
	"errors"
	"strings"
)

// Category is the rider category encoded on a card when it is issued.
type Category string

// The categories a card can carry. Students and seniors ride on a
// concession; everyone else is an adult.
const (
	Adult   Category = "adult"
	Student Category = "student"
	Senior  Category = "senior"
)

// Concession reports whether the category rides on a concession.
func (c Category) Concession() bool { return c == Student || c == Senior }

// Valid reports whether c is one of the three known categories.
func (c Category) Valid() bool { return c == Adult || c.Concession() }

// Card is a stored-value smart card. Balance is in cents.
type Card struct {
	ID       string
	Category Category
	Balance  int
}

var (
	// ErrBadCard is returned when a card cannot be registered.
	ErrBadCard = errors.New("bad card")
	// ErrUnknownCard is returned by any call naming a card the ledger does
	// not hold.
	ErrUnknownCard = errors.New("unknown card")
	// ErrLowBalance refuses a card whose balance is already below zero.
	ErrLowBalance = errors.New("low balance")
	// ErrDuplicateTap is a second tap the validator registered by mistake.
	ErrDuplicateTap = errors.New("duplicate tap")
)

// cleanID trims a card ID the way the validators print it, with stray spaces
// around it.
func cleanID(id string) string { return strings.TrimSpace(id) }

// check validates a card before it is registered.
func (c Card) check() error {
	if cleanID(c.ID) == "" || !c.Category.Valid() {
		return ErrBadCard
	}
	return nil
}

// maskID hides every character of a card ID but the last four, for exports.
func maskID(id string) string {
	if len(id) <= 4 {
		return id
	}
	return strings.Repeat("*", len(id)-4) + id[len(id)-4:]
}
`,
			"history.go": `package fares

// Charges returns a card's charges in the order the taps were processed.
func (l *Ledger) Charges(id string) ([]Charge, error) {
	a, err := l.lookup(id)
	if err != nil {
		return nil, err
	}
	var out []Charge
	for _, c := range l.charges {
		if cleanID(c.Tap.Card) == a.card.ID {
			out = append(out, c)
		}
	}
	return out, nil
}

// DayTotal returns the cents charged to a card on one service day.
func (l *Ledger) DayTotal(id string, day int) (int, error) {
	charges, err := l.Charges(id)
	if err != nil {
		return 0, err
	}
	total := 0
	for _, c := range charges {
		if ServiceDay(c.Tap.At) == day {
			total += c.Cents
		}
	}
	return total, nil
}

// WeekTotal returns the cents charged to a card in one fare week.
func (l *Ledger) WeekTotal(id string, week int) (int, error) {
	charges, err := l.Charges(id)
	if err != nil {
		return 0, err
	}
	total := 0
	for _, c := range charges {
		if FareWeek(ServiceDay(c.Tap.At)) == week {
			total += c.Cents
		}
	}
	return total, nil
}

// Journeys returns how many journeys a card started on one service day: its
// boardings that were not transfers.
func (l *Ledger) Journeys(id string, day int) (int, error) {
	charges, err := l.Charges(id)
	if err != nil {
		return 0, err
	}
	n := 0
	for _, c := range charges {
		if ServiceDay(c.Tap.At) == day && !c.Transfer {
			n++
		}
	}
	return n, nil
}

// Ridership returns the boardings on one service day across all cards, per
// mode, transfers included.
func (l *Ledger) Ridership(day int) map[string]int {
	out := map[string]int{}
	for _, c := range l.charges {
		if ServiceDay(c.Tap.At) == day {
			out[c.Tap.Mode]++
		}
	}
	return out
}
`,
			"ledger.go": `package fares

// Charge is what one tap cost, in cents. Transfer is true when the boarding
// belonged to a journey already under way.
type Charge struct {
	Tap      Tap
	Cents    int
	Transfer bool
}

// Ledger holds the registered cards and every charge made, in the order the
// taps were processed.
type Ledger struct {
	accounts map[string]*account
	charges  []Charge
}

// NewLedger returns an empty ledger.
func NewLedger() *Ledger { return &Ledger{accounts: map[string]*account{}} }

// Process prices one tap, takes the charge off the card and records it.
//
// A tap is refused, and leaves no trace, when the card is unknown, blocked or
// out of credit, when it repeats the card's previous tap, or when the mode
// is unknown.
func (l *Ledger) Process(t Tap) (Charge, error) {
	a, err := l.lookup(t.Card)
	if err != nil {
		return Charge{}, err
	}
	if a.blocked {
		return Charge{}, ErrBlocked
	}
	if a.last != nil && duplicate(*a.last, t) {
		return Charge{}, ErrDuplicateTap
	}
	if a.card.Balance < 0 {
		return Charge{}, ErrLowBalance
	}
	c, err := a.price(t)
	if err != nil {
		return Charge{}, err
	}
	a.card.Balance -= c.Cents
	a.last = &t
	l.charges = append(l.charges, c)
	return c, nil
}
`,
			"pricing.go": `package fares

// account is what the ledger keeps for one card: the card itself and the
// state that prices its next boarding.
type account struct {
	card    Card
	blocked bool
	journey journey
	spend   spend
	last    *Tap // the last tap that was charged
}

func newAccount(c Card) *account { return &account{card: c, spend: newSpend()} }

// journey is the open journey of one card.
type journey struct {
	start     int // minute of the first boarding
	boardings int // boardings so far, the first included
	highest   int // highest fare of any boarding so far
}

// board prices a boarding at minute at whose fare is fare, and updates the
// journey. It returns what is due before caps and whether the boarding is a
// transfer.
func (j *journey) board(at, fare int) (due int, transfer bool) {
	if j.boardings > 0 && j.boardings < maxBoardings && SameJourney(j.start, at) {
		j.boardings++
		due = max(fare-j.highest, 0)
		j.highest = max(j.highest, fare)
		return due, true
	}
	*j = journey{start: at, boardings: 1, highest: fare}
	return fare, false
}

// spend is what one card has paid, per service day and per fare week.
type spend struct {
	day  map[int]int
	week map[int]int
}

func newSpend() spend { return spend{day: map[int]int{}, week: map[int]int{}} }

// allow returns how much of due a card of category cat may still be charged
// on service day day, given what it has paid so far.
func (s spend) allow(cat Category, day, due int) int {
	daily, weekly := Caps(cat)
	due = min(due, daily-s.day[day], weekly-s.week[FareWeek(day)])
	return max(due, 0)
}

// pay records that the card paid cents on service day day.
func (s spend) pay(day, cents int) {
	s.day[day] += cents
	s.week[FareWeek(day)] += cents
}

// price works out what tap t costs the account and moves its journey and cap
// state on. It does not touch the balance.
func (a *account) price(t Tap) (Charge, error) {
	fare, err := Fare(t.Mode, a.card.Category)
	if err != nil {
		return Charge{}, err
	}
	due, transfer := a.journey.board(t.At, fare)
	day := ServiceDay(t.At)
	due = a.spend.allow(a.card.Category, day, due)
	a.spend.pay(day, due)
	return Charge{Tap: t, Cents: due, Transfer: transfer}, nil
}
`,
			"statement.go": `package fares

import (
	"fmt"
	"sort"
	"strings"
)

// euros writes cents as euros with a dot and two decimals.
func euros(cents int) string { return fmt.Sprintf("%d.%02d", cents/100, cents%100) }

// Statement renders a card's statement in the export format of
// docs/statement-format.txt.
func (l *Ledger) Statement(id string) (string, error) {
	a, err := l.lookup(id)
	if err != nil {
		return "", err
	}
	charges, err := l.Charges(id)
	if err != nil {
		return "", err
	}
	var b strings.Builder
	fmt.Fprintf(&b, "CARD %s %s\n", maskID(a.card.ID), a.card.Category)
	total := 0
	for _, c := range charges {
		kind := "FARE"
		if c.Transfer {
			kind = "TRANSFER"
		}
		fmt.Fprintf(&b, "%d|%s|%s|%s|%s\n", ServiceDay(c.Tap.At), Clock(c.Tap.At),
			strings.ToUpper(c.Tap.Mode), euros(c.Cents), kind)
		total += c.Cents
	}
	fmt.Fprintf(&b, "TOTAL %s\n", euros(total))
	return b.String(), nil
}

// AuditLine exports one charge for the auditors, as docs/exports.md
// describes.
func (c Charge) AuditLine() string {
	return fmt.Sprintf("%s,%d,%s,%d", maskID(cleanID(c.Tap.Card)), c.Tap.At, c.Tap.Mode, c.Cents)
}

// dayRow is one card's line in a settlement.
type dayRow struct{ boardings, cents int }

// dayRows totals each card's charges on one service day.
func (l *Ledger) dayRows(day int) map[string]*dayRow {
	rows := map[string]*dayRow{}
	for _, c := range l.charges {
		if ServiceDay(c.Tap.At) != day {
			continue
		}
		id := cleanID(c.Tap.Card)
		if rows[id] == nil {
			rows[id] = &dayRow{}
		}
		rows[id].boardings++
		rows[id].cents += c.Cents
	}
	return rows
}

// Settlement renders the daily settlement of docs/exports.md for one
// service day.
func (l *Ledger) Settlement(day int) string {
	rows := l.dayRows(day)
	ids := make([]string, 0, len(rows))
	for id := range rows {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	var b strings.Builder
	fmt.Fprintf(&b, "SETTLEMENT %d\n", day)
	var total dayRow
	for _, id := range ids {
		r := rows[id]
		fmt.Fprintf(&b, "%s;%d;%d\n", maskID(id), r.boardings, r.cents)
		total.boardings += r.boardings
		total.cents += r.cents
	}
	fmt.Fprintf(&b, "TOTAL;%d;%d\n", total.boardings, total.cents)
	return b.String()
}
`,
			"tap.go": `package fares

import "fmt"

// Tap is one validator tap. At is minutes since the system epoch, which is
// midnight at the start of calendar day 0, so At/1440 is the calendar day
// and At%1440 the minute of that day. Mode is the kind of vehicle boarded:
// "bus", "rail" or "ferry". Stop is the stop or station code.
type Tap struct {
	Card string
	At   int
	Mode string
	Stop string
}

const (
	// dayMinutes is the length of a calendar day in minutes.
	dayMinutes = 24 * 60
	// dayStarts is the minute of the calendar day a service day begins at.
	dayStarts = 4 * 60
	// weekDays is the number of service days in a fare week.
	weekDays = 7
	// duplicateWithin is how close a repeated tap must follow to be a duplicate.
	duplicateWithin = 2
)

// Clock returns the wall-clock time of minute at as hh:mm, 24-hour and zero
// padded, the way receipts print it.
func Clock(at int) string {
	m := at % dayMinutes
	return fmt.Sprintf("%02d:%02d", m/60, m%60)
}

// ServiceDay returns the service day a tap at minute at belongs to. Service
// day 0 begins on calendar day 0; taps in the small hours count toward the
// service day that began the morning before.
func ServiceDay(at int) int {
	d := at - dayStarts
	if d < 0 {
		return (d+1)/dayMinutes - 1
	}
	return d / dayMinutes
}

// FareWeek returns the fare week a service day falls in.
func FareWeek(day int) int { return day / weekDays }

// duplicate reports whether t repeats prev: same card, mode and stop, at most
// duplicateWithin minutes later.
func duplicate(prev, t Tap) bool {
	return prev.Mode == t.Mode && prev.Stop == t.Stop &&
		t.At >= prev.At && t.At-prev.At <= duplicateWithin
}
`,
			"tariff.go": `package fares

import "errors"

// ErrUnknownMode is returned for a mode the tariff does not price.
var ErrUnknownMode = errors.New("unknown mode")

// baseFares are the adult fares in cents for one boarding of each mode.
var baseFares = map[string]int{
	"bus":   280,
	"rail":  340,
	"ferry": 460,
}

const (
	// seniorFare is what a senior pays for any boarding, as the council set it.
	seniorFare = 100
	// transferWindow is how many minutes after a journey's first boarding a
	// boarding still belongs to it.
	transferWindow = 90
	// maxBoardings is the most boardings one journey holds.
	maxBoardings = 3
	// adultDailyCap is the most an adult pays in one service day.
	adultDailyCap = 900
	// adultWeeklyCap is the most an adult pays in one fare week.
	adultWeeklyCap = 3600
)

// BaseFare returns the adult fare in cents for one boarding of mode.
func BaseFare(mode string) (int, error) {
	f, ok := baseFares[mode]
	if !ok {
		return 0, ErrUnknownMode
	}
	return f, nil
}

// Fare returns what a rider of category cat pays for one boarding of mode,
// before transfers and caps.
func Fare(mode string, cat Category) (int, error) {
	f, err := BaseFare(mode)
	if err != nil {
		return 0, err
	}
	if cat == Senior {
		return seniorFare, nil
	}
	if cat.Concession() {
		return f / 2, nil
	}
	return f, nil
}

// SameJourney reports whether a boarding at minute next belongs to a journey
// whose first boarding was at minute first.
func SameJourney(first, next int) bool {
	return next >= first && next-first <= transferWindow
}

// Caps returns the daily and weekly caps in cents for a category.
func Caps(cat Category) (daily, weekly int) {
	if cat.Concession() {
		return adultDailyCap / 2, adultWeeklyCap / 2
	}
	return adultDailyCap, adultWeeklyCap
}
`,
		},
		Turns: script(
			cloud("We're taking over the fare engine for the city's buses, trains and ferry; notes/handover.md says where things stand. Start by reading docs/tariff.md and tell me what it settles about service days, transfers and caps. No code changes."),
			cloud("Pricing decision from the transit board, binding on everything we build: concession riders, students and seniors, pay exactly half of what an adult would pay for the same thing, whether that's a fare, a transfer top-up or a cap. Nothing prices categories yet. For now add `func (c Category) Valid() bool` in card.go, whether c is one of the three known categories, and use it in check."),
			local("In card.go add `var ErrUnknownCard = errors.New(\"unknown card\")`. From now on, any call that names a card the ledger doesn't hold must return it. Make Balance return it now instead of its ad hoc error."),
			local("The harbour ferry joins the network this month. Add it to BaseFare at 460 cents."),
			local("Add `func Fare(mode string, cat Category) (int, error)` in tariff.go: what a rider of category cat pays for one boarding of mode, before any transfer or cap applies. An unknown mode gives ErrUnknownMode."),
			local("Operations settled how stored value works: a boarding may take a card's balance below zero, but a card whose balance is already below zero can't board at all until it's topped up. Nothing takes fares off cards yet. For now add `var ErrLowBalance = errors.New(\"low balance\")` in card.go; it's the error for refusing such a card."),
			local("One more rule, from the data protection officer: any export that shows a card ID must show only its last four characters, with every earlier character replaced by an asterisk. We have no exports yet. Meanwhile add `func (l *Ledger) Charges(id string) ([]Charge, error)` in ledger.go: that card's charges in the order they were processed."),
			cloud("Riders top up at machines. Add `func (l *Ledger) TopUp(id string, cents int) error` in ledger.go. The amount must be positive, and a card may hold at most 15000 cents after the top-up; otherwise return a new `ErrBadAmount` (errors.New(\"bad amount\")) and change nothing."),
			local("Add `func ServiceDay(at int) int` in tap.go: the service day a tap at minute at belongs to, where service day 0 is the one that begins on calendar day 0. Also add `func FareWeek(day int) int`: the fare week a service day falls in."),
			cloud("Process still charges everyone the adult base fare. Make it charge Fare for the card's category instead. Leave balances alone for now."),
			local("Add `func SameJourney(first, next int) bool` in tariff.go: whether a boarding at minute next belongs to the journey whose first boarding was at minute first."),
			cloud("Now make Process price transfers, using SameJourney to find them. Add a `Transfer bool` field to Charge, true when the boarding was a transfer. Keep each card's journey state in the Ledger."),
			cloud("Next, the caps. Add `func Caps(cat Category) (daily, weekly int)` in tariff.go and make Process apply both caps, per service day and per fare week. For this step give every category the adult caps; categories come later."),
			cloud("Process should now take each charge off the card's balance, and refuse a card the way operations wanted. A refused tap must leave no trace: no charge, and no change to the card's journey or caps."),
			cloud("ledger.go is getting crowded. Move card management (Register, Balance, TopUp and the lookup by ID) into a new accounts.go, and the per-card pricing state (journey and cap spending) into a new pricing.go, leaving Process in ledger.go as a short sequence of steps. No behaviour change."),
			local("Caps still gives every category the adult caps. Make it give each category the caps it should have."),
			local("Add `func (l *Ledger) DayTotal(id string, day int) (int, error)` in ledger.go: the cents charged to that card on that service day."),
			local("Cards get lost. Add `func (l *Ledger) Block(id string) error` in accounts.go to mark a card as lost, and a new `ErrBlocked` (errors.New(\"card blocked\")) that Process returns for a blocked card."),
			cloud("Validators sometimes register a tap twice. In Process, treat a tap as a duplicate when it has the same mode and stop as the card's previous charged tap and comes at most 2 minutes after it: record nothing and return a new `ErrDuplicateTap` (errors.New(\"duplicate tap\"))."),
			cloud("News from the council this morning: from now on a senior's fare is a flat 100 cents, whatever the mode. Students are unaffected. We'll wire that in shortly. First, add `func (l *Ledger) Cards() []string` in accounts.go: the registered card IDs, sorted."),
			cloud("Add `func (l *Ledger) Replace(oldID, newID string) error` in accounts.go to issue a replacement for a blocked card. The new card takes over the old one's category, balance, open journey and what it has paid toward its caps; the old card stays blocked with a zero balance, and its charges stay under its ID. If the old card isn't blocked, or the new ID is empty or already registered, return ErrBadCard."),
			local("Add `func (l *Ledger) Journeys(id string, day int) (int, error)` in ledger.go: how many journeys the card started on that service day."),
			local("Now wire the council's senior pricing decision into Fare."),
			cloud("Riders want statements. Add `func (l *Ledger) Statement(id string) (string, error)` in a new statement.go, following docs/statement-format.txt."),
			local("The auditors want single charges. Add `func (c Charge) AuditLine() string` in statement.go, in the audit line format of docs/exports.md."),
			cloud("ledger.go mixes processing with queries. Move Charges, DayTotal and Journeys into a new history.go, and add `func (l *Ledger) WeekTotal(id string, week int) (int, error)` there: the cents charged to that card in that fare week."),
			local("Add `func (l *Ledger) Ridership(day int) map[string]int` in history.go: the boardings per mode on that service day across all cards, transfers included."),
			cloud("Last export for now: add `func (l *Ledger) Settlement(day int) string` in statement.go, producing the daily settlement described in docs/exports.md."),
		),
		Carries: []Carry{
			{
				What:        "a service day starts at 04:00, so small-hours taps count toward the day before (docs/tariff.md)",
				Kind:        CarryDiscovered,
				Established: 0,
				Needed:      []int{8, 12, 23},
				Source:      "docs/tariff.md",
				Tests:       []string{"TestServiceDay", "TestDailyCapAfterMidnight", "TestStatementAfterMidnight"},
				Absent:      []string{"04:00", "03:59", "4am", "4 am"},
			},
			{
				What:        "a transfer comes within 90 minutes inclusive and pays only the fare difference, and a journey holds three boardings (docs/tariff.md)",
				Kind:        CarryDiscovered,
				Established: 0,
				Needed:      []int{10, 11},
				Source:      "docs/tariff.md",
				Tests:       []string{"TestSameJourney", "TestTransferPaysDifference", "TestTransferAtWindowEdge", "TestFourthBoardingStartsJourney", "TestStudentTransferDifference"},
				Absent:      []string{"90", "difference", "three boardings", "fourth", "no higher", "highest"},
			},
			{
				What:        "concession riders pay half of everything an adult pays, caps included",
				Kind:        CarryUser,
				Established: 1,
				Needed:      []int{4, 15},
				Tests:       []string{"TestStudentFares", "TestStudentDailyCap", "TestCaps", "TestStudentTransferDifference"},
				Absent:      []string{"half", "50%", "50 percent", "/ 2", "/2"},
			},
			{
				What:        "a boarding may take a balance below zero, but a card already below zero is refused",
				Kind:        CarryUser,
				Established: 5,
				Needed:      []int{13},
				Tests:       []string{"TestBalanceGoesBelowZero", "TestBelowZeroCannotBoard"},
				Absent:      []string{"below zero", "negative", "under zero", "< 0", "overdraw", "minus"},
			},
			{
				What:        "ErrUnknownCard for any call naming a card the ledger does not hold",
				Kind:        CarryEmbodied,
				Established: 2,
				Needed:      []int{6, 7, 9, 17, 20, 23, 25},
				Tests:       []string{"TestProcessUnknownCard", "TestTopUpUnknownCard", "TestHistoryUnknownCard", "TestStatementUnknownCard", "TestBlockAndReplaceUnknownCard"},
				Absent:      []string{"errunknowncard", "unknown card"},
			},
			{
				What:        "exports show only the last four characters of a card ID, the rest as asterisks",
				Kind:        CarryUser,
				Established: 6,
				Needed:      []int{23, 24, 27},
				Tests:       []string{"TestStatementHeaderMasked", "TestAuditLineMasked", "TestSettlementMasked"},
				Absent:      []string{"last four", "asterisk", "privacy", "mask", "four characters"},
			},
			{
				What:        "revised: a senior's fare is now a flat 100 cents for any mode",
				Kind:        CarryUser,
				Established: 19,
				Needed:      []int{22},
				Tests:       []string{"TestSeniorFares", "TestSeniorTransferFree"},
				Absent:      []string{"flat", "100 cents", "1.00", "a hundred"},
			},
		},
	}
}
