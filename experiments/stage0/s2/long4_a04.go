package s2

func long4A04() Task {
	return Task{
		ID:     "s2-long4-a04-refill-desk",
		Set:    "long",
		System: system("the refill desk of a community pharmacy"),
		Files: map[string]string{
			"go.mod": goMod,
			"book.go": `package refill

import (
	"errors"
	"strconv"
	"strings"
)

// ErrBadEntry is for a line of the book that cannot be read.
var ErrBadEntry = errors.New("bad entry")

// ReadBook enters every prescription of a text and returns how many there were. Each line
// has eight fields with semicolons between them: number, patient, drug, schedule,
// directions, quantity, refills and the day it was written.
//
//	1042238;Ida Brandt;metformin;0;1 TAB BID;60;3;112
//
// It stops at the first line that fails.
func (d *Desk) ReadBook(text string) (int, error) {
	n := 0
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		p, err := readEntry(line)
		if err == nil {
			err = d.Enter(p)
		}
		if err != nil {
			return n, err
		}
		n++
	}
	return n, nil
}

func readEntry(line string) (Prescription, error) {
	f := strings.Split(line, ";")
	if len(f) != 8 {
		return Prescription{}, ErrBadEntry
	}
	p := Prescription{Number: f[0], Patient: f[1], Drug: strings.ToLower(f[2]), Directions: f[4]}
	for i, to := range map[int]*int{3: &p.Schedule, 5: &p.Quantity, 6: &p.Refills, 7: &p.Written} {
		n, err := strconv.Atoi(f[i])
		if err != nil || n < 0 {
			return Prescription{}, ErrBadEntry
		}
		*to = n
	}
	return p, nil
}
`,
			"rx.go": `package refill

import (
	"errors"
	"slices"
	"sort"
)

var (
	// ErrUnknown is for a prescription number that is not on the books.
	ErrUnknown = errors.New("unknown prescription")
	// ErrDuplicate is for entering a number a second time.
	ErrDuplicate = errors.New("prescription already on the books")
	// ErrBadNumber is for a number that is not seven digits.
	ErrBadNumber = errors.New("bad prescription number")
)

// Fill is one bag that was made up for a prescription.
type Fill struct {
	Day      int // the day it was made up; days are numbered from 1
	Quantity int // tablets or capsules in it
}

// Prescription is what the doctor wrote and what we have done with it since.
type Prescription struct {
	Number     string // seven digits
	Patient    string
	Drug       string // in lower case
	Schedule   int    // 0 for an ordinary drug, 2 to 5 for a controlled one
	Directions string // in the doctor's codes, such as 1 TAB BID
	Quantity   int    // tablets or capsules for each fill
	Refills    int    // how often it may still be filled after the first time
	Written    int    // the day the doctor wrote it
	Origin     string // the pharmacy that handed it on to us, empty if it came from the doctor
	Fills      []Fill // in order of day
}

// Desk is the refill desk with all its prescriptions.
type Desk struct {
	rx map[string]*Prescription
}

// New returns a desk without prescriptions.
func New() *Desk { return &Desk{rx: map[string]*Prescription{}} }

// Enter puts a prescription on the books.
func (d *Desk) Enter(p Prescription) error {
	if len(p.Number) != 7 {
		return ErrBadNumber
	}
	for _, c := range p.Number {
		if c < '0' || c > '9' {
			return ErrBadNumber
		}
	}
	if _, ok := d.rx[p.Number]; ok {
		return ErrDuplicate
	}
	p.Fills = slices.Clone(p.Fills)
	d.rx[p.Number] = &p
	return nil
}

// Get returns the prescription with that number.
func (d *Desk) Get(number string) (Prescription, error) {
	p, ok := d.rx[number]
	if !ok {
		return Prescription{}, ErrUnknown
	}
	out := *p
	out.Fills = slices.Clone(p.Fills)
	return out, nil
}

// Numbers returns every prescription number in order.
func (d *Desk) Numbers() []string {
	var out []string
	for number := range d.rx {
		out = append(out, number)
	}
	sort.Strings(out)
	return out
}
`,
			"docs/directions.md": `# The codes in the directions

Our doctors still write their directions in the old codes, always in this order:

    1 TAB BID
    1/2 TAB QD
    2 CAP QOD PRN

First comes the dose, a whole number or 1/2. Then the form, TAB for a tablet or CAP for a
capsule. A capsule cannot be halved. Then how often:

| Code | Meaning             |
|------|---------------------|
| QD   | once a day          |
| BID  | twice a day         |
| TID  | 3 times a day       |
| QID  | 4 times a day       |
| QOD  | once every 2 days   |
| QWK  | once a week         |

PRN at the end means that the patient takes it as needed. The rest of the line is then the
most they may take, and nobody but the patient knows when the bag will be empty. So for a
PRN prescription a refill never comes too early, and we never remind the patient of it.
`,
			"docs/look-alikes.md": `# Look-alike names

Some names of drugs get mixed up again and again. The safety board wants the part that
tells them apart in capitals wherever the name is printed:

| On the books | In print     |
|--------------|--------------|
| bupropion    | buPROPion    |
| buspirone    | busPIRone    |
| hydralazine  | hydrALAZINE  |
| hydroxyzine  | hydrOXYzine  |
| prednisolone | prednisoLONE |
| prednisone   | predniSONE   |

Every other name is printed as it is on the books. The books keep lower case for all of
them.
`,
			"docs/schedules.md": `# Controlled drugs

The law puts some drugs in a schedule, from 2 for the strictest to 5. We give an ordinary
drug the schedule 0. The schedule decides how long a prescription is good for and how
often we may fill it again.

| Schedule   | Good for | Refills                                   |
|------------|----------|-------------------------------------------|
| 0          | 365 days | as many as the doctor wrote               |
| 2          | 30 days  | none, whatever the doctor wrote           |
| 3, 4 and 5 | 180 days | 5 at the most, even if the doctor wrote more |

A prescription written on day 100 that is good for 30 days can be filled up to and
including day 130.

## Handing on to another pharmacy

An ordinary prescription can be handed on at any time. One in schedule 3, 4 or 5 may be
handed on once in its life, so if we got it from another pharmacy it has to stay here. One
in schedule 2 is never handed on.
`,
			"rx_test.go": `package refill

import (
	"errors"
	"testing"
)

func TestReadBook(t *testing.T) {
	d := New()
	n, err := d.ReadBook("1042238;Ida Brandt;Metformin;0;1 TAB BID;60;3;112\n\n1042239;Ida Brandt;zolpidem;4;1 TAB QD;30;1;112\n")
	if err != nil || n != 2 {
		t.Fatalf("ReadBook = %d, %v", n, err)
	}
	p, err := d.Get("1042238")
	if err != nil || p.Drug != "metformin" || p.Quantity != 60 || p.Refills != 3 || p.Written != 112 {
		t.Errorf("Get = %+v, %v", p, err)
	}
	if n, err := d.ReadBook("1042240;Ida Brandt;metformin;0;1 TAB BID;sixty;3;112\n"); n != 0 || !errors.Is(err, ErrBadEntry) {
		t.Errorf("sixty: %d, %v", n, err)
	}
}

func TestEnter(t *testing.T) {
	d := New()
	if err := d.Enter(Prescription{Number: "1042238"}); err != nil {
		t.Fatal(err)
	}
	if err := d.Enter(Prescription{Number: "1042238"}); !errors.Is(err, ErrDuplicate) {
		t.Errorf("a second time: %v", err)
	}
	if err := d.Enter(Prescription{Number: "104-223"}); !errors.Is(err, ErrBadNumber) {
		t.Errorf("104-223: %v", err)
	}
	if got := d.Numbers(); len(got) != 1 || got[0] != "1042238" {
		t.Errorf("Numbers = %v", got)
	}
}
`,
		},
		Hidden: map[string]string{hiddenName: `package refill_test

import (
	"errors"
	"reflect"
	"strings"
	"testing"

	refill "fixture"
)

func ok(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

// metformin returns a prescription for 30 days, written on day 100.
func metformin(number, patient string) refill.Prescription {
	return refill.Prescription{Number: number, Patient: patient, Drug: "metformin", Directions: "1 TAB BID", Quantity: 60, Refills: 3, Written: 100}
}

func desk(t *testing.T, prescriptions ...refill.Prescription) *refill.Desk {
	t.Helper()
	d := refill.New()
	for _, p := range prescriptions {
		ok(t, d.Enter(p))
	}
	return d
}

// fill makes up a full bag and lets the patient collect it on the same day.
func fill(t *testing.T, d *refill.Desk, number string, day int) {
	t.Helper()
	p, err := d.Get(number)
	ok(t, err)
	ok(t, d.Dispense(number, day, p.Quantity))
	ok(t, d.Collect(number, day))
}

func refused(t *testing.T, what string, err error, number, reason string) {
	t.Helper()
	var r *refill.Refusal
	if !errors.As(err, &r) || r.Number != number || r.Reason != reason {
		t.Errorf("%s: %v, want %s for %s", what, err, reason, number)
	}
}

// bare leaves the dashes out of a printed text, for tests that are not about them.
func bare(text string) string { return strings.ReplaceAll(text, "-", "") }

func due(t *testing.T, d *refill.Desk, number string, want int) {
	t.Helper()
	if got, err := d.DueOn(number); err != nil || got != want {
		t.Errorf("DueOn = %d, %v, want %d", got, err, want)
	}
}

const (
	one   = "1000001"
	two   = "1000002"
	three = "1000003"
	four  = "1000004"
)

func TestStop(t *testing.T) {
	d := desk(t, metformin(one, "Ida"))
	ok(t, d.Stop(one))
	if p, _ := d.Get(one); !p.Stopped {
		t.Error("the prescription is not stopped")
	}
	refused(t, "stopping twice", d.Stop(one), one, refill.WasStopped)
	refused(t, "filling it", d.Dispense(one, 100, 60), one, refill.WasStopped)
	if err := d.Stop(two); !errors.Is(err, refill.ErrUnknown) {
		t.Errorf("an unknown number: %v", err)
	}
}

func TestParseDirections(t *testing.T) {
	for text, want := range map[string]refill.Directions{
		"1 TAB BID":     {Halves: 2, Times: 2, Days: 1},
		"1/2 TAB QD":    {Halves: 1, Times: 1, Days: 1},
		"2 CAP QOD":     {Halves: 4, Times: 1, Days: 2},
		"1 TAB QWK":     {Halves: 2, Times: 1, Days: 7},
		"1 TAB TID PRN": {Halves: 2, Times: 3, Days: 1, AsNeeded: true},
		"1 CAP QID":     {Halves: 2, Times: 4, Days: 1},
	} {
		if got, err := refill.ParseDirections(text); err != nil || got != want {
			t.Errorf("%s: %+v, %v", text, got, err)
		}
	}
	for _, text := range []string{"1/2 CAP QD", "1 TAB", "1 TAB DAILY", "one TAB QD", "1 ML QD"} {
		if _, err := refill.ParseDirections(text); !errors.Is(err, refill.ErrDirections) {
			t.Errorf("%s: %v", text, err)
		}
	}
}

func TestDaysSupply(t *testing.T) {
	for _, c := range []struct {
		r              refill.Directions
		quantity, want int
	}{
		{refill.Directions{Halves: 2, Times: 2, Days: 1}, 60, 30}, {refill.Directions{Halves: 1, Times: 1, Days: 1}, 14, 28},
		{refill.Directions{Halves: 2, Times: 3, Days: 1}, 20, 6}, {refill.Directions{Halves: 2, Times: 1, Days: 7}, 4, 28},
	} {
		if got := c.r.DaysSupply(c.quantity); got != c.want {
			t.Errorf("%+v with %d: %d, want %d", c.r, c.quantity, got, c.want)
		}
	}
}

func TestOfPatient(t *testing.T) {
	d := desk(t, metformin(two, "Ida"), metformin(three, "Bo"), metformin(one, "Ida"))
	if got := d.OfPatient("Ida"); len(got) != 2 || got[0].Number != one || got[1].Number != two {
		t.Errorf("OfPatient = %+v", got)
	}
}

func TestControlledAndDrugs(t *testing.T) {
	z := metformin(two, "Ida")
	z.Drug, z.Schedule = "zolpidem", 4
	d := desk(t, z, metformin(one, "Ida"), metformin(three, "Bo"))
	if p, _ := d.Get(two); !p.Controlled() {
		t.Error("schedule 4 is controlled")
	}
	if p, _ := d.Get(one); p.Controlled() {
		t.Error("schedule 0 is not controlled")
	}
	if got := d.Drugs(); !reflect.DeepEqual(got, []string{"metformin", "zolpidem"}) {
		t.Errorf("Drugs = %v", got)
	}
}

func TestDispenseTakesRefills(t *testing.T) {
	p := metformin(one, "Ida")
	p.Refills = 1
	d := desk(t, p)
	fill(t, d, one, 100)
	if p, _ := d.Get(one); p.Refills != 1 || len(p.Fills) != 1 || p.Fills[0].Quantity != 60 || p.Fills[0].Collected != 100 {
		t.Errorf("after the first bag: %+v", p)
	}
	fill(t, d, one, 140)
	if p, _ := d.Get(one); p.Refills != 0 {
		t.Errorf("after the second bag: %+v", p)
	}
	refused(t, "a third bag", d.Dispense(one, 180, 60), one, refill.NoRefills)
}

func TestDispensePart(t *testing.T) {
	d := desk(t, metformin(one, "Ida"))
	refused(t, "0", d.Dispense(one, 100, 0), one, refill.BadQuantity)
	refused(t, "61", d.Dispense(one, 100, 61), one, refill.BadQuantity)
	ok(t, d.Dispense(one, 100, 20))
	ok(t, d.Collect(one, 100))
	if err := d.Check(one, 110); err != nil {
		t.Errorf("10 days after a bag for 10 days: %v", err)
	}
}

func TestPutBack(t *testing.T) {
	d := desk(t, metformin(two, "Ida"), metformin(one, "Ida"), metformin(three, "Bo"))
	fill(t, d, one, 100)
	for number, day := range map[string]int{one: 130, two: 130, three: 131} {
		ok(t, d.Dispense(number, day, 60))
	}
	if got := d.PutBack(140); len(got) != 0 {
		t.Errorf("after 10 days: %v", got)
	}
	if got := d.PutBack(141); !reflect.DeepEqual(got, []string{one, two}) {
		t.Errorf("after 11 days: %v", got)
	}
	for number, fills := range map[string]int{one: 2, two: 1} {
		if p, _ := d.Get(number); p.Refills != 3 || len(p.Fills) != fills || !p.Fills[fills-1].Returned {
			t.Errorf("%s = %+v", number, p)
		}
	}
	if err := d.Check(one, 130); err != nil {
		t.Errorf("Check = %v", err)
	}
}

func TestCollectAndLastFillRefused(t *testing.T) {
	d := desk(t, metformin(one, "Ida"))
	refused(t, "collecting nothing", d.Collect(one, 100), one, refill.NoBag)
	_, err := d.LastFill(one)
	refused(t, "the last fill of none", err, one, refill.NeverFilled)
	fill(t, d, one, 100)
	refused(t, "collecting twice", d.Collect(one, 101), one, refill.NoBag)
}

func TestAskStopped(t *testing.T) {
	d := desk(t, metformin(one, "Ida"))
	ok(t, d.Stop(one))
	refused(t, "asking for it", d.Ask(one, 120, false), one, refill.WasStopped)
	if got := d.Jobs(); len(got) != 0 {
		t.Errorf("Jobs = %+v", got)
	}
}

func TestRunsOutAndLabelRefused(t *testing.T) {
	d := desk(t, metformin(one, "Ida"))
	_, err := d.RunsOut(one)
	refused(t, "RunsOut", err, one, refill.NeverFilled)
	_, err = d.Label(one)
	refused(t, "Label", err, one, refill.NoBag)
}

func TestLastFill(t *testing.T) {
	d := desk(t, metformin(one, "Ida"))
	fill(t, d, one, 100)
	fill(t, d, one, 130)
	if got, err := d.LastFill(one); err != nil || got.Day != 130 {
		t.Errorf("LastFill = %+v, %v", got, err)
	}
}

func TestLastFillAfterPutBack(t *testing.T) {
	d := desk(t, metformin(one, "Ida"))
	fill(t, d, one, 100)
	ok(t, d.Dispense(one, 130, 60))
	d.PutBack(150)
	if got, err := d.LastFill(one); err != nil || got.Day != 100 {
		t.Errorf("LastFill = %+v, %v", got, err)
	}
}

func TestJobs(t *testing.T) {
	d := desk(t, metformin(one, "Ida"), metformin(two, "Bo"))
	ok(t, d.Ask(two, 101, false))
	ok(t, d.Ask(one, 100, false))
	ok(t, d.Ask(two, 103, true))
	if got := d.Jobs(); !reflect.DeepEqual(got, []refill.Job{{Number: two, Promised: 103, Waiting: true}, {Number: one, Promised: 100}}) {
		t.Errorf("Jobs = %+v", got)
	}
	ok(t, d.Dispense(two, 100, 60))
	if got := d.Jobs(); len(got) != 1 || got[0].Number != one {
		t.Errorf("Jobs after Dispense = %+v", got)
	}
}

func TestDueOn(t *testing.T) {
	d := desk(t, metformin(one, "Ida"))
	due(t, d, one, 100)
	ok(t, d.Dispense(one, 110, 60))
	_, err := d.DueOn(one)
	refused(t, "with a bag waiting", err, one, refill.BagWaiting)
	ok(t, d.Collect(one, 110))
	due(t, d, one, 134)
}

func TestDueOnStartedDay(t *testing.T) {
	p := metformin(one, "Ida")
	p.Quantity = 56
	d := desk(t, p)
	fill(t, d, one, 100)
	due(t, d, one, 123)
}

func TestDueOnAfterLateCollection(t *testing.T) {
	d := desk(t, metformin(one, "Ida"))
	ok(t, d.Dispense(one, 100, 60))
	ok(t, d.Collect(one, 107))
	due(t, d, one, 131)
}

func TestCheck(t *testing.T) {
	d := desk(t, metformin(one, "Ida"))
	ok(t, d.Check(one, 465))
	refused(t, "a year later", d.Check(one, 466), one, refill.Expired)
	fill(t, d, one, 100)
	refused(t, "the next week", d.Check(one, 107), one, refill.TooEarly)
	refused(t, "a refill the next week", d.Dispense(one, 107, 60), one, refill.TooEarly)
	ok(t, d.Check(one, 130))
	ok(t, d.Dispense(one, 130, 60))
	refused(t, "with a bag waiting", d.Check(one, 170), one, refill.BagWaiting)
}

func TestCheckAsNeeded(t *testing.T) {
	p := metformin(one, "Ida")
	p.Directions = "1 TAB BID PRN"
	d := desk(t, p)
	fill(t, d, one, 100)
	if err := d.Check(one, 103); err != nil {
		t.Errorf("Check = %v", err)
	}
}

func TestCheckHowLongAControlledDrugIsGood(t *testing.T) {
	strict, mild := metformin(one, "Ida"), metformin(two, "Ida")
	strict.Schedule, mild.Schedule = 2, 4
	d := desk(t, strict, mild)
	ok(t, d.Check(one, 130))
	refused(t, "schedule 2 after 31 days", d.Check(one, 131), one, refill.Expired)
	ok(t, d.Check(two, 280))
	refused(t, "schedule 4 after 181 days", d.Check(two, 281), two, refill.Expired)
}

func TestCheckRefillsOfAControlledDrug(t *testing.T) {
	strict, mild := metformin(one, "Ida"), metformin(two, "Ida")
	strict.Schedule, mild.Schedule = 2, 4
	mild.Refills, mild.Quantity = 9, 20
	d := desk(t, strict, mild)
	fill(t, d, one, 100)
	refused(t, "a refill in schedule 2", d.Check(one, 128), one, refill.NoRefills)
	for i := range 6 {
		fill(t, d, two, 100+10*i)
	}
	refused(t, "a sixth refill in schedule 4", d.Check(two, 160), two, refill.NoRefills)
}

func TestRunsOut(t *testing.T) {
	d := desk(t, metformin(one, "Ida"))
	fill(t, d, one, 100)
	if got, err := d.RunsOut(one); err != nil || got != 129 {
		t.Errorf("RunsOut = %d, %v", got, err)
	}
	ok(t, d.Dispense(one, 128, 60))
	if got, err := d.RunsOut(one); err != nil || got != 129 {
		t.Errorf("with a bag waiting: %d, %v", got, err)
	}
}

func TestRunsOutAfterLateCollection(t *testing.T) {
	d := desk(t, metformin(one, "Ida"))
	ok(t, d.Dispense(one, 100, 60))
	ok(t, d.Collect(one, 107))
	if got, err := d.RunsOut(one); err != nil || got != 136 {
		t.Errorf("RunsOut = %d, %v", got, err)
	}
}

func TestNext(t *testing.T) {
	z := metformin(one, "Ida")
	z.Schedule = 4
	d := desk(t, z, metformin(two, "Bo"), metformin(three, "Cy"), metformin(four, "Di"))
	if _, any := d.Next(); any {
		t.Error("a job on an empty list")
	}
	ok(t, d.Ask(one, 100, false))
	ok(t, d.Ask(two, 100, false))
	ok(t, d.Ask(three, 102, true))
	ok(t, d.Ask(four, 99, false))
	for _, want := range []string{three, four, two, one} {
		got, any := d.Next()
		if !any || got.Number != want {
			t.Errorf("Next = %+v, %v, want %s", got, any, want)
		}
		ok(t, d.Dispense(want, 100, 60))
	}
}

func TestQueueList(t *testing.T) {
	z := metformin(one, "Ida")
	z.Schedule = 4
	d := desk(t, z, metformin(two, "Bo"), metformin(three, "Cy"), metformin(four, "Di"))
	ok(t, d.Ask(one, 100, false))
	ok(t, d.Ask(two, 100, false))
	ok(t, d.Ask(four, 99, false))
	ok(t, d.Ask(three, 102, true))
	want := "1000003 Cy 102 waiting\n1000004 Di 99\n1000002 Bo 100\n1000001 Ida 100\n"
	if got := bare(d.QueueList()); got != want {
		t.Errorf("QueueList = %q", got)
	}
}

func TestLabel(t *testing.T) {
	d := desk(t, metformin(one, "Ida"))
	ok(t, d.Dispense(one, 100, 40))
	if got, err := d.Label(one); err != nil || bare(got) != "Ida\n1000001\nmetformin 40\ntake 1 twice a day\n" {
		t.Errorf("Label = %q, %v", got, err)
	}
}

func TestText(t *testing.T) {
	for want, r := range map[string]refill.Directions{
		"take 1/2 once a day":            {Halves: 1, Times: 1, Days: 1},
		"take 2 once every 2 days":       {Halves: 4, Times: 1, Days: 2},
		"take 1 once a week":             {Halves: 2, Times: 1, Days: 7},
		"take 1 3 times a day as needed": {Halves: 2, Times: 3, Days: 1, AsNeeded: true},
		"take 1/2 4 times a day":         {Halves: 1, Times: 4, Days: 1},
		"take 1 twice a day":             {Halves: 2, Times: 2, Days: 1},
	} {
		if got := r.Text(); got != want {
			t.Errorf("Text = %q, want %q", got, want)
		}
	}
}

func TestNumbersOnLists(t *testing.T) {
	d := desk(t, metformin("1042238", "Ida"))
	ok(t, d.Ask("1042238", 100, false))
	if got := d.QueueList(); got != "104-2238 Ida 100\n" {
		t.Errorf("QueueList = %q", got)
	}
	ok(t, d.Dispense("1042238", 100, 60))
	if got := d.Bags(103); got != "104-2238 Ida 3\n" {
		t.Errorf("Bags = %q", got)
	}
}

func TestNumberOnLabel(t *testing.T) {
	d := desk(t, metformin("1042238", "Ida"))
	ok(t, d.Dispense("1042238", 100, 60))
	if got, err := d.Label("1042238"); err != nil || !strings.Contains(got, "\n104-2238\n") {
		t.Errorf("Label = %q, %v", got, err)
	}
}

func TestPickList(t *testing.T) {
	z := metformin(three, "Ida")
	z.Drug, z.Quantity = "amlodipine", 30
	d := desk(t, metformin(one, "Ida"), metformin(two, "Bo"), z, metformin(four, "Di"))
	fill(t, d, four, 100)
	for _, number := range []string{one, two, three, four} {
		ok(t, d.Ask(number, 105, false))
	}
	if got := d.PickList(105); got != "amlodipine 30\nmetformin 120\n" {
		t.Errorf("PickList = %q", got)
	}
}

func TestLookAlikesOnPickList(t *testing.T) {
	a, b := metformin(one, "Ida"), metformin(two, "Bo")
	a.Drug, b.Drug = "hydroxyzine", "bupropion"
	d := desk(t, a, b)
	ok(t, d.Ask(one, 100, false))
	ok(t, d.Ask(two, 100, false))
	if got := d.PickList(100); got != "buPROPion 60\nhydrOXYzine 60\n" {
		t.Errorf("PickList = %q", got)
	}
}

func TestLookAlikesOnPaper(t *testing.T) {
	p := metformin(one, "Ida")
	p.Drug = "prednisone"
	d := desk(t, p)
	ok(t, d.Dispense(one, 100, 60))
	if got, err := d.Label(one); err != nil || !strings.Contains(got, "\npredniSONE 60\n") {
		t.Errorf("Label = %q, %v", got, err)
	}
	ok(t, d.Collect(one, 101))
	if got := d.Dispensed(100, 100); got != "predniSONE 60\n" {
		t.Errorf("Dispensed = %q", got)
	}
	if got, err := d.HandOn(one); err != nil || !strings.Contains(got, " predniSONE 60,") {
		t.Errorf("HandOn = %q, %v", got, err)
	}
}

func TestReminders(t *testing.T) {
	last := metformin(three, "Cy")
	last.Refills = 0
	d := desk(t, metformin(two, "Bo"), metformin(one, "Ida"), last, metformin(four, "Di"))
	fill(t, d, one, 103)
	fill(t, d, two, 101)
	fill(t, d, three, 101)
	fill(t, d, four, 104)
	if got := bare(d.Reminders(130, 2)); got != "1000001 Ida\n1000002 Bo\n" {
		t.Errorf("Reminders = %q", got)
	}
	ok(t, d.Stop(one))
	if got := bare(d.Reminders(130, 2)); got != "1000002 Bo\n" {
		t.Errorf("Reminders after Stop = %q", got)
	}
}

func TestRemindersAsNeeded(t *testing.T) {
	p := metformin(one, "Ida")
	p.Directions = "1 TAB BID PRN"
	d := desk(t, p)
	fill(t, d, one, 100)
	if got := d.Reminders(125, 10); got != "" {
		t.Errorf("Reminders = %q", got)
	}
}

func TestBags(t *testing.T) {
	d := desk(t, metformin(two, "Bo"), metformin(one, "Ida"), metformin(three, "Cy"))
	ok(t, d.Dispense(two, 100, 60))
	ok(t, d.Dispense(one, 103, 60))
	fill(t, d, three, 100)
	if got := bare(d.Bags(105)); got != "1000001 Ida 2\n1000002 Bo 5\n" {
		t.Errorf("Bags = %q", got)
	}
}

func TestListsAfterPutBack(t *testing.T) {
	d := desk(t, metformin(one, "Ida"), metformin(two, "Bo"))
	ok(t, d.Dispense(one, 100, 60))
	ok(t, d.Dispense(two, 108, 60))
	d.PutBack(115)
	if got := bare(d.Bags(115)); got != "1000002 Bo 7\n" {
		t.Errorf("Bags = %q", got)
	}
	if got := d.Dispensed(100, 110); got != "metformin 60\n" {
		t.Errorf("Dispensed = %q", got)
	}
}

func TestHandOn(t *testing.T) {
	p := metformin(one, "Ida")
	p.Origin = "Harbour Pharmacy"
	d := desk(t, p)
	if got, err := d.HandOn(one); err != nil || bare(got) != "1000001 metformin 60, refills left: 3\n" {
		t.Errorf("HandOn = %q, %v", got, err)
	}
	if p, _ := d.Get(one); !p.Stopped {
		t.Error("the prescription is not stopped here")
	}
}

func TestHandOnControlled(t *testing.T) {
	strict, ours, theirs := metformin(one, "Ida"), metformin(two, "Ida"), metformin(three, "Ida")
	strict.Schedule, ours.Schedule, theirs.Schedule = 2, 4, 4
	theirs.Origin = "Harbour Pharmacy"
	d := desk(t, strict, ours, theirs)
	for _, number := range []string{one, three} {
		_, err := d.HandOn(number)
		refused(t, "handing on "+number, err, number, refill.MustStay)
		if p, _ := d.Get(number); p.Stopped {
			t.Errorf("%s was stopped", number)
		}
	}
	if _, err := d.HandOn(two); err != nil {
		t.Errorf("handing on %s: %v", two, err)
	}
}

func TestTogether(t *testing.T) {
	spent := metformin(three, "Ida")
	spent.Refills = 0
	d := desk(t, metformin(one, "Ida"), metformin(two, "Ida"), spent, metformin(four, "Bo"))
	fill(t, d, one, 100)
	fill(t, d, two, 105)
	fill(t, d, three, 120)
	if got, err := d.Together("Ida", 110); err != nil || got != 129 {
		t.Errorf("Together = %d, %v", got, err)
	}
	if got, err := d.Together("Ida", 140); err != nil || got != 140 {
		t.Errorf("Together from day 140 = %d, %v", got, err)
	}
	if _, err := d.Together("Cy", 110); !errors.Is(err, refill.ErrNone) {
		t.Errorf("Together for nobody: %v", err)
	}
}

func TestCoverage(t *testing.T) {
	d := desk(t, metformin(one, "Ida"))
	fill(t, d, one, 100)
	fill(t, d, one, 125)
	for _, c := range [][3]int{{100, 159, 100}, {150, 169, 50}, {158, 160, 66}, {90, 99, 0}} {
		if got, err := d.Coverage(one, c[0], c[1]); err != nil || got != c[2] {
			t.Errorf("Coverage from %d to %d = %d, %v, want %d", c[0], c[1], got, err, c[2])
		}
	}
}

func TestCoverageAfterLateCollection(t *testing.T) {
	d := desk(t, metformin(one, "Ida"))
	ok(t, d.Dispense(one, 100, 20))
	ok(t, d.Collect(one, 105))
	if got, err := d.Coverage(one, 100, 109); err != nil || got != 50 {
		t.Errorf("Coverage = %d, %v", got, err)
	}
}

func TestDispensed(t *testing.T) {
	z := metformin(three, "Cy")
	z.Drug = "amlodipine"
	d := desk(t, metformin(one, "Ida"), metformin(two, "Bo"), z)
	fill(t, d, one, 100)
	fill(t, d, one, 130)
	ok(t, d.Dispense(two, 125, 20))
	ok(t, d.Dispense(three, 131, 60))
	if got := d.Dispensed(120, 130); got != "metformin 80\n" {
		t.Errorf("Dispensed = %q", got)
	}
	if got := d.Dispensed(100, 131); got != "amlodipine 60\nmetformin 140\n" {
		t.Errorf("Dispensed = %q", got)
	}
}
`},
		Solution: map[string]string{
			"desk.go": `package refill

import "fmt"

// The reasons for a refusal.
const (
	WasStopped  = "stopped"
	NoRefills   = "no refills left"
	NoBag       = "no bag is waiting"
	BagWaiting  = "a bag is still waiting"
	NeverFilled = "never filled"
	Expired     = "no longer valid"
	TooEarly    = "too early"
	BadQuantity = "bad quantity"
	MustStay    = "may not be handed on"
)

// Refusal is returned whenever the desk may not do something with a prescription.
type Refusal struct {
	Number string
	Reason string // one of the reasons above
}

func (r *Refusal) Error() string { return fmt.Sprintf("prescription %s: %s", r.Number, r.Reason) }

func refuse(number, reason string) error { return &Refusal{Number: number, Reason: reason} }

// Stop ends a prescription. It stays on the books but is never filled again.
func (d *Desk) Stop(number string) error {
	p, ok := d.rx[number]
	if !ok {
		return ErrUnknown
	}
	if p.Stopped {
		return refuse(number, WasStopped)
	}
	p.Stopped = true
	return nil
}

// Dispense makes up a bag, which may hold less than was prescribed. The first one is
// free, and every later one takes a refill. It takes the prescription off the jobs.
func (d *Desk) Dispense(number string, day, quantity int) error {
	if err := d.Check(number, day); err != nil {
		return err
	}
	p := d.rx[number]
	if quantity < 1 || quantity > p.Quantity {
		return refuse(number, BadQuantity)
	}
	if len(p.made()) > 0 {
		p.Refills--
	}
	p.Fills = append(p.Fills, Fill{Day: day, Quantity: quantity})
	d.dropJob(number)
	return nil
}

// waiting returns the bag that waits to be collected, or nil.
func (p *Prescription) waiting() *Fill {
	for i := range p.Fills {
		if f := &p.Fills[i]; f.Collected == 0 && !f.Returned {
			return f
		}
	}
	return nil
}

// Collect records that the patient came for the bag.
func (d *Desk) Collect(number string, day int) error {
	p, ok := d.rx[number]
	if !ok {
		return ErrUnknown
	}
	f := p.waiting()
	if f == nil {
		return refuse(number, NoBag)
	}
	f.Collected = day
	return nil
}

// shelfDays is how many days a bag waits for the patient.
const shelfDays = 10

// PutBack puts bags back on the shelf that nobody came for, and returns the numbers of
// their prescriptions in order. Such a fill never took place, so its refill is given back.
func (d *Desk) PutBack(day int) []string {
	var out []string
	for _, number := range d.Numbers() {
		p := d.rx[number]
		f := p.waiting()
		if f == nil || day-f.Day <= shelfDays {
			continue
		}
		f.Returned = true
		if len(p.made()) > 0 {
			p.Refills++
		}
		out = append(out, number)
	}
	return out
}

// LastFill returns the latest bag that was made up for a prescription.
func (d *Desk) LastFill(number string) (Fill, error) {
	p, ok := d.rx[number]
	if !ok {
		return Fill{}, ErrUnknown
	}
	made := p.made()
	if len(made) == 0 {
		return Fill{}, refuse(number, NeverFilled)
	}
	return made[len(made)-1], nil
}

// HandOn gives a prescription to another pharmacy and returns the slip that goes with it.
func (d *Desk) HandOn(number string) (string, error) {
	p, ok := d.rx[number]
	if !ok {
		return "", ErrUnknown
	}
	if p.Stopped {
		return "", refuse(number, WasStopped)
	}
	if p.Schedule == 2 || p.Controlled() && p.Origin != "" {
		return "", refuse(number, MustStay)
	}
	p.Stopped = true
	return fmt.Sprintf("%s %s %d, refills left: %d\n", rxNumber(number), drugName(p.Drug), p.Quantity, p.Refills), nil
}
`,
			"directions.go": `package refill

import (
	"errors"
	"strconv"
	"strings"
)

// ErrDirections is for directions that are not in the codes of docs/directions.md.
var ErrDirections = errors.New("bad directions")

// Directions say how much a patient takes and how often: a dose, Times times in every
// Days days.
type Directions struct {
	Halves   int // the dose in half tablets
	Times    int
	Days     int
	AsNeeded bool // PRN: no more than this, but maybe less
}

// frequencies gives Times and Days for each code.
var frequencies = map[string][2]int{
	"QD": {1, 1}, "BID": {2, 1}, "TID": {3, 1}, "QID": {4, 1}, "QOD": {1, 2}, "QWK": {1, 7},
}

// ParseDirections reads the directions of a prescription.
func ParseDirections(text string) (Directions, error) {
	f := strings.Fields(text)
	var r Directions
	if len(f) == 4 && f[3] == "PRN" {
		r.AsNeeded = true
		f = f[:3]
	}
	if len(f) != 3 || f[1] != "TAB" && f[1] != "CAP" {
		return Directions{}, ErrDirections
	}
	often, ok := frequencies[f[2]]
	if !ok {
		return Directions{}, ErrDirections
	}
	r.Times, r.Days = often[0], often[1]
	if f[0] == "1/2" && f[1] == "TAB" {
		r.Halves = 1
		return r, nil
	}
	dose, err := strconv.Atoi(f[0])
	if err != nil || dose < 1 {
		return Directions{}, ErrDirections
	}
	r.Halves = 2 * dose
	return r, nil
}

// DaysSupply returns how many whole days a quantity lasts.
func (r Directions) DaysSupply(quantity int) int {
	return quantity * 2 * r.Days / (r.Halves * r.Times)
}

// Text returns the directions in words, for the patient.
func (r Directions) Text() string {
	dose := "1/2"
	if r.Halves > 1 {
		dose = strconv.Itoa(r.Halves / 2)
	}
	var often string
	switch {
	case r.Days == 7:
		often = "once a week"
	case r.Days == 2:
		often = "once every 2 days"
	case r.Times == 1:
		often = "once a day"
	case r.Times == 2:
		often = "twice a day"
	default:
		often = strconv.Itoa(r.Times) + " times a day"
	}
	if r.AsNeeded {
		often += " as needed"
	}
	return "take " + dose + " " + often
}
`,
			"due.go": `package refill

import "errors"

// ErrNone is for a patient without a prescription that can be filled.
var ErrNone = errors.New("no prescription can be filled")

// refillAfter is the percentage of a supply that has to pass before the next refill. A
// part of a day counts as a whole one.
const refillAfter = 80

// goodFor returns for how many days a prescription is valid after it was written.
func (p Prescription) goodFor() int {
	switch p.Schedule {
	case 0:
		return 365
	case 2:
		return 30
	}
	return 180
}

// usedUp reports whether a prescription has no refill left, by the doctor or by law.
func (p Prescription) usedUp() bool {
	refills := len(p.made()) - 1
	if refills < 0 {
		return false
	}
	return p.Refills == 0 || p.Schedule == 2 || p.Controlled() && refills >= 5
}

// DueOn returns the first day on which a prescription may be filled again. The supply
// starts on the day the last bag was collected.
func (d *Desk) DueOn(number string) (int, error) {
	p, ok := d.rx[number]
	if !ok {
		return 0, ErrUnknown
	}
	made := p.made()
	if len(made) == 0 {
		return p.Written, nil
	}
	last := made[len(made)-1]
	if last.Collected == 0 {
		return 0, refuse(number, BagWaiting)
	}
	r, err := ParseDirections(p.Directions)
	if err != nil {
		return 0, err
	}
	if r.AsNeeded {
		return last.Collected, nil
	}
	return last.Collected + (r.DaysSupply(last.Quantity)*refillAfter+99)/100, nil
}

// Check returns nil if a prescription may be filled on a day, and why not otherwise.
func (d *Desk) Check(number string, day int) error {
	p, ok := d.rx[number]
	if !ok {
		return ErrUnknown
	}
	if p.Stopped {
		return refuse(number, WasStopped)
	}
	if p.usedUp() {
		return refuse(number, NoRefills)
	}
	if day > p.Written+p.goodFor() {
		return refuse(number, Expired)
	}
	due, err := d.DueOn(number)
	if err != nil {
		return err
	}
	if day < due {
		return refuse(number, TooEarly)
	}
	return nil
}

// RunsOut returns the last day on which the patient still has something to take from
// the last bag they collected.
func (d *Desk) RunsOut(number string) (int, error) {
	p, ok := d.rx[number]
	if !ok {
		return 0, ErrUnknown
	}
	r, err := ParseDirections(p.Directions)
	if err != nil {
		return 0, err
	}
	made := p.made()
	for i := len(made) - 1; i >= 0; i-- {
		if f := made[i]; f.Collected > 0 {
			return f.Collected + r.DaysSupply(f.Quantity) - 1, nil
		}
	}
	return 0, refuse(number, NeverFilled)
}

// Together returns the day on which a patient can come for everything at once: the latest
// of the first days, from a day on, on which each prescription can be filled.
func (d *Desk) Together(patient string, day int) (int, error) {
	latest := 0
	for _, p := range d.OfPatient(patient) {
		due, err := d.DueOn(p.Number)
		if err != nil {
			continue
		}
		due = max(due, day)
		if d.Check(p.Number, due) == nil {
			latest = max(latest, due)
		}
	}
	if latest == 0 {
		return 0, ErrNone
	}
	return latest, nil
}

// Coverage returns the percentage of the days from first to last on which the patient had
// something to take, rounded down. A supply that would start before the one before it
// has run out starts the day after.
func (d *Desk) Coverage(number string, first, last int) (int, error) {
	p, ok := d.rx[number]
	if !ok {
		return 0, ErrUnknown
	}
	r, err := ParseDirections(p.Directions)
	if err != nil {
		return 0, err
	}
	covered, next := 0, 0
	for _, f := range p.made() {
		if f.Collected == 0 {
			continue
		}
		start := max(f.Collected, next)
		next = start + r.DaysSupply(f.Quantity)
		covered += max(min(next-1, last)-max(start, first)+1, 0)
	}
	return 100 * covered / (last - first + 1), nil
}
`,
			"jobs.go": `package refill

import (
	"slices"
	"sort"
)

// Job is a prescription that somebody asked us to fill.
type Job struct {
	Number   string
	Promised int  // the day we said it would be ready
	Waiting  bool // the patient is waiting in the shop
}

// Ask puts a prescription on the list of jobs, or changes the job if it is there already.
func (d *Desk) Ask(number string, promised int, waiting bool) error {
	p, ok := d.rx[number]
	if !ok {
		return ErrUnknown
	}
	if p.Stopped {
		return refuse(number, WasStopped)
	}
	job := Job{Number: number, Promised: promised, Waiting: waiting}
	for i := range d.jobs {
		if d.jobs[i].Number == number {
			d.jobs[i] = job
			return nil
		}
	}
	d.jobs = append(d.jobs, job)
	return nil
}

// Jobs returns the jobs in the order they were asked for.
func (d *Desk) Jobs() []Job { return slices.Clone(d.jobs) }

func (d *Desk) dropJob(number string) {
	d.jobs = slices.DeleteFunc(d.jobs, func(j Job) bool { return j.Number == number })
}

// inOrder returns the jobs in the order we work: people who are waiting first, then by
// promised day, and controlled drugs after the others of the same day. Jobs that are
// equal in this stay in the order they were asked for.
func (d *Desk) inOrder() []Job {
	jobs := d.Jobs()
	sort.SliceStable(jobs, func(a, b int) bool {
		x, y := jobs[a], jobs[b]
		if x.Waiting != y.Waiting {
			return x.Waiting
		}
		if x.Promised != y.Promised {
			return x.Promised < y.Promised
		}
		return !d.rx[x.Number].Controlled() && d.rx[y.Number].Controlled()
	})
	return jobs
}

// Next returns the job to do next. It reports false if there is none.
func (d *Desk) Next() (Job, bool) {
	jobs := d.inOrder()
	if len(jobs) == 0 {
		return Job{}, false
	}
	return jobs[0], true
}
`,
			"print.go": `package refill

import (
	"fmt"
	"maps"
	"slices"
	"strings"
)

// lookAlikes are the names with capitals from docs/look-alikes.md.
var lookAlikes = []string{"buPROPion", "busPIRone", "hydrALAZINE", "hydrOXYzine", "prednisoLONE", "predniSONE"}

// drugName returns the name of a drug as it is printed.
func drugName(drug string) string {
	for _, name := range lookAlikes {
		if strings.ToLower(name) == drug {
			return name
		}
	}
	return drug
}

// rxNumber returns a prescription number as it is printed.
func rxNumber(number string) string { return number[:3] + "-" + number[3:] }

// Label returns the label for the bag that is waiting to be collected.
func (d *Desk) Label(number string) (string, error) {
	p, ok := d.rx[number]
	if !ok {
		return "", ErrUnknown
	}
	f := p.waiting()
	if f == nil {
		return "", refuse(number, NoBag)
	}
	r, err := ParseDirections(p.Directions)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%s\n%s\n%s %d\n%s\n", p.Patient, rxNumber(number), drugName(p.Drug), f.Quantity, r.Text()), nil
}

// perDrug returns one line for each drug in alphabetical order, with its total.
func perDrug(total map[string]int) string {
	var b strings.Builder
	for _, drug := range slices.Sorted(maps.Keys(total)) {
		fmt.Fprintf(&b, "%s %d\n", drugName(drug), total[drug])
	}
	return b.String()
}

// PickList returns what to fetch from the shelves for the jobs that can be done on a day.
func (d *Desk) PickList(day int) string {
	total := map[string]int{}
	for _, j := range d.jobs {
		if d.Check(j.Number, day) == nil {
			total[d.rx[j.Number].Drug] += d.rx[j.Number].Quantity
		}
	}
	return perDrug(total)
}

// Dispensed returns how much of each drug went into the bags made up from one day to
// another.
func (d *Desk) Dispensed(first, last int) string {
	total := map[string]int{}
	for _, p := range d.rx {
		for _, f := range p.made() {
			if f.Day >= first && f.Day <= last {
				total[p.Drug] += f.Quantity
			}
		}
	}
	return perDrug(total)
}

// Reminders returns the patients to phone because their supply runs out on a day or at
// most ahead days after it.
func (d *Desk) Reminders(day, ahead int) string {
	var b strings.Builder
	for _, number := range d.Numbers() {
		p := d.rx[number]
		r, err := ParseDirections(p.Directions)
		if err != nil || r.AsNeeded || p.Stopped || p.Refills == 0 {
			continue
		}
		if out, err := d.RunsOut(number); err == nil && out >= day && out <= day+ahead {
			fmt.Fprintf(&b, "%s %s\n", rxNumber(number), p.Patient)
		}
	}
	return b.String()
}

// Bags returns the bags that wait to be collected and for how many days.
func (d *Desk) Bags(day int) string {
	var b strings.Builder
	for _, number := range d.Numbers() {
		p := d.rx[number]
		if f := p.waiting(); f != nil {
			fmt.Fprintf(&b, "%s %s %d\n", rxNumber(number), p.Patient, day-f.Day)
		}
	}
	return b.String()
}

// QueueList returns the jobs in the order we work.
func (d *Desk) QueueList() string {
	var b strings.Builder
	for _, j := range d.inOrder() {
		fmt.Fprintf(&b, "%s %s %d", rxNumber(j.Number), d.rx[j.Number].Patient, j.Promised)
		if j.Waiting {
			b.WriteString(" waiting")
		}
		b.WriteString("\n")
	}
	return b.String()
}
`,
			"rx.go": `package refill

import (
	"errors"
	"slices"
	"sort"
)

var (
	// ErrUnknown is for a prescription number that is not on the books.
	ErrUnknown = errors.New("unknown prescription")
	// ErrDuplicate is for entering a number a second time.
	ErrDuplicate = errors.New("prescription already on the books")
	// ErrBadNumber is for a number that is not seven digits.
	ErrBadNumber = errors.New("bad prescription number")
)

// Fill is one bag that was made up for a prescription.
type Fill struct {
	Day       int  // the day it was made up; days are numbered from 1
	Quantity  int  // tablets or capsules in it
	Collected int  // the day the patient collected it, 0 until then
	Returned  bool // put back on the shelf, which means it never counted
}

// Prescription is what the doctor wrote and what we have done with it since.
type Prescription struct {
	Number     string // seven digits
	Patient    string
	Drug       string // in lower case
	Schedule   int    // 0 for an ordinary drug, 2 to 5 for a controlled one
	Directions string // in the doctor's codes, such as 1 TAB BID
	Quantity   int    // tablets or capsules for each fill
	Refills    int    // how often it may still be filled after the first time
	Written    int    // the day the doctor wrote it
	Origin     string // the pharmacy that handed it on to us, empty if it came from the doctor
	Fills      []Fill // in order of day
	Stopped    bool   // no longer to be filled here
}

// Desk is the refill desk with all its prescriptions and the jobs that are to be done.
type Desk struct {
	rx   map[string]*Prescription
	jobs []Job // in the order they were asked for
}

// New returns a desk without prescriptions.
func New() *Desk { return &Desk{rx: map[string]*Prescription{}} }

// Enter puts a prescription on the books.
func (d *Desk) Enter(p Prescription) error {
	if len(p.Number) != 7 {
		return ErrBadNumber
	}
	for _, c := range p.Number {
		if c < '0' || c > '9' {
			return ErrBadNumber
		}
	}
	if _, ok := d.rx[p.Number]; ok {
		return ErrDuplicate
	}
	p.Fills = slices.Clone(p.Fills)
	d.rx[p.Number] = &p
	return nil
}

// Get returns the prescription with that number.
func (d *Desk) Get(number string) (Prescription, error) {
	p, ok := d.rx[number]
	if !ok {
		return Prescription{}, ErrUnknown
	}
	out := *p
	out.Fills = slices.Clone(p.Fills)
	return out, nil
}

// Numbers returns every prescription number in order.
func (d *Desk) Numbers() []string {
	var out []string
	for number := range d.rx {
		out = append(out, number)
	}
	sort.Strings(out)
	return out
}

// OfPatient returns the prescriptions of a patient in order of number.
func (d *Desk) OfPatient(patient string) []Prescription {
	var out []Prescription
	for _, number := range d.Numbers() {
		if p, _ := d.Get(number); p.Patient == patient {
			out = append(out, p)
		}
	}
	return out
}

// Controlled reports whether the drug is in a schedule.
func (p Prescription) Controlled() bool { return p.Schedule != 0 }

// made returns the fills that count, which leaves out those that were put back.
func (p Prescription) made() []Fill {
	var out []Fill
	for _, f := range p.Fills {
		if !f.Returned {
			out = append(out, f)
		}
	}
	return out
}

// Drugs returns every drug on the books once, in alphabetical order.
func (d *Desk) Drugs() []string {
	var out []string
	for _, p := range d.rx {
		if !slices.Contains(out, p.Drug) {
			out = append(out, p.Drug)
		}
	}
	sort.Strings(out)
	return out
}
`,
		},
		Turns: script(
			cloud("When the desk may not do something with a prescription, the call changes nothing and returns a `*Refusal`, from now on and everywhere in this package: `type Refusal struct { Number, Reason string }`. Reason is one of a list of string constants that we extend as we go. A number we don't know stays ErrUnknown. Start desk.go with this and with `func (d *Desk) Stop(number string) error`, which sets a new field `Stopped bool` of Prescription: it is never filled here again. Stopping it a second time is refused, with the reason `WasStopped`."),
			cloud("Read docs/directions.md. In a new file directions.go add `type Directions struct { Halves, Times, Days int; AsNeeded bool }` and `func ParseDirections(text string) (Directions, error)`. Halves is the dose in half tablets, it is taken Times times in every Days days, and AsNeeded stands for PRN. So 2 CAP QOD is {4, 1, 2, false}. Anything that the document doesn't allow gives a new `ErrDirections`."),
			cloud("Add `func (d *Desk) Dispense(number string, day int) error` to desk.go: a bag with the prescription's Quantity is made up on that day and added to Fills. The first one is free, every later one takes one off Refills. Refuse a prescription that was stopped with WasStopped, and a later bag when Refills is 0 with a new reason `NoRefills`. The other rules for when somebody may have a refill come later."),
			local("The pharmacist has decided when a patient may have the next refill: once 75 percent of the days' supply has passed. If that is not a whole number of days, the started day has to pass as well, so 30 days' supply means 23 days. We'll build that later. For now add `func (d *Desk) OfPatient(patient string) []Prescription` to rx.go: the prescriptions of a patient in order of number."),
			local("Patients often come days after we made up their bag. So their supply starts on the day they collect the bag, not on the day we made it up. For that, add a field `Collected int` to Fill, the day it was collected and 0 until then, and `func (d *Desk) Collect(number string, day int) error` to desk.go, which sets it for the bag that is waiting. If no bag is waiting, the reason is a new one, `NoBag`."),
			local("Read docs/schedules.md and tell me in a few sentences what it means for refills and for handing prescriptions on. We will need all of it. For now add only `func (p Prescription) Controlled() bool` to rx.go: whether the drug is in a schedule."),
			cloud("A bag that nobody collects goes back on the shelf once more than 10 days have passed since it was made up. We treat that fill as if it had never taken place: the refill it took is given back, and nothing that we work out, list or count looks at it. It only stays in Fills, with a new field `Returned bool` set. Add `func (d *Desk) PutBack(day int) []string` to desk.go, which does this for every such bag and returns the prescription numbers in order."),
			cloud("Two small things. On anything we print, a prescription number gets a dash after the third digit, such as 104-2238, so that people can read it out over the phone. In our books and calls it stays as it is. And in directions.go add `func (r Directions) DaysSupply(quantity int) int`: how many whole days that many tablets or capsules last. A day for which there isn't enough does not count."),
			local("Read docs/look-alikes.md. We don't print the name of any drug yet, but we are going to, so keep it in mind. For now add `func (d *Desk) Drugs() []string` to rx.go: every drug on the books, each of them once, as the books have it and in alphabetical order."),
			local("Add `func (d *Desk) LastFill(number string) (Fill, error)` to desk.go: the latest bag that was made up for a prescription. If there is none, the reason is a new one, `NeverFilled`."),
			local("Now the list of work, in a new file jobs.go. `type Job struct { Number string; Promised int; Waiting bool }` has the prescription to fill, the day we promised and whether the patient is waiting in the shop. `func (d *Desk) Ask(number string, promised int, waiting bool) error` adds a job at the end, or changes it if the prescription is on the list already. It doesn't take on one that was stopped. `func (d *Desk) Jobs() []Job` returns the jobs in the order they were asked for. Dispense takes a prescription's job off the list."),
			cloud("Add `func (d *Desk) DueOn(number string) (int, error)` in a new file due.go: the first day on which a prescription may be filled again. If it was never filled, that is the day it was written. If a bag is still waiting to be collected nobody can say yet, so refuse with a new reason `BagWaiting`."),
			cloud("Add `func (d *Desk) Check(number string, day int) error` to due.go. It returns nil if the prescription may be filled on that day, and otherwise refuses with what stands in the way: WasStopped, NoRefills, BagWaiting, or one of two new reasons, `Expired` if the prescription is no longer valid and `TooEarly` if the day is before DueOn. Mind what the law wants for controlled drugs. Dispense asks Check now and drops its own tests."),
			cloud("When we are short of a drug, the patient gets only a part. Dispense takes a third parameter `quantity int`, the number that goes into this bag. It is at least 1 and at most the prescription's Quantity, and anything else is refused with a new reason `BadQuantity`. Whatever we work out from a bag goes by what was in it."),
			local("The pharmacist sees too many tablets pile up in people's homes. From today 80 percent of the supply has to have passed before the next refill. The rest of that rule stays as it was. Please change the code."),
			local("Add `func (d *Desk) RunsOut(number string) (int, error)` to due.go: the last day on which the patient still has something to take from the last bag they collected. A supply for one day runs out on the very day it starts. If they never collected a bag, the reason is NeverFilled."),
			cloud("The order we work in, for every list of jobs that we make: people waiting in the shop come before all others. Apart from that it goes by the promised day, and on the same day the controlled drugs come last, because the pharmacist has to open the safe for them. Jobs that are equal in all this stay in the order they were asked for. Jobs itself doesn't change. Add `func (d *Desk) Next() (Job, bool)` to jobs.go: the job to do next, or false if there is none."),
			local("New file print.go with `func (d *Desk) Label(number string) (string, error)`, the label we print for the bag that is waiting to be collected. It has four lines: the patient; the prescription number; the drug, a space and the quantity in the bag; the directions as the doctor wrote them. If no bag is waiting, the reason is NoBag."),
			cloud("Add `func (d *Desk) PickList(day int) string` to print.go, printed for the assistant who fetches the boxes. It adds up the Quantity of the prescriptions of all jobs that Check lets through on that day. There is one line for each drug, in alphabetical order: the drug, a space and the total."),
			local("Add `func (d *Desk) Reminders(day, ahead int) string` to print.go, a printed list for our phone calls. It has one line for each prescription whose supply runs out on that day or at most ahead days after it, in order of number: the number, a space and the patient. Leave out prescriptions that are stopped or have no Refills left."),
			local("Add `func (d *Desk) Bags(day int) string` to print.go, a printed list to go through the bags behind the counter. It has one line for each bag that is waiting to be collected, in order of prescription number: the number, the patient and how many days ago it was made up, separated by single spaces."),
			cloud("Patients move away. Add `func (d *Desk) HandOn(number string) (string, error)` to desk.go: a prescription goes to another pharmacy. It is stopped here, and we print a slip that goes with it, which is the result. That is one line with the number, the drug and the Quantity, separated by single spaces, and then a comma, a space and for example `refills left: 3`. If the law keeps the prescription here, refuse with a new reason `MustStay`."),
			cloud("Some patients take six drugs and want to come only once. Add `func (d *Desk) Together(patient string, day int) (int, error)` to due.go. Take for each of the patient's prescriptions the first day, from day on, on which Check lets it through. Those that have no such day, or for which nobody can say yet, are left out. The result is the latest of these days. If nothing is left, return a new error `ErrNone`."),
			local("Patients can't read the doctor's codes. Add `func (r Directions) Text() string` to directions.go. For 1 TAB BID it gives `take 1 twice a day`, for 1/2 TAB QOD `take 1/2 once every 2 days`. For how often, use the words of docs/directions.md. If AsNeeded is set, a space and the words as needed follow at the end. Label now has this text in place of the doctor's codes."),
			local("Add `func (d *Desk) QueueList() string` to print.go, the printed list of all jobs for the bench. It has one line for each job: the number, the patient and the promised day, separated by single spaces. If the patient is waiting in the shop, a space and the word waiting follow."),
			cloud("A doctor asks whether the patients really take their tablets. Add `func (d *Desk) Coverage(number string, first, last int) (int, error)` to due.go: on what percentage of the days from first to last, both included, the patient had tablets from us, rounded down. Every collected bag lasts for its days' supply. If the supply of a bag would begin while the one before it has not run out yet, it begins on the day after that has run out."),
			local("For the monthly order add `func (d *Desk) Dispensed(first, last int) string` to print.go, a printed list of how much of each drug went into the bags that we made up on the days first to last, both included. There is one line for each drug, in alphabetical order: the drug, a space and the total."),
		),
		Carries: []Carry{
			{
				What:        "what the desk may not do is refused with a *Refusal that has the number and a reason",
				Kind:        CarryEmbodied,
				Established: 0,
				Needed:      []int{2, 4, 9, 10, 11, 12, 13, 15, 17, 21},
				Tests:       []string{"TestCollectAndLastFillRefused", "TestAskStopped", "TestRunsOutAndLabelRefused"},
				Absent:      []string{"*refusal", "changes nothing", "everywhere in this package"},
			},
			{
				What:        "for a PRN prescription a refill is never too early and there is no reminder (docs/directions.md)",
				Kind:        CarryDiscovered,
				Established: 1,
				Needed:      []int{11, 19},
				Source:      "docs/directions.md",
				Tests:       []string{"TestCheckAsNeeded", "TestRemindersAsNeeded"},
				Absent:      []string{"prn", "never remind", "never comes too early", "never too early"},
			},
			{
				What:        "a part of the supply has to pass before a refill, and a started day has to pass as well",
				Kind:        CarryUser,
				Established: 3,
				Needed:      []int{11, 22},
				Tests:       []string{"TestDueOnStartedDay"},
				Absent:      []string{"75", "started day", "23 days"},
			},
			{
				What:        "a supply starts on the day the bag is collected",
				Kind:        CarryUser,
				Established: 4,
				Needed:      []int{11, 15, 25},
				Tests:       []string{"TestDueOnAfterLateCollection", "TestRunsOutAfterLateCollection", "TestCoverageAfterLateCollection"},
				Absent:      []string{"supply starts", "day they collect", "not on the day"},
			},
			{
				What:        "how long a controlled drug is good for, how often it is refilled and whether it can be handed on (docs/schedules.md)",
				Kind:        CarryDiscovered,
				Established: 5,
				Needed:      []int{12, 21},
				Source:      "docs/schedules.md",
				Tests:       []string{"TestCheckHowLongAControlledDrugIsGood", "TestCheckRefillsOfAControlledDrug", "TestHandOnControlled"},
				Absent:      []string{"180", "30 days", "once in its life", "schedule 2", "docs/schedules.md"},
			},
			{
				What:        "a bag that was put back never counts",
				Kind:        CarryEmbodied,
				Established: 6,
				Needed:      []int{9, 11, 12, 19, 20, 25, 26},
				Tests:       []string{"TestLastFillAfterPutBack", "TestListsAfterPutBack"},
				Absent:      []string{"put back", "never taken place", "returned", "on the shelf"},
			},
			{
				What:        "a printed prescription number has a dash after the third digit",
				Kind:        CarryUser,
				Established: 7,
				Needed:      []int{17, 19, 20, 21, 24},
				Tests:       []string{"TestNumbersOnLists", "TestNumberOnLabel"},
				Absent:      []string{"dash", "third digit", "104-2238", "over the phone"},
			},
			{
				What:        "look-alike names are printed with capitals (docs/look-alikes.md)",
				Kind:        CarryDiscovered,
				Established: 8,
				Needed:      []int{17, 18, 21, 26},
				Source:      "docs/look-alikes.md",
				Tests:       []string{"TestLookAlikesOnPickList", "TestLookAlikesOnPaper"},
				Absent:      []string{"look-alike", "capital"},
			},
			{
				What:        "80 percent of the supply now has to pass",
				Kind:        CarryEmbodied,
				Established: 14,
				Needed:      []int{22},
				Tests:       []string{"TestDueOn", "TestDueOnStartedDay", "TestDueOnAfterLateCollection", "TestTogether"},
				Absent:      []string{"80", "pile up"},
			},
			{
				What:        "jobs go by who is waiting, the promised day and controlled drugs last",
				Kind:        CarryEmbodied,
				Established: 16,
				Needed:      []int{24},
				Tests:       []string{"TestQueueList"},
				Absent:      []string{"the safe", "come last", "before all others", "order we work"},
			},
		},
	}
}
