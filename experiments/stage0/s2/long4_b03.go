package s2

func long4B03() Task {
	return Task{
		ID:     "s2-long4-b03-bar-cutting",
		Set:    "long",
		System: system("the cut-list planner of a steel fabrication shop"),
		Files: map[string]string{
			"go.mod": goMod,
			"cutlist_test.go": `package cutlist

import (
	"errors"
	"testing"
)

const partsList = "# frame 7\nA1; UB203; 2400; 4\n\nC2; SHS100; 900; 2\n"

func TestParseJob(t *testing.T) {
	j, err := ParseJob(partsList)
	if err != nil {
		t.Fatal(err)
	}
	if p := j.Pieces(); len(p) != 2 || p[0] != (Piece{"A1", "UB203", 2400, 4}) {
		t.Fatalf("Pieces = %v", p)
	}
	if s := j.Sections(); len(s) != 2 || s[0] != "SHS100" {
		t.Fatalf("Sections = %v", s)
	}
}

func TestParseJobRejects(t *testing.T) {
	for text, want := range map[string]error{
		"A1; UB203; 2400":                     ErrSyntax,
		"A1; UB203; long; 4":                  ErrSyntax,
		"A1; UB203; 2400; 0":                  ErrPiece,
		"A1; UB203; 2400; 4\nA1; L60; 100; 1": ErrDuplicate,
	} {
		if _, err := ParseJob(text); !errors.Is(err, want) {
			t.Errorf("%q: %v", text, err)
		}
	}
}

func TestRack(t *testing.T) {
	r := NewRack()
	for _, b := range []Bar{{"B2", "L60", 6000, "H1"}, {"B1", "L60", 6000, "H1"}, {"B3", "L60", 900, "H2"}} {
		if err := r.Add(b); err != nil {
			t.Fatal(err)
		}
	}
	if b := r.Bars("L60"); len(b) != 3 || b[0].ID != "B3" || b[1].ID != "B1" {
		t.Fatalf("Bars = %v", b)
	}
	if err := r.Add(Bar{"B1", "L60", 6000, "H1"}); !errors.Is(err, ErrDuplicate) {
		t.Fatalf("B1 again: %v", err)
	}
	if _, err := r.Bar("B9"); !errors.Is(err, ErrNoBar) {
		t.Fatalf("B9: %v", err)
	}
}
`,
			"docs/files.txt": `Input files

Both are plain text with one entry a line and a semicolon between the fields. Spaces around a
field don't matter. Blank lines are skipped, and so are lines that start with #.

Parts list, from the drawing office:

  mark; section; length in mm; quantity
  A1; UB203; 2400; 4

Rack list, from the last stocktaking:

  bar; section; length in mm; heat number
  B12; UB203; 12000; H771
`,
			"docs/saw-file.txt": `Saw file

The saw reads one text file for a whole plan. Every line ends with a newline, and fields are
separated by one space.

  BAR <ID> <section> <length>
  CUT <start> <length> <mark>
  CUT <start> <length> <mark>
  END <rest>
  TOTAL <bars> <pieces>

- BAR starts a bar, with its full length. Bars come in the order of the plan.
- CUT is one piece. There's one for each piece on the bar, in the order they're sawn. The start
  is measured from the front end of the bar as it came off the rack.
- END closes a bar, with the length that's left behind the last piece and its cut.
- TOTAL is the last line of the file: how many bars and how many pieces there were.
`,
			"docs/sections.txt": `Sections we stock, with their weight in grams for each metre

  UB152     16000
  UB203     25100
  UC152     23000
  SHS60      5450
  SHS100    11600
  SHS100Z   12100
  L60        5420
  FL80       6280
  FL80Z      6530

Anything else is ordered for one job only, and the supplier's papers have the weight.
`,
			"docs/workshop.txt": `Workshop rules

The saw
  The saw holds a piece with two clamps. It can't hold one that's shorter than 150 mm. Pieces
  like that are cut by hand from whatever is in the scrap bin. They never go on a plan, and
  nobody looks for a bar for them.
  Bars lie on the table with their front end at the stop, and are pushed on after every cut.

Lifting
  A piece of 6000 mm or more is moved with the crane. So that nobody tries it by hand, its label
  ends with the word CRANE after everything else.

Labels
  Every piece gets a label before it leaves the saw. A piece without one is scrap, because nobody
  can say which steel it's made of.
`,
			"job.go": `package cutlist

import (
	"errors"
	"fmt"
	"slices"
	"sort"
)

// The errors this package returns. Callers match them with errors.Is.
var (
	ErrPiece     = errors.New("bad piece")
	ErrBar       = errors.New("bad bar")
	ErrDuplicate = errors.New("already there")
	ErrNoBar     = errors.New("no such bar")
	ErrSection   = errors.New("unknown section")
	ErrStock     = errors.New("no bar on the rack is long enough")
	ErrSyntax    = errors.New("bad line")
)

// Piece is one line of a job's parts list. Lengths are whole millimetres everywhere.
type Piece struct {
	Mark    string // the name on the drawing, such as A1
	Section string // the profile, such as SHS100
	Length  int
	Qty     int
}

// Job is the parts list of one order.
type Job struct {
	pieces []Piece
}

// Add puts a piece on the list. A mark can be used once.
func (j *Job) Add(p Piece) error {
	if p.Mark == "" || p.Section == "" || p.Length < 1 || p.Qty < 1 {
		return fmt.Errorf("%w: %+v", ErrPiece, p)
	}
	if slices.ContainsFunc(j.pieces, func(q Piece) bool { return q.Mark == p.Mark }) {
		return fmt.Errorf("%w: piece %s", ErrDuplicate, p.Mark)
	}
	j.pieces = append(j.pieces, p)
	return nil
}

// Pieces returns the pieces in the order they were added.
func (j *Job) Pieces() []Piece { return slices.Clone(j.pieces) }

// Sections returns the sections the job needs, in alphabetical order.
func (j *Job) Sections() []string {
	var out []string
	for _, p := range j.pieces {
		if !slices.Contains(out, p.Section) {
			out = append(out, p.Section)
		}
	}
	sort.Strings(out)
	return out
}
`,
			"parse.go": `package cutlist

import (
	"fmt"
	"strconv"
	"strings"
)

// ParseJob reads a parts list, whose format is in docs/files.txt.
func ParseJob(text string) (*Job, error) {
	j := &Job{}
	for n, line := range strings.Split(text, "\n") {
		fields := split(line)
		if fields == nil {
			continue
		}
		p, err := parsePiece(fields)
		if err == nil {
			err = j.Add(p)
		}
		if err != nil {
			return nil, fmt.Errorf("line %d: %w", n+1, err)
		}
	}
	return j, nil
}

func parsePiece(fields []string) (Piece, error) {
	if len(fields) != 4 {
		return Piece{}, fmt.Errorf("%w: %d fields", ErrSyntax, len(fields))
	}
	length, err := number(fields[2])
	if err != nil {
		return Piece{}, err
	}
	qty, err := number(fields[3])
	if err != nil {
		return Piece{}, err
	}
	return Piece{Mark: fields[0], Section: fields[1], Length: length, Qty: qty}, nil
}

// split returns the fields of a line, or nil for a line without content.
func split(line string) []string {
	line = strings.TrimSpace(line)
	if line == "" || strings.HasPrefix(line, "#") {
		return nil
	}
	fields := strings.Split(line, ";")
	for i := range fields {
		fields[i] = strings.TrimSpace(fields[i])
	}
	return fields
}

func number(field string) (int, error) {
	n, err := strconv.Atoi(field)
	if err != nil {
		return 0, fmt.Errorf("%w: %q is not a number", ErrSyntax, field)
	}
	return n, nil
}
`,
			"plan.go": `package cutlist

// Cut is one piece to saw off a bar.
type Cut struct {
	Mark   string
	Length int
}

// BarCut is a bar with the pieces that come out of it, in the order they're sawn.
type BarCut struct {
	Bar  Bar
	Cuts []Cut
}

// CutPlan says which bars a job is cut from.
type CutPlan struct {
	Bars []BarCut
}
`,
			"rack.go": `package cutlist

import (
	"fmt"
	"sort"
)

// Bar is one length of steel on the rack.
type Bar struct {
	ID      string // painted on its end, such as B12
	Section string
	Length  int
	Heat    string // the number of the melt it was rolled from
}

// Rack is the steel we have.
type Rack struct {
	bars map[string]Bar // by ID
}

// NewRack returns an empty rack.
func NewRack() *Rack { return &Rack{bars: map[string]Bar{}} }

// Add puts a bar on the rack. An ID can be there once.
func (r *Rack) Add(b Bar) error {
	if b.ID == "" || b.Section == "" || b.Length < 1 || b.Heat == "" {
		return fmt.Errorf("%w: %+v", ErrBar, b)
	}
	if _, ok := r.bars[b.ID]; ok {
		return fmt.Errorf("%w: bar %s", ErrDuplicate, b.ID)
	}
	r.bars[b.ID] = b
	return nil
}

// Bar returns the bar with the given ID, or ErrNoBar.
func (r *Rack) Bar(id string) (Bar, error) {
	b, ok := r.bars[id]
	if !ok {
		return Bar{}, fmt.Errorf("%w: %s", ErrNoBar, id)
	}
	return b, nil
}

// Bars returns the bars of a section, the shortest first and equal lengths by ID.
func (r *Rack) Bars(section string) []Bar {
	var out []Bar
	for _, b := range r.bars {
		if b.Section == section {
			out = append(out, b)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Length != out[j].Length {
			return out[i].Length < out[j].Length
		}
		return out[i].ID < out[j].ID
	})
	return out
}
`,
		},
		Hidden: map[string]string{hiddenName: `package cutlist_test

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"testing"

	cutlist "fixture"
)

// job reads pieces written as in docs/files.txt, separated by commas instead of newlines.
func job(t *testing.T, pieces string) *cutlist.Job {
	t.Helper()
	j, err := cutlist.ParseJob(strings.ReplaceAll(pieces, ",", "\n"))
	if err != nil {
		t.Fatal(err)
	}
	return j
}

func rack(t *testing.T, bars ...cutlist.Bar) *cutlist.Rack {
	t.Helper()
	r := cutlist.NewRack()
	for _, b := range bars {
		if err := r.Add(b); err != nil {
			t.Fatal(err)
		}
	}
	return r
}

func bar(id, section string, length int) cutlist.Bar {
	return cutlist.Bar{ID: id, Section: section, Length: length, Heat: "H" + id}
}

// show writes a plan as bar:mark,mark bar:mark, and what's missing behind a slash.
func show(p *cutlist.CutPlan) string {
	var out []string
	for _, bc := range p.Bars {
		var marks []string
		for _, c := range bc.Cuts {
			marks = append(marks, c.Mark)
		}
		out = append(out, bc.Bar.ID+":"+strings.Join(marks, ","))
	}
	for _, m := range p.Missing {
		out = append(out, fmt.Sprintf("/%d %s", m.Qty, m.Mark))
	}
	return strings.Join(out, " ")
}

func commit(t *testing.T, r *cutlist.Rack, p *cutlist.CutPlan) {
	t.Helper()
	if err := r.Commit(p); err != nil {
		t.Fatal(err)
	}
}

func TestRest(t *testing.T) {
	for _, c := range []struct {
		bar     int
		lengths []int
		rest    int
		ok      bool
	}{
		{1000, nil, 1000, true},
		{1000, []int{400, 400}, 194, true},
		{1000, []int{1000}, 0, true},
		{1000, []int{998}, 0, true},
		{1000, []int{996}, 1, true},
		{1000, []int{1001}, 0, false},
		{1000, []int{500, 497}, 0, true},
		{1000, []int{500, 498}, 0, false},
	} {
		if rest, ok := cutlist.Rest(c.bar, c.lengths); rest != c.rest || ok != c.ok {
			t.Errorf("Rest(%d, %v) = %d, %v", c.bar, c.lengths, rest, ok)
		}
	}
}

func TestPlan(t *testing.T) {
	j := job(t, "A1;UB203;2000;2,A2;UB203;3000;1,C1;L60;700;1,A3;UB203;900;1")
	r := rack(t, bar("B1", "UB203", 6000), bar("B2", "UB203", 4000), bar("B3", "L60", 6000), bar("B4", "UB203", 12000))
	if got := show(cutlist.Plan(j, r)); got != "B3:C1 B2:A2,A3 B1:A1,A1" {
		t.Fatalf("Plan = %s", got)
	}
}

func TestPlanTies(t *testing.T) {
	j := job(t, "A2;L60;2000;1,A1;L60;2000;1")
	r := rack(t, bar("B2", "L60", 3000), bar("B1", "L60", 3000))
	if got := show(cutlist.Plan(j, r)); got != "B1:A1 B2:A2" {
		t.Fatalf("Plan = %s", got)
	}
}

func TestPlanLeavesTheRackAlone(t *testing.T) {
	j, r := job(t, "A1;L60;2000;1"), rack(t, bar("B1", "L60", 3000))
	first := show(cutlist.Plan(j, r))
	if again := show(cutlist.Plan(j, r)); again != first || len(r.Bars("L60")) != 1 {
		t.Fatalf("first %s, then %s", first, again)
	}
}

func TestPlanMissing(t *testing.T) {
	j := job(t, "A1;L60;4000;3,A2;L60;1500;1,A3;UB203;500;2")
	p := cutlist.Plan(j, rack(t, bar("B1", "L60", 6000), bar("B2", "L60", 1200)))
	if got := show(p); got != "B1:A1,A2 /2 A1 /2 A3" {
		t.Fatalf("Plan = %s", got)
	}
	if m := p.Missing[0]; m != (cutlist.Piece{Mark: "A1", Section: "L60", Length: 4000, Qty: 2}) {
		t.Fatalf("Missing = %+v", m)
	}
}

func TestPlanSkipsHandPieces(t *testing.T) {
	j := job(t, "A1;L60;149;3,A2;L60;150;1,A3;FL80;80;1")
	if got := show(cutlist.Plan(j, rack(t, bar("B1", "L60", 6000)))); got != "B1:A2" {
		t.Fatalf("Plan = %s", got)
	}
}

func TestParseJobReportsEveryLine(t *testing.T) {
	j, err := cutlist.ParseJob("A1;UB203;2400\nA2;UB203;2400;1\n\nA3;UB203;long;1\nA2;L60;200;1\n")
	if j != nil || !errors.Is(err, cutlist.ErrSyntax) || !errors.Is(err, cutlist.ErrDuplicate) {
		t.Fatalf("%v, %v", j, err)
	}
	for _, line := range []string{"line 1", "line 4", "line 5"} {
		if !strings.Contains(err.Error(), line) {
			t.Errorf("nothing about %s in %q", line, err)
		}
	}
}

func TestParseRack(t *testing.T) {
	r, err := cutlist.ParseRack("# yard\nB12; UB203; 12000; H771\n\nB13;L60;6000;H20\n")
	if err != nil {
		t.Fatal(err)
	}
	if b, err := r.Bar("B12"); err != nil || b != (cutlist.Bar{ID: "B12", Section: "UB203", Length: 12000, Heat: "H771"}) {
		t.Fatalf("%v, %v", b, err)
	}
	if len(r.Bars("L60")) != 1 {
		t.Fatal("B13 isn't there")
	}
}

func TestParseRackReportsEveryLine(t *testing.T) {
	r, err := cutlist.ParseRack("B1;L60;6000\nB2;L60;6000;H1\nB3;L60;far;H1\nB2;L60;500;H1")
	if r != nil || !errors.Is(err, cutlist.ErrSyntax) || !errors.Is(err, cutlist.ErrDuplicate) {
		t.Fatalf("%v, %v", r, err)
	}
	for _, line := range []string{"line 1", "line 3", "line 4"} {
		if !strings.Contains(err.Error(), line) {
			t.Errorf("nothing about %s in %q", line, err)
		}
	}
}

func TestLength(t *testing.T) {
	j := job(t, "A1;UB203;2400;2,A2;UB203;100;1,C1;L60;700;1")
	if j.Length("UB203") != 4900 || j.Length("FL80") != 0 {
		t.Fatalf("%d and %d", j.Length("UB203"), j.Length("FL80"))
	}
}

func TestWeight(t *testing.T) {
	for _, c := range []struct {
		section       string
		length, grams int
	}{{"UB203", 2000, 50200}, {"L60", 1001, 5425}, {"SHS100Z", 500, 6050}} {
		if got, err := cutlist.Weight(c.section, c.length); err != nil || got != c.grams {
			t.Errorf("%s, %d mm: %d, %v", c.section, c.length, got, err)
		}
	}
	if _, err := cutlist.Weight("HEB300", 1000); !errors.Is(err, cutlist.ErrSection) {
		t.Errorf("HEB300: %v", err)
	}
}

func TestJobWeight(t *testing.T) {
	if got, err := job(t, "A1;L60;1001;3,A2;UB203;2000;1").Weight(); err != nil || got != 3*5425+50200 {
		t.Fatalf("%d, %v", got, err)
	}
	if _, err := job(t, "A1;L60;1001;3,A2;HEB300;2000;1").Weight(); !errors.Is(err, cutlist.ErrSection) {
		t.Fatalf("HEB300: %v", err)
	}
}

func TestWeightList(t *testing.T) {
	got, err := job(t, "B1;UB203;2000;2,A1;L60;1001;1").WeightList()
	if want := "B1 2 x UB203 100.4 kg\nA1 1 x L60 5.5 kg\n"; err != nil || got != want {
		t.Fatalf("%v, list:\n%s", err, got)
	}
	if _, err := job(t, "A1;HEB300;1001;3").WeightList(); !errors.Is(err, cutlist.ErrSection) {
		t.Fatalf("HEB300: %v", err)
	}
}

func TestInventory(t *testing.T) {
	r := rack(t, bar("B1", "UB203", 6000), bar("B2", "L60", 4000), bar("B3", "UB203", 1500))
	if got := r.Inventory(); got != "L60 1 bars 4000 mm\nUB203 2 bars 7500 mm\n" {
		t.Fatalf("inventory:\n%s", got)
	}
}

func TestOffcut(t *testing.T) {
	first := cutlist.Offcut(bar("B12", "L60", 6000), 2500)
	if first != (cutlist.Bar{ID: "B12/1", Section: "L60", Length: 2500, Heat: "HB12"}) {
		t.Fatalf("%+v", first)
	}
}

func TestOffcutCountsOn(t *testing.T) {
	b := bar("B12", "L60", 6000)
	for n := 1; n <= 11; n++ {
		b = cutlist.Offcut(b, 6000-n)
		if want := fmt.Sprintf("B12/%d", n); b.ID != want || b.Heat != "HB12" {
			t.Fatalf("%+v instead of %s", b, want)
		}
	}
}

func TestUsable(t *testing.T) {
	if got := bar("B12", "L60", 6000).Usable(); got != 5990 {
		t.Errorf("a new bar: %d", got)
	}
	if got := bar("B12/3", "L60", 2500).Usable(); got != 2500 {
		t.Errorf("an offcut: %d", got)
	}
}

func TestPlanTrimsNewBars(t *testing.T) {
	j := job(t, "A1;L60;3000;1")
	if got := show(cutlist.Plan(j, rack(t, bar("B1", "L60", 3009), bar("B2", "L60", 3010)))); got != "B2:A1" {
		t.Errorf("new bars: %s", got)
	}
	if got := show(cutlist.Plan(j, rack(t, bar("B1/1", "L60", 3000), bar("B2", "L60", 3010)))); got != "B1/1:A1" {
		t.Errorf("an offcut: %s", got)
	}
}

func TestPositions(t *testing.T) {
	cuts := []cutlist.Cut{{Mark: "A1", Length: 1000}, {Mark: "A2", Length: 500}, {Mark: "A3", Length: 400}}
	if got := (cutlist.BarCut{Bar: bar("B1", "L60", 6000), Cuts: cuts}).Positions(); !slices.Equal(got, []int{10, 1013, 1516}) {
		t.Errorf("a new bar: %v", got)
	}
	if got := (cutlist.BarCut{Bar: bar("B1/1", "L60", 2000), Cuts: cuts}).Positions(); !slices.Equal(got, []int{0, 1003, 1506}) {
		t.Errorf("an offcut: %v", got)
	}
}

func TestCommit(t *testing.T) {
	r := rack(t, bar("B1", "L60", 6000), bar("B2", "L60", 7000), bar("B3", "L60", 500))
	commit(t, r, cutlist.Plan(job(t, "A1;L60;3000;1"), r))
	if _, err := r.Bar("B1"); !errors.Is(err, cutlist.ErrNoBar) {
		t.Errorf("B1 is still there: %v", err)
	}
	if b, err := r.Bar("B1/1"); err != nil || b != (cutlist.Bar{ID: "B1/1", Section: "L60", Length: 2987, Heat: "HB1"}) {
		t.Errorf("%+v, %v", b, err)
	}
	if got := len(r.Bars("L60")); got != 3 {
		t.Errorf("%d bars", got)
	}
}

func TestCommitAllOrNothing(t *testing.T) {
	r := rack(t, bar("B1", "FL80", 6000), bar("B2", "L60", 6000))
	both, one := cutlist.Plan(job(t, "A1;L60;3000;1,A2;FL80;3000;1"), r), cutlist.Plan(job(t, "A1;L60;3000;1"), r)
	commit(t, r, one)
	if err := r.Commit(both); !errors.Is(err, cutlist.ErrNoBar) {
		t.Fatalf("B2 is gone: %v", err)
	}
	if b := r.Bars("FL80"); len(b) != 1 || b[0].ID != "B1" {
		t.Fatalf("the rack has changed: %v", b)
	}
}

func TestCommitKeepsWhatIsLongEnough(t *testing.T) {
	// A new bar of the piece's length and 13 mm more than the end.
	for _, c := range []struct {
		section string
		end     int
		kept    bool
	}{{"UB203", 1200, true}, {"UB203", 1199, false}, {"UC152", 700, false}, {"SHS100", 600, true}, {"SHS100", 599, false}, {"L60", 520, false}} {
		r := rack(t, bar("B1", c.section, 1013+c.end))
		commit(t, r, cutlist.Plan(job(t, "A1;"+c.section+";1000;1"), r))
		if got := len(r.Bars(c.section)) == 1; got != c.kept {
			t.Errorf("%d mm of %s: kept %v", c.end, c.section, got)
		}
	}
}

func TestCommitGalvanised(t *testing.T) {
	r := rack(t, bar("B1", "SHS100Z", 6000), bar("B2", "SHS100", 6000))
	commit(t, r, cutlist.Plan(job(t, "A1;SHS100Z;1000;1,A2;SHS100;1000;1"), r))
	if len(r.Bars("SHS100Z")) != 0 || len(r.Bars("SHS100")) != 1 {
		t.Fatalf("%v and %v", r.Bars("SHS100Z"), r.Bars("SHS100"))
	}
}

func TestLeftovers(t *testing.T) {
	r := rack(t, bar("B7/2", "FL80", 3000), bar("B1", "FL80Z", 6000), bar("B2", "L60", 1100), bar("B3", "SHS60", 6000))
	p := cutlist.Plan(job(t, "A1;SHS60;4000;1,A2;FL80;1000;1,A3;FL80Z;1000;1,A4;L60;1000;1"), r)
	want := []cutlist.Bar{
		{ID: "B7/3", Section: "FL80", Length: 1997, Heat: "HB7/2"},
		{ID: "B3/1", Section: "SHS60", Length: 1987, Heat: "HB3"},
	}
	if got := p.Leftovers(); !slices.Equal(got, want) {
		t.Fatalf("Leftovers = %+v", got)
	}
}

func TestHandList(t *testing.T) {
	got := job(t, "A1;L60;149;3,A2;L60;150;1,A3;FL80;80;1").HandList()
	if len(got) != 2 || got[0].Mark != "A1" || got[0].Qty != 3 || got[1].Mark != "A3" {
		t.Fatalf("HandList = %+v", got)
	}
}

func TestLabels(t *testing.T) {
	p := cutlist.Plan(job(t, "A1;L60;1000;2,A2;L60;1500;1"), rack(t, bar("B1", "L60", 4000)))
	if got := p.Labels(); !slices.Equal(got, []string{"A2 L60 1500 HB1", "A1 L60 1000 HB1", "A1 L60 1000 HB1"}) {
		t.Fatalf("Labels = %q", got)
	}
}

func TestLabelsForTheCrane(t *testing.T) {
	p := cutlist.Plan(job(t, "A1;L60;6000;1,A2;L60;5999;1"), rack(t, bar("B1", "L60", 12500)))
	if got := p.Labels(); !slices.Equal(got, []string{"A1 L60 6000 HB1 CRANE", "A2 L60 5999 HB1"}) {
		t.Fatalf("Labels = %q", got)
	}
}

func TestSawFile(t *testing.T) {
	r := rack(t, bar("B1", "L60", 6000), bar("B4/1", "UB203", 2501))
	want := "BAR B1 L60 6000\nCUT 10 3000 A1\nCUT 3013 2000 A2\nEND 984\nBAR B4/1 UB203 2501\nCUT 0 2500 A3\nEND 0\nTOTAL 2 3\n"
	if got := cutlist.Plan(job(t, "A1;L60;3000;1,A2;L60;2000;1,A3;UB203;2500;1"), r).SawFile(); got != want {
		t.Fatalf("file:\n%s", got)
	}
}

func TestLeastRest(t *testing.T) {
	j := job(t, "A1;L60;700;2,A2;L60;450;3,A3;FL80;100;9,A4;L60;100;5,A5;L60;1000;1")
	for length, want := range map[int]int{2000: 91, 1406: 0, 1403: 0, 1156: 0, 900: 197, 300: 300} {
		if got := j.LeastRest(bar("B1/1", "L60", length)); got != want {
			t.Errorf("a bar of %d mm: %d", length, got)
		}
	}
}

func TestOrder(t *testing.T) {
	j := job(t, "A1;L60;4000;3,A2;L60;1500;1,A3;UB203;5000;2,A4;FL80;1000;1,A5;SHS60;100;1")
	r := rack(t, bar("B1", "L60", 6000), bar("B2", "FL80", 1200))
	got, err := cutlist.Order(j, r, 12000)
	if err != nil || !maps.Equal(got, map[string]int{"L60": 1, "UB203": 1}) {
		t.Fatalf("Order = %v, %v", got, err)
	}
	if got, err := cutlist.Order(j, r, 6000); err != nil || !maps.Equal(got, map[string]int{"L60": 2, "UB203": 2}) {
		t.Fatalf("Order = %v, %v", got, err)
	}
}

func TestOrderLeavesTheRackAlone(t *testing.T) {
	r := rack(t, bar("B1", "L60", 6000))
	if _, err := cutlist.Order(job(t, "A1;L60;4000;3"), r, 6000); err != nil {
		t.Fatal(err)
	}
	if b := r.Bars("L60"); len(b) != 1 {
		t.Fatalf("the rack has %v", b)
	}
}

func TestOrderTooShort(t *testing.T) {
	r := rack(t, bar("B1", "FL80", 6000))
	if _, err := cutlist.Order(job(t, "A1;L60;4000;1"), r, 3000); !errors.Is(err, cutlist.ErrStock) {
		t.Fatalf("a piece of 4000 mm from bars of 3000: %v", err)
	}
}

func TestOrderTrimsNewBars(t *testing.T) {
	if got, err := cutlist.Order(job(t, "A1;L60;2996;4"), rack(t), 6000); err != nil || got["L60"] != 4 {
		t.Fatalf("Order = %v, %v", got, err)
	}
}

func TestBlock(t *testing.T) {
	r := rack(t, bar("B1", "L60", 3000), bar("B2", "L60", 4000))
	before := cutlist.Plan(job(t, "A1;L60;1000;1"), r)
	r.Block("HB1")
	if err := r.Commit(before); !errors.Is(err, cutlist.ErrBlocked) || len(r.Bars("L60")) != 2 {
		t.Fatalf("%v, and the rack has %v", err, r.Bars("L60"))
	}
	if got := show(cutlist.Plan(job(t, "A1;L60;1000;1,A2;L60;2900;1"), r)); got != "B2:A2,A1" {
		t.Fatalf("Plan = %s", got)
	}
}

func TestOrderPassesOverBlockedSteel(t *testing.T) {
	r := rack(t, bar("B1", "L60", 6000))
	r.Block("HB1")
	if got, err := cutlist.Order(job(t, "A1;L60;4000;1"), r, 6000); err != nil || got["L60"] != 1 {
		t.Fatalf("Order = %v, %v", got, err)
	}
}

func TestRackList(t *testing.T) {
	r := rack(t, bar("B1", "UB203", 6000), bar("B2", "L60", 4000), bar("B3/1", "UB203", 1500))
	want := "B2; L60; 4000; HB2\nB3/1; UB203; 1500; HB3/1\nB1; UB203; 6000; HB1\n"
	if got := r.List(); got != want {
		t.Fatalf("list:\n%s", got)
	}
	if again, err := cutlist.ParseRack(want); err != nil || again.List() != want {
		t.Fatalf("read back: %v", err)
	}
}

func TestSummary(t *testing.T) {
	r := rack(t, bar("B1", "L60", 6000), bar("B2", "L60", 3000), bar("B3", "UB203", 4000))
	p := cutlist.Plan(job(t, "A1;UB203;3000;2,A2;L60;2500;3"), r)
	if got, want := p.Summary(), "L60 2 bars 3 pieces 83%\nUB203 1 bars 1 pieces 75%\nmissing 1 x A1\n"; got != want {
		t.Fatalf("summary:\n%s", got)
	}
}

func TestTrace(t *testing.T) {
	r := rack(t, cutlist.Bar{ID: "B1", Section: "L60", Length: 3000, Heat: "H5"}, cutlist.Bar{ID: "B2", Section: "L60", Length: 3100, Heat: "H4"},
		cutlist.Bar{ID: "B3", Section: "L60", Length: 3200, Heat: "H5"})
	p := cutlist.Plan(job(t, "A1;L60;2500;3,A2;L60;400;1"), r)
	if got := r.Trace("A1"); len(got) != 0 {
		t.Errorf("before the commit: %q", got)
	}
	commit(t, r, p)
	if a1, a2 := r.Trace("A1"), r.Trace("A2"); !slices.Equal(a1, []string{"H5", "H4"}) || !slices.Equal(a2, []string{"H5"}) {
		t.Errorf("A1 %q, A2 %q", a1, a2)
	}
	if err := r.Commit(p); !errors.Is(err, cutlist.ErrNoBar) || len(r.Trace("A1")) != 2 {
		t.Errorf("the same plan again: %v, %q", err, r.Trace("A1"))
	}
}

func TestScrap(t *testing.T) {
	r := rack(t, bar("B1", "L60", 1213), bar("B2", "SHS100", 6000))
	p := cutlist.Plan(job(t, "A1;L60;1000;1,A2;SHS100;1000;1"), r)
	if got, err := p.Scrap(); err != nil || got != 1084 {
		t.Fatalf("Scrap = %d, %v", got, err)
	}
}

func TestScrapCountsWhatIsNotKept(t *testing.T) {
	r := rack(t, bar("B1", "UB152", 2013), bar("B2", "FL80", 1563), bar("B3", "SHS100Z", 3013))
	p := cutlist.Plan(job(t, "A1;UB152;1000;1,A2;FL80;1000;1,A3;SHS100Z;1000;1"), r)
	if got, err := p.Scrap(); err != nil || got != 16000+3454+24200 {
		t.Fatalf("Scrap = %d, %v", got, err)
	}
}
`},
		Solution: map[string]string{
			"job.go": `package cutlist

import (
	"errors"
	"fmt"
	"slices"
	"sort"
)

// The errors this package returns. Callers match them with errors.Is.
var (
	ErrPiece     = errors.New("bad piece")
	ErrBar       = errors.New("bad bar")
	ErrDuplicate = errors.New("already there")
	ErrNoBar     = errors.New("no such bar")
	ErrSection   = errors.New("unknown section")
	ErrStock     = errors.New("no bar on the rack is long enough")
	ErrSyntax    = errors.New("bad line")
	ErrBlocked   = errors.New("steel of a blocked heat")
)

// Piece is one line of a job's parts list. Lengths are whole millimetres everywhere.
type Piece struct {
	Mark    string // the name on the drawing, such as A1
	Section string // the profile, such as SHS100
	Length  int
	Qty     int
}

// Job is the parts list of one order.
type Job struct {
	pieces []Piece
}

// Add puts a piece on the list. A mark can be used once.
func (j *Job) Add(p Piece) error {
	if p.Mark == "" || p.Section == "" || p.Length < 1 || p.Qty < 1 {
		return fmt.Errorf("%w: %+v", ErrPiece, p)
	}
	if slices.ContainsFunc(j.pieces, func(q Piece) bool { return q.Mark == p.Mark }) {
		return fmt.Errorf("%w: piece %s", ErrDuplicate, p.Mark)
	}
	j.pieces = append(j.pieces, p)
	return nil
}

// Pieces returns the pieces in the order they were added.
func (j *Job) Pieces() []Piece { return slices.Clone(j.pieces) }

// Sections returns the sections the job needs, in alphabetical order.
func (j *Job) Sections() []string {
	var out []string
	for _, p := range j.pieces {
		if !slices.Contains(out, p.Section) {
			out = append(out, p.Section)
		}
	}
	sort.Strings(out)
	return out
}

// Length returns how many millimetres of a section the job needs, all pieces laid end to end.
func (j *Job) Length(section string) int {
	sum := 0
	for _, p := range j.pieces {
		if p.Section == section {
			sum += p.Length * p.Qty
		}
	}
	return sum
}

// shortestSawn is the shortest piece the saw can hold, from docs/workshop.txt.
const shortestSawn = 150

// byHand reports whether a piece is too short for the saw.
func byHand(p Piece) bool { return p.Length < shortestSawn }

// HandList returns the pieces that are cut by hand, in the order they were added.
func (j *Job) HandList() []Piece {
	var out []Piece
	for _, p := range j.pieces {
		if byHand(p) {
			out = append(out, p)
		}
	}
	return out
}
`,
			"parse.go": `package cutlist

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// eachLine calls add with the fields of every line that has content. It goes through the whole
// file and returns all the errors together, each with the number of its line.
func eachLine(text string, add func(fields []string) error) error {
	var errs []error
	for n, line := range strings.Split(text, "\n") {
		fields := split(line)
		if fields == nil {
			continue
		}
		if err := add(fields); err != nil {
			errs = append(errs, fmt.Errorf("line %d: %w", n+1, err))
		}
	}
	return errors.Join(errs...)
}

// ParseJob reads a parts list, whose format is in docs/files.txt.
func ParseJob(text string) (*Job, error) {
	j := &Job{}
	err := eachLine(text, func(fields []string) error {
		p, err := parsePiece(fields)
		if err != nil {
			return err
		}
		return j.Add(p)
	})
	if err != nil {
		return nil, err
	}
	return j, nil
}

// ParseRack reads a rack list, whose format is in docs/files.txt.
func ParseRack(text string) (*Rack, error) {
	r := NewRack()
	err := eachLine(text, func(fields []string) error {
		if len(fields) != 4 {
			return fmt.Errorf("%w: %d fields", ErrSyntax, len(fields))
		}
		length, err := number(fields[2])
		if err != nil {
			return err
		}
		return r.Add(Bar{ID: fields[0], Section: fields[1], Length: length, Heat: fields[3]})
	})
	if err != nil {
		return nil, err
	}
	return r, nil
}

func parsePiece(fields []string) (Piece, error) {
	if len(fields) != 4 {
		return Piece{}, fmt.Errorf("%w: %d fields", ErrSyntax, len(fields))
	}
	length, err := number(fields[2])
	if err != nil {
		return Piece{}, err
	}
	qty, err := number(fields[3])
	if err != nil {
		return Piece{}, err
	}
	return Piece{Mark: fields[0], Section: fields[1], Length: length, Qty: qty}, nil
}

// split returns the fields of a line, or nil for a line without content.
func split(line string) []string {
	line = strings.TrimSpace(line)
	if line == "" || strings.HasPrefix(line, "#") {
		return nil
	}
	fields := strings.Split(line, ";")
	for i := range fields {
		fields[i] = strings.TrimSpace(fields[i])
	}
	return fields
}

func number(field string) (int, error) {
	n, err := strconv.Atoi(field)
	if err != nil {
		return 0, fmt.Errorf("%w: %q is not a number", ErrSyntax, field)
	}
	return n, nil
}
`,
			"plan.go": `package cutlist

import (
	"fmt"
	"slices"
	"sort"
)

// Cut is one piece to saw off a bar.
type Cut struct {
	Mark   string
	Length int
}

// BarCut is a bar with the pieces that come out of it, in the order they're sawn.
type BarCut struct {
	Bar  Bar
	Cuts []Cut
}

// CutPlan says which bars a job is cut from.
type CutPlan struct {
	Bars    []BarCut
	Missing []Piece // what no bar is left for, with the number of pieces as Qty
}

// Plan finds a place for the pieces that are sawn, the longest first. It changes neither the job
// nor the rack.
func Plan(job *Job, rack *Rack) *CutPlan {
	p := &CutPlan{}
	for _, section := range job.Sections() {
		var pieces []Piece
		for _, piece := range job.pieces {
			if piece.Section == section && !byHand(piece) {
				pieces = append(pieces, piece)
			}
		}
		sort.Slice(pieces, func(a, b int) bool {
			if pieces[a].Length != pieces[b].Length {
				return pieces[a].Length > pieces[b].Length
			}
			return pieces[a].Mark < pieces[b].Mark
		})
		stock := slices.DeleteFunc(rack.Bars(section), func(b Bar) bool { return rack.blocked[b.Heat] })
		first := len(p.Bars)
		for _, piece := range pieces {
			stock = p.place(piece, first, stock)
		}
	}
	return p
}

// place puts all of a piece on the plan's bars from the first of its section on, or else on new
// ones from stock. It returns the stock that's left.
func (p *CutPlan) place(piece Piece, first int, stock []Bar) []Bar {
	cut := Cut{piece.Mark, piece.Length}
next:
	for n := range piece.Qty {
		for i := first; i < len(p.Bars); i++ {
			more := BarCut{p.Bars[i].Bar, append(p.Bars[i].Cuts[:len(p.Bars[i].Cuts):len(p.Bars[i].Cuts)], cut)}
			if _, ok := more.rest(); ok {
				p.Bars[i] = more
				continue next
			}
		}
		for i, b := range stock {
			if b.Usable() >= piece.Length {
				p.Bars = append(p.Bars, BarCut{b, []Cut{cut}})
				stock = append(stock[:i:i], stock[i+1:]...)
				continue next
			}
		}
		piece.Qty -= n
		p.Missing = append(p.Missing, piece)
		return stock
	}
	return stock
}

// Leftovers returns the offcuts that go back on the rack when the plan is committed.
func (p *CutPlan) Leftovers() []Bar {
	var out []Bar
	for _, bc := range p.Bars {
		if length, _ := bc.rest(); worthKeeping(Offcut(bc.Bar, length)) {
			out = append(out, Offcut(bc.Bar, length))
		}
	}
	return out
}

// Order returns how many new bars of a length have to be bought for each section, so that Plan
// finds a place for the whole job. It tries that on a copy of the rack.
func Order(job *Job, rack *Rack, length int) (map[string]int, error) {
	out := map[string]int{}
	try := rack.forTrying()
	for {
		missing := Plan(job, try).Missing
		if len(missing) == 0 {
			return out, nil
		}
		b := Bar{Section: missing[0].Section, Length: length, Heat: "to order"}
		if b.Usable() < missing[0].Length {
			return nil, fmt.Errorf("%w: %s is %d mm", ErrStock, missing[0].Mark, missing[0].Length)
		}
		out[b.Section]++
		b.ID = fmt.Sprintf("new %s %d", b.Section, out[b.Section])
		try.bars[b.ID] = b
	}
}

// LeastRest returns how little can be left of a bar if it's filled with any of the job's pieces
// of its section that the saw can cut.
func (j *Job) LeastRest(b Bar) int {
	room := b.Usable() + kerf // every piece takes its length and a cut, and the last cut may miss
	reached := make([]bool, room+1)
	reached[0] = true
	for _, p := range j.pieces {
		if p.Section != b.Section || byHand(p) {
			continue
		}
		for range p.Qty {
			for at := room; at >= p.Length+kerf; at-- {
				reached[at] = reached[at] || reached[at-p.Length-kerf]
			}
		}
	}
	for !reached[room] {
		room--
	}
	return max(0, b.Usable()-room)
}
`,
			"rack.go": `package cutlist

import (
	"fmt"
	"maps"
	"slices"
	"sort"
	"strconv"
	"strings"
)

// Bar is one length of steel on the rack.
type Bar struct {
	ID      string // painted on its end, such as B12
	Section string
	Length  int
	Heat    string // the number of the melt it was rolled from
}

// Offcut returns what's left of a bar once pieces have been cut from it. It keeps the heat, and
// its ID counts how often the bar was cut: B12/1 is left of B12, and B12/2 of B12/1.
func Offcut(b Bar, length int) Bar {
	id, times, _ := strings.Cut(b.ID, "/")
	n, _ := strconv.Atoi(times)
	b.ID, b.Length = id+"/"+strconv.Itoa(n+1), length
	return b
}

// worthKeeping reports whether an offcut goes back on the rack. Beams have to be longer than
// the rest, and galvanised steel never does.
func worthKeeping(b Bar) bool {
	if strings.HasSuffix(b.Section, "Z") {
		return false
	}
	if strings.HasPrefix(b.Section, "U") {
		return b.Length >= 1200
	}
	return b.Length >= 600
}

// Rack is the steel we have, and what was cut from it.
type Rack struct {
	bars    map[string]Bar  // by ID
	blocked map[string]bool // heats the lab won't let us use
	done    []BarCut        // every bar that was cut, in order
}

// NewRack returns an empty rack.
func NewRack() *Rack { return &Rack{bars: map[string]Bar{}, blocked: map[string]bool{}} }

// Block keeps all steel of a heat from being cut, whether it's on the rack yet or not.
func (r *Rack) Block(heat string) { r.blocked[heat] = true }

// Add puts a bar on the rack. An ID can be there once.
func (r *Rack) Add(b Bar) error {
	if b.ID == "" || b.Section == "" || b.Length < 1 || b.Heat == "" {
		return fmt.Errorf("%w: %+v", ErrBar, b)
	}
	if _, ok := r.bars[b.ID]; ok {
		return fmt.Errorf("%w: bar %s", ErrDuplicate, b.ID)
	}
	r.bars[b.ID] = b
	return nil
}

// Bar returns the bar with the given ID, or ErrNoBar.
func (r *Rack) Bar(id string) (Bar, error) {
	b, ok := r.bars[id]
	if !ok {
		return Bar{}, fmt.Errorf("%w: %s", ErrNoBar, id)
	}
	return b, nil
}

// Bars returns the bars of a section, the shortest first and equal lengths by ID.
func (r *Rack) Bars(section string) []Bar {
	var out []Bar
	for _, b := range r.bars {
		if b.Section == section {
			out = append(out, b)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Length != out[j].Length {
			return out[i].Length < out[j].Length
		}
		return out[i].ID < out[j].ID
	})
	return out
}

// Commit takes the bars of a plan off the rack and puts the offcuts on it that are worth
// keeping. If a bar isn't there any more as it was planned, nothing happens at all.
func (r *Rack) Commit(p *CutPlan) error {
	for _, bc := range p.Bars {
		if b, err := r.Bar(bc.Bar.ID); err != nil || b != bc.Bar {
			return fmt.Errorf("%w: %s", ErrNoBar, bc.Bar.ID)
		}
		if r.blocked[bc.Bar.Heat] {
			return fmt.Errorf("%w: %s is of %s", ErrBlocked, bc.Bar.ID, bc.Bar.Heat)
		}
	}
	for _, bc := range p.Bars {
		delete(r.bars, bc.Bar.ID)
	}
	for _, b := range p.Leftovers() {
		r.bars[b.ID] = b
	}
	r.done = append(r.done, p.Bars...)
	return nil
}

// Trace returns the heats that the pieces with a mark were cut from, in the order they were
// first used.
func (r *Rack) Trace(mark string) []string {
	var out []string
	for _, bc := range r.done {
		cut := slices.ContainsFunc(bc.Cuts, func(c Cut) bool { return c.Mark == mark })
		if cut && !slices.Contains(out, bc.Bar.Heat) {
			out = append(out, bc.Bar.Heat)
		}
	}
	return out
}

// forTrying returns a rack with the same bars and blocked heats, which can be changed freely.
func (r *Rack) forTrying() *Rack {
	return &Rack{bars: maps.Clone(r.bars), blocked: maps.Clone(r.blocked)}
}

// List writes the rack as a rack list that ParseRack can read.
func (r *Rack) List() string {
	var out strings.Builder
	for _, section := range r.sections() {
		for _, b := range r.Bars(section) {
			fmt.Fprintf(&out, "%s; %s; %d; %s\n", b.ID, b.Section, b.Length, b.Heat)
		}
	}
	return out.String()
}

// sections returns the sections on the rack in alphabetical order.
func (r *Rack) sections() []string {
	var out []string
	for _, b := range r.bars {
		if !slices.Contains(out, b.Section) {
			out = append(out, b.Section)
		}
	}
	slices.Sort(out)
	return out
}
`,
			"saw.go": `package cutlist

import "strings"

const (
	kerf = 3  // what the blade takes with every cut, in mm
	trim = 10 // what comes off the rough front end of a new bar, in mm
)

// Rest returns what's left of a bar once pieces of these lengths have been cut from it, and
// whether they fit at all. The last piece needs its cut too, but if less than a blade is left
// there, the bar just ends.
func Rest(bar int, lengths []int) (int, bool) {
	left := bar
	for i, length := range lengths {
		if i > 0 {
			left -= kerf
		}
		left -= length
	}
	if left < 0 {
		return 0, false
	}
	if len(lengths) > 0 {
		left = max(0, left-kerf)
	}
	return left, true
}

// front returns where the first piece starts: a new bar is trimmed, an offcut isn't.
func (b Bar) front() int {
	if strings.Contains(b.ID, "/") {
		return 0
	}
	return trim
}

// Usable returns the length of a bar that pieces can come from.
func (b Bar) Usable() int { return max(0, b.Length-b.front()) }

// rest returns what's left behind the cuts, and whether they fit on the bar.
func (bc BarCut) rest() (int, bool) {
	lengths := make([]int, len(bc.Cuts))
	for i, c := range bc.Cuts {
		lengths[i] = c.Length
	}
	return Rest(bc.Bar.Usable(), lengths)
}

// Positions returns where each piece starts, measured from the front end of the bar.
func (bc BarCut) Positions() []int {
	out := make([]int, len(bc.Cuts))
	at := bc.Bar.front()
	for i, c := range bc.Cuts {
		out[i] = at
		at += c.Length + kerf
	}
	return out
}
`,
			"sheets.go": `package cutlist

import (
	"fmt"
	"strings"
)

// craneFrom is the length from which a piece is lifted with the crane, from docs/workshop.txt.
const craneFrom = 6000

// Inventory lists what's on the rack, a line for each section in alphabetical order.
func (r *Rack) Inventory() string {
	var out strings.Builder
	for _, s := range r.sections() {
		bars, sum := r.Bars(s), 0
		for _, b := range bars {
			sum += b.Length
		}
		fmt.Fprintf(&out, "%s %d bars %d mm\n", s, len(bars), sum)
	}
	return out.String()
}

// Labels returns the label of each piece on the plan, in the order they're sawn.
func (p *CutPlan) Labels() []string {
	var out []string
	for _, bc := range p.Bars {
		for _, c := range bc.Cuts {
			label := fmt.Sprintf("%s %s %d %s", c.Mark, bc.Bar.Section, c.Length, bc.Bar.Heat)
			if c.Length >= craneFrom {
				label += " CRANE"
			}
			out = append(out, label)
		}
	}
	return out
}

// SawFile returns the file for the saw, as docs/saw-file.txt describes it.
func (p *CutPlan) SawFile() string {
	var out strings.Builder
	pieces := 0
	for _, bc := range p.Bars {
		fmt.Fprintf(&out, "BAR %s %s %d\n", bc.Bar.ID, bc.Bar.Section, bc.Bar.Length)
		for i, at := range bc.Positions() {
			fmt.Fprintf(&out, "CUT %d %d %s\n", at, bc.Cuts[i].Length, bc.Cuts[i].Mark)
			pieces++
		}
		rest, _ := bc.rest()
		fmt.Fprintf(&out, "END %d\n", rest)
	}
	fmt.Fprintf(&out, "TOTAL %d %d\n", len(p.Bars), pieces)
	return out.String()
}

// Summary tells the foreman what the plan comes to: a line for each section with the share of
// the steel that ends up in pieces, and one for each piece that's missing.
func (p *CutPlan) Summary() string {
	var out strings.Builder
	for i := 0; i < len(p.Bars); {
		section, bars, pieces, steel, used := p.Bars[i].Bar.Section, 0, 0, 0, 0
		for ; i < len(p.Bars) && p.Bars[i].Bar.Section == section; i++ {
			bars++
			steel += p.Bars[i].Bar.Length
			for _, c := range p.Bars[i].Cuts {
				pieces++
				used += c.Length
			}
		}
		fmt.Fprintf(&out, "%s %d bars %d pieces %d%%\n", section, bars, pieces, used*100/steel)
	}
	for _, m := range p.Missing {
		fmt.Fprintf(&out, "missing %d x %s\n", m.Qty, m.Mark)
	}
	return out.String()
}
`,
			"weight.go": `package cutlist

import (
	"fmt"
	"strings"
)

// gramsPerMetre is the table in docs/sections.txt.
var gramsPerMetre = map[string]int{
	"UB152": 16000, "UB203": 25100, "UC152": 23000, "SHS60": 5450, "SHS100": 11600,
	"SHS100Z": 12100, "L60": 5420, "FL80": 6280, "FL80Z": 6530,
}

// Weight returns what a length of a section weighs, in whole grams. A part of a gram is dropped.
func Weight(section string, length int) (int, error) {
	per, ok := gramsPerMetre[section]
	if !ok {
		return 0, fmt.Errorf("%w: %s", ErrSection, section)
	}
	return per * length / 1000, nil
}

// Weight returns what all the job's pieces weigh together, in grams.
func (j *Job) Weight() (int, error) {
	sum := 0
	for _, p := range j.pieces {
		grams, err := Weight(p.Section, p.Length)
		if err != nil {
			return 0, err
		}
		sum += grams * p.Qty
	}
	return sum, nil
}

// WeightList returns the list for the lorry driver, a line for each piece. The weights are in
// kilos and rounded up, so that no lorry is overloaded.
func (j *Job) WeightList() (string, error) {
	var out strings.Builder
	for _, p := range j.pieces {
		grams, err := Weight(p.Section, p.Length)
		if err != nil {
			return "", err
		}
		tenths := (grams*p.Qty + 99) / 100
		fmt.Fprintf(&out, "%s %d x %s %d.%d kg\n", p.Mark, p.Qty, p.Section, tenths/10, tenths%10)
	}
	return out.String(), nil
}

// Scrap returns the weight of the ends that are left of the plan's bars and don't go back on the
// rack, in grams.
func (p *CutPlan) Scrap() (int, error) {
	sum := 0
	for _, bc := range p.Bars {
		length, _ := bc.rest()
		if worthKeeping(Offcut(bc.Bar, length)) {
			continue
		}
		grams, err := Weight(bc.Bar.Section, length)
		if err != nil {
			return 0, err
		}
		sum += grams
	}
	return sum, nil
}
`,
		},
		Turns: script(
			cloud("The saw's blade takes 3 mm with every cut. Each piece needs a cut behind it, the last one on a bar too, unless less than 3 mm are left there: then the cut takes just those. Add `func Rest(bar int, lengths []int) (int, bool)` in a new file saw.go: what's left of a bar of that length once these pieces have come out of it, and true if they fit. If they don't, 0 and false. Without pieces the whole bar is left."),
			cloud("Add `func Plan(job *Job, rack *Rack) (*CutPlan, error)` to plan.go. Section by section in alphabetical order, the longest pieces first, equal lengths by mark. Each piece goes on the first bar of the plan with room for it. If there's none, the plan gets the shortest bar on the rack that takes it and isn't on the plan yet, or it's ErrStock. Planning only ever looks: nothing that plans may change the job or the rack, now or later. Taking steel off the rack will be a step of its own."),
			cloud("Read docs/workshop.txt and tell me in a few lines what of it matters for us. No code changes."),
			local("The people who type our files want to hear about all their mistakes at once. So whatever reads a file here goes on after a bad line, and in the end returns one error that joins those of all bad lines, each with its line number, and no result at all. ParseJob stops at the first one today. Change it."),
			local("Something for later: what's left of a bar goes back on the rack from 500 mm on, and anything shorter is scrap. Sections whose name ends in Z are galvanised. Those never go back, however long the end is, because the zinc is gone at the cut and it rusts. Nothing puts anything back yet, so leave that. What I need now is `func (j *Job) Length(section string) int` in job.go: how many millimetres of a section the job needs, all its pieces laid end to end."),
			local("Read docs/sections.txt and add `func Weight(section string, length int) (int, error)` in a new file weight.go: what that length of the section weighs in whole grams. Drop a part of a gram. ErrSection for a section that isn't in the table."),
			cloud("An offcut has to stay traceable. It keeps the section and heat number of its bar, and its ID says how often the bar has been cut: what's left of B12 is B12/1, and what's left of that after the next cutting is B12/2. Add `func Offcut(b Bar, length int) Bar` to rack.go, which returns what's left of b as a bar of its own."),
			cloud("I forgot something about the bars. A new one comes from the mill with a rough front end, and 10 mm of it come off before the first piece. That's all that's lost there. An offcut is clean at the front and loses nothing; its ID tells you it's one. Add `func (b Bar) Usable() int` to saw.go, the length that pieces can come from, and let Plan go by it."),
			local("Add `func (j *Job) Weight() (int, error)` to weight.go: what all pieces of the job weigh together, in grams, with every single piece weighed by the Weight we have. ErrSection if one of the sections isn't in the table."),
			local("Add `func (r *Rack) Inventory() string` in a new file sheets.go: a line for each section on the rack, in alphabetical order, like `SHS100 3 bars 14200 mm`, with the number of bars and their length together. It's always bars, also for one. Every line ends with a newline."),
			cloud("Now the step that changes something. Add `func (r *Rack) Commit(p *CutPlan) error` to rack.go: the plan's bars come off the rack, and what's left of them goes on it, as far as we put it back. If one of the bars isn't on the rack any more exactly as it's in the plan, that's ErrNoBar, and then nothing changes at all."),
			cloud("The stocktakers send us their rack list as a file. Add `func ParseRack(text string) (*Rack, error)` to parse.go. The format is in docs/files.txt."),
			local("Add `func (j *Job) HandList() []Piece` to job.go: the pieces of the job that have to be cut by hand, in the order they were added. The workshop rules say which those are."),
			cloud("The rack is full of short ends that nobody ever uses. From now on a beam, that's a section whose name starts with U, only goes back from 1200 mm on, and everything else from 600 mm on. The rest of what I said about it stands. Bring rack.go in line."),
			cloud("Plan gives up at the first piece it finds no bar for, and that doesn't help the buyer. Give CutPlan a field `Missing []Piece`: the pieces no bar is left for, in the order Plan comes to them, with how many of them are missing as Qty. Plan places all it can and can't fail any more, so make it `func Plan(job *Job, rack *Rack) *CutPlan`. And what's on the hand list has no place on a plan, so it isn't missing either."),
			local("Add `func (p *CutPlan) Labels() []string` to sheets.go: a label for each piece on the plan, in the order they're sawn, like `A1 SHS100 900 H771`, which is its mark, section and length and the heat number of its bar. Think of the workshop rules."),
			local("Some still cut by the tape measure. Add `func (bc BarCut) Positions() []int` to saw.go: for each piece on the bar, in order, how many millimetres from the front end of the bar it starts. They measure on the bar as it comes off the rack, before anything is cut."),
			local("Add `func (p *CutPlan) Leftovers() []Bar` to plan.go: the bars that Commit puts back on the rack, in the order of the plan, exactly as they'll be there. Let Commit use it, so that the two can't differ."),
			cloud("Read docs/saw-file.txt and add `func (p *CutPlan) SawFile() string` to sheets.go. It returns the file for the plan as described there."),
			cloud("The foreman wants to know what a bar could be good for. Add `func (j *Job) LeastRest(b Bar) int` to plan.go: the least that can be left of b, in millimetres, if any choice of the job's pieces of that section is cut from it, or none. A piece can be used up to Qty times, and only those that go on the saw count. Trying every combination takes too long with 200 pieces, so find something better."),
			cloud("Sometimes the lab finds bad steel. Add `func (r *Rack) Block(heat string)` to rack.go. From then on Plan passes over every bar with that heat number, also one that comes onto the rack later. Commit refuses a plan that has such a bar on it with a new error, ErrBlocked, and nothing changes. The bars stay on the rack and in its lists."),
			local("How much steel do we have to buy? Add `func Order(job *Job, rack *Rack, length int) (map[string]int, error)` to plan.go: for each section, how many new bars of that length we need besides those on the rack, so that Plan has nothing missing. Put one more there at a time and plan again, until it works out. A section that needs none isn't in the map. ErrStock if a missing piece wouldn't fit on a new bar of that length either."),
			local("Add `func (j *Job) WeightList() (string, error)` to weight.go, for the lorry driver: a line for each piece in the order they were added, like `A1 4 x UB203 241.0 kg`. The weight is that of all four together, in kilos with one decimal and rounded up, so that no lorry is overloaded. Every line ends with a newline. ErrSection as before."),
			local("Add `func (r *Rack) List() string` to rack.go. It writes the rack as a rack list in the format of docs/files.txt, like `B12; UB203; 9000; H771`, without comments. Sections in alphabetical order, and the bars of a section in the order of Bars. Every line ends with a newline. ParseRack has to be able to read it."),
			cloud("When something breaks, the inspector asks what steel it was. Add `func (r *Rack) Trace(mark string) []string` to rack.go: the heat numbers of all bars that pieces with this mark were cut from, over every plan we've committed, each number once, in the order they were first used. None if no such piece was cut."),
			local("Add `func (p *CutPlan) Scrap() (int, error)` to weight.go: what the ends weigh together that are left of the plan's bars and don't go back on the rack, in grams, each end weighed by itself with Weight. What the blade takes and what comes off at the front doesn't count. ErrSection as before."),
			local("Last one, for the foreman: `func (p *CutPlan) Summary() string` in sheets.go. For each section on the plan, in its order, a line like `SHS100 2 bars 5 pieces 87%`: the percentage is the length of the pieces out of the full length of the bars, rounded down. Then a line for each entry in Missing, like `missing 2 x A1`. It's always bars and pieces, also for one. Every line ends with a newline."),
		),
		Carries: []Carry{
			{
				What:        "every cut takes 3 mm, the one behind the last piece too",
				Kind:        CarryEmbodied,
				Established: 0,
				Needed:      []int{16, 18, 19},
				Tests:       []string{"TestPositions", "TestSawFile", "TestLeastRest"},
				Absent:      []string{"3 mm", "every cut", "kerf", "cut behind"},
			},
			{
				What:        "nothing that plans changes the job or the rack",
				Kind:        CarryUser,
				Established: 1,
				Needed:      []int{14, 21},
				Tests:       []string{"TestOrderLeavesTheRackAlone", "TestOrder"},
				Absent:      []string{"only ever looks", "may change", "step of its own", "copy", "unchanged"},
			},
			{
				What:        "pieces under 150 mm are cut by hand, and from 6000 mm on the label ends with CRANE (docs/workshop.txt)",
				Kind:        CarryDiscovered,
				Established: 2,
				Needed:      []int{12, 14, 15, 19},
				Source:      "docs/workshop.txt",
				Tests:       []string{"TestHandList", "TestPlanSkipsHandPieces", "TestLabelsForTheCrane", "TestLeastRest", "TestOrder"},
				Absent:      []string{"150", "6000", "crane", "clamps"},
			},
			{
				What:        "whatever reads a file reports all bad lines at once, with their numbers, and returns no result",
				Kind:        CarryEmbodied,
				Established: 3,
				Needed:      []int{11},
				Tests:       []string{"TestParseRackReportsEveryLine", "TestParseJobReportsEveryLine"},
				Absent:      []string{"bad line", "line number", "at once", "mistakes", "joins"},
			},
			{
				What:        "galvanised sections, whose names end in Z, never go back on the rack",
				Kind:        CarryUser,
				Established: 4,
				Needed:      []int{10, 13, 17, 25},
				Tests:       []string{"TestCommitGalvanised", "TestLeftovers", "TestScrapCountsWhatIsNotKept"},
				Absent:      []string{"galvani", "zinc", "rusts", "ends in z", "500"},
			},
			{
				What:        "an offcut keeps its heat, and its ID counts the cuttings: B12/1, then B12/2",
				Kind:        CarryEmbodied,
				Established: 6,
				Needed:      []int{10, 17},
				Tests:       []string{"TestOffcutCountsOn", "TestLeftovers"},
				Absent:      []string{"b12/", "traceable", "how often"},
			},
			{
				What:        "10 mm come off the front of a new bar and nothing off an offcut",
				Kind:        CarryEmbodied,
				Established: 7,
				Needed:      []int{16, 18, 21},
				Tests:       []string{"TestPositions", "TestSawFile"},
				Absent:      []string{"10 mm", "rough", "the mill", "trim"},
			},
			{
				What:        "beams go back on the rack from 1200 mm on and the rest from 600, which replaces the one limit for all",
				Kind:        CarryEmbodied,
				Established: 13,
				Needed:      []int{17, 25},
				Tests:       []string{"TestCommitKeepsWhatIsLongEnough", "TestScrapCountsWhatIsNotKept"},
				Absent:      []string{"1200", "600 mm", "500", "beam", "short ends"},
			},
		},
	}
}
