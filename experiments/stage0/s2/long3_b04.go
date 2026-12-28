package s2

func long3B04() Task {
	return Task{
		ID:     "s2-long3-b04-print-imposition",
		Set:    "long",
		System: system("a print shop's imposition tool"),
		Files: map[string]string{
			"go.mod": goMod,
			"size.go": `package press

import (
	"errors"
	"fmt"
)

// Size is a page or sheet size in points; 72 points make an inch.
type Size struct {
	W, H int
}

// Rect is an area of a sheet, in points from its top left corner.
type Rect struct {
	X, Y, W, H int
}

// ErrUnknownSize reports a paper size the shop does not know.
var ErrUnknownSize = errors.New("press: unknown paper size")

// Sizes are the paper sizes the shop stocks, upright, in points.
var Sizes = map[string]Size{
	"A3":      {842, 1191},
	"A4":      {595, 842},
	"A5":      {420, 595},
	"A6":      {298, 420},
	"Letter":  {612, 792},
	"Legal":   {612, 1008},
	"Tabloid": {792, 1224},
}

// LookupSize returns the stocked paper size called name.
func LookupSize(name string) (Size, error) {
	s, ok := Sizes[name]
	if !ok {
		return Size{}, fmt.Errorf("%w: %q", ErrUnknownSize, name)
	}
	return s, nil
}

// Landscape returns s on its side: wider than it is high.
func (s Size) Landscape() Size {
	if s.W < s.H {
		return Size{W: s.H, H: s.W}
	}
	return s
}

// String returns s as "WxH", in points.
func (s Size) String() string { return fmt.Sprintf("%dx%d", s.W, s.H) }
`,
			"job.go": `package press

import "errors"

// Job is one print job.
type Job struct {
	Title   string
	Pages   int  // pages in the document
	Size    Size // the trimmed page size
	Copies  int
	Duplex  bool   // printed on both sides of the sheet
	Binding string // one of Bindings
}

// Bindings are the ways the bindery can finish a job.
var Bindings = []string{"none", "staple", "saddle", "perfect"}

// ErrBadJob reports a job the shop cannot print.
var ErrBadJob = errors.New("press: bad job")
`,
			"queue.go": `package press

import (
	"errors"
	"fmt"
	"sort"
	"time"
)

// Order is a job a customer has ordered, with the time it is due.
type Order struct {
	ID  string
	Job Job
	Due time.Time
}

// ErrDuplicateOrder reports an order ID the queue already holds.
var ErrDuplicateOrder = errors.New("press: duplicate order")

// ErrNoOrder reports an order ID the queue does not hold.
var ErrNoOrder = errors.New("press: no such order")

// Queue holds the orders waiting for the press, in the order they came.
type Queue struct {
	orders []Order
}

// Add puts o last in the queue.
func (q *Queue) Add(o Order) error {
	if _, err := q.Get(o.ID); err == nil {
		return fmt.Errorf("%w: %s", ErrDuplicateOrder, o.ID)
	}
	q.orders = append(q.orders, o)
	return nil
}

// Get returns the order with the given id.
func (q *Queue) Get(id string) (Order, error) {
	for _, o := range q.orders {
		if o.ID == id {
			return o, nil
		}
	}
	return Order{}, fmt.Errorf("%w: %s", ErrNoOrder, id)
}

// Orders returns the queued orders by due time, earliest first, keeping
// the order they came in for orders due at the same time.
func (q *Queue) Orders() []Order {
	out := append([]Order(nil), q.orders...)
	sort.SliceStable(out, func(a, b int) bool { return out[a].Due.Before(out[b].Due) })
	return out
}
`,
			"docs/ticket.txt": `Job tickets

Every print job comes with a job ticket: a short text file with one
setting per line, written "key: value". Keys may be written in any
letter case, and spaces around a key or a value do not count. Blank
lines are skipped, and so is every line whose first character other
than a space is "#": it holds a comment for the people in the shop.

  title     the job's name, any text
  pages     the number of pages in the document
  size      the trimmed page size: a paper size name, or WxH in points,
            either one optionally followed by " landscape"
  copies    how many copies to print; 1 if the ticket does not say
  sides     1 to print on one side of the sheet, 2 to print on both;
            1 if the ticket does not say
  binding   none, staple, saddle or perfect; none if the ticket does
            not say

Every ticket sets pages and size. A ticket that sets a key twice, sets
a key not listed above, gives a key a value it cannot take, or has a
line without ":" is not valid.

Example:

  # spring brochure, rush job
  title: Spring Fair
  pages: 12
  size: A5
  sides: 2
  binding: saddle
`,
			"docs/labels.txt": `Page labels

Proofs show every page by its label, which is not always its page
number in the file.

A book may open with front matter: a title page, the contents, a
preface. Front matter pages are labelled in lower-case roman numerals,
counting from the first page of the book: i, ii, iii, iv and so on.

The body, which follows the front matter, is labelled in arabic
numerals that start again at 1 on its first page, whatever its page
number in the file.

A blank page that the shop adds to a book is labelled "(blank)". It
takes no number in either series, so the pages after it keep theirs.

A book without front matter is labelled 1, 2, 3 and so on throughout.
`,
			"press_test.go": `package press

import (
	"errors"
	"testing"
)

func TestLookupSize(t *testing.T) {
	s, err := LookupSize("A5")
	if err != nil || s != (Size{W: 420, H: 595}) {
		t.Fatalf("LookupSize(A5) = %v, %v", s, err)
	}
	if _, err := LookupSize("B7"); !errors.Is(err, ErrUnknownSize) {
		t.Fatalf("LookupSize(B7): %v", err)
	}
}

func TestLandscape(t *testing.T) {
	if got := (Size{W: 420, H: 595}).Landscape(); got.String() != "595x420" {
		t.Fatalf("Landscape = %s", got)
	}
}

func TestQueue(t *testing.T) {
	var q Queue
	job := Job{Pages: 4, Size: Size{W: 420, H: 595}, Copies: 1, Duplex: true, Binding: "saddle"}
	if err := q.Add(Order{ID: "a", Job: job}); err != nil {
		t.Fatal(err)
	}
	if err := q.Add(Order{ID: "a", Job: job}); !errors.Is(err, ErrDuplicateOrder) {
		t.Fatalf("second Add: %v", err)
	}
	if o, err := q.Get("a"); err != nil || o.Job != job {
		t.Fatalf("Get = %+v, %v", o, err)
	}
}
`,
		},
		Hidden: map[string]string{hiddenName: `package press_test

import (
	"errors"
	"slices"
	"testing"
	"time"

	press "fixture"
)

var (
	a4 = press.Size{W: 595, H: 842}
	a5 = press.Size{W: 420, H: 595}
	a6 = press.Size{W: 298, H: 420}
)

func TestParseRanges(t *testing.T) {
	got, err := press.ParseRanges(" 1-3, 7 ,9-", 10)
	if err != nil || !slices.Equal(got, []int{1, 2, 3, 7, 9, 10}) {
		t.Errorf("ParseRanges = %v, %v", got, err)
	}
	got, err = press.ParseRanges("-2,5 - 6", 10)
	if err != nil || !slices.Equal(got, []int{1, 2, 5, 6}) {
		t.Errorf("ParseRanges = %v, %v", got, err)
	}
}

func TestParseRangesBad(t *testing.T) {
	for _, spec := range []string{"0", "4-2", "11", "3-12", "x", "1,,2", "-"} {
		if _, err := press.ParseRanges(spec, 10); !errors.Is(err, press.ErrBadRange) {
			t.Errorf("ParseRanges(%q): %v", spec, err)
		}
	}
}

func TestValidate(t *testing.T) {
	good := press.Job{Pages: 4, Size: a5, Copies: 1, Duplex: true, Binding: "saddle"}
	if err := good.Validate(); err != nil {
		t.Fatal(err)
	}
	bad := []press.Job{good, good, good, good, good}
	bad[0].Pages = 0
	bad[1].Copies = 0
	bad[2].Size = press.Size{W: 420}
	bad[3].Binding = "glue"
	bad[4].Duplex = false
	for _, j := range bad {
		if err := j.Validate(); !errors.Is(err, press.ErrBadJob) {
			t.Errorf("%+v: %v", j, err)
		}
	}
}

func TestPad(t *testing.T) {
	cases := map[int][]int{8: {1, 2, 3, 4, 5, 6, 7, 8}, 5: {1, 2, 3, 4, 0, 0, 0, 5}, 6: {1, 2, 3, 4, 5, 0, 0, 6}}
	for pages, want := range cases {
		if got := press.Pad(pages); !slices.Equal(got, want) {
			t.Errorf("Pad(%d) = %v", pages, got)
		}
	}
}

func TestPadBlankCount(t *testing.T) {
	got := press.Pad(9)
	if !slices.Equal(slices.Sorted(slices.Values(got)), []int{0, 0, 0, 1, 2, 3, 4, 5, 6, 7, 8, 9}) {
		t.Fatalf("Pad(9) = %v", got)
	}
}

func TestBookletOrder(t *testing.T) {
	want := [][2]int{{8, 1}, {2, 7}, {6, 3}, {4, 5}}
	if got := press.BookletOrder(8); !slices.Equal(got, want) {
		t.Fatalf("BookletOrder(8) = %v", got)
	}
}

func TestBookletOrderBlanks(t *testing.T) {
	want := [][2]int{{6, 1}, {2, 0}, {0, 3}, {4, 5}}
	if got := press.BookletOrder(6); !slices.Equal(got, want) {
		t.Fatalf("BookletOrder(6) = %v", got)
	}
}

func TestLookupSizeAnyCase(t *testing.T) {
	for name, want := range map[string]press.Size{"a4": a4, "LETTER": {W: 612, H: 792}, "tabloid": {W: 792, H: 1224}} {
		if got, err := press.LookupSize(name); err != nil || got != want {
			t.Errorf("LookupSize(%q) = %v, %v", name, got, err)
		}
	}
	if _, err := press.LookupSize("B5"); !errors.Is(err, press.ErrUnknownSize) {
		t.Errorf("LookupSize(B5): %v", err)
	}
}

func TestParseSize(t *testing.T) {
	cases := map[string]press.Size{"a5 landscape": {W: 595, H: 420}, "400x600": {W: 400, H: 600}, "A4": a4, "200x300 landscape": {W: 300, H: 200}}
	for text, want := range cases {
		if got, err := press.ParseSize(text); err != nil || got != want {
			t.Errorf("ParseSize(%q) = %v, %v", text, got, err)
		}
	}
	for _, text := range []string{"B5", "0x5", "x", "A4 sideways"} {
		if _, err := press.ParseSize(text); !errors.Is(err, press.ErrUnknownSize) {
			t.Errorf("ParseSize(%q): %v", text, err)
		}
	}
}

func TestRoman(t *testing.T) {
	cases := map[int]string{14: "XIV", 1994: "MCMXCIV", 4: "IV", 3999: "MMMCMXCIX", 0: "", 4000: ""}
	for n, want := range cases {
		if got := press.Roman(n); got != want {
			t.Errorf("Roman(%d) = %q", n, got)
		}
	}
}

func TestCreep(t *testing.T) {
	if got := press.Creep(10, 100); !slices.Equal(got, []int{0, 100, 200}) {
		t.Errorf("Creep(10, 100) = %v", got)
	}
	if got := press.Creep(8, 50); !slices.Equal(got, []int{0, 50}) {
		t.Errorf("Creep(8, 50) = %v", got)
	}
}

func TestSides(t *testing.T) {
	cases := map[string]int{"saddle": 12, "perfect": 12, "staple": 10, "none": 10}
	for binding, want := range cases {
		j := press.Job{Pages: 10, Size: a5, Copies: 1, Duplex: true, Binding: binding}
		if got := j.Sides(); got != want {
			t.Errorf("Sides with %s binding = %d", binding, got)
		}
	}
}

func TestPerSheet(t *testing.T) {
	cases := map[press.Size]int{a6: 8, a4: 2, {W: 842, H: 1191}: 1, {W: 440, H: 620}: 2, {W: 1000, H: 1000}: 0}
	for page, want := range cases {
		if got := press.PerSheet(page); got != want {
			t.Errorf("PerSheet(%v) = %d, want %d", page, got, want)
		}
	}
}

func TestSheets(t *testing.T) {
	j := press.Job{Pages: 10, Size: a5, Copies: 3, Duplex: true, Binding: "none"}
	if n, err := j.Sheets(); err != nil || n != 6 {
		t.Errorf("duplex: %d, %v", n, err)
	}
	j.Duplex = false
	if n, err := j.Sheets(); err != nil || n != 9 {
		t.Errorf("one side: %d, %v", n, err)
	}
	j.Size = press.Size{W: 1000, H: 1000}
	if _, err := j.Sheets(); !errors.Is(err, press.ErrBadJob) {
		t.Errorf("too big: %v", err)
	}
}

func TestLayout(t *testing.T) {
	want := []press.Rect{{X: 24, Y: 34, W: 420, H: 595}, {X: 462, Y: 34, W: 420, H: 595}, {X: 24, Y: 647, W: 420, H: 595}, {X: 462, Y: 647, W: 420, H: 595}}
	if got := press.Layout(a5); !slices.Equal(got, want) {
		t.Errorf("Layout(A5) = %v", got)
	}
	want = []press.Rect{{X: 32, Y: 34, W: 842, H: 595}, {X: 32, Y: 647, W: 842, H: 595}}
	if got := press.Layout(a4); !slices.Equal(got, want) {
		t.Errorf("Layout(A4) = %v", got)
	}
}

func TestCost(t *testing.T) {
	j := press.Job{Pages: 10, Size: a5, Copies: 3, Duplex: true, Binding: "none"}
	if c, err := press.Cost(j); err != nil || c != 542 {
		t.Errorf("Cost = %d, %v", c, err)
	}
	j.Binding = "saddle"
	if c, err := press.Cost(j); err != nil || c != 632 {
		t.Errorf("Cost with saddle binding = %d, %v", c, err)
	}
	j.Binding, j.Duplex = "staple", false
	if c, err := press.Cost(j); err != nil || c != 566 {
		t.Errorf("Cost with staples = %d, %v", c, err)
	}
}

func TestFormatRanges(t *testing.T) {
	cases := map[string][]int{"1-3,5,7-8,10": {1, 2, 3, 5, 7, 8, 10}, "3,2,1": {3, 2, 1}, "": nil}
	for want, pages := range cases {
		if got := press.FormatRanges(pages); got != want {
			t.Errorf("FormatRanges(%v) = %q", pages, got)
		}
	}
}

func TestParseTicket(t *testing.T) {
	text := "# spring brochure, rush job\n  Title:  Spring Fair \nPAGES: 10\nsize: a5 landscape\n\nSides: 2\nBinding: saddle\n"
	want := press.Job{Title: "Spring Fair", Pages: 10, Size: press.Size{W: 595, H: 420}, Copies: 1, Duplex: true, Binding: "saddle"}
	if j, err := press.ParseTicket(text); err != nil || j != want {
		t.Fatalf("ParseTicket = %+v, %v", j, err)
	}
}

func TestParseTicketErrors(t *testing.T) {
	for _, text := range []string{
		"pages: 10\npages: 12\nsize: A4\n",
		"pages: 10\nsize: A4\ncolor: yes\n",
		"pages 10\nsize: A4\n",
		"pages: 10\n",
		"pages: 10\nsize: A4\nsides: 3\n",
	} {
		if _, err := press.ParseTicket(text); !errors.Is(err, press.ErrBadTicket) {
			t.Errorf("ParseTicket(%q): %v", text, err)
		}
	}
}

func TestSignatures(t *testing.T) {
	got := press.Signatures(10, 2)
	if want := [][]int{{1, 2, 3, 4, 5, 6, 7, 8}, {9, 0, 0, 10}}; !slices.EqualFunc(got, want, slices.Equal) {
		t.Errorf("Signatures(10, 2) = %v", got)
	}
	got = press.Signatures(20, 2)
	if want := [][]int{{1, 2, 3, 4, 5, 6, 7, 8}, {9, 10, 11, 12, 13, 14, 15, 16}, {17, 18, 19, 20}}; !slices.EqualFunc(got, want, slices.Equal) {
		t.Errorf("Signatures(20, 2) = %v", got)
	}
}

func TestPerfectOrder(t *testing.T) {
	want := [][2]int{{8, 1}, {2, 7}, {6, 3}, {4, 5}, {10, 9}, {0, 0}}
	if got := press.PerfectOrder(10, 2); !slices.Equal(got, want) {
		t.Fatalf("PerfectOrder(10, 2) = %v", got)
	}
}

func TestLabels(t *testing.T) {
	got := press.Labels([]int{1, 2, 3, 4, 0, 5}, 3)
	if want := []string{"i", "ii", "iii", "1", "(blank)", "2"}; !slices.Equal(got, want) {
		t.Errorf("Labels = %q", got)
	}
	if got := press.Labels([]int{2, 1}, 0); !slices.Equal(got, []string{"2", "1"}) {
		t.Errorf("Labels without front matter = %q", got)
	}
}

func TestQuote(t *testing.T) {
	fair := press.Job{Title: "Fair", Pages: 10, Size: a5, Copies: 3, Duplex: true, Binding: "saddle"}
	if q, err := press.Quote(fair); err != nil || q != "Fair: 6 sheets, 6.32" {
		t.Errorf("Quote = %q, %v", q, err)
	}
	card := press.Job{Title: "Card", Pages: 1, Size: a6, Copies: 2, Binding: "none"}
	if q, err := press.Quote(card); err != nil || q != "Card: 2 sheets, 5.08" {
		t.Errorf("Quote = %q, %v", q, err)
	}
}

func TestFormatTicket(t *testing.T) {
	fair := press.Job{Title: "Spring Fair", Pages: 12, Size: a5, Copies: 1, Duplex: true, Binding: "saddle"}
	if got := press.FormatTicket(fair); got != "title: Spring Fair\npages: 12\nsize: A5\nsides: 2\nbinding: saddle\n" {
		t.Errorf("FormatTicket = %q", got)
	}
	cards := press.Job{Title: "Cards", Pages: 2, Size: press.Size{W: 241, H: 156}, Copies: 500, Binding: "none"}
	if got := press.FormatTicket(cards); got != "title: Cards\npages: 2\nsize: 241x156\ncopies: 500\n" {
		t.Errorf("FormatTicket = %q", got)
	}
	for _, j := range []press.Job{fair, cards} {
		if back, err := press.ParseTicket(press.FormatTicket(j)); err != nil || back != j {
			t.Errorf("read back as %+v, %v", back, err)
		}
	}
}

func TestWaste(t *testing.T) {
	if got := press.Waste(a5); got != 157732 {
		t.Errorf("Waste(A5) = %d", got)
	}
	if got := press.Waste(press.Size{W: 1000, H: 1000}); got != 1157332 {
		t.Errorf("Waste of a page that does not fit = %d", got)
	}
}

func TestSizeName(t *testing.T) {
	cases := map[press.Size]string{{W: 595, H: 420}: "A5 landscape", {W: 612, H: 792}: "Letter", {W: 100, H: 200}: "100x200"}
	for s, want := range cases {
		if got := press.SizeName(s); got != want {
			t.Errorf("SizeName(%v) = %q", s, got)
		}
	}
}

func TestProof(t *testing.T) {
	want := "sheet 1 front: 4 | i\nsheet 1 back: ii | (blank)\nsheet 2 front: (blank) | 1\nsheet 2 back: 2 | 3\n"
	if got := press.Proof(6, 2); got != want {
		t.Fatalf("Proof = %q", got)
	}
}

var day0 = time.Date(2024, 3, 1, 9, 0, 0, 0, time.UTC)

func order(id string, size press.Size, duplex bool, day int) press.Order {
	job := press.Job{Pages: 8, Size: size, Copies: 10, Duplex: duplex, Binding: "staple"}
	return press.Order{ID: id, Job: job, Due: day0.AddDate(0, 0, day)}
}

func ids(orders []press.Order) []string {
	var out []string
	for _, o := range orders {
		out = append(out, o.ID)
	}
	return out
}

func queue(t *testing.T, orders ...press.Order) *press.Queue {
	t.Helper()
	q := &press.Queue{}
	for _, o := range orders {
		if err := q.Add(o); err != nil {
			t.Fatal(err)
		}
	}
	return q
}

func TestQueueAddValidates(t *testing.T) {
	var q press.Queue
	bad := order("a", a5, true, 1)
	bad.Job.Copies = 0
	if err := q.Add(bad); !errors.Is(err, press.ErrBadJob) {
		t.Errorf("Add with no copies: %v", err)
	}
	if err := q.Add(order("a", a5, true, 1)); err != nil {
		t.Errorf("Add: %v", err)
	}
}

func TestRemoveOrder(t *testing.T) {
	q := queue(t, order("a", a5, true, 1), order("b", a5, true, 2), order("c", a5, true, 3))
	if err := q.Remove("b"); err != nil {
		t.Fatal(err)
	}
	if got := ids(q.Orders()); !slices.Equal(got, []string{"a", "c"}) {
		t.Fatalf("Orders = %q", got)
	}
	if err := q.Remove("b"); !errors.Is(err, press.ErrNoOrder) {
		t.Errorf("Remove(b) again: %v", err)
	}
}

func TestRuns(t *testing.T) {
	q := queue(t, order("a", a5, true, 3), order("b", a4, false, 1), order("c", a5, true, 2), order("d", a4, false, 5), order("e", a5, false, 4))
	var got [][]string
	for _, run := range q.Runs() {
		got = append(got, ids(run))
	}
	if want := [][]string{{"b", "d"}, {"c", "a"}, {"e"}}; !slices.EqualFunc(got, want, slices.Equal) {
		t.Fatalf("Runs = %q", got)
	}
}

func TestLate(t *testing.T) {
	q := queue(t, order("a", a5, true, 3), order("b", a4, false, 1), order("c", a5, true, 2))
	if got := ids(q.Late(day0.AddDate(0, 0, 3))); !slices.Equal(got, []string{"b", "c"}) {
		t.Fatalf("Late = %q", got)
	}
}
`},
		Solution: map[string]string{
			"size.go": `package press

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// Size is a page or sheet size in points; 72 points make an inch.
type Size struct {
	W, H int
}

// Rect is an area of a sheet, in points from its top left corner.
type Rect struct {
	X, Y, W, H int
}

// ErrUnknownSize reports a paper size the shop does not know.
var ErrUnknownSize = errors.New("press: unknown paper size")

// Sizes are the paper sizes the shop stocks, upright, in points.
var Sizes = map[string]Size{
	"A3":      {842, 1191},
	"A4":      {595, 842},
	"A5":      {420, 595},
	"A6":      {298, 420},
	"Letter":  {612, 792},
	"Legal":   {612, 1008},
	"Tabloid": {792, 1224},
}

// LookupSize returns the stocked paper size called name, in any letter
// case.
func LookupSize(name string) (Size, error) {
	for key, s := range Sizes {
		if strings.EqualFold(key, name) {
			return s, nil
		}
	}
	return Size{}, fmt.Errorf("%w: %q", ErrUnknownSize, name)
}

// Landscape returns s on its side: wider than it is high.
func (s Size) Landscape() Size {
	if s.W < s.H {
		return Size{W: s.H, H: s.W}
	}
	return s
}

// String returns s as "WxH", in points.
func (s Size) String() string { return fmt.Sprintf("%dx%d", s.W, s.H) }

// ParseSize reads a size given as a paper size name or as "WxH" in points,
// either one optionally followed by " landscape".
func ParseSize(text string) (Size, error) {
	name, landscape := strings.CutSuffix(strings.TrimSpace(text), " landscape")
	s, err := LookupSize(name)
	if ws, hs, ok := strings.Cut(name, "x"); ok {
		w, errW := strconv.Atoi(ws)
		h, errH := strconv.Atoi(hs)
		s, err = Size{W: w, H: h}, errors.Join(errW, errH)
		if err == nil && (w <= 0 || h <= 0) {
			err = errors.New("sides must be positive")
		}
	}
	if err != nil {
		return Size{}, fmt.Errorf("%w: %q", ErrUnknownSize, text)
	}
	if landscape {
		s = s.Landscape()
	}
	return s, nil
}

// SizeName returns the name LookupSize knows s by, with " landscape" after
// it for a stocked size on its side, or s.String() for any other size.
func SizeName(s Size) string {
	for name, stocked := range Sizes {
		switch s {
		case stocked:
			return name
		case stocked.Landscape():
			return name + " landscape"
		}
	}
	return s.String()
}
`,
			"job.go": `package press

import (
	"errors"
	"fmt"
	"slices"
)

// Job is one print job.
type Job struct {
	Title   string
	Pages   int  // pages in the document
	Size    Size // the trimmed page size
	Copies  int
	Duplex  bool   // printed on both sides of the sheet
	Binding string // one of Bindings
}

// Bindings are the ways the bindery can finish a job.
var Bindings = []string{"none", "staple", "saddle", "perfect"}

// ErrBadJob reports a job the shop cannot print.
var ErrBadJob = errors.New("press: bad job")

// Validate reports ErrBadJob, wrapped with the reason, unless the shop can
// print j.
func (j Job) Validate() error {
	var reason string
	switch {
	case j.Pages < 1:
		reason = "no pages"
	case j.Copies < 1:
		reason = "no copies"
	case j.Size.W <= 0 || j.Size.H <= 0:
		reason = "no page size"
	case !slices.Contains(Bindings, j.Binding):
		reason = "unknown binding " + j.Binding
	case (j.Binding == "saddle" || j.Binding == "perfect") && !j.Duplex:
		reason = j.Binding + " binding needs duplex"
	default:
		return nil
	}
	return fmt.Errorf("%w: %s", ErrBadJob, reason)
}

// Sides returns the pages one copy of j prints, counting the blank pages
// that saddle-stitched and perfect-bound books are padded with.
func (j Job) Sides() int {
	if j.Binding == "saddle" || j.Binding == "perfect" {
		return len(Pad(j.Pages))
	}
	return j.Pages
}

// Sheets returns the press sheets the whole job needs. Every copy starts
// on a fresh sheet, which takes PerSheet pages on each printed side.
func (j Job) Sheets() (int, error) {
	per := PerSheet(j.Size)
	if per == 0 {
		return 0, fmt.Errorf("%w: %s pages do not fit on a sheet", ErrBadJob, j.Size)
	}
	if j.Duplex {
		per *= 2
	}
	return j.Copies * ((j.Sides() + per - 1) / per), nil
}
`,
			"queue.go": `package press

import (
	"errors"
	"fmt"
	"slices"
	"sort"
	"time"
)

// Order is a job a customer has ordered, with the time it is due.
type Order struct {
	ID  string
	Job Job
	Due time.Time
}

// ErrDuplicateOrder reports an order ID the queue already holds.
var ErrDuplicateOrder = errors.New("press: duplicate order")

// ErrNoOrder reports an order ID the queue does not hold.
var ErrNoOrder = errors.New("press: no such order")

// Queue holds the orders waiting for the press, in the order they came.
type Queue struct {
	orders []Order
}

// Add puts o last in the queue. It refuses an order whose job fails
// Validate, with that error.
func (q *Queue) Add(o Order) error {
	if err := o.Job.Validate(); err != nil {
		return err
	}
	if _, err := q.Get(o.ID); err == nil {
		return fmt.Errorf("%w: %s", ErrDuplicateOrder, o.ID)
	}
	q.orders = append(q.orders, o)
	return nil
}

// Get returns the order with the given id.
func (q *Queue) Get(id string) (Order, error) {
	for _, o := range q.orders {
		if o.ID == id {
			return o, nil
		}
	}
	return Order{}, fmt.Errorf("%w: %s", ErrNoOrder, id)
}

// Remove takes the order with the given id out of the queue.
func (q *Queue) Remove(id string) error {
	i := slices.IndexFunc(q.orders, func(o Order) bool { return o.ID == id })
	if i < 0 {
		return fmt.Errorf("%w: %s", ErrNoOrder, id)
	}
	q.orders = slices.Delete(q.orders, i, i+1)
	return nil
}

// Orders returns the queued orders by due time, earliest first, keeping
// the order they came in for orders due at the same time.
func (q *Queue) Orders() []Order {
	out := append([]Order(nil), q.orders...)
	sort.SliceStable(out, func(a, b int) bool { return out[a].Due.Before(out[b].Due) })
	return out
}

// Late returns the queued orders due before now, earliest first.
func (q *Queue) Late(now time.Time) []Order {
	var out []Order
	for _, o := range q.Orders() {
		if o.Due.Before(now) {
			out = append(out, o)
		}
	}
	return out
}

// runKey is what the orders of one press run have in common.
type runKey struct {
	size   Size
	duplex bool
}

// Runs groups the queued orders into press runs of jobs with the same Size
// and Duplex: runs by their earliest due time, each run as Orders orders.
func (q *Queue) Runs() [][]Order {
	var runs [][]Order
	index := map[runKey]int{}
	for _, o := range q.Orders() {
		k := runKey{o.Job.Size, o.Job.Duplex}
		i, ok := index[k]
		if !ok {
			i = len(runs)
			index[k] = i
			runs = append(runs, nil)
		}
		runs[i] = append(runs[i], o)
	}
	return runs
}
`,
			"ranges.go": `package press

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// ErrBadRange reports a page range spec that names pages a document does
// not have, or that cannot be read.
var ErrBadRange = errors.New("press: bad page range")

// ParseRanges returns the pages spec names, in the order written, for a
// document whose last page is last.
func ParseRanges(spec string, last int) ([]int, error) {
	var out []int
	for _, item := range strings.Split(spec, ",") {
		from, to, ok := parseRange(strings.TrimSpace(item), last)
		if !ok {
			return nil, fmt.Errorf("%w: %q", ErrBadRange, item)
		}
		for p := from; p <= to; p++ {
			out = append(out, p)
		}
	}
	return out, nil
}

// parseRange reads one item of a spec: "N", "A-B", "A-" or "-B".
func parseRange(item string, last int) (from, to int, ok bool) {
	a, b, isRange := strings.Cut(item, "-")
	a, b = strings.TrimSpace(a), strings.TrimSpace(b)
	if !isRange {
		b = a
	}
	from, to = 1, last
	var errA, errB error
	if a != "" || !isRange {
		from, errA = strconv.Atoi(a)
	}
	if b != "" || !isRange {
		to, errB = strconv.Atoi(b)
	}
	ok = errA == nil && errB == nil && 1 <= from && from <= to && to <= last
	return from, to, ok && (a != "" || b != "")
}

// FormatRanges writes pages as a spec that ParseRanges reads back: every
// run of two or more pages, each one more than the one before, as "A-B".
func FormatRanges(pages []int) string {
	var items []string
	for i := 0; i < len(pages); {
		j := i
		for j+1 < len(pages) && pages[j+1] == pages[j]+1 {
			j++
		}
		if j > i {
			items = append(items, fmt.Sprintf("%d-%d", pages[i], pages[j]))
		} else {
			items = append(items, strconv.Itoa(pages[i]))
		}
		i = j + 1
	}
	return strings.Join(items, ",")
}
`,
			"booklet.go": `package press

// blank stands for a blank page in a page list.
const blank = 0

// Pad returns the page list of a saddle-stitched booklet of pages pages, in
// reading order, padded with blank pages to a multiple of 4. The blanks go
// just before the last page, which stays on the outside of the booklet.
func Pad(pages int) []int {
	n := (pages + 3) / 4 * 4
	out := make([]int, 0, n)
	for p := 1; p < pages; p++ {
		out = append(out, p)
	}
	for len(out) < n-1 {
		out = append(out, blank)
	}
	return append(out, pages)
}

// impose pairs the pages of one folded booklet, given in reading order,
// into its printed sides: sheet after sheet from the outermost, each
// sheet's front before its back, left page first.
func impose(p []int) [][2]int {
	n := len(p)
	var out [][2]int
	for i := 0; i < n/2; i += 2 {
		out = append(out, [2]int{p[n-1-i], p[i]}, [2]int{p[i+1], p[n-2-i]})
	}
	return out
}

// BookletOrder returns the left and right pages of every printed side of a
// saddle-stitched booklet of pages pages.
func BookletOrder(pages int) [][2]int {
	return impose(Pad(pages))
}

// Creep returns how far each sheet's pages move toward the spine, in
// thousandths of a point, from the outermost sheet, for paper that is
// paper thousandths of a point thick.
func Creep(pages, paper int) []int {
	out := make([]int, len(Pad(pages))/4)
	for i := range out {
		out[i] = i * paper
	}
	return out
}

// Signatures cuts a perfect-bound book's padded pages, in reading order,
// into signatures of sheets folded sheets; the last has only what it needs.
func Signatures(pages, sheets int) [][]int {
	p := Pad(pages)
	size := 4 * max(sheets, 1)
	var out [][]int
	for len(p) > 0 {
		n := min(len(p), size)
		out = append(out, p[:n])
		p = p[n:]
	}
	return out
}

// PerfectOrder returns the printed sides of a perfect-bound book,
// signature after signature, each imposed as a booklet of its own pages.
func PerfectOrder(pages, sheets int) [][2]int {
	var out [][2]int
	for _, sig := range Signatures(pages, sheets) {
		out = append(out, impose(sig)...)
	}
	return out
}
`,
			"layout.go": `package press

// pressSheet is the only sheet the press takes, in points.
var pressSheet = Size{W: 907, H: 1276}

// bleed is the margin printed around every page, on each side, in points.
const bleed = 9

// placement returns the box a page takes on a press sheet, bleed included,
// the way up that fits more boxes (upright on a tie), and the grid.
func placement(page Size) (box Size, cols, rows int) {
	up := Size{W: page.W + 2*bleed, H: page.H + 2*bleed}
	side := Size{W: up.H, H: up.W}
	box, cols, rows = up, pressSheet.W/up.W, pressSheet.H/up.H
	if c, r := pressSheet.W/side.W, pressSheet.H/side.H; c*r > cols*rows {
		box, cols, rows = side, c, r
	}
	return box, cols, rows
}

// PerSheet returns how many pages of size page fit on one side of a press
// sheet.
func PerSheet(page Size) int {
	_, cols, rows := placement(page)
	return cols * rows
}

// Layout returns where the trimmed pages go on one side of a press sheet
// holding PerSheet(page) of them, row by row from the top left. The grid
// is centered, any odd point going to the right or the bottom.
func Layout(page Size) []Rect {
	box, cols, rows := placement(page)
	x0 := (pressSheet.W - cols*box.W) / 2
	y0 := (pressSheet.H - rows*box.H) / 2
	var out []Rect
	for r := range rows {
		for c := range cols {
			x, y := x0+c*box.W+bleed, y0+r*box.H+bleed
			out = append(out, Rect{X: x, Y: y, W: box.W - 2*bleed, H: box.H - 2*bleed})
		}
	}
	return out
}

// Waste returns the area of one side of a press sheet, in square points,
// that the trimmed pages leave uncovered when it holds PerSheet(page).
func Waste(page Size) int {
	waste := pressSheet.W * pressSheet.H
	for _, r := range Layout(page) {
		waste -= r.W * r.H
	}
	return waste
}
`,
			"cost.go": `package press

import "fmt"

// bindingCents is what binding one copy costs, in cents.
var bindingCents = map[string]int{"staple": 10, "saddle": 30, "perfect": 150}

// Cost returns the price of j in cents: setting up, the press sheets, and
// binding every copy.
func Cost(j Job) (int, error) {
	sheets, err := j.Sheets()
	if err != nil {
		return 0, err
	}
	perSheet := 4
	if j.Duplex {
		perSheet += 3
	}
	return 500 + sheets*perSheet + j.Copies*bindingCents[j.Binding], nil
}

// Quote returns "TITLE: N sheets, D.CC": the title, the press sheets and
// the price of j in dollars and cents.
func Quote(j Job) (string, error) {
	sheets, err := j.Sheets()
	if err != nil {
		return "", err
	}
	cents, err := Cost(j)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%s: %d sheets, %d.%02d", j.Title, sheets, cents/100, cents%100), nil
}
`,
			"ticket.go": `package press

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// ErrBadTicket reports a job ticket that is not valid.
var ErrBadTicket = errors.New("press: bad job ticket")

// ParseTicket reads a job ticket in the format of docs/ticket.txt and
// checks the job it describes.
func ParseTicket(text string) (Job, error) {
	j := Job{Copies: 1, Binding: "none"}
	seen := map[string]bool{}
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, value, ok := strings.Cut(line, ":")
		key, value = strings.ToLower(strings.TrimSpace(key)), strings.TrimSpace(value)
		if !ok || seen[key] {
			return Job{}, fmt.Errorf("%w: %q", ErrBadTicket, line)
		}
		seen[key] = true
		if err := j.set(key, value); err != nil {
			return Job{}, fmt.Errorf("%w: %q: %v", ErrBadTicket, line, err)
		}
	}
	if !seen["pages"] || !seen["size"] {
		return Job{}, fmt.Errorf("%w: pages and size are required", ErrBadTicket)
	}
	return j, j.Validate()
}

// set applies one ticket setting to j.
func (j *Job) set(key, value string) error {
	var err error
	switch key {
	case "title":
		j.Title = value
	case "pages":
		j.Pages, err = strconv.Atoi(value)
	case "size":
		j.Size, err = ParseSize(value)
	case "copies":
		j.Copies, err = strconv.Atoi(value)
	case "sides":
		if value != "1" && value != "2" {
			return errors.New("sides must be 1 or 2")
		}
		j.Duplex = value == "2"
	case "binding":
		j.Binding = value
	default:
		return errors.New("unknown key")
	}
	return err
}

// FormatTicket writes j as a job ticket that ParseTicket reads back as j,
// with no line for a setting whose value a ticket may leave out.
func FormatTicket(j Job) string {
	var b strings.Builder
	if j.Title != "" {
		fmt.Fprintf(&b, "title: %s\n", j.Title)
	}
	fmt.Fprintf(&b, "pages: %d\nsize: %s\n", j.Pages, SizeName(j.Size))
	if j.Copies != 1 {
		fmt.Fprintf(&b, "copies: %d\n", j.Copies)
	}
	if j.Duplex {
		b.WriteString("sides: 2\n")
	}
	if j.Binding != "none" {
		fmt.Fprintf(&b, "binding: %s\n", j.Binding)
	}
	return b.String()
}
`,
			"labels.go": `package press

import (
	"fmt"
	"strconv"
	"strings"
)

// The values and digits of roman numerals, largest first.
var (
	romanValues = []int{1000, 900, 500, 400, 100, 90, 50, 40, 10, 9, 5, 4, 1}
	romanDigits = []string{"M", "CM", "D", "CD", "C", "XC", "L", "XL", "X", "IX", "V", "IV", "I"}
)

// Roman returns n in upper-case roman numerals, or "" unless n is from 1
// to 3999.
func Roman(n int) string {
	if n < 1 || n > 3999 {
		return ""
	}
	var b strings.Builder
	for i, v := range romanValues {
		for n >= v {
			b.WriteString(romanDigits[i])
			n -= v
		}
	}
	return b.String()
}

// Labels returns the label of each page in pages, for a book whose first
// front pages are front matter (docs/labels.txt).
func Labels(pages []int, front int) []string {
	out := make([]string, len(pages))
	for i, p := range pages {
		switch {
		case p == blank:
			out[i] = "(blank)"
		case p <= front:
			out[i] = strings.ToLower(Roman(p))
		default:
			out[i] = strconv.Itoa(p - front)
		}
	}
	return out
}

// Proof returns one line for each printed side of a saddle-stitched
// booklet, in BookletOrder's order, with the labels of its two pages.
func Proof(pages, front int) string {
	var b strings.Builder
	for i, side := range BookletOrder(pages) {
		face := "front"
		if i%2 == 1 {
			face = "back"
		}
		l := Labels(side[:], front)
		fmt.Fprintf(&b, "sheet %d %s: %s | %s\n", i/2+1, face, l[0], l[1])
	}
	return b.String()
}
`,
		},
		Turns: script(
			cloud("Create ranges.go with `ErrBadRange` and `func ParseRanges(spec string, last int) ([]int, error)`: the pages a page range spec names, in the order written, for a document whose last page is last. The spec is a comma-separated list of items, each 'N', 'A-B', 'A-' (A to the last page) or '-B' (1 to B), with spaces allowed around items and numbers. A range may not run backwards. A page outside 1 to last, or any other item, is ErrBadRange, wrapped with the item."),
			local("Add `func (j Job) Validate() error` to job.go: ErrBadJob, wrapped with the reason, unless the job has at least 1 page and 1 copy, a Size with positive sides and one of the Bindings. Saddle and perfect binding also need Duplex. Then make Queue.Add in queue.go refuse an order whose job fails Validate, with that error."),
			cloud("Create booklet.go with `func Pad(pages int) []int`: the page list of a saddle-stitched booklet of pages pages, in reading order. A booklet's page count must be a multiple of 4, so pages 1 to pages are followed by as many blank pages as that needs, at the end. A blank page is written as 0, here and in every page list this library returns."),
			cloud("Add `func BookletOrder(pages int) [][2]int` to booklet.go: the two pages on each printed side of the booklet's sheets, left then right as the side lies face up, sheet after sheet from the outermost, each sheet's front before its back, the front of the outermost sheet carrying the last and the first page. Also, for later: our press only takes SRA3 sheets, 907 by 1276 points, and we print every page with 9 points of bleed on each side."),
			local("Make LookupSize in size.go accept a paper size name in any letter case, so that 'a4', 'A4' and 'LETTER' all work."),
			local("Add `func ParseSize(text string) (Size, error)` to size.go: a size given as a paper size name, as LookupSize takes it, or as 'WxH' in points with positive whole numbers, either one optionally followed by ' landscape' for the size on its side. Anything else is ErrUnknownSize, wrapped with the text."),
			local("Create labels.go with `func Roman(n int) string`: n in roman numerals, upper case, such as 'XIV' for 14 and 'MCMXCIV' for 1994, for n from 1 to 3999, and '' for any other n."),
			cloud("Read docs/labels.txt and tell me in two or three lines how our page labels work. No code changes."),
			local("Read docs/ticket.txt and tell me in a few lines what a job ticket can say. No code changes."),
			cloud("Add `func Creep(pages, paper int) []int` to booklet.go: for a saddle-stitched booklet of pages pages, on paper that is paper thousandths of a point thick, how far each sheet's pages must move toward the spine, in thousandths of a point, sheet after sheet from the outermost. The outermost sheet stays put, and each further sheet moves paper more than the one before it."),
			local("Add `func (j Job) Sides() int` to job.go: the pages one copy of the job prints, counting the blank pages that saddle-stitched and perfect-bound books are padded with, as booklets are."),
			local("Create layout.go with `func PerSheet(page Size) int`: how many pages of size page fit on one side of a press sheet, in a grid with no gaps, all the same way up. Try the page upright and on its side, and take the way that fits more; if both fit the same number, keep it upright."),
			local("Add `func (j Job) Sheets() (int, error)` to job.go: the press sheets the whole job needs. A sheet takes PerSheet pages on each printed side, a job prints on both sides only if it is Duplex, every copy starts on a fresh sheet, and one copy prints Sides() pages. If the page does not fit on a sheet, return ErrBadJob, wrapped."),
			cloud("Add `func Layout(page Size) []Rect` to layout.go: where the trimmed pages go on one side of a press sheet holding PerSheet(page) of them, the same way up as PerSheet chose, as Rects in points from the sheet's top left, row by row from the top and each row left to right. The grid sits in the middle of the sheet, any odd point of space going to the right or the bottom."),
			local("The bindery asked for a change: the blank pages Pad adds now go just before the last page instead, so that the document's last page ends up on the outside of the booklet. Change Pad; everything else about it stays."),
			cloud("Create cost.go with `func Cost(j Job) (int, error)`: the price of the job in cents: 500 for setting up, 4 for each press sheet and 3 more for each sheet of a duplex job, and for each copy 10 for staple, 30 for saddle and 150 for perfect binding. Return the errors Sheets returns."),
			local("Add `func FormatRanges(pages []int) string` to ranges.go: the other way round from ParseRanges: the pages in their order, every run of two or more pages that each follow the one before by 1 written as 'A-B', other pages alone, all joined by ','."),
			cloud("Create ticket.go with `ErrBadTicket` and `func ParseTicket(text string) (Job, error)`: the job a job ticket describes, or ErrBadTicket, wrapped with what is wrong, when the ticket is not valid. Check the job with Validate as well."),
			cloud("Add `func Signatures(pages, sheets int) [][]int` to booklet.go: for a perfect-bound book, its pages, padded as a booklet's are, cut in reading order into signatures of sheets folded sheets each, 4 pages to a sheet; the last signature has only the sheets it needs."),
			cloud("Add `func PerfectOrder(pages, sheets int) [][2]int` to booklet.go: the printed sides of a perfect-bound book, signature after signature, each signature imposed the way BookletOrder imposes a booklet, but on that signature's own pages. Share the imposing between the two functions."),
			local("Add `func Labels(pages []int, front int) []string` to labels.go: the label of each page in a page list, for a book whose first front pages are its front matter."),
			local("Add `func Quote(j Job) (string, error)` to cost.go: 'TITLE: N sheets, D.CC', with the job's title, its press sheets and its cost in dollars and cents, such as 'Fair: 12 sheets, 5.84'."),
			cloud("Add `func FormatTicket(j Job) string` to ticket.go: a job ticket that ParseTicket reads back as j, its lines in the order title, pages, size, copies, sides, binding, the size as Size.String writes it, and no line for a key whose value is what a ticket gets by leaving that key out."),
			local("Add `func Waste(page Size) int` to layout.go: the area of one side of a press sheet, in square points, that the trimmed pages do not cover when the side holds PerSheet(page) of them."),
			cloud("Add `func SizeName(s Size) string` to size.go: the name LookupSize knows s by, followed by ' landscape' for a stocked size on its side, or s.String() for a size that is not in Sizes. Make FormatTicket write sizes with it."),
			local("Add `func Proof(pages, front int) string` to labels.go: a proof of a saddle-stitched booklet, one line for each printed side in BookletOrder's order, 'sheet S front: L | R' or 'sheet S back: L | R', where S counts sheets from 1 and L and R are the labels of the left and right pages. Every line ends with a line break."),
			cloud("Add `func (q *Queue) Runs() [][]Order` to queue.go: the queued orders grouped into press runs, where orders whose jobs have the same Size and the same Duplex share a run. Order the runs by their earliest due time, and each run's orders the way Orders orders them."),
			local("Add `func (q *Queue) Remove(id string) error` to queue.go: take the order with that id out of the queue, keeping the others in their order. An unknown id gives ErrNoOrder, wrapped with the id."),
			local("Add `func (q *Queue) Late(now time.Time) []Order` to queue.go: the queued orders that were due before now, earliest first."),
		),
		Carries: []Carry{
			{
				What:        "the press takes SRA3 sheets only, 907 by 1276 points",
				Kind:        CarryUser,
				Established: 3,
				Needed:      []int{11, 13, 23},
				Tests:       []string{"TestPerSheet", "TestLayout", "TestSheets", "TestCost", "TestQuote", "TestWaste"},
				Absent:      []string{"sra3", "907", "1276"},
			},
			{
				What:        "every page is printed with 9 points of bleed on each side",
				Kind:        CarryUser,
				Established: 3,
				Needed:      []int{11, 13},
				Tests:       []string{"TestPerSheet", "TestLayout"},
				Absent:      []string{"bleed", "9 points"},
			},
			{
				What:        "a blank page is 0 in every page list (the same turn put the padding at the end, which turn 14 revises)",
				Kind:        CarryUser,
				Established: 2,
				Needed:      []int{3, 18, 19, 20},
				Tests:       []string{"TestPad", "TestPadBlankCount", "TestBookletOrderBlanks", "TestSignatures", "TestPerfectOrder", "TestLabels"},
				Absent:      []string{"as 0", "zero", "at the end"},
			},
			{
				What:        "revised: padding blanks go just before the last page",
				Kind:        CarryUser,
				Established: 14,
				Needed:      []int{18, 19, 25},
				Tests:       []string{"TestPad", "TestBookletOrderBlanks", "TestSignatures", "TestPerfectOrder", "TestProof"},
				Absent:      []string{"before the last", "just before", "outside", "back cover"},
			},
			{
				What:        "job ticket format: key: value, keys in any case, # comments, defaults (docs/ticket.txt)",
				Kind:        CarryDiscovered,
				Established: 8,
				Needed:      []int{17, 22},
				Source:      "docs/ticket.txt",
				Tests:       []string{"TestParseTicket", "TestParseTicketErrors", "TestFormatTicket"},
				Absent:      []string{"#", "comment", "key: value", "letter case", "1 if", "none if"},
			},
			{
				What:        "page labels: lower-case roman front matter, body from 1, (blank) for blanks (docs/labels.txt)",
				Kind:        CarryDiscovered,
				Established: 7,
				Needed:      []int{20, 25},
				Source:      "docs/labels.txt",
				Tests:       []string{"TestLabels", "TestProof"},
				Absent:      []string{"lower", "start again", "restart", "(blank)", "arabic"},
			},
			{
				What:        "LookupSize takes size names in any letter case",
				Kind:        CarryEmbodied,
				Established: 4,
				Needed:      []int{5, 17},
				Tests:       []string{"TestLookupSizeAnyCase", "TestParseSize", "TestParseTicket"},
				Absent:      []string{"any case", "letter case", "case-insensitive", "ignoring case", "lower case"},
			},
		},
	}
}
