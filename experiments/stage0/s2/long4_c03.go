package s2

func long4C03() Task {
	return Task{
		ID:     "s2-long4-c03-wine-cellar",
		Set:    "long",
		System: system("the wine cellar program of a restaurant"),
		Files: map[string]string{
			"board.go": `package cellar

import (
	"fmt"
	"strings"
)

// BinList says what is in the cellar, a line for each lot.
func BinList(c *Cellar) string {
	var b strings.Builder
	for _, l := range c.Lots {
		fmt.Fprintf(&b, "%s: %d %s %s", l.Bin, l.Count, l.Size, l.Wine)
		if l.Owner != "" {
			fmt.Fprintf(&b, " (%s)", l.Owner)
		}
		b.WriteString("\n")
	}
	return b.String()
}
`,
			"cellar.go": `package cellar

// Lot is some bottles of one wine and one size in one bin.
type Lot struct {
	Bin   string // a letter and a number, such as B12
	Wine  string // the wine's code
	Size  string // half, bottle or magnum
	Count int    // how many pieces of that size
	Owner string // the guest the bottles belong to, empty when they are ours
}

// Cellar is the wines we know and the bottles that are there.
type Cellar struct {
	Wines []Wine
	Lots  []Lot
}

// wine returns the wine with a code and whether we know it.
func (c *Cellar) wine(code string) (Wine, bool) {
	for _, w := range c.Wines {
		if w.Code == code {
			return w, true
		}
	}
	return Wine{}, false
}

// Contents returns the lots in one bin.
func (c *Cellar) Contents(bin string) []Lot {
	var out []Lot
	for _, l := range c.Lots {
		if l.Bin == bin {
			out = append(out, l)
		}
	}
	return out
}
`,
			"cellar_test.go": `package cellar

import "testing"

const register = "# code, name, region, colour, vintage, cost\n" +
	"BAR-16, Barolo Cerretta, Piedmont, red, 2016, 3200\n" +
	"CAV, Cava Brut, Penedes, sparkling, -, 780\n"

const shelf = "B12, BAR-16, bottle, 11\n" +
	"\n" +
	"A3, CAV, magnum, 2, Frau Keller\n"

func open(t *testing.T) *Cellar {
	t.Helper()
	wines, err := ParseWines(register)
	if err != nil {
		t.Fatal(err)
	}
	lots, err := ParseLots(shelf)
	if err != nil {
		t.Fatal(err)
	}
	return &Cellar{Wines: wines, Lots: lots}
}

func TestParse(t *testing.T) {
	c := open(t)
	if len(c.Wines) != 2 || len(c.Lots) != 2 {
		t.Fatalf("got %+v", c)
	}
	if c.Wines[0] != (Wine{Code: "BAR-16", Name: "Barolo Cerretta", Region: "Piedmont", Colour: "red", Vintage: 2016, Cost: 3200}) {
		t.Errorf("wine %+v", c.Wines[0])
	}
	if c.Wines[1].Vintage != 0 || c.Lots[1].Owner != "Frau Keller" {
		t.Errorf("got %+v", c)
	}
}

func TestParseRefusals(t *testing.T) {
	if _, err := ParseWines("BAR-16, Barolo, Piedmont, red, old, 3200"); err == nil {
		t.Error("a vintage of old was taken")
	}
	for _, line := range []string{"B12, BAR-16, bottle", "B12, BAR-16, jug, 1", "B12, BAR-16, bottle, 0"} {
		if _, err := ParseLots(line); err == nil {
			t.Errorf("%q was taken", line)
		}
	}
}

func TestContents(t *testing.T) {
	if got := open(t).Contents("B12"); len(got) != 1 || got[0].Count != 11 {
		t.Errorf("got %+v", got)
	}
}

func TestBinList(t *testing.T) {
	c := open(t)
	c.Lots = c.Lots[:1]
	if got := BinList(c); got != "B12: 11 bottle BAR-16\n" {
		t.Errorf("got %q", got)
	}
}
`,
			"docs/drinking-windows.md": `# When to drink what

The sommelier's rules of thumb. A window runs from its first year to its last
year, and both belong to it. Count from the vintage.

    colour       first   last
    sparkling    +2      +7
    white        +1      +5
    rose         +1      +2
    red          +3      +10

Three regions keep better, and have their own window:

    red from Piedmont      +8     +25
    red from Rioja         +5     +18
    white from Mosel       +3     +20

A white from Piedmont or a red from Mosel is nothing special and goes by its
colour.

A wine that cost us 40.00 or more for a bottle lasts longer than its kind: add 5
years to the end of its window, whichever of the two tables it is in. The start
stays where it is.

A wine that carries no vintage is ready when it is delivered and has no window.
Where the software asks for years, both are 0.

Magnums age more slowly than bottles, but nobody here has ever agreed on how much
more slowly, so for the software all sizes have the same window.
`,
			"docs/stocktake.md": `# The stocktake file

At the end of the quarter the accountant loads a text file with what the cellar
is worth. His program is old, and French.

    BAR-16;BOTTLE;11;352,00
    BAR-16;MAGNUM;3;192,00
    RIE-20;HALF;5;31,25
    TOTAL;;19;575,25

- There is a line for each wine and size, with the code, the size in capitals,
  the number of pieces and their value at cost.
- The lines go by code, in alphabetical order, and for one wine by size: HALF,
  BOTTLE, MAGNUM. Several lots of the same wine and size make one line.
- The number is the pieces on the shelf as they are. Three magnums are 3.
- A magnum is worth two bottles and a half bottle is worth half of one. If the
  value of a line comes to half a cent, that half cent is dropped.
- Amounts have a decimal comma and two decimals.
- The last line has the word TOTAL, no size, all pieces and the sum of the
  values above it. An empty cellar still has that line.
- Every line ends with a newline.
`,
			"go.mod": goMod,
			"note.go": `package cellar

import (
	"fmt"
	"strconv"
	"strings"
)

// ParseWines reads the wine register: one wine per line, with its code, name,
// region, colour, vintage (a dash when it carries none) and cost in cents,
// separated by commas.
func ParseWines(text string) ([]Wine, error) {
	var out []Wine
	for _, f := range records(text) {
		if len(f) != 6 {
			return nil, fmt.Errorf("wine %q: want 6 fields, have %d", f[0], len(f))
		}
		w := Wine{Code: f[0], Name: f[1], Region: f[2], Colour: f[3]}
		var err error
		if f[4] != "-" {
			if w.Vintage, err = strconv.Atoi(f[4]); err != nil {
				return nil, fmt.Errorf("wine %q: bad vintage %q", f[0], f[4])
			}
		}
		if w.Cost, err = strconv.Atoi(f[5]); err != nil {
			return nil, fmt.Errorf("wine %q: bad cost %q", f[0], f[5])
		}
		out = append(out, w)
	}
	return out, nil
}

// ParseLots reads a delivery note or a shelf count: one lot per line, with its
// bin, wine code, size and count, and the owner if the bottles are not ours,
// separated by commas.
func ParseLots(text string) ([]Lot, error) {
	var out []Lot
	for _, f := range records(text) {
		if len(f) != 4 && len(f) != 5 {
			return nil, fmt.Errorf("lot in %q: want 4 or 5 fields, have %d", f[0], len(f))
		}
		if f[2] != "half" && f[2] != "bottle" && f[2] != "magnum" {
			return nil, fmt.Errorf("lot in %q: no size %q", f[0], f[2])
		}
		n, err := strconv.Atoi(f[3])
		if err != nil || n <= 0 {
			return nil, fmt.Errorf("lot in %q: bad count %q", f[0], f[3])
		}
		l := Lot{Bin: f[0], Wine: f[1], Size: f[2], Count: n}
		if len(f) == 5 {
			l.Owner = f[4]
		}
		out = append(out, l)
	}
	return out, nil
}

// records splits text into lines and lines into trimmed fields. It skips blank
// lines and lines that start with #.
func records(text string) [][]string {
	var out [][]string
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		f := strings.Split(line, ",")
		for i := range f {
			f[i] = strings.TrimSpace(f[i])
		}
		out = append(out, f)
	}
	return out
}
`,
			"wine.go": `package cellar

// Wine is one wine we keep. Money in this module is in cents.
type Wine struct {
	Code    string // our own short name for it, such as BAR-16
	Name    string
	Region  string
	Colour  string // sparkling, white, rose or red
	Vintage int    // the year, 0 for a wine that carries none
	Cost    int    // what a bottle of 75 cl cost us
}

// Colours are the colours in the order of a wine list.
var Colours = []string{"sparkling", "white", "rose", "red"}
`,
		},
		Hidden: map[string]string{hiddenName: `package cellar_test

import (
	"errors"
	"reflect"
	"strings"
	"testing"

	cellar "fixture"
)

func wine(code, colour, region string, vintage, cost int) cellar.Wine {
	return cellar.Wine{Code: code, Name: "Wine " + code, Region: region, Colour: colour, Vintage: vintage, Cost: cost}
}

func lot(bin, code, size string, count int) cellar.Lot {
	return cellar.Lot{Bin: bin, Wine: code, Size: size, Count: count}
}

func theirs(bin, code, size string, count int) cellar.Lot {
	return cellar.Lot{Bin: bin, Wine: code, Size: size, Count: count, Owner: "Frau Keller"}
}

// house knows two reds, a white and a sparkling wine, and has the given lots.
func house(lots ...cellar.Lot) *cellar.Cellar {
	return &cellar.Cellar{
		Wines: []cellar.Wine{
			wine("RED", "red", "Tuscany", 2018, 2000), wine("BIG", "red", "Umbria", 2015, 5000),
			wine("WHI", "white", "Alsace", 2021, 1200), wine("CAV", "sparkling", "Penedes", 0, 780),
		},
		Lots: lots,
	}
}

func codes(wines []cellar.Wine) string {
	var out []string
	for _, w := range wines {
		out = append(out, w.Code)
	}
	return strings.Join(out, " ")
}

func number(t *testing.T, want int) func(int, error) {
	return func(got int, err error) {
		t.Helper()
		if err != nil || got != want {
			t.Errorf("got %d, %v, want %d", got, err, want)
		}
	}
}

func same(t *testing.T, got, want []cellar.Lot) {
	t.Helper()
	if len(got) != len(want) || (len(want) > 0 && !reflect.DeepEqual(got, want)) {
		t.Errorf("lots are %+v, want %+v", got, want)
	}
}

func TestStock(t *testing.T) {
	c := house(lot("A1", "RED", "bottle", 5), lot("A2", "RED", "magnum", 2), lot("A3", "RED", "half", 3), lot("A3", "WHI", "bottle", 9))
	number(t, 10)(c.Stock("RED"))
	number(t, 0)(c.Stock("CAV"))
	if _, err := c.Stock("XXX"); !errors.Is(err, cellar.ErrNoWine) {
		t.Errorf("err = %v", err)
	}
}

func TestStockWithoutGuests(t *testing.T) {
	number(t, 5)(house(lot("A1", "RED", "bottle", 5), theirs("A1", "RED", "bottle", 7)).Stock("RED"))
}

func TestAvailable(t *testing.T) {
	number(t, 7)(house(lot("A1", "RED", "bottle", 10)).Available("RED"))
	number(t, 0)(house(lot("A1", "RED", "bottle", 2)).Available("RED"))
}

func TestAvailableSparkling(t *testing.T) {
	number(t, 4)(house(lot("A1", "CAV", "bottle", 4)).Available("CAV"))
}

func TestDraw(t *testing.T) {
	c := house(lot("A1", "RED", "bottle", 12), lot("A2", "RED", "bottle", 2), lot("B1", "RED", "bottle", 4), lot("B1", "WHI", "bottle", 1))
	got, err := c.Draw("RED", 7)
	if err != nil {
		t.Fatal(err)
	}
	same(t, got, []cellar.Lot{lot("A2", "RED", "bottle", 2), lot("B1", "RED", "bottle", 4), lot("A1", "RED", "bottle", 1)})
	same(t, c.Lots, []cellar.Lot{lot("A1", "RED", "bottle", 11), lot("B1", "WHI", "bottle", 1)})
}

func TestDrawShort(t *testing.T) {
	lots := []cellar.Lot{lot("A1", "RED", "bottle", 4), lot("A2", "RED", "magnum", 20)}
	c := house(lots...)
	if _, err := c.Draw("RED", 5); !errors.Is(err, cellar.ErrShort) {
		t.Errorf("err = %v", err)
	}
	same(t, c.Lots, lots)
	if _, err := c.Draw("XXX", 1); !errors.Is(err, cellar.ErrNoWine) {
		t.Errorf("err = %v", err)
	}
}

func TestDrawLeavesGuestsAlone(t *testing.T) {
	c := house(lot("A1", "RED", "bottle", 12), theirs("A2", "RED", "bottle", 2))
	got, err := c.Draw("RED", 3)
	if err != nil {
		t.Fatal(err)
	}
	same(t, got, []cellar.Lot{lot("A1", "RED", "bottle", 3)})
}

func TestDrawHoldsBack(t *testing.T) {
	c := house(lot("A1", "RED", "bottle", 10))
	if _, err := c.Draw("RED", 8); !errors.Is(err, cellar.ErrShort) {
		t.Errorf("err = %v", err)
	}
}

func TestDrawDownToThree(t *testing.T) {
	c := house(lot("A1", "RED", "bottle", 10))
	if _, err := c.Draw("RED", 7); err != nil {
		t.Errorf("err = %v", err)
	}
}

func TestDrawParty(t *testing.T) {
	c := house(lot("A1", "RED", "bottle", 9), lot("A2", "RED", "magnum", 4), lot("A3", "RED", "magnum", 1), lot("A4", "RED", "half", 30))
	got, err := c.DrawParty("RED", 7)
	if err != nil {
		t.Fatal(err)
	}
	same(t, got, []cellar.Lot{lot("A3", "RED", "magnum", 1), lot("A2", "RED", "magnum", 2), lot("A1", "RED", "bottle", 1)})
	if got, err = c.DrawParty("RED", 8); err != nil {
		t.Fatal(err)
	}
	same(t, got, []cellar.Lot{lot("A2", "RED", "magnum", 2), lot("A1", "RED", "bottle", 4)})
}

func TestDrawPartyShort(t *testing.T) {
	lots := []cellar.Lot{lot("A1", "RED", "bottle", 2), lot("A2", "RED", "magnum", 2), lot("A4", "RED", "half", 30)}
	c := house(lots...)
	if _, err := c.DrawParty("RED", 7); !errors.Is(err, cellar.ErrShort) {
		t.Errorf("err = %v", err)
	}
	same(t, c.Lots, lots)
}

func TestDrawPartyLeavesGuestsAlone(t *testing.T) {
	c := house(lot("A1", "RED", "magnum", 12), theirs("A2", "RED", "magnum", 2))
	got, err := c.DrawParty("RED", 6)
	if err != nil {
		t.Fatal(err)
	}
	same(t, got, []cellar.Lot{lot("A1", "RED", "magnum", 3)})
}

func TestDrawPartyHoldsBack(t *testing.T) {
	c := house(lot("A1", "RED", "bottle", 2), lot("A2", "RED", "magnum", 4))
	if _, err := c.DrawParty("RED", 8); !errors.Is(err, cellar.ErrShort) {
		t.Errorf("err = %v", err)
	}
}

func TestLabel(t *testing.T) {
	if got := cellar.Label(wine("RED", "red", "Tuscany", 2018, 2000)); got != "Wine RED 2018" {
		t.Errorf("got %q", got)
	}
	if got := cellar.Label(wine("CAV", "sparkling", "Penedes", 0, 780)); got != "Wine CAV NV" {
		t.Errorf("got %q", got)
	}
}

func TestBinListOrder(t *testing.T) {
	c := house(lot("B10", "RED", "bottle", 1), lot("B2", "WHI", "half", 2), theirs("A11", "RED", "magnum", 3), lot("B2", "RED", "bottle", 4))
	want := "A11: 3 magnum RED (Frau Keller)\nB2: 2 half WHI\nB2: 4 bottle RED\nB10: 1 bottle RED\n"
	if got := cellar.BinList(c); got != want {
		t.Errorf("BinList = %q", got)
	}
}

func TestReceive(t *testing.T) {
	c := house(lot("A1", "RED", "bottle", 5), theirs("A1", "RED", "bottle", 2))
	err := c.Receive([]cellar.Lot{lot("A1", "RED", "bottle", 6), lot("A1", "RED", "magnum", 1), theirs("A1", "RED", "bottle", 1)})
	if err != nil {
		t.Fatal(err)
	}
	same(t, c.Lots, []cellar.Lot{lot("A1", "RED", "bottle", 11), theirs("A1", "RED", "bottle", 3), lot("A1", "RED", "magnum", 1)})
}

func TestReceiveUnknownWine(t *testing.T) {
	c := house(lot("A1", "RED", "bottle", 5))
	if err := c.Receive([]cellar.Lot{lot("A1", "RED", "bottle", 6), lot("A2", "XXX", "bottle", 1)}); !errors.Is(err, cellar.ErrNoWine) {
		t.Errorf("err = %v", err)
	}
	same(t, c.Lots, []cellar.Lot{lot("A1", "RED", "bottle", 5)})
}

func TestLowStock(t *testing.T) {
	c := house(lot("A1", "RED", "bottle", 9), lot("A2", "BIG", "bottle", 5), lot("A3", "WHI", "bottle", 6))
	if got := codes(c.LowStock(6)); got != "BIG CAV" {
		t.Errorf("LowStock = %s", got)
	}
}

func TestLowStockSizes(t *testing.T) {
	c := house(lot("A1", "RED", "magnum", 3), lot("A2", "BIG", "half", 11), lot("A3", "WHI", "bottle", 6), lot("A3", "CAV", "bottle", 6))
	if got := codes(c.LowStock(6)); got != "BIG" {
		t.Errorf("LowStock = %s", got)
	}
}

func TestWindow(t *testing.T) {
	for _, c := range []struct {
		colour, region string
		from, to       int
	}{
		{"sparkling", "Penedes", 2012, 2017}, {"white", "Alsace", 2011, 2015}, {"rose", "Provence", 2011, 2012},
		{"red", "Tuscany", 2013, 2020}, {"white", "Piedmont", 2011, 2015}, {"red", "Mosel", 2013, 2020},
	} {
		if from, to := cellar.Window(wine("X", c.colour, c.region, 2010, 1000)); from != c.from || to != c.to {
			t.Errorf("%s from %s: %d to %d", c.colour, c.region, from, to)
		}
	}
	if from, to := cellar.Window(wine("X", "sparkling", "Penedes", 0, 1000)); from != 0 || to != 0 {
		t.Errorf("no vintage: %d to %d", from, to)
	}
}

func TestWindowRegions(t *testing.T) {
	for region, want := range map[string][2]int{"Piedmont": {2018, 2035}, "Rioja": {2015, 2028}} {
		if from, to := cellar.Window(wine("X", "red", region, 2010, 1000)); from != want[0] || to != want[1] {
			t.Errorf("red from %s: %d to %d", region, from, to)
		}
	}
	if from, to := cellar.Window(wine("X", "white", "Mosel", 2010, 1000)); from != 2013 || to != 2030 {
		t.Errorf("white from Mosel: %d to %d", from, to)
	}
}

func TestWindowDearWines(t *testing.T) {
	if from, to := cellar.Window(wine("X", "red", "Tuscany", 2010, 4000)); from != 2013 || to != 2025 {
		t.Errorf("40.00: %d to %d", from, to)
	}
	if from, to := cellar.Window(wine("X", "red", "Piedmont", 2010, 9000)); from != 2018 || to != 2040 {
		t.Errorf("90.00: %d to %d", from, to)
	}
	if _, to := cellar.Window(wine("X", "red", "Tuscany", 2010, 3999)); to != 2020 {
		t.Errorf("39.99: to %d", to)
	}
}

func TestDrinkUp(t *testing.T) {
	// the windows end in 2028, 2030 and 2026
	c := house(lot("A1", "RED", "bottle", 4), lot("A2", "BIG", "bottle", 4), lot("A3", "WHI", "bottle", 4), lot("A4", "CAV", "bottle", 4))
	for year, want := range map[int]string{2025: "", 2026: "WHI", 2028: "WHI RED", 2031: "WHI RED BIG"} {
		if got := codes(c.DrinkUp(year)); got != want {
			t.Errorf("%d: %s, want %s", year, got, want)
		}
	}
	c.Lots = c.Lots[1:]
	if got := codes(c.DrinkUp(2030)); got != "WHI BIG" {
		t.Errorf("without RED: %s", got)
	}
}

func TestListPrice(t *testing.T) {
	for cost, want := range map[int]int{780: 2400, 1500: 4500, 1510: 3800, 3200: 8000} {
		if got := cellar.ListPrice(cellar.Wine{Cost: cost}); got != want {
			t.Errorf("cost %d: %d, want %d", cost, got, want)
		}
	}
}

func TestSizePrices(t *testing.T) {
	w := cellar.Wine{Cost: 780}
	for size, want := range map[string]int{"half": 1500, "bottle": 2400, "magnum": 5300} {
		if got := cellar.SizePrice(w, size); got != want {
			t.Errorf("%s: %d, want %d", size, got, want)
		}
	}
}

func TestSizePricesOfRoundWines(t *testing.T) {
	w := cellar.Wine{Cost: 4000}
	if half, magnum, glass := cellar.SizePrice(w, "half"), cellar.SizePrice(w, "magnum"), cellar.GlassPrice(w); half != 6000 || magnum != 22000 || glass != 2000 {
		t.Errorf("got %d, %d and %d", half, magnum, glass)
	}
}

func TestGlassPrice(t *testing.T) {
	for cost, want := range map[int]int{780: 500, 3200: 1600} {
		if got := cellar.GlassPrice(cellar.Wine{Cost: cost}); got != want {
			t.Errorf("cost %d: %d, want %d", cost, got, want)
		}
	}
}

// full has plenty of every one of the given wines.
func full(wines ...cellar.Wine) *cellar.Cellar {
	c := &cellar.Cellar{Wines: wines}
	for _, w := range wines {
		c.Lots = append(c.Lots, lot("A1", w.Code, "bottle", 20))
	}
	return c
}

func TestOffered(t *testing.T) {
	c := full(
		wine("R1", "red", "Umbria", 2012, 900), wine("R2", "red", "Tuscany", 2019, 900), wine("R3", "red", "Tuscany", 2015, 900),
		wine("S1", "sparkling", "Penedes", 2020, 900), wine("P1", "rose", "Provence", 2022, 900),
		wine("W1", "white", "Alsace", 2021, 900), wine("R0", "red", "Tuscany", 2019, 900),
	)
	if got := codes(c.Offered()); got != "S1 W1 P1 R3 R0 R2 R1" {
		t.Errorf("Offered = %s", got)
	}
}

func TestOfferedWithoutVintage(t *testing.T) {
	c := full(
		wine("S1", "sparkling", "Penedes", 0, 900), wine("S2", "sparkling", "Penedes", 2019, 900), wine("S3", "sparkling", "Penedes", 2016, 900),
	)
	if got := codes(c.Offered()); got != "S3 S2 S1" {
		t.Errorf("Offered = %s", got)
	}
}

func TestOfferedHoldsBack(t *testing.T) {
	c := house(lot("A1", "RED", "bottle", 3), lot("A2", "BIG", "bottle", 20), lot("A3", "WHI", "bottle", 1))
	if got := codes(c.Offered()); got != "BIG" {
		t.Errorf("Offered = %s", got)
	}
}

func TestSuggest(t *testing.T) {
	c := full(
		wine("R1", "red", "Umbria", 2012, 1000), wine("R2", "red", "Tuscany", 2019, 2000),
		wine("R3", "red", "Tuscany", 2015, 4000), wine("W1", "white", "Alsace", 2021, 1900),
	)
	for budget, want := range map[int]string{3000: "R1", 5000: "R2", 9999: "R2", 10000: "R3"} {
		if got, err := c.Suggest("red", budget); err != nil || got.Code != want {
			t.Errorf("%d: %s, %v, want %s", budget, got.Code, err, want)
		}
	}
	if _, err := c.Suggest("red", 2999); !errors.Is(err, cellar.ErrNothing) {
		t.Errorf("err = %v", err)
	}
}

func TestSuggestHoldsBack(t *testing.T) {
	c := house(lot("A1", "RED", "bottle", 20), lot("A2", "BIG", "bottle", 3))
	if got, err := c.Suggest("red", 50000); err != nil || got.Code != "RED" {
		t.Errorf("Suggest = %s, %v", got.Code, err)
	}
}

func TestRoute(t *testing.T) {
	c := house(lot("B3", "RED", "bottle", 1), lot("A2", "WHI", "half", 2), lot("B3", "WHI", "bottle", 3), lot("B1", "RED", "magnum", 4), lot("A1", "BIG", "bottle", 4))
	got, err := c.Route([]string{"RED", "WHI"})
	if err != nil || !reflect.DeepEqual(got, []string{"A2", "B1", "B3"}) {
		t.Errorf("Route = %v, %v", got, err)
	}
	if _, err := c.Route([]string{"RED", "XXX"}); !errors.Is(err, cellar.ErrNoWine) {
		t.Errorf("err = %v", err)
	}
}

func TestRouteOrder(t *testing.T) {
	c := house(lot("B10", "RED", "bottle", 1), lot("C1", "RED", "bottle", 1), lot("B9", "RED", "bottle", 1), lot("A12", "RED", "bottle", 1))
	if got, err := c.Route([]string{"RED"}); err != nil || !reflect.DeepEqual(got, []string{"A12", "B9", "B10", "C1"}) {
		t.Errorf("Route = %v, %v", got, err)
	}
}

func TestRouteLeavesGuestsAlone(t *testing.T) {
	c := house(lot("B1", "RED", "bottle", 1), theirs("A1", "RED", "bottle", 6))
	if got, err := c.Route([]string{"RED"}); err != nil || !reflect.DeepEqual(got, []string{"B1"}) {
		t.Errorf("Route = %v, %v", got, err)
	}
}

func TestWineList(t *testing.T) {
	c := full(
		wine("R1", "red", "Umbria", 2012, 2000), wine("R2", "red", "Tuscany", 2019, 780), wine("S1", "sparkling", "Penedes", 0, 1000),
	)
	want := "SPARKLING\n  Wine S1 NV, Penedes 30\nRED\n  Wine R2 2019, Tuscany 24\n  Wine R1 2012, Umbria 50\n"
	if got := cellar.WineList(c); got != want {
		t.Errorf("WineList = %q", got)
	}
}

func TestBreak(t *testing.T) {
	c := house(lot("A1", "RED", "bottle", 5), lot("A1", "RED", "magnum", 2), lot("A2", "RED", "bottle", 1))
	if err := c.Break("A1", "RED", "bottle", 2); err != nil {
		t.Fatal(err)
	}
	if err := c.Break("A1", "RED", "magnum", 2); err != nil {
		t.Fatal(err)
	}
	same(t, c.Lots, []cellar.Lot{lot("A1", "RED", "bottle", 3), lot("A2", "RED", "bottle", 1)})
}

func TestBreakTooMany(t *testing.T) {
	c := house(lot("A1", "RED", "bottle", 5))
	if err := c.Break("A1", "RED", "bottle", 6); !errors.Is(err, cellar.ErrShort) {
		t.Errorf("six of five: %v", err)
	}
	if err := c.Break("A2", "RED", "bottle", 1); !errors.Is(err, cellar.ErrShort) {
		t.Errorf("one of none: %v", err)
	}
	same(t, c.Lots, []cellar.Lot{lot("A1", "RED", "bottle", 5)})
}

func TestBreakUnknownWine(t *testing.T) {
	if err := house(lot("A1", "RED", "bottle", 5)).Break("A1", "XXX", "bottle", 1); !errors.Is(err, cellar.ErrNoWine) {
		t.Errorf("err = %v", err)
	}
}

func TestStocktake(t *testing.T) {
	c := &cellar.Cellar{
		Wines: []cellar.Wine{wine("BAR", "red", "Piedmont", 2016, 3200), wine("RIE", "white", "Mosel", 2020, 1250), wine("SEC", "white", "Mosel", 2020, 1005)},
		Lots:  []cellar.Lot{lot("A1", "BAR", "magnum", 3), lot("A1", "BAR", "bottle", 11), lot("A2", "RIE", "half", 5), lot("A2", "SEC", "half", 1)},
	}
	want := "BAR;BOTTLE;11;352,00\nBAR;MAGNUM;3;192,00\nRIE;HALF;5;31,25\nSEC;HALF;1;5,02\nTOTAL;;20;580,27\n"
	if got := cellar.Stocktake(c); got != want {
		t.Errorf("Stocktake = %q", got)
	}
}

func TestStocktakeOrder(t *testing.T) {
	c := house(lot("A1", "WHI", "bottle", 1), lot("A2", "RED", "bottle", 2), lot("A3", "WHI", "bottle", 3), lot("A3", "BIG", "bottle", 1))
	want := "BIG;BOTTLE;1;50,00\nRED;BOTTLE;2;40,00\nWHI;BOTTLE;4;48,00\nTOTAL;;7;138,00\n"
	if got := cellar.Stocktake(c); got != want {
		t.Errorf("Stocktake = %q", got)
	}
}

func TestStocktakeWithoutGuests(t *testing.T) {
	got := cellar.Stocktake(house(lot("A1", "RED", "bottle", 2), theirs("A1", "RED", "bottle", 5), theirs("A1", "WHI", "bottle", 5)))
	if strings.Contains(got, "WHI") || strings.Contains(got, "7") {
		t.Errorf("Stocktake = %q", got)
	}
}

func TestToOrder(t *testing.T) {
	number(t, 4)(house(lot("A1", "RED", "bottle", 9)).ToOrder("RED", 10))
	number(t, 4)(house(lot("A1", "RED", "bottle", 1)).ToOrder("RED", 2))
	number(t, 2)(house(lot("A1", "CAV", "bottle", 8)).ToOrder("CAV", 10))
}

func TestToOrderNothing(t *testing.T) {
	c := house(lot("A1", "RED", "bottle", 30))
	number(t, 0)(c.ToOrder("RED", 10))
	if _, err := c.ToOrder("XXX", 1); !errors.Is(err, cellar.ErrNoWine) {
		t.Errorf("err = %v", err)
	}
}

func TestCollect(t *testing.T) {
	c := house(theirs("B2", "RED", "bottle", 1), lot("A1", "RED", "bottle", 5), theirs("B1", "WHI", "magnum", 2))
	c.Lots = append(c.Lots, cellar.Lot{Bin: "A1", Wine: "RED", Size: "bottle", Count: 3, Owner: "Ms Okoro"})
	same(t, c.Collect("Frau Keller"), []cellar.Lot{theirs("B1", "WHI", "magnum", 2), theirs("B2", "RED", "bottle", 1)})
	if len(c.Lots) != 2 || c.Lots[0].Owner != "" || c.Lots[1].Owner != "Ms Okoro" {
		t.Errorf("left: %+v", c.Lots)
	}
}

func TestCollectOrder(t *testing.T) {
	c := house(theirs("B12", "RED", "bottle", 1), theirs("B3", "RED", "bottle", 2))
	same(t, c.Collect("Frau Keller"), []cellar.Lot{theirs("B3", "RED", "bottle", 2), theirs("B12", "RED", "bottle", 1)})
}

func TestSummary(t *testing.T) {
	c := house(lot("A1", "RED", "bottle", 7), lot("A1", "BIG", "bottle", 5), lot("A2", "CAV", "bottle", 30))
	if got := cellar.Summary(c); got != "sparkling: 30\nwhite: 0\nrose: 0\nred: 12\n" {
		t.Errorf("Summary = %q", got)
	}
}

func TestSummarySizes(t *testing.T) {
	c := house(lot("A1", "RED", "bottle", 7), lot("A1", "RED", "magnum", 5), lot("A2", "WHI", "half", 6))
	if got := cellar.Summary(c); !strings.Contains(got, "red: 17\n") || !strings.Contains(got, "white: 3\n") {
		t.Errorf("Summary = %q", got)
	}
}

func TestSummaryWithoutGuests(t *testing.T) {
	c := house(lot("A1", "RED", "bottle", 7), theirs("A1", "RED", "bottle", 4))
	if got := cellar.Summary(c); !strings.Contains(got, "red: 7\n") {
		t.Errorf("Summary = %q", got)
	}
}

func TestVertical(t *testing.T) {
	c := full(wine("A", "red", "Tuscany", 2019, 900), wine("B", "red", "Tuscany", 2012, 900), wine("C", "red", "Tuscany", 2015, 900), wine("D", "red", "Tuscany", 2010, 900))
	for i := range 3 {
		c.Wines[i].Name = "Montefosco"
	}
	if got := codes(c.Vertical("Montefosco")); got != "B C A" {
		t.Errorf("Vertical = %s", got)
	}
	c.Lots = c.Lots[1:]
	if got := codes(c.Vertical("Montefosco")); got != "B C" {
		t.Errorf("Vertical = %s", got)
	}
}

func TestVerticalWithoutVintage(t *testing.T) {
	c := full(wine("A", "sparkling", "Penedes", 2019, 900), wine("B", "sparkling", "Penedes", 0, 900), wine("C", "sparkling", "Penedes", 2015, 900))
	for i := range c.Wines {
		c.Wines[i].Name = "Cava Brut"
	}
	if got := codes(c.Vertical("Cava Brut")); got != "C A B" {
		t.Errorf("Vertical = %s", got)
	}
}

func TestShopping(t *testing.T) {
	c := house(lot("A1", "RED", "bottle", 8), lot("A2", "BIG", "bottle", 30), lot("A3", "WHI", "bottle", 5), lot("A4", "CAV", "bottle", 6))
	want := []cellar.Need{{Code: "RED", Cartons: 1, Cost: 12000}, {Code: "WHI", Cartons: 2, Cost: 14400}, {Code: "CAV", Cartons: 1, Cost: 4680}}
	if got := c.Shopping(11); !reflect.DeepEqual(got, want) {
		t.Errorf("Shopping = %+v", got)
	}
}

func TestShoppingList(t *testing.T) {
	c := house(lot("A2", "BIG", "bottle", 99), lot("A3", "WHI", "bottle", 99), lot("A4", "RED", "bottle", 99), lot("A4", "CAV", "bottle", 90))
	if got := cellar.ShoppingList(c, 50); got != "TOTAL: 0.00\n" {
		t.Errorf("ShoppingList = %q", got)
	}
	c.Lots = []cellar.Lot{lot("A2", "BIG", "bottle", 99), lot("A3", "WHI", "bottle", 99)}
	c.Wines[0].Colour = "sparkling"
	if got := cellar.ShoppingList(c, 12); got != "RED: 2 cartons, 240.00\nCAV: 2 cartons, 93.60\nTOTAL: 333.60\n" {
		t.Errorf("ShoppingList = %q", got)
	}
}
`},
		Solution: map[string]string{
			"board.go": `package cellar

import (
	"fmt"
	"slices"
	"strings"
)

// BinList says what is in the cellar, a line for each lot, bin by bin.
func BinList(c *Cellar) string {
	lots := append([]Lot(nil), c.Lots...)
	slices.SortStableFunc(lots, func(a, b Lot) int { return byBin(a.Bin, b.Bin) })
	var b strings.Builder
	for _, l := range lots {
		fmt.Fprintf(&b, "%s: %d %s %s", l.Bin, l.Count, l.Size, l.Wine)
		if l.Owner != "" {
			fmt.Fprintf(&b, " (%s)", l.Owner)
		}
		b.WriteString("\n")
	}
	return b.String()
}

// WineList is the list for the guests: a heading for each colour and the wines we
// offer under it, with their prices in euros.
func WineList(c *Cellar) string {
	var b strings.Builder
	colour := ""
	for _, w := range c.Offered() {
		if w.Colour != colour {
			colour = w.Colour
			b.WriteString(strings.ToUpper(colour) + "\n")
		}
		fmt.Fprintf(&b, "  %s, %s %d\n", Label(w), w.Region, ListPrice(w)/100)
	}
	return b.String()
}

// Summary says how much we have of each colour, in bottles of 75 cl.
func Summary(c *Cellar) string {
	var b strings.Builder
	for _, colour := range Colours {
		n := 0
		for _, l := range c.Lots {
			if w, _ := c.wine(l.Wine); w.Colour == colour && l.Owner == "" {
				n += l.Count * halves[l.Size]
			}
		}
		fmt.Fprintf(&b, "%s: %d\n", colour, n/2)
	}
	return b.String()
}

// ShoppingList is what to buy, for the merchant: a line for each wine and one for
// the total.
func ShoppingList(c *Cellar, want int) string {
	var b strings.Builder
	total := 0
	for _, n := range c.Shopping(want) {
		cartons := "cartons"
		if n.Cartons == 1 {
			cartons = "carton"
		}
		fmt.Fprintf(&b, "%s: %d %s, %d.%02d\n", n.Code, n.Cartons, cartons, n.Cost/100, n.Cost%100)
		total += n.Cost
	}
	fmt.Fprintf(&b, "TOTAL: %d.%02d\n", total/100, total%100)
	return b.String()
}
`,
			"cellar.go": `package cellar

import "errors"

var (
	// ErrNoWine is for a code that is not in the register.
	ErrNoWine = errors.New("no such wine")
	// ErrShort is for when there are fewer bottles than somebody asks for.
	ErrShort = errors.New("not enough bottles")
)

// Lot is some bottles of one wine and one size in one bin.
type Lot struct {
	Bin   string // a letter and a number, such as B12
	Wine  string // the wine's code
	Size  string // half, bottle or magnum
	Count int    // how many pieces of that size
	Owner string // the guest the bottles belong to, empty when they are ours
}

// Cellar is the wines we know and the bottles that are there.
type Cellar struct {
	Wines []Wine
	Lots  []Lot
}

// halves is how many half bottles are in a piece of each size.
var halves = map[string]int{"half": 1, "bottle": 2, "magnum": 4}

// wine returns the wine with a code and whether we know it.
func (c *Cellar) wine(code string) (Wine, bool) {
	for _, w := range c.Wines {
		if w.Code == code {
			return w, true
		}
	}
	return Wine{}, false
}

// Contents returns the lots in one bin.
func (c *Cellar) Contents(bin string) []Lot {
	var out []Lot
	for _, l := range c.Lots {
		if l.Bin == bin {
			out = append(out, l)
		}
	}
	return out
}

// ours returns how many half bottles we have of a wine, guests' bottles left out.
func (c *Cellar) ours(code string) int {
	n := 0
	for _, l := range c.Lots {
		if l.Wine == code && l.Owner == "" {
			n += l.Count * halves[l.Size]
		}
	}
	return n
}

// Stock returns how much we have of a wine, in bottles of 75 cl.
func (c *Cellar) Stock(code string) (int, error) {
	if _, ok := c.wine(code); !ok {
		return 0, ErrNoWine
	}
	return c.ours(code) / 2, nil
}

// held is how many bottles of a wine we keep back for the set menus.
func held(w Wine) int {
	if w.Colour == "sparkling" {
		return 0
	}
	return 3
}

// Available returns how many bottles of a wine we can sell.
func (c *Cellar) Available(code string) (int, error) {
	n, err := c.Stock(code)
	if err != nil {
		return 0, err
	}
	w, _ := c.wine(code)
	return max(n-held(w), 0), nil
}

// LowStock returns the wines of which we have less than a number of bottles.
func (c *Cellar) LowStock(limit int) []Wine {
	var out []Wine
	for _, w := range c.Wines {
		if n, _ := c.Stock(w.Code); n < limit {
			out = append(out, w)
		}
	}
	return out
}
`,
			"draw.go": `package cellar

import (
	"cmp"
	"slices"
)

// take removes pieces of one size of our bottles of a wine from a copy of the
// lots. It empties the smallest lots first and takes n pieces, or all there are.
// It returns what is left and what it took from where.
func take(lots []Lot, code, size string, n int) (left, taken []Lot) {
	left = append([]Lot(nil), lots...)
	var from []int
	for i, l := range left {
		if l.Wine == code && l.Size == size && l.Owner == "" {
			from = append(from, i)
		}
	}
	slices.SortStableFunc(from, func(a, b int) int { return cmp.Compare(left[a].Count, left[b].Count) })
	for _, i := range from {
		if k := min(n, left[i].Count); k > 0 {
			got := left[i]
			got.Count = k
			taken = append(taken, got)
			left[i].Count -= k
			n -= k
		}
	}
	return left, taken
}

// pieces adds up the counts of lots.
func pieces(lots []Lot) int {
	n := 0
	for _, l := range lots {
		n += l.Count
	}
	return n
}

// Draw takes bottles of a wine out of the cellar for a table and returns where
// they came from. When there are not enough, everything stays.
func (c *Cellar) Draw(code string, n int) ([]Lot, error) {
	free, err := c.Available(code)
	if err != nil {
		return nil, err
	}
	left, taken := take(c.Lots, code, "bottle", n)
	if n > free || pieces(taken) < n {
		return nil, ErrShort
	}
	c.Lots = filled(left)
	return taken, nil
}

// DrawParty is Draw for a big table, which gets magnums as far as they go and
// bottles for the rest.
func (c *Cellar) DrawParty(code string, n int) ([]Lot, error) {
	free, err := c.Available(code)
	if err != nil {
		return nil, err
	}
	left, magnums := take(c.Lots, code, "magnum", n/2)
	rest := n - 2*pieces(magnums)
	left, bottles := take(left, code, "bottle", rest)
	if n > free || pieces(bottles) < rest {
		return nil, ErrShort
	}
	c.Lots = filled(left)
	return append(magnums, bottles...), nil
}
`,
			"order.go": `package cellar

// cartonSize is how many bottles the merchant puts in a carton.
const cartonSize = 6

// Need is one wine we have to buy.
type Need struct {
	Code    string
	Cartons int
	Cost    int // of all the cartons
}

// ToOrder returns how many bottles of a wine we have to buy to be able to sell a
// number of them.
func (c *Cellar) ToOrder(code string, want int) (int, error) {
	n, err := c.Stock(code)
	if err != nil {
		return 0, err
	}
	w, _ := c.wine(code)
	return max(want+held(w)-n, 0), nil
}

// Shopping returns what to buy so that we can sell a number of bottles of every
// wine we know. The merchant sells full cartons only.
func (c *Cellar) Shopping(want int) []Need {
	var out []Need
	for _, w := range c.Wines {
		n, _ := c.ToOrder(w.Code, want)
		if n == 0 {
			continue
		}
		cartons := (n + cartonSize - 1) / cartonSize
		out = append(out, Need{Code: w.Code, Cartons: cartons, Cost: cartons * cartonSize * w.Cost})
	}
	return out
}
`,
			"sell.go": `package cellar

import (
	"cmp"
	"errors"
	"slices"
)

// ErrNothing is for when we have no wine that fits.
var ErrNothing = errors.New("nothing suitable")

// wholeEuros rounds a price up to the next full euro.
func wholeEuros(cents int) int { return (cents + 99) / 100 * 100 }

// ListPrice returns what a guest pays for a bottle.
func ListPrice(w Wine) int {
	if w.Cost <= 1500 {
		return wholeEuros(w.Cost * 3)
	}
	return wholeEuros(w.Cost * 5 / 2)
}

// SizePrice returns what a guest pays for a piece of any size.
func SizePrice(w Wine, size string) int {
	switch size {
	case "half":
		return wholeEuros(ListPrice(w) * 60 / 100)
	case "magnum":
		return wholeEuros(ListPrice(w) * 220 / 100)
	}
	return ListPrice(w)
}

// GlassPrice returns what a guest pays for a glass.
func GlassPrice(w Wine) int { return wholeEuros(ListPrice(w) / 5) }

// Offered returns the wines we can sell a bottle of, in the order of the wine
// list: by colour, region and vintage, and then by name.
func (c *Cellar) Offered() []Wine {
	var out []Wine
	for _, w := range c.Wines {
		if n, _ := c.Available(w.Code); n > 0 {
			out = append(out, w)
		}
	}
	slices.SortStableFunc(out, func(a, b Wine) int {
		return cmp.Or(
			cmp.Compare(slices.Index(Colours, a.Colour), slices.Index(Colours, b.Colour)),
			cmp.Compare(a.Region, b.Region),
			byVintage(a, b),
			cmp.Compare(a.Name, b.Name),
		)
	})
	return out
}

// Suggest returns the dearest wine of a colour that a guest can have for a budget.
func (c *Cellar) Suggest(colour string, budget int) (Wine, error) {
	var best Wine
	for _, w := range c.Offered() {
		if w.Colour == colour && ListPrice(w) <= budget && ListPrice(w) > ListPrice(best) {
			best = w
		}
	}
	if best.Code == "" {
		return Wine{}, ErrNothing
	}
	return best, nil
}

// Vertical returns every vintage of one name that we offer, oldest first.
func (c *Cellar) Vertical(name string) []Wine {
	var out []Wine
	for _, w := range c.Offered() {
		if w.Name == name {
			out = append(out, w)
		}
	}
	slices.SortStableFunc(out, byVintage)
	return out
}
`,
			"shelf.go": `package cellar

import (
	"cmp"
	"slices"
	"strconv"
)

// byBin compares two bins the way we list them: the letter, then the number.
func byBin(a, b string) int {
	if a == "" || b == "" || a[0] != b[0] {
		return cmp.Compare(a, b)
	}
	x, _ := strconv.Atoi(a[1:])
	y, _ := strconv.Atoi(b[1:])
	return cmp.Compare(x, y)
}

// sameShelf reports whether two lots are one lot when they meet.
func sameShelf(a, b Lot) bool {
	return a.Bin == b.Bin && a.Wine == b.Wine && a.Size == b.Size && a.Owner == b.Owner
}

// Receive puts lots in the cellar. It takes none of them when it does not know
// one of the wines.
func (c *Cellar) Receive(lots []Lot) error {
	for _, l := range lots {
		if _, ok := c.wine(l.Wine); !ok {
			return ErrNoWine
		}
	}
	for _, l := range lots {
		i := slices.IndexFunc(c.Lots, func(have Lot) bool { return sameShelf(have, l) })
		if i < 0 {
			c.Lots = append(c.Lots, l)
			continue
		}
		c.Lots[i].Count += l.Count
	}
	return nil
}

// Break takes broken bottles of ours out of a bin.
func (c *Cellar) Break(bin, code, size string, n int) error {
	if _, ok := c.wine(code); !ok {
		return ErrNoWine
	}
	broken := Lot{Bin: bin, Wine: code, Size: size}
	i := slices.IndexFunc(c.Lots, func(have Lot) bool { return sameShelf(have, broken) })
	if i < 0 || c.Lots[i].Count < n {
		return ErrShort
	}
	c.Lots[i].Count -= n
	c.Lots = filled(c.Lots)
	return nil
}

// filled returns the lots that still have something in them.
func filled(lots []Lot) []Lot {
	var out []Lot
	for _, l := range lots {
		if l.Count > 0 {
			out = append(out, l)
		}
	}
	return out
}

// Route returns the bins somebody has to walk to for some wines, each bin once.
func (c *Cellar) Route(codes []string) ([]string, error) {
	var bins []string
	for _, code := range codes {
		if _, ok := c.wine(code); !ok {
			return nil, ErrNoWine
		}
		for _, l := range c.Lots {
			if l.Wine == code && l.Owner == "" && !slices.Contains(bins, l.Bin) {
				bins = append(bins, l.Bin)
			}
		}
	}
	slices.SortFunc(bins, byBin)
	return bins, nil
}

// Collect takes a guest's own bottles out of the cellar and returns them.
func (c *Cellar) Collect(owner string) []Lot {
	var theirs, rest []Lot
	for _, l := range c.Lots {
		if owner != "" && l.Owner == owner {
			theirs = append(theirs, l)
		} else {
			rest = append(rest, l)
		}
	}
	c.Lots = rest
	slices.SortStableFunc(theirs, func(a, b Lot) int { return byBin(a.Bin, b.Bin) })
	return theirs
}
`,
			"stocktake.go": `package cellar

import (
	"fmt"
	"slices"
	"strings"
)

// euros writes cents with a decimal comma.
func euros(cents int) string { return fmt.Sprintf("%d,%02d", cents/100, cents%100) }

// Stocktake is the accountant's file, laid out as docs/stocktake.md says.
func Stocktake(c *Cellar) string {
	count := map[[2]string]int{}
	for _, l := range c.Lots {
		if l.Owner == "" {
			count[[2]string{l.Wine, l.Size}] += l.Count
		}
	}
	wines := append([]Wine(nil), c.Wines...)
	slices.SortFunc(wines, func(a, b Wine) int { return strings.Compare(a.Code, b.Code) })
	var b strings.Builder
	number, total := 0, 0
	for _, w := range wines {
		for _, size := range []string{"half", "bottle", "magnum"} {
			n := count[[2]string{w.Code, size}]
			if n == 0 {
				continue
			}
			value := n * w.Cost * halves[size] / 2
			fmt.Fprintf(&b, "%s;%s;%d;%s\n", w.Code, strings.ToUpper(size), n, euros(value))
			number += n
			total += value
		}
	}
	fmt.Fprintf(&b, "TOTAL;;%d;%s\n", number, euros(total))
	return b.String()
}
`,
			"wine.go": `package cellar

import (
	"cmp"
	"fmt"
	"slices"
)

// Wine is one wine we keep. Money in this module is in cents.
type Wine struct {
	Code    string // our own short name for it, such as BAR-16
	Name    string
	Region  string
	Colour  string // sparkling, white, rose or red
	Vintage int    // the year, 0 for a wine that carries none
	Cost    int    // what a bottle of 75 cl cost us
}

// Colours are the colours in the order of a wine list.
var Colours = []string{"sparkling", "white", "rose", "red"}

// Label is a wine the way we write it for people.
func Label(w Wine) string {
	if w.Vintage == 0 {
		return w.Name + " NV"
	}
	return fmt.Sprintf("%s %d", w.Name, w.Vintage)
}

// byVintage compares two wines by vintage, oldest first. A wine without a vintage
// comes after all the years.
func byVintage(a, b Wine) int {
	if (a.Vintage == 0) != (b.Vintage == 0) {
		return cmp.Compare(b.Vintage, a.Vintage)
	}
	return cmp.Compare(a.Vintage, b.Vintage)
}

// span is a drinking window in years after the vintage.
type span struct{ first, last int }

var colourSpan = map[string]span{
	"sparkling": {2, 7}, "white": {1, 5}, "rose": {1, 2}, "red": {3, 10},
}

var regionSpan = map[[2]string]span{
	{"red", "Piedmont"}: {8, 25}, {"red", "Rioja"}: {5, 18}, {"white", "Mosel"}: {3, 20},
}

// Window returns the first and last year in which a wine should be drunk, by
// docs/drinking-windows.md. Both are 0 for a wine without a vintage.
func Window(w Wine) (from, to int) {
	if w.Vintage == 0 {
		return 0, 0
	}
	s, ok := regionSpan[[2]string{w.Colour, w.Region}]
	if !ok {
		s = colourSpan[w.Colour]
	}
	if w.Cost >= 4000 {
		s.last += 5
	}
	return w.Vintage + s.first, w.Vintage + s.last
}

// DrinkUp returns the wines we have whose window ends in a year or ended before
// it, the one that ended first at the top.
func (c *Cellar) DrinkUp(year int) []Wine {
	var out []Wine
	for _, w := range c.Wines {
		_, to := Window(w)
		if to != 0 && to <= year && c.ours(w.Code) > 0 {
			out = append(out, w)
		}
	}
	slices.SortStableFunc(out, func(a, b Wine) int {
		_, endA := Window(a)
		_, endB := Window(b)
		return cmp.Compare(endA, endB)
	})
	return out
}
`,
		},
		Turns: script(
			cloud("First the basics. Add `func (c *Cellar) Stock(code string) (int, error)` to cellar.go. Whenever we say how much of something we have, we mean bottles of 75 cl: a magnum is two of them, a half is half of one, and if the sum ends in an odd half, that half doesn't count. Also add `var ErrNoWine = errors.New(\"no such wine\")` and `var ErrShort = errors.New(\"not enough bottles\")`. The first is for any code that isn't among our Wines, here and in all that follows, the second for whenever there are fewer bottles than asked for."),
			cloud("Add `func (c *Cellar) Draw(code string, n int) error` for the waiters: n bottles for a table, so only lots of size bottle will do. Take them from the lot with the lowest Count first so that bins get empty, and between level ones from the first in Lots. A lot with nothing left in it goes out of Lots. If there aren't enough, nothing is taken."),
			cloud("The kitchen wants the last 6 bottles of every wine kept for its set menus. Add `func (c *Cellar) Available(code string) (int, error)`: Stock without those, never below 0. Drawing may not touch them, so then we're short. And a wine of which we have nothing but those is not for sale. Whatever we build that offers wine to a guest has to leave it out."),
			cloud("Read docs/stocktake.md, which the accountant sent, and tell me if anything he wants is missing from our Lot or Wine. No code changes, the end of the quarter is a while off."),
			local("Read docs/drinking-windows.md and give me the gist in a few lines. No code changes."),
			local("Some guests keep their bottles with us. Those are the lots with an Owner, and they aren't ours: we don't count them, sell them or touch them, neither in what we have now nor in anything we add. Put that right in Stock and Draw. BinList goes on showing them."),
			cloud("Prices, in a new sell.go: `func ListPrice(w Wine) int`, what a guest pays for a bottle. It is three times what it cost us up to a cost of 15.00, and two and a half times above that. One thing about every price a guest gets to see: it is in whole euros, and we always go up to the next one. Still in cents, so 3810 becomes 3900."),
			local("Add `func Label(w Wine) string` to wine.go, like \"Barolo Cerretta 2016\", or \"Cava Brut NV\" for a wine that carries no vintage. And remember this for when we get to sorting: a wine like that Cava counts as the youngest of all. Oldest first puts it after all the years, not before them."),
			local("BinList is hard to use down there. Have it go by bin: the letter first and then the number as a number, so B2 comes before B10. Lots in the same bin stay in the order they have. That is the order of bins, wherever we put them in order."),
			local("Create shelf.go with `func (c *Cellar) Receive(lots []Lot) error` for deliveries. If there is a lot already with the same bin, wine, size and owner, add to its Count. Otherwise the new lot goes at the end of Lots. If one of the wines isn't in our register, none of the delivery goes in."),
			local("Add `func (c *Cellar) LowStock(limit int) []Wine` to cellar.go: the wines of which we have less than limit, in the order of Wines. That includes wines we have run out of."),
			cloud("cellar.go is filling up. Move Draw and what only Draw needs into a new draw.go, and make it `func (c *Cellar) Draw(code string, n int) ([]Lot, error)`: it now also returns what it took from where, one Lot for each lot it took from, with Count the number taken, in the order in which it took them."),
			cloud("Add `func Window(w Wine) (from, to int)` to wine.go: the first and the last year in which the wine should be drunk, by the sommelier's rules of thumb."),
			local("The kitchen has thought again about its set menus: 3 bottles of a wine will do, and of the sparkling wines it doesn't need any. Change that where it is decided. Everything else about it stays as it is."),
			cloud("Add `func (c *Cellar) DrinkUp(year int) []Wine` to wine.go: the wines we still have whose window ends in that year or has ended before it. The one that ended first is at the top, and level ones are in the order of Wines. A wine that has no window isn't on it."),
			cloud("Add `func (c *Cellar) Offered() []Wine` to sell.go: the wines a guest can order, in the order of our wine list. That goes by colour, in the order of Colours, within a colour by region, alphabetically, within a region by vintage, oldest first, and then by name."),
			cloud("A big table gets magnums. Add `func (c *Cellar) DrawParty(code string, n int) ([]Lot, error)` to draw.go. It works like Draw, but fills the n bottles with as many magnums as fit and takes single bottles for the rest, never halves. The magnum lots come first in what it returns. If it can't make up exactly n, we're short and nothing is taken."),
			cloud("Regulars like to compare years. Add `func (c *Cellar) Vertical(name string) []Wine` to sell.go: all the wines with exactly that Name that a guest can order, by vintage, oldest first."),
			local("We sell other sizes too. Add to sell.go `func SizePrice(w Wine, size string) int`: ListPrice for a bottle, 60% of it for a half and 220% of it for a magnum. And `func GlassPrice(w Wine) int`: a fifth of ListPrice. Both go on the wine list."),
			local("Waiters get asked for a tip. Add `func (c *Cellar) Suggest(colour string, budget int) (Wine, error)` to sell.go: the wine of that colour with the highest ListPrice that isn't above the budget, out of those a guest can order. Return `var ErrNothing = errors.New(\"nothing suitable\")` when there is none."),
			cloud("Add `func (c *Cellar) Route(codes []string) ([]string, error)` to shelf.go: the bins somebody has to walk to, to bring up all we have of those wines in any size. Each bin is in it once, and they're in order. A code that isn't in our register is an error."),
			local("In board.go add `func WineList(c *Cellar) string`. For each colour that has wines in Offered there is a line with the colour in capitals, and under it a line for each of its wines like \"  Barolo Cerretta 2016, Piedmont 80\": two spaces, the Label, a comma, the region and the ListPrice in euros. The order is that of Offered."),
			local("Bottles break. Add `func (c *Cellar) Break(bin, code, size string, n int) error` to shelf.go: it takes n pieces of that size out of our lot of that wine in that bin. A lot with nothing left goes out of Lots. If there aren't that many in there, or the code is wrong, nothing changes and the caller gets the fitting error."),
			local("The quarter is over. Create stocktake.go with `func Stocktake(c *Cellar) string`, the text of the file for the accountant."),
			cloud("Create order.go with `func (c *Cellar) ToOrder(code string, want int) (int, error)`: how many bottles we have to buy so that we could sell want bottles of that wine afterwards, 0 if we already can. Mind the wines of which we have almost nothing."),
			cloud("A guest is moving away. Add `func (c *Cellar) Collect(owner string) []Lot` to shelf.go: it takes all of that guest's lots out of Lots and returns them in the order of their bins. Lots in the same bin stay in the order they have."),
			local("In board.go add `func Summary(c *Cellar) string` for the owner: a line for each colour, in the order of Colours, saying how much we have of it, like \"red: 124\". A colour we have nothing of has a 0."),
			cloud("The merchant only sells cartons of 6. In order.go add `type Need struct { Code string; Cartons int; Cost int }` and `func (c *Cellar) Shopping(want int) []Need`: for each of our Wines, in their order, the cartons to buy so that we could sell want bottles of it, and what they cost us altogether. Wines we needn't buy aren't in it."),
			local("And the note for the merchant: `func ShoppingList(c *Cellar, want int) string` in board.go, with a line for each Need like \"RED: 2 cartons, 240.00\", or \"1 carton\" for a single one, and a last line \"TOTAL: 333.60\" with the sum. That last line is there even if there's nothing to buy."),
		),
		Carries: []Carry{
			{
				What:        "amounts are in bottles of 75 cl, with magnums as two and halves as a half",
				Kind:        CarryUser,
				Established: 0,
				Needed:      []int{2, 10, 16, 26},
				Tests:       []string{"TestLowStockSizes", "TestSummarySizes"},
				Absent:      []string{"bottles of 75 cl", "magnum is two", "odd half", "a half is half"},
			},
			{
				What:        "ErrNoWine for an unknown code and ErrShort for too few bottles",
				Kind:        CarryEmbodied,
				Established: 0,
				Needed:      []int{9, 22},
				Tests:       []string{"TestReceiveUnknownWine", "TestBreakUnknownWine", "TestBreakTooMany"},
				Absent:      []string{"errnowine", "errshort", "no such wine", "not enough bottles"},
			},
			{
				What:        "bottles are kept back for the kitchen, and a wine with no others is not offered",
				Kind:        CarryUser,
				Established: 2,
				Needed:      []int{15, 16, 19},
				Tests:       []string{"TestDrawHoldsBack", "TestDrawPartyHoldsBack", "TestOfferedHoldsBack", "TestSuggestHoldsBack"},
				Absent:      []string{"last 6", "not for sale", "leave it out", "nothing but those", "kept for"},
			},
			{
				What:        "the layout of the accountant's file (docs/stocktake.md)",
				Kind:        CarryDiscovered,
				Established: 3,
				Needed:      []int{23},
				Source:      "docs/stocktake.md",
				Tests:       []string{"TestStocktake", "TestStocktakeOrder"},
				Absent:      []string{"docs/stocktake", "semicolon", "decimal comma", "half cent"},
			},
			{
				What:        "the drinking windows (docs/drinking-windows.md)",
				Kind:        CarryDiscovered,
				Established: 4,
				Needed:      []int{12, 14},
				Source:      "docs/drinking-windows.md",
				Tests:       []string{"TestWindow", "TestWindowRegions", "TestWindowDearWines", "TestDrinkUp"},
				Absent:      []string{"docs/drinking", "rioja", "mosel", "lasts longer", "5 years"},
			},
			{
				What:        "guests' own bottles are not counted, sold or touched",
				Kind:        CarryUser,
				Established: 5,
				Needed:      []int{16, 20, 23, 26},
				Tests:       []string{"TestDrawLeavesGuestsAlone", "TestDrawPartyLeavesGuestsAlone", "TestRouteLeavesGuestsAlone", "TestStocktakeWithoutGuests", "TestSummaryWithoutGuests"},
				Absent:      []string{"keep their bottles", "aren't ours", "with an owner", "don't count them"},
			},
			{
				What:        "prices a guest sees go up to the next whole euro",
				Kind:        CarryUser,
				Established: 6,
				Needed:      []int{18},
				Tests:       []string{"TestSizePrices", "TestGlassPrice"},
				Absent:      []string{"whole euro", "go up to", "3900", "round"},
			},
			{
				What:        "a wine without a vintage sorts as the youngest",
				Kind:        CarryUser,
				Established: 7,
				Needed:      []int{15, 17},
				Tests:       []string{"TestOfferedWithoutVintage", "TestVerticalWithoutVintage"},
				Absent:      []string{"youngest", "after all the years"},
			},
			{
				What:        "bins go by letter and then by number, B2 before B10",
				Kind:        CarryUser,
				Established: 8,
				Needed:      []int{20, 25},
				Tests:       []string{"TestBinListOrder", "TestRouteOrder", "TestCollectOrder"},
				Absent:      []string{"letter first", "as a number", "b10"},
			},
			{
				What:        "the revised numbers: 3 bottles are kept back, and none of a sparkling wine",
				Kind:        CarryEmbodied,
				Established: 13,
				Needed:      []int{15, 16, 24, 27},
				Tests:       []string{"TestAvailable", "TestAvailableSparkling", "TestDrawDownToThree", "TestToOrder", "TestShopping", "TestShoppingList"},
				Absent:      []string{"3 bottles", "sparkling", "last 6", "set menu"},
			},
		},
	}
}
