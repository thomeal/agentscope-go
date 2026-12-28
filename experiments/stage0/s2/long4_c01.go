package s2

func long4C01() Task {
	return Task{
		ID:     "s2-long4-c01-regatta-scoring",
		Set:    "long",
		System: system("the scoring program of a sailing regatta"),
		Files: map[string]string{
			"board.go": `package regatta

import (
	"fmt"
	"strings"
)

// EntryBoard is the entry list for the notice board: a line for every fleet and
// under it a line for each of her boats.
func EntryBoard(e Entries) string {
	var b strings.Builder
	for _, fleet := range e.Fleets() {
		fmt.Fprintf(&b, "%s fleet\n", fleet)
		for _, boat := range e.InFleet(fleet) {
			fmt.Fprintf(&b, "  %s %s (%d)\n", boat.Sail, boat.Name, boat.Rating)
		}
	}
	return b.String()
}
`,
			"boat.go": `package regatta

// Boat is one entry in the regatta.
type Boat struct {
	Sail   string // sail number as the office typed it, such as GBR 1421
	Name   string
	Fleet  string
	Rating int // handicap number; 1000 is a scratch boat, a slower boat has more
}

// Entries is the entry list, in the order the office took the entries.
type Entries []Boat

// Fleets returns the fleet names in order of first entry.
func (e Entries) Fleets() []string {
	seen := map[string]bool{}
	var out []string
	for _, b := range e {
		if !seen[b.Fleet] {
			seen[b.Fleet] = true
			out = append(out, b.Fleet)
		}
	}
	return out
}

// InFleet returns the boats entered in one fleet, in entry order.
func (e Entries) InFleet(fleet string) Entries {
	var out Entries
	for _, b := range e {
		if b.Fleet == fleet {
			out = append(out, b)
		}
	}
	return out
}
`,
			"docs/sailing-instructions.md": `# Sailing instructions, section 10: scoring

10.1  The low point system applies. The winner of a race scores 1 point, the
      second boat 2 points, the third 3 points, and so on. The lowest score wins
      the series.

10.2  A boat without a finishing time is scored by the code the race officer
      gives her:

        DNC  did not come to the starting area
        OCS  was over the line at the start and did not come back
        DNF  started but did not finish
        RET  retired
        DSQ  was disqualified

10.3  DNC and DSQ score one point more than the number of boats entered in the
      fleet.

10.4  OCS, DNF and RET score one point more than the number of boats that came
      to the starting area for that race. That is every boat entered in the
      fleet except the ones scored DNC.

10.5  A boat entered in the fleet that does not appear on the finish sheet at
      all did not come to the starting area, and is scored DNC.

10.6  Times are corrected with the boat's rating. The rating does not change
      during the regatta.

# Section 11: prizes

11.1  Each fleet has one prize for every three boats entered in it, and one more
      if there are boats over. No fleet has more than five prizes.

11.2  Prizes go to the boats at the top of the final ranking. A fleet that has
      sailed fewer than three races has no prizes at all.
`,
			"docs/website-feed.md": `# The class website's feed

The website reads one block of plain text for each fleet. The program at the
other end is old and takes everything literally, so the layout has to be exact.
A block for a fleet of two boats after three races:

    fleet|Laser|2
    1|GBR1421|Kittiwake|40|10 10 20
    2|IRL7|Tern|65|20 25* 20
    end|Laser

- The first line has the word fleet, the name of the fleet and the number of
  boats. The last line has the word end and the name of the fleet.
- In between is one line for each boat, in the order of the ranking: her rank,
  her sail number, her name, the points that count for her in the series, and
  her points in each race with single spaces between them.
- The website wants points in tenths, as whole numbers. 2.5 points is 25.
- A sail number is sent in capitals and without spaces.
- A race that does not count for the boat has an asterisk after its points.
- A boat's name may contain a | of its own. It is sent as a / instead.
- Every line ends with a newline, the last one too.
`,
			"go.mod": goMod,
			"parse.go": `package regatta

import (
	"fmt"
	"strconv"
	"strings"
)

// ParseEntries reads an entry list with one boat per line: the sail number, the
// boat's name, her fleet and her rating, with commas between them.
func ParseEntries(text string) (Entries, error) {
	var out Entries
	for _, line := range lines(text) {
		f := fields(line)
		if len(f) != 4 {
			return nil, fmt.Errorf("entry %q: want 4 fields, have %d", line, len(f))
		}
		rating, err := strconv.Atoi(f[3])
		if err != nil || rating <= 0 {
			return nil, fmt.Errorf("entry %q: bad rating", line)
		}
		out = append(out, Boat{Sail: f[0], Name: f[1], Fleet: f[2], Rating: rating})
	}
	return out, nil
}

// ParseSheet reads a finish sheet. Its first line is the race number and the
// fleet. Every other line is a sail number and either an elapsed time or a code.
func ParseSheet(text string) (Race, error) {
	all := lines(text)
	if len(all) == 0 {
		return Race{}, fmt.Errorf("the sheet is blank")
	}
	head := fields(all[0])
	number, err := strconv.Atoi(head[0])
	if err != nil || len(head) != 2 {
		return Race{}, fmt.Errorf("sheet heading %q: want a race number and a fleet", all[0])
	}
	r := Race{Number: number, Fleet: head[1]}
	for _, line := range all[1:] {
		f := fields(line)
		if len(f) != 2 || f[1] == "" {
			return Race{}, fmt.Errorf("finish %q: want a sail number and a time or code", line)
		}
		finish := Finish{Sail: f[0]}
		if f[1][0] >= '0' && f[1][0] <= '9' {
			if finish.Elapsed, err = ParseElapsed(f[1]); err != nil {
				return Race{}, err
			}
		} else {
			finish.Code = f[1]
		}
		r.Finishes = append(r.Finishes, finish)
	}
	return r, nil
}

// ParseElapsed reads a time written as m:ss or h:mm:ss and returns seconds.
func ParseElapsed(s string) (int, error) {
	parts := strings.Split(s, ":")
	if len(parts) < 2 || len(parts) > 3 {
		return 0, fmt.Errorf("time %q: want m:ss or h:mm:ss", s)
	}
	total := 0
	for i, p := range parts {
		n, err := strconv.Atoi(p)
		if err != nil || n < 0 || (i > 0 && (n > 59 || len(p) != 2)) {
			return 0, fmt.Errorf("time %q: want m:ss or h:mm:ss", s)
		}
		total = total*60 + n
	}
	return total, nil
}

// lines returns the lines of text that are neither blank nor remarks starting with #.
func lines(text string) []string {
	var out []string
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if line != "" && !strings.HasPrefix(line, "#") {
			out = append(out, line)
		}
	}
	return out
}

// fields splits a line at its commas and trims every field.
func fields(line string) []string {
	out := strings.Split(line, ",")
	for i := range out {
		out[i] = strings.TrimSpace(out[i])
	}
	return out
}
`,
			"race.go": `package regatta

// Finish is one line of a finish sheet.
type Finish struct {
	Sail    string
	Elapsed int    // seconds from the start; 0 when the boat has a code
	Code    string // why there is no time, such as DNF; empty for a boat with a time
}

// Race is the finish sheet of one fleet for one race.
type Race struct {
	Number   int
	Fleet    string
	Finishes []Finish
}

// Timed returns the finishes that have a time, in sheet order.
func (r Race) Timed() []Finish {
	var out []Finish
	for _, f := range r.Finishes {
		if f.Code == "" {
			out = append(out, f)
		}
	}
	return out
}
`,
			"regatta_test.go": `package regatta

import (
	"reflect"
	"testing"
)

const entryList = "# taken at the desk\n" +
	"GBR 1421, Kittiwake, Laser, 1000\n" +
	"NED 12, Curlew, Finn, 1050\n" +
	"\n" +
	"IRL 7, Tern, Laser, 900\n"

func TestParseEntries(t *testing.T) {
	e, err := ParseEntries(entryList)
	if err != nil {
		t.Fatal(err)
	}
	if len(e) != 3 || e[1].Sail != "NED 12" || e[2].Rating != 900 {
		t.Fatalf("got %+v", e)
	}
	if got := e.Fleets(); !reflect.DeepEqual(got, []string{"Laser", "Finn"}) {
		t.Errorf("Fleets = %v", got)
	}
	if got := e.InFleet("Laser"); len(got) != 2 || got[1].Name != "Tern" {
		t.Errorf("InFleet = %+v", got)
	}
	if _, err := ParseEntries("GBR 1, Gannet, Laser"); err == nil {
		t.Error("a line without a rating was taken")
	}
}

func TestParseSheet(t *testing.T) {
	r, err := ParseSheet("3, Laser\nGBR 1421, 45:10\nIRL 7, DNF\n")
	if err != nil {
		t.Fatal(err)
	}
	if r.Number != 3 || r.Fleet != "Laser" || len(r.Finishes) != 2 {
		t.Fatalf("got %+v", r)
	}
	if r.Finishes[0].Elapsed != 2710 || r.Finishes[1].Code != "DNF" {
		t.Errorf("finishes %+v", r.Finishes)
	}
	if got := r.Timed(); len(got) != 1 || got[0].Sail != "GBR 1421" {
		t.Errorf("Timed = %+v", got)
	}
}

func TestParseElapsed(t *testing.T) {
	for in, want := range map[string]int{"0:09": 9, "45:10": 2710, "1:02:03": 3723} {
		if got, err := ParseElapsed(in); err != nil || got != want {
			t.Errorf("ParseElapsed(%q) = %d, %v", in, got, err)
		}
	}
	if _, err := ParseElapsed("45.10"); err == nil {
		t.Error("45.10 was taken as a time")
	}
}

func TestEntryBoard(t *testing.T) {
	e, err := ParseEntries(entryList)
	if err != nil {
		t.Fatal(err)
	}
	want := "Laser fleet\n  GBR 1421 Kittiwake (1000)\n  IRL 7 Tern (900)\nFinn fleet\n  NED 12 Curlew (1050)\n"
	if got := EntryBoard(e); got != want {
		t.Errorf("EntryBoard = %q", got)
	}
}
`,
		},
		Hidden: map[string]string{hiddenName: `package regatta_test

import (
	"errors"
	"reflect"
	"strings"
	"testing"

	regatta "fixture"
)

func boat(sail, name string, rating int) regatta.Boat {
	return regatta.Boat{Sail: sail, Name: name, Fleet: "Laser", Rating: rating}
}

// lasers is a fleet of four in which only two boats have the same rating.
func lasers() regatta.Entries {
	return regatta.Entries{
		boat("GBR 1421", "Kittiwake", 1000), boat("GBR 88", "Puffin", 1100),
		boat("IRL 7", "Tern", 900), boat("GBR 300", "Gannet", 1000),
	}
}

func trio() regatta.Entries {
	return regatta.Entries{boat("A 1", "Auk", 1000), boat("B 2", "Brant", 1000), boat("C 3", "Coot", 1000)}
}

func timed(sail string, elapsed int) regatta.Finish {
	return regatta.Finish{Sail: sail, Elapsed: elapsed}
}

func coded(sail, code string) regatta.Finish { return regatta.Finish{Sail: sail, Code: code} }

func laserRace(number int, finishes ...regatta.Finish) regatta.Race {
	return regatta.Race{Number: number, Fleet: "Laser", Finishes: finishes}
}

// placings makes the trio's races from strings such as "BAC", the finishing order.
func placings(orders ...string) []regatta.Race {
	sails := map[rune]string{'A': "A 1", 'B': "B 2", 'C': "C 3"}
	var out []regatta.Race
	for i, order := range orders {
		r := laserRace(i + 1)
		for j, c := range order {
			r.Finishes = append(r.Finishes, timed(sails[c], 600+10*j))
		}
		out = append(out, r)
	}
	return out
}

func score(t *testing.T, r regatta.Race, e regatta.Entries) []regatta.Score {
	t.Helper()
	got, err := regatta.ScoreRace(r, e)
	if err != nil {
		t.Fatal(err)
	}
	return got
}

func series(t *testing.T, races []regatta.Race, e regatta.Entries) []regatta.Standing {
	t.Helper()
	got, err := regatta.Series(races, e, "Laser")
	if err != nil {
		t.Fatal(err)
	}
	return got
}

func sails(st []regatta.Standing) string {
	var out []string
	for _, s := range st {
		out = append(out, s.Boat.Sail)
	}
	return strings.Join(out, ",")
}

func standing(t *testing.T, st []regatta.Standing, sail string) regatta.Standing {
	t.Helper()
	for _, s := range st {
		if s.Boat.Sail == sail {
			return s
		}
	}
	t.Fatalf("no standing for %s in %+v", sail, st)
	return regatta.Standing{}
}

func points(scores []regatta.Score) []int {
	var out []int
	for _, s := range scores {
		out = append(out, s.Points)
	}
	return out
}

func TestFind(t *testing.T) {
	b, err := lasers().Find("IRL 7")
	if err != nil || b.Name != "Tern" {
		t.Fatalf("Find = %+v, %v", b, err)
	}
	if _, err := lasers().Find("NED 5"); !errors.Is(err, regatta.ErrNoBoat) {
		t.Fatalf("err = %v", err)
	}
}

func TestFindAnySpelling(t *testing.T) {
	for _, sail := range []string{"gbr1421", "Gbr 14 21", "GBR1421"} {
		if b, err := lasers().Find(sail); err != nil || b.Name != "Kittiwake" {
			t.Errorf("Find(%q) = %+v, %v", sail, b, err)
		}
	}
}

func TestCorrected(t *testing.T) {
	for _, c := range [][3]int{{3000, 1000, 3000}, {3000, 1100, 2727}, {2900, 900, 3222}, {3001, 2000, 1501}} {
		if got := regatta.Corrected(c[0], c[1]); got != c[2] {
			t.Errorf("Corrected(%d, %d) = %d, want %d", c[0], c[1], got, c[2])
		}
	}
}

func TestEntriesTwice(t *testing.T) {
	_, err := regatta.ParseEntries("GBR 1, Auk, Laser, 1000\nGBR 2, Coot, Laser, 1000\nGBR 1, Auk, Laser, 1000\n")
	if !errors.Is(err, regatta.ErrTwice) {
		t.Fatalf("err = %v", err)
	}
}

func TestEntriesTwiceAnySpelling(t *testing.T) {
	_, err := regatta.ParseEntries("GBR 1, Auk, Laser, 1000\ngbr1, Auk, Laser, 1000\n")
	if !errors.Is(err, regatta.ErrTwice) {
		t.Fatalf("err = %v", err)
	}
}

func TestClub(t *testing.T) {
	e, err := regatta.ParseEntries("GBR 1, Auk, Laser, 1000, Mudeford SC\nGBR 2, Coot, Laser, 990\n")
	if err != nil {
		t.Fatal(err)
	}
	if e[0].Club != "Mudeford SC" || e[1].Club != "" {
		t.Errorf("entries %+v", e)
	}
	want := "Laser fleet\n  GBR 1 Auk (1000), Mudeford SC\n  GBR 2 Coot (990)\n"
	if got := regatta.EntryBoard(e); got != want {
		t.Errorf("EntryBoard = %q", got)
	}
}

func TestSheetRemarks(t *testing.T) {
	r, err := regatta.ParseSheet("2, Laser\nGBR 88, 45:10; port tack, protested \nIRL 7, DNF;\nGBR 300, 46:00\n")
	if err != nil {
		t.Fatal(err)
	}
	want := []regatta.Finish{
		{Sail: "GBR 88", Elapsed: 2710, Note: "port tack, protested"},
		{Sail: "IRL 7", Code: "DNF"}, {Sail: "GBR 300", Elapsed: 2760},
	}
	if !reflect.DeepEqual(r.Finishes, want) {
		t.Fatalf("Finishes = %+v", r.Finishes)
	}
}

func TestFormatElapsed(t *testing.T) {
	for in, want := range map[int]string{9: "0:09", 2710: "45:10", 3600: "1:00:00", 3723: "1:02:03"} {
		if got := regatta.FormatElapsed(in); got != want {
			t.Errorf("FormatElapsed(%d) = %q", in, got)
		}
	}
}

func TestCount(t *testing.T) {
	r := laserRace(1, coded("A 1", "DNF"), timed("B 2", 600), coded("C 3", "DNF"))
	if r.Count("DNF") != 2 || r.Count("DSQ") != 0 {
		t.Fatalf("Count = %d, %d", r.Count("DNF"), r.Count("DSQ"))
	}
}

func TestScoreRaceOrder(t *testing.T) {
	got := score(t, laserRace(1, timed("GBR 1421", 3000), timed("GBR 88", 3080), timed("IRL 7", 2800), timed("GBR 300", 2950)), lasers())
	want := []regatta.Score{
		{Sail: "GBR 88", Corrected: 2800, Points: 10}, {Sail: "GBR 300", Corrected: 2950, Points: 20},
		{Sail: "GBR 1421", Corrected: 3000, Points: 30}, {Sail: "IRL 7", Corrected: 3111, Points: 40},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("ScoreRace = %+v", got)
	}
}

func TestScoreRaceTies(t *testing.T) {
	got := score(t, laserRace(1, timed("GBR 1421", 2800), timed("GBR 88", 3080), timed("IRL 7", 2700), timed("GBR 300", 2700)), lasers())
	if want := []int{10, 25, 25, 40}; !reflect.DeepEqual(points(got), want) {
		t.Fatalf("points = %v", points(got))
	}
}

func TestScoreRaceAnySpelling(t *testing.T) {
	got, err := regatta.ScoreRace(laserRace(1, timed("a1", 600), timed("b 2", 610), timed("C3", 620)), trio())
	if err != nil || len(got) != 3 || got[0].Sail != "A 1" || got[2].Sail != "C 3" {
		t.Fatalf("ScoreRace = %+v, %v", got, err)
	}
}

func TestScoreRaceUnknown(t *testing.T) {
	if _, err := regatta.ScoreRace(laserRace(1, timed("NED 5", 600)), trio()); !errors.Is(err, regatta.ErrNoBoat) {
		t.Fatalf("err = %v", err)
	}
}

func TestScoreRaceCodes(t *testing.T) {
	r := laserRace(1, coded("GBR 88", "DNF"), timed("GBR 1421", 3000), coded("IRL 7", "DNC"), coded("GBR 300", "DSQ"))
	want := []regatta.Score{
		{Sail: "GBR 1421", Corrected: 3000, Points: 10}, {Sail: "GBR 88", Code: "DNF", Points: 40},
		{Sail: "IRL 7", Code: "DNC", Points: 50}, {Sail: "GBR 300", Code: "DSQ", Points: 50},
	}
	if got := score(t, r, lasers()); !reflect.DeepEqual(got, want) {
		t.Fatalf("ScoreRace = %+v", got)
	}
}

func TestScoreRaceNotOnTheSheet(t *testing.T) {
	got := score(t, laserRace(1, timed("GBR 300", 3000), timed("GBR 88", 3080)), lasers())
	want := []regatta.Score{{Sail: "GBR 1421", Code: "DNC", Points: 50}, {Sail: "IRL 7", Code: "DNC", Points: 50}}
	if len(got) != 4 || !reflect.DeepEqual(got[2:], want) {
		t.Fatalf("ScoreRace = %+v", got)
	}
}

func TestRaceBoard(t *testing.T) {
	got := regatta.RaceBoard([]regatta.Score{
		{Sail: "GBR 88", Corrected: 2710, Points: 10}, {Sail: "IRL 7", Corrected: 3723, Points: 20},
		{Sail: "GBR 300", Code: "DNF", Points: 110},
	})
	if want := "GBR 88 45:10 1.0\nIRL 7 1:02:03 2.0\nGBR 300 DNF 11.0\n"; got != want {
		t.Fatalf("RaceBoard = %q", got)
	}
}

func TestRaceBoardTied(t *testing.T) {
	got := regatta.RaceBoard([]regatta.Score{{Sail: "A 1", Corrected: 600, Points: 15}, {Sail: "B 2", Corrected: 600, Points: 15}})
	if want := "A 1 10:00 1.5\nB 2 10:00 1.5\n"; got != want {
		t.Fatalf("RaceBoard = %q", got)
	}
}

func TestWithdraw(t *testing.T) {
	got, err := lasers().Withdraw("GBR 88")
	if err != nil || len(got) != 3 || got[0].Sail != "GBR 1421" || got[1].Sail != "IRL 7" {
		t.Fatalf("Withdraw = %+v, %v", got, err)
	}
}

func TestWithdrawAnySpelling(t *testing.T) {
	if got, err := trio().Withdraw("c3"); err != nil || len(got) != 2 {
		t.Fatalf("Withdraw = %+v, %v", got, err)
	}
}

func TestWithdrawLeavesTheList(t *testing.T) {
	e := lasers()
	if _, err := e.Withdraw("GBR 1421"); err != nil || !reflect.DeepEqual(e, lasers()) {
		t.Fatalf("the entry list is now %+v (%v)", e, err)
	}
}

func TestWithdrawUnknown(t *testing.T) {
	if _, err := trio().Withdraw("NED 5"); !errors.Is(err, regatta.ErrNoBoat) {
		t.Fatalf("err = %v", err)
	}
}

func TestAmend(t *testing.T) {
	r := laserRace(1, timed("A 1", 600), timed("B 2", 610))
	if got := r.Amend(coded("A 1", "OCS")).Finishes; !reflect.DeepEqual(got, []regatta.Finish{coded("A 1", "OCS"), timed("B 2", 610)}) {
		t.Errorf("replaced: %+v", got)
	}
	if got := r.Amend(timed("C 3", 620)).Finishes; len(got) != 3 || got[2].Sail != "C 3" {
		t.Errorf("added: %+v", got)
	}
}

func TestAmendAnySpelling(t *testing.T) {
	if got := laserRace(1, timed("A 1", 600)).Amend(timed("a1", 630)).Finishes; len(got) != 1 || got[0].Elapsed != 630 {
		t.Fatalf("Finishes = %+v", got)
	}
}

func TestAmendLeavesTheSheet(t *testing.T) {
	r := laserRace(1, timed("A 1", 600), timed("B 2", 610))
	r.Amend(coded("A 1", "OCS"))
	if !reflect.DeepEqual(r.Finishes, []regatta.Finish{timed("A 1", 600), timed("B 2", 610)}) {
		t.Fatalf("the sheet is now %+v", r.Finishes)
	}
}

func TestSeries(t *testing.T) {
	races := placings("ABC", "CAB", "ACB")
	races = append(races, regatta.Race{Number: 1, Fleet: "Finn"})
	races[0], races[2] = races[2], races[0]
	got := standing(t, series(t, races, trio()), "C 3")
	if !reflect.DeepEqual(got.Scores, []int{30, 10, 20}) || got.Total != 60 {
		t.Fatalf("standing %+v", got)
	}
}

func TestSeriesLeavesTheRaces(t *testing.T) {
	races := placings("ABC", "CAB", "ACB")
	races[0], races[2] = races[2], races[0]
	series(t, races, trio())
	if races[0].Number != 3 || races[1].Number != 2 || races[2].Number != 1 {
		t.Fatalf("races are now %+v", races)
	}
}

func TestSeriesRanking(t *testing.T) {
	st := series(t, placings("CBA", "CAB", "CBA"), trio())
	if sails(st) != "C 3,B 2,A 1" || st[0].Rank != 1 || st[1].Rank != 2 || st[2].Rank != 3 {
		t.Fatalf("ranking %+v", st)
	}
}

func TestSeriesLevelBoats(t *testing.T) {
	if got := sails(series(t, placings("ABC", "BAC"), trio())); got != "B 2,A 1,C 3" {
		t.Fatalf("ranking %s", got)
	}
}

func TestSeriesLevelInTheLatestRace(t *testing.T) {
	races := placings("ABC", "BAC")
	races = append(races, laserRace(3, timed("A 1", 600), timed("B 2", 600), timed("C 3", 700)))
	if got := sails(series(t, races, trio())); got != "B 2,A 1,C 3" {
		t.Fatalf("ranking %s", got)
	}
}

func TestFourRacesAllCount(t *testing.T) {
	got := standing(t, series(t, placings("ABC", "BCA", "ABC", "ACB"), trio()), "A 1")
	if got.Total != 60 || got.Net != 60 || !reflect.DeepEqual(got.Out, []bool{false, false, false, false}) {
		t.Fatalf("standing %+v", got)
	}
}

func TestSixRaces(t *testing.T) {
	st := series(t, placings("ABC", "BCA", "ABC", "ACB", "CAB", "CAB"), trio())
	got := standing(t, st, "A 1")
	if got.Total != 100 || got.Net != 70 || !reflect.DeepEqual(got.Out, []bool{false, true, false, false, false, false}) {
		t.Fatalf("standing %+v", got)
	}
}

func TestEightRaces(t *testing.T) {
	got := standing(t, series(t, placings("ABC", "BCA", "ABC", "ACB", "CBA", "CAB", "ABC", "ABC"), trio()), "A 1")
	if got.Total != 130 || got.Net != 70 || !got.Out[1] || !got.Out[4] {
		t.Fatalf("standing %+v", got)
	}
}

func TestEqualHighScores(t *testing.T) {
	got := standing(t, series(t, placings("ABC", "BCA", "BAC", "CBA", "ABC"), trio()), "A 1")
	if got.Net != 70 || !reflect.DeepEqual(got.Out, []bool{false, true, false, false, false}) {
		t.Fatalf("standing %+v", got)
	}
}

func TestRankingByNet(t *testing.T) {
	st := series(t, placings("ABC", "ABC", "ABC", "BCA", "BCA", "BCA"), trio())
	if sails(st) != "B 2,A 1,C 3" || st[0].Net != 70 || st[1].Net != 90 {
		t.Fatalf("ranking %+v", st)
	}
	st = series(t, placings("BCA", "ABC", "ABC", "ABC", "BAC"), trio())
	if sails(st) != "A 1,B 2,C 3" || st[0].Net != 50 || st[1].Net != 60 {
		t.Fatalf("ranking %+v", st)
	}
}

func judged() []regatta.Score {
	return []regatta.Score{
		{Sail: "A 1", Corrected: 600, Points: 10}, {Sail: "B 2", Corrected: 610, Points: 20}, {Sail: "C 3", Corrected: 620, Points: 30},
	}
}

func TestRedress(t *testing.T) {
	got, err := regatta.Redress(judged(), "C 3", 15)
	if err != nil || !reflect.DeepEqual(points(got), []int{10, 20, 15}) || got[2].Corrected != 620 {
		t.Fatalf("Redress = %+v, %v", got, err)
	}
}

func TestRedressAnySpelling(t *testing.T) {
	if got, err := regatta.Redress(judged(), "b2", 15); err != nil || got[1].Points != 15 {
		t.Fatalf("Redress = %+v, %v", got, err)
	}
}

func TestRedressLeavesTheScores(t *testing.T) {
	scores := judged()
	if _, err := regatta.Redress(scores, "C 3", 15); err != nil || !reflect.DeepEqual(scores, judged()) {
		t.Fatalf("the scores are now %+v (%v)", scores, err)
	}
}

func TestRedressUnknown(t *testing.T) {
	if _, err := regatta.Redress(judged(), "NED 5", 15); !errors.Is(err, regatta.ErrNoBoat) {
		t.Fatalf("err = %v", err)
	}
}

func TestPenalise(t *testing.T) {
	got, err := regatta.Penalise(judged(), "A 1", 2)
	if err != nil || !reflect.DeepEqual(points(got), []int{30, 20, 30}) {
		t.Fatalf("Penalise = %+v, %v", got, err)
	}
}

func TestPenaliseLimit(t *testing.T) {
	if got, err := regatta.Penalise(judged(), "B 2", 5); err != nil || got[1].Points != 40 {
		t.Fatalf("Penalise = %+v, %v", got, err)
	}
}

func TestPenaliseLeavesTheScores(t *testing.T) {
	scores := judged()
	if _, err := regatta.Penalise(scores, "A 1", 1); err != nil || !reflect.DeepEqual(scores, judged()) {
		t.Fatalf("the scores are now %+v (%v)", scores, err)
	}
}

func TestPenaliseUnknown(t *testing.T) {
	if _, err := regatta.Penalise(judged(), "NED 5", 1); !errors.Is(err, regatta.ErrNoBoat) {
		t.Fatalf("err = %v", err)
	}
}

func table() []regatta.Standing {
	return []regatta.Standing{
		{Rank: 1, Boat: boat("gbr 88", "Puffin|Too", 1100), Scores: []int{10, 25}, Out: []bool{false, false}, Total: 35, Net: 35},
		{Rank: 2, Boat: boat("IRL 7", "Tern", 900), Scores: []int{90, 20}, Out: []bool{true, false}, Total: 110, Net: 20},
	}
}

func TestSeriesBoard(t *testing.T) {
	want := "1 gbr 88 1.0 2.5 3.5 3.5\n2 IRL 7 (9.0) 2.0 11.0 2.0\n"
	if got := regatta.SeriesBoard(table()); got != want {
		t.Fatalf("SeriesBoard = %q", got)
	}
}

func TestSeriesBoardHalves(t *testing.T) {
	st := []regatta.Standing{{Rank: 1, Boat: boat("A 1", "Auk", 1000), Scores: []int{15, 25, 15}, Out: []bool{false, true, false}, Total: 55, Net: 35}}
	if got := regatta.SeriesBoard(st); got != "1 A 1 1.5 (2.5) 1.5 5.5 3.5\n" {
		t.Fatalf("SeriesBoard = %q", got)
	}
}

func TestHistory(t *testing.T) {
	races := placings("ABC", "CAB", "ACB")
	races[0], races[2] = races[2], races[0]
	got, err := regatta.History(races, trio(), "B 2")
	if err != nil || !reflect.DeepEqual(points(got), []int{20, 30, 30}) {
		t.Fatalf("History = %+v, %v", got, err)
	}
	if _, err := regatta.History(races, trio(), "NED 5"); !errors.Is(err, regatta.ErrNoBoat) {
		t.Errorf("err = %v", err)
	}
}

func TestFeedFrame(t *testing.T) {
	got := regatta.Feed("Laser", table())
	if !strings.HasPrefix(got, "fleet|Laser|2\n") || !strings.HasSuffix(got, "\nend|Laser\n") || strings.Count(got, "\n") != 4 {
		t.Fatalf("Feed = %q", got)
	}
}

func TestFeedBoats(t *testing.T) {
	got := regatta.Feed("Laser", table())
	for _, want := range []string{"1|GBR88|Puffin/Too|35|10 25\n", "2|IRL7|Tern|20|90* 20\n"} {
		if !strings.Contains(got, want) {
			t.Errorf("Feed = %q, want the line %q", got, want)
		}
	}
}

func TestPublish(t *testing.T) {
	e := append(regatta.Entries{{Sail: "NED 12", Name: "Curlew", Fleet: "Finn", Rating: 1000}}, trio()...)
	e = append(e, regatta.Boat{Sail: "NED 13", Name: "Whimbrel", Fleet: "Topper", Rating: 1000})
	races := append(placings("ABC"), regatta.Race{Number: 1, Fleet: "Topper", Finishes: []regatta.Finish{timed("NED 13", 900)}})
	got, err := regatta.Publish(races, e)
	want := "fleet|Laser|3\n1|A1|Auk|10|10\n2|B2|Brant|20|20\n3|C3|Coot|30|30\nend|Laser\n" +
		"fleet|Topper|1\n1|NED13|Whimbrel|10|10\nend|Topper\n"
	if err != nil || got != want {
		t.Fatalf("Publish = %q, %v", got, err)
	}
}

// ranked is a table of n boats after a number of races, the best with 10 points a race.
func ranked(n, races int) []regatta.Standing {
	var out []regatta.Standing
	for i := range n {
		s := regatta.Standing{Rank: i + 1, Boat: boat("A 1", "Boat "+string(rune('A'+i)), 1000)}
		for range races {
			s.Scores = append(s.Scores, 10*(i+1))
			s.Out = append(s.Out, false)
			s.Total += 10 * (i + 1)
		}
		s.Net = s.Total
		out = append(out, s)
	}
	return out
}

func TestPrizewinners(t *testing.T) {
	for boats, want := range map[int]int{1: 1, 3: 1, 4: 2, 9: 3, 20: 5} {
		if got := regatta.Prizewinners(ranked(boats, 3)); len(got) != want || got[want-1].Rank != want {
			t.Errorf("%d boats: %d prizes, want %d", boats, len(got), want)
		}
	}
	if got := regatta.Prizewinners(ranked(9, 2)); len(got) != 0 {
		t.Errorf("after two races: %+v", got)
	}
}

func TestPrizeBoard(t *testing.T) {
	st := ranked(4, 3)
	st[1].Boat.Club = "Mudeford SC"
	if got := regatta.PrizeBoard(st); got != "1. Boat A: 3.0\n2. Boat B (Mudeford SC): 6.0\n" {
		t.Fatalf("PrizeBoard = %q", got)
	}
}
`},
		Solution: map[string]string{
			"board.go": `package regatta

import (
	"fmt"
	"strings"
)

// EntryBoard is the entry list for the notice board: a line for every fleet and
// under it a line for each of her boats.
func EntryBoard(e Entries) string {
	var b strings.Builder
	for _, fleet := range e.Fleets() {
		fmt.Fprintf(&b, "%s fleet\n", fleet)
		for _, boat := range e.InFleet(fleet) {
			fmt.Fprintf(&b, "  %s %s (%d)", boat.Sail, boat.Name, boat.Rating)
			if boat.Club != "" {
				b.WriteString(", " + boat.Club)
			}
			b.WriteString("\n")
		}
	}
	return b.String()
}

// boardPoints writes tenths of a point the way the notice board shows points.
func boardPoints(tenths int) string {
	return fmt.Sprintf("%d.%d", tenths/10, tenths%10)
}

// RaceBoard is one race's result for the notice board, a line for each boat.
func RaceBoard(scores []Score) string {
	var b strings.Builder
	for _, s := range scores {
		result := s.Code
		if result == "" {
			result = FormatElapsed(s.Corrected)
		}
		fmt.Fprintf(&b, "%s %s %s\n", s.Sail, result, boardPoints(s.Points))
	}
	return b.String()
}

// SeriesBoard is the series table for the notice board, a line for each boat.
// Scores that do not count are in brackets.
func SeriesBoard(st []Standing) string {
	var b strings.Builder
	for _, s := range st {
		fmt.Fprintf(&b, "%d %s", s.Rank, s.Boat.Sail)
		for i, p := range s.Scores {
			if s.Out[i] {
				fmt.Fprintf(&b, " (%s)", boardPoints(p))
			} else {
				b.WriteString(" " + boardPoints(p))
			}
		}
		fmt.Fprintf(&b, " %s %s\n", boardPoints(s.Total), boardPoints(s.Net))
	}
	return b.String()
}

// PrizeBoard lists a fleet's prizewinners for the notice board.
func PrizeBoard(st []Standing) string {
	var b strings.Builder
	for _, s := range Prizewinners(st) {
		fmt.Fprintf(&b, "%d. %s", s.Rank, s.Boat.Name)
		if s.Boat.Club != "" {
			fmt.Fprintf(&b, " (%s)", s.Boat.Club)
		}
		fmt.Fprintf(&b, ": %s\n", boardPoints(s.Net))
	}
	return b.String()
}
`,
			"boat.go": `package regatta

import (
	"errors"
	"strings"
)

var (
	// ErrNoBoat is for a sail number that is not in the list it was looked up in.
	ErrNoBoat = errors.New("sail number not entered")
	// ErrTwice is for an entry list that enters a boat a second time.
	ErrTwice = errors.New("boat entered twice")
)

// Boat is one entry in the regatta.
type Boat struct {
	Sail   string // sail number as the office typed it, such as GBR 1421
	Name   string
	Fleet  string
	Rating int    // handicap number; 1000 is a scratch boat, a slower boat has more
	Club   string // empty when the office did not write one down
}

// Entries is the entry list, in the order the office took the entries.
type Entries []Boat

// Fleets returns the fleet names in order of first entry.
func (e Entries) Fleets() []string {
	seen := map[string]bool{}
	var out []string
	for _, b := range e {
		if !seen[b.Fleet] {
			seen[b.Fleet] = true
			out = append(out, b.Fleet)
		}
	}
	return out
}

// InFleet returns the boats entered in one fleet, in entry order.
func (e Entries) InFleet(fleet string) Entries {
	var out Entries
	for _, b := range e {
		if b.Fleet == fleet {
			out = append(out, b)
		}
	}
	return out
}

// sailKey is the form sail numbers are compared in.
func sailKey(sail string) string {
	return strings.ToUpper(strings.Join(strings.Fields(sail), ""))
}

// sameSail reports whether two sail numbers are the same boat's.
func sameSail(a, b string) bool { return sailKey(a) == sailKey(b) }

// Find returns the boat with a sail number.
func (e Entries) Find(sail string) (Boat, error) {
	for _, b := range e {
		if sameSail(b.Sail, sail) {
			return b, nil
		}
	}
	return Boat{}, ErrNoBoat
}

// Withdraw returns the entry list without one boat.
func (e Entries) Withdraw(sail string) (Entries, error) {
	for i, b := range e {
		if sameSail(b.Sail, sail) {
			out := append(Entries(nil), e[:i]...)
			return append(out, e[i+1:]...), nil
		}
	}
	return nil, ErrNoBoat
}
`,
			"feed.go": `package regatta

import (
	"fmt"
	"strings"
)

// Feed is one fleet's block of text for the class website, laid out as
// docs/website-feed.md says.
func Feed(fleet string, st []Standing) string {
	var b strings.Builder
	fmt.Fprintf(&b, "fleet|%s|%d\n", fleet, len(st))
	for _, s := range st {
		points := make([]string, len(s.Scores))
		for i, p := range s.Scores {
			points[i] = fmt.Sprint(p)
			if s.Out[i] {
				points[i] += "*"
			}
		}
		name := strings.ReplaceAll(s.Boat.Name, "|", "/")
		fmt.Fprintf(&b, "%d|%s|%s|%d|%s\n", s.Rank, sailKey(s.Boat.Sail), name, s.Net, strings.Join(points, " "))
	}
	fmt.Fprintf(&b, "end|%s\n", fleet)
	return b.String()
}

// Publish is everything the class website reads: a block for each fleet that has
// sailed, in the order the fleets were first entered.
func Publish(races []Race, e Entries) (string, error) {
	var b strings.Builder
	for _, fleet := range e.Fleets() {
		if len(sailed(races, fleet)) == 0 {
			continue
		}
		table, err := Series(races, e, fleet)
		if err != nil {
			return "", err
		}
		b.WriteString(Feed(fleet, table))
	}
	return b.String(), nil
}
`,
			"parse.go": `package regatta

import (
	"fmt"
	"strconv"
	"strings"
)

// ParseEntries reads an entry list with one boat per line: the sail number, the
// boat's name, her fleet, her rating and, if she has one, her club, with commas
// between them. A boat may be entered only once.
func ParseEntries(text string) (Entries, error) {
	var out Entries
	for _, line := range lines(text) {
		f := fields(line)
		if len(f) != 4 && len(f) != 5 {
			return nil, fmt.Errorf("entry %q: want 4 or 5 fields, have %d", line, len(f))
		}
		rating, err := strconv.Atoi(f[3])
		if err != nil || rating <= 0 {
			return nil, fmt.Errorf("entry %q: bad rating", line)
		}
		if _, err := out.Find(f[0]); err == nil {
			return nil, fmt.Errorf("entry %q: %w", line, ErrTwice)
		}
		boat := Boat{Sail: f[0], Name: f[1], Fleet: f[2], Rating: rating}
		if len(f) == 5 {
			boat.Club = f[4]
		}
		out = append(out, boat)
	}
	return out, nil
}

// lines returns the lines of text that are neither blank nor remarks starting with #.
func lines(text string) []string {
	var out []string
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if line != "" && !strings.HasPrefix(line, "#") {
			out = append(out, line)
		}
	}
	return out
}

// fields splits a line at its commas and trims every field.
func fields(line string) []string {
	out := strings.Split(line, ",")
	for i := range out {
		out[i] = strings.TrimSpace(out[i])
	}
	return out
}
`,
			"race.go": `package regatta

// Finish is one line of a finish sheet.
type Finish struct {
	Sail    string
	Elapsed int    // seconds from the start; 0 when the boat has a code
	Code    string // why there is no time, such as DNF; empty for a boat with a time
	Note    string // the race officer's remark, often empty
}

// Race is the finish sheet of one fleet for one race.
type Race struct {
	Number   int
	Fleet    string
	Finishes []Finish
}

// Timed returns the finishes that have a time, in sheet order.
func (r Race) Timed() []Finish {
	var out []Finish
	for _, f := range r.Finishes {
		if f.Code == "" {
			out = append(out, f)
		}
	}
	return out
}

// Count returns how many lines of the sheet carry a code.
func (r Race) Count(code string) int {
	n := 0
	for _, f := range r.Finishes {
		if f.Code == code {
			n++
		}
	}
	return n
}

// Amend returns the sheet with one boat's line replaced, or added when she had none.
func (r Race) Amend(f Finish) Race {
	r.Finishes = append([]Finish(nil), r.Finishes...)
	for i := range r.Finishes {
		if sameSail(r.Finishes[i].Sail, f.Sail) {
			r.Finishes[i] = f
			return r
		}
	}
	r.Finishes = append(r.Finishes, f)
	return r
}
`,
			"score.go": `package regatta

import "sort"

// Score is one boat's result in one race.
type Score struct {
	Sail      string // as the entry list has it
	Corrected int    // seconds; 0 for a boat without a time
	Code      string // why there is no time; empty for a boat with one
	Points    int    // tenths of a point, because boats that tie split their points
}

// Corrected returns an elapsed time scaled by a rating, in whole seconds with
// halves rounded up.
func Corrected(elapsed, rating int) int {
	return (2*elapsed*1000 + rating) / (2 * rating)
}

// ScoreRace scores every boat of the race's fleet. The boats with a time come
// first, best corrected time first. After them come the boats without one, those
// on the sheet before those it does not mention.
func ScoreRace(r Race, e Entries) ([]Score, error) {
	fleet := e.InFleet(r.Fleet)
	var timed, coded []Score
	listed := map[string]bool{}
	for _, f := range r.Finishes {
		boat, err := fleet.Find(f.Sail)
		if err != nil {
			return nil, err
		}
		listed[boat.Sail] = true
		if f.Code != "" {
			coded = append(coded, Score{Sail: boat.Sail, Code: f.Code})
			continue
		}
		timed = append(timed, Score{Sail: boat.Sail, Corrected: Corrected(f.Elapsed, boat.Rating)})
	}
	for _, boat := range fleet {
		if !listed[boat.Sail] {
			coded = append(coded, Score{Sail: boat.Sail, Code: "DNC"})
		}
	}
	sharePlaces(timed)
	scoreCodes(coded, len(fleet))
	return append(timed, coded...), nil
}

// sharePlaces puts boats with a time in order and gives them their points. Boats
// with the same corrected time share the average of the places they take up.
func sharePlaces(timed []Score) {
	sort.SliceStable(timed, func(i, j int) bool { return timed[i].Corrected < timed[j].Corrected })
	for i := 0; i < len(timed); {
		j := i
		for j < len(timed) && timed[j].Corrected == timed[i].Corrected {
			j++
		}
		for k := i; k < j; k++ {
			timed[k].Points = 5 * (i + 1 + j) // the average of places i+1 to j, in tenths
		}
		i = j
	}
}

// scoreCodes gives the boats without a time their points, for a fleet in which
// this many boats are entered.
func scoreCodes(coded []Score, entered int) {
	came := entered
	for _, s := range coded {
		if s.Code == "DNC" {
			came--
		}
	}
	for i, s := range coded {
		if s.Code == "DNC" || s.Code == "DSQ" {
			coded[i].Points = 10 * (entered + 1)
		} else {
			coded[i].Points = 10 * (came + 1)
		}
	}
}

// Redress returns the scores with one boat's points set to what the protest
// committee awarded her, in tenths.
func Redress(scores []Score, sail string, points int) ([]Score, error) {
	return change(scores, sail, func(int) int { return points })
}

// Penalise returns the scores with one boat's points raised by a number of
// places, up to what a disqualification scores.
func Penalise(scores []Score, sail string, places int) ([]Score, error) {
	limit := 10 * (len(scores) + 1) // the scores cover every boat entered
	return change(scores, sail, func(points int) int { return min(points+10*places, limit) })
}

// change returns a copy of the scores in which f has replaced one boat's points.
func change(scores []Score, sail string, f func(points int) int) ([]Score, error) {
	out := append([]Score(nil), scores...)
	for i := range out {
		if sameSail(out[i].Sail, sail) {
			out[i].Points = f(out[i].Points)
			return out, nil
		}
	}
	return nil, ErrNoBoat
}
`,
			"series.go": `package regatta

import "sort"

// Standing is one boat's line in the series table. All points are in tenths.
type Standing struct {
	Rank   int
	Boat   Boat
	Scores []int  // her points in each race, by race number
	Out    []bool // for each race, whether its score does not count for her
	Total  int    // the points of every race
	Net    int    // the points that count
}

// Series works out the series table of one fleet from the races of the whole
// regatta, best boat first.
func Series(races []Race, e Entries, fleet string) ([]Standing, error) {
	var table []Standing
	at := map[string]int{}
	for i, boat := range e.InFleet(fleet) {
		table = append(table, Standing{Boat: boat})
		at[boat.Sail] = i
	}
	for _, r := range sailed(races, fleet) {
		scores, err := ScoreRace(r, e)
		if err != nil {
			return nil, err
		}
		for _, s := range scores {
			st := &table[at[s.Sail]]
			st.Scores = append(st.Scores, s.Points)
			st.Total += s.Points
		}
	}
	for i := range table {
		table[i].Out, table[i].Net = settle(table[i].Scores)
	}
	rank(table)
	return table, nil
}

// sailed returns one fleet's races by race number.
func sailed(races []Race, fleet string) []Race {
	var out []Race
	for _, r := range races {
		if r.Fleet == fleet {
			out = append(out, r)
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Number < out[j].Number })
	return out
}

// spare is how many of her scores a boat drops once this many races are sailed.
func spare(races int) int {
	switch {
	case races >= 8:
		return 2
	case races >= 5:
		return 1
	}
	return 0
}

// settle marks the scores a boat drops, her worst ones and among equals the
// earliest, and adds up the others.
func settle(scores []int) (out []bool, net int) {
	out = make([]bool, len(scores))
	for n := spare(len(scores)); n > 0; n-- {
		worst := -1
		for i, p := range scores {
			if !out[i] && (worst < 0 || p > scores[worst]) {
				worst = i
			}
		}
		out[worst] = true
	}
	for i, p := range scores {
		if !out[i] {
			net += p
		}
	}
	return out, net
}

// rank orders the table by the points that count and numbers it.
func rank(table []Standing) {
	sort.SliceStable(table, func(i, j int) bool {
		if table[i].Net != table[j].Net {
			return table[i].Net < table[j].Net
		}
		return better(table[i].Scores, table[j].Scores)
	})
	for i := range table {
		table[i].Rank = i + 1
	}
}

// better separates two boats level on points: the latest race in which they
// scored differently decides.
func better(a, b []int) bool {
	for i := len(a) - 1; i >= 0; i-- {
		if a[i] != b[i] {
			return a[i] < b[i]
		}
	}
	return false
}

// History returns one boat's score in each race of her fleet, by race number.
func History(races []Race, e Entries, sail string) ([]Score, error) {
	boat, err := e.Find(sail)
	if err != nil {
		return nil, err
	}
	var out []Score
	for _, r := range sailed(races, boat.Fleet) {
		scores, err := ScoreRace(r, e)
		if err != nil {
			return nil, err
		}
		for _, s := range scores {
			if s.Sail == boat.Sail {
				out = append(out, s)
			}
		}
	}
	return out, nil
}

// Prizewinners returns the boats at the top of a fleet's table that win a prize:
// one for every three boats or part of three, five at most, none before the third
// race.
func Prizewinners(st []Standing) []Standing {
	if len(st) == 0 || len(st[0].Scores) < 3 {
		return nil
	}
	n := min((len(st)+2)/3, 5)
	return append([]Standing(nil), st[:n]...)
}
`,
			"sheet.go": `package regatta

import (
	"fmt"
	"strconv"
	"strings"
)

// ParseSheet reads a finish sheet. Its first line is the race number and the
// fleet. Every other line is a sail number and either an elapsed time or a code,
// and may end with a semicolon and a remark.
func ParseSheet(text string) (Race, error) {
	all := lines(text)
	if len(all) == 0 {
		return Race{}, fmt.Errorf("the sheet is blank")
	}
	head := fields(all[0])
	number, err := strconv.Atoi(head[0])
	if err != nil || len(head) != 2 {
		return Race{}, fmt.Errorf("sheet heading %q: want a race number and a fleet", all[0])
	}
	r := Race{Number: number, Fleet: head[1]}
	for _, line := range all[1:] {
		f, err := parseFinish(line)
		if err != nil {
			return Race{}, err
		}
		r.Finishes = append(r.Finishes, f)
	}
	return r, nil
}

// parseFinish reads one boat's line of a finish sheet.
func parseFinish(line string) (Finish, error) {
	result, note, _ := strings.Cut(line, ";")
	f := fields(result)
	if len(f) != 2 || f[1] == "" {
		return Finish{}, fmt.Errorf("finish %q: want a sail number and a time or code", line)
	}
	finish := Finish{Sail: f[0], Note: strings.TrimSpace(note)}
	if f[1][0] < '0' || f[1][0] > '9' {
		finish.Code = f[1]
		return finish, nil
	}
	var err error
	finish.Elapsed, err = ParseElapsed(f[1])
	return finish, err
}

// ParseElapsed reads a time written as m:ss or h:mm:ss and returns seconds.
func ParseElapsed(s string) (int, error) {
	parts := strings.Split(s, ":")
	if len(parts) < 2 || len(parts) > 3 {
		return 0, fmt.Errorf("time %q: want m:ss or h:mm:ss", s)
	}
	total := 0
	for i, p := range parts {
		n, err := strconv.Atoi(p)
		if err != nil || n < 0 || (i > 0 && (n > 59 || len(p) != 2)) {
			return 0, fmt.Errorf("time %q: want m:ss or h:mm:ss", s)
		}
		total = total*60 + n
	}
	return total, nil
}

// FormatElapsed writes seconds the way ParseElapsed reads them.
func FormatElapsed(seconds int) string {
	if seconds < 3600 {
		return fmt.Sprintf("%d:%02d", seconds/60, seconds%60)
	}
	return fmt.Sprintf("%d:%02d:%02d", seconds/3600, seconds/60%60, seconds%60)
}
`,
		},
		Turns: script(
			cloud("Let's start with lookups. In boat.go add `var ErrNoBoat = errors.New(\"sail number not entered\")` and `func (e Entries) Find(sail string) (Boat, error)`. From here on that is the error every function gives back when it is handed a sail number it can't find, whatever list it was looking in."),
			cloud("Create score.go with `type Score struct { Sail string; Corrected int; Code string; Points int }`. Points are in tenths of a point, so a win is 10, because boats that tie split their points. Also add `func Corrected(elapsed, rating int) int`: elapsed times 1000 divided by the rating, in whole seconds, with halves rounded up."),
			local("Read docs/sailing-instructions.md and tell me in a few lines how boats that have no finishing time are scored. No code changes."),
			local("The office types sail numbers any old way: \"GBR 1421\", \"gbr1421\" and \"Gbr 14 21\" are all the same boat. Wherever we compare sail numbers, case and spaces make no difference. Make Find work like that."),
			local("ParseEntries should refuse a list that enters a boat a second time. Add `var ErrTwice = errors.New(\"boat entered twice\")` in boat.go and return it for that, wrapped or not as you like."),
			cloud("Add `func ScoreRace(r Race, e Entries) ([]Score, error)` to score.go, for now only for boats with a time: best corrected time first, 10 for first, 20 for second and so on, and boats with the same corrected time share the average of the places they take up. Score.Sail is the sail number as the entry list has it. One standing rule: the race office keeps what it gave us as evidence, so our functions never alter a slice they are passed, neither its order nor what's in it. They hand back new ones."),
			cloud("Read docs/website-feed.md so we know what's coming, and tell me if our Score type gets in the way of any of it. No code changes. Something else for later: nothing on the notice board shows points yet, but when it does, points there always have one decimal, 3.0 and never 3. The website's file goes by its own document."),
			local("Add `func FormatElapsed(seconds int) string` to parse.go: 45:10, or 1:02:03 from an hour up, so that ParseElapsed can read it back. And a decision by the committee for the series table we'll build later: once 4 races are sailed each boat drops her worst score, and if she has that score more than once, the earliest of them is the one that goes. Nothing to code for that yet."),
			local("Boats have a club now. Add `Club string` to Boat, read it from an optional fifth field in ParseEntries, and have EntryBoard end the line with a comma, a space and the club when there is one. Another committee decision for the series table, nothing to code yet: boats level on points are separated by their latest race, where the better score goes first. If that is level too, the race before it decides, and so on back."),
			cloud("parse.go does two jobs. Move the finish sheet side, ParseSheet, ParseElapsed and FormatElapsed, into a new sheet.go. While you're there: a line of the sheet can now end with a semicolon and a remark, as in \"GBR 88, 45:10; port tack, protested\". Keep the remark, trimmed, in a new `Note string` on Finish."),
			cloud("ScoreRace still ignores every boat without a time. Have it return them too, after the timed ones, with the points they are due: first those on the sheet, in sheet order, then the boats of the fleet the sheet doesn't mention, in entry order. Fill in Code for every one of them."),
			local("In board.go add `func RaceBoard(scores []Score) string` for the notice board: one line per boat in the order given, with the sail number, the corrected time as FormatElapsed writes it (the code instead for a boat that has one), and the points, with single spaces between."),
			local("A boat can pull out of the regatta. Add `func (e Entries) Withdraw(sail string) (Entries, error)` to boat.go: the list without that boat, the others in the same order."),
			local("The committee met again about the series table and changed its numbers: with fewer than 5 races sailed every score counts, from 5 races one score is left out, and from 8 races two are. The rest of what they decided stands, and there's still nothing to code for it. What I do need today is `func (r Race) Count(code string) int` in race.go: how many lines of the sheet have that code."),
			cloud("Create series.go with `type Standing struct { Boat Boat; Scores []int; Total int }` and `func Series(races []Race, e Entries, fleet string) ([]Standing, error)`. It gets the whole regatta's races in any order, uses the ones of that fleet, and returns a Standing for each boat in the fleet, in entry order. Scores holds her points in each race, by race number, and Total adds them up."),
			cloud("The protest committee can award a boat points. Add `func Redress(scores []Score, sail string, points int) ([]Score, error)` to score.go: the same scores in the same order, with that boat's Points set to the new figure, which is in tenths like the rest."),
			cloud("Series should come back as a ranking. Add `Rank int` to Standing: lowest Total first, ranked 1, 2, 3 and so on, with no rank used twice. Boats that nothing separates stay in entry order."),
			local("Add `func Penalise(scores []Score, sail string, places int) ([]Score, error)` to score.go: the same scores in the same order, with that boat's points raised by that many places, a place being worth 10 in Points. A penalty never leaves her with more points than being disqualified from the race would have. The scores passed in are always those of the whole fleet."),
			local("The race officer corrects sheets after the race. Add `func (r Race) Amend(f Finish) Race` to race.go: the sheet with that boat's line replaced by f in the same position, or with f added at the end if she wasn't on it."),
			local("In board.go add `func SeriesBoard(st []Standing) string` for the notice board: one line per boat in the order given, with her rank, sail number, points in each race and Total, with single spaces between."),
			cloud("Skippers ask how they did. Add `func History(races []Race, e Entries, sail string) ([]Score, error)` to series.go: that boat's Score from each race of her fleet, by race number. The races can come in any order here too."),
			cloud("Time to build in what the committee decided about which scores count. Standing gets `Net int`, the points that count, and `Out []bool`, one per race, true where the score doesn't count for her. The ranking now goes by Net instead of Total. Total stays what it is."),
			local("SeriesBoard should show that as well: put the points of a race that is Out in round brackets, and add Net at the end of the line, after Total."),
			local("Create feed.go with `func Feed(fleet string, st []Standing) string`: the block of text the class website reads for one fleet, from its table in the order given."),
			cloud("Add `func Publish(races []Race, e Entries) (string, error)` to feed.go: the website's blocks for all fleets that have sailed at least one race, one straight after the other, in the order the fleets were first entered."),
			cloud("Prize-giving is coming up. Add `func Prizewinners(st []Standing) []Standing` to series.go. It takes a fleet's ranking and returns the boats that win a prize, in the same order. The sailing instructions say how many prizes there are."),
			local("And the board for it: `func PrizeBoard(st []Standing) string` in board.go takes a fleet's ranking and writes a line for each prizewinner, like \"2. Tern (Mudeford SC): \" followed by her Net points. Leave out the brackets and the space before them for a boat without a club."),
		),
		Carries: []Carry{
			{
				What:        "ErrNoBoat for a sail number that is not in the list at hand",
				Kind:        CarryEmbodied,
				Established: 0,
				Needed:      []int{12, 15, 17},
				Tests:       []string{"TestWithdrawUnknown", "TestRedressUnknown", "TestPenaliseUnknown"},
				Absent:      []string{"errnoboat", "not entered", "can't find", "unknown"},
			},
			{
				What:        "how boats without a time score (docs/sailing-instructions.md)",
				Kind:        CarryDiscovered,
				Established: 2,
				Needed:      []int{10, 17},
				Source:      "docs/sailing-instructions.md",
				Tests:       []string{"TestScoreRaceCodes", "TestScoreRaceNotOnTheSheet", "TestPenaliseLimit"},
				Absent:      []string{"dnc", "starting area", "one point more", "docs/sailing", "one more than"},
			},
			{
				What:        "case and spaces make no difference in sail numbers",
				Kind:        CarryUser,
				Established: 3,
				Needed:      []int{4, 5, 12, 15, 18, 20},
				Tests:       []string{"TestFindAnySpelling", "TestEntriesTwiceAnySpelling", "TestScoreRaceAnySpelling", "TestWithdrawAnySpelling", "TestRedressAnySpelling", "TestAmendAnySpelling"},
				Absent:      []string{"any old way", "same boat", "make no difference", "upper case", "spelling"},
			},
			{
				What:        "a function never alters a slice it is passed",
				Kind:        CarryUser,
				Established: 5,
				Needed:      []int{12, 14, 15, 17, 18, 20},
				Tests:       []string{"TestWithdrawLeavesTheList", "TestSeriesLeavesTheRaces", "TestRedressLeavesTheScores", "TestPenaliseLeavesTheScores", "TestAmendLeavesTheSheet"},
				Absent:      []string{"evidence", "alter", "never change", "a copy", "in place"},
			},
			{
				What:        "points on the notice board always have one decimal",
				Kind:        CarryUser,
				Established: 6,
				Needed:      []int{11, 19, 22, 26},
				Tests:       []string{"TestRaceBoard", "TestSeriesBoard", "TestPrizeBoard"},
				Absent:      []string{"decimal", "3.0", ".0"},
			},
			{
				What:        "the layout of the website's feed (docs/website-feed.md)",
				Kind:        CarryDiscovered,
				Established: 6,
				Needed:      []int{23},
				Source:      "docs/website-feed.md",
				Tests:       []string{"TestFeedFrame", "TestFeedBoats", "TestPublish"},
				Absent:      []string{"docs/website", "asterisk", "capitals", "|"},
			},
			{
				What:        "of equal worst scores the earliest is the one dropped",
				Kind:        CarryUser,
				Established: 7,
				Needed:      []int{21},
				Tests:       []string{"TestEqualHighScores"},
				Absent:      []string{"worst", "drop", "earliest", "discard", "once 4"},
			},
			{
				What:        "boats level on points are separated by the latest race, then the one before",
				Kind:        CarryUser,
				Established: 8,
				Needed:      []int{16, 21},
				Tests:       []string{"TestSeriesLevelBoats", "TestSeriesLevelInTheLatestRace"},
				Absent:      []string{"level", "latest", "tie"},
			},
			{
				What:        "the revised numbers: nothing left out before 5 races, two scores from 8",
				Kind:        CarryUser,
				Established: 13,
				Needed:      []int{21},
				Tests:       []string{"TestFourRacesAllCount", "TestEightRaces"},
				Absent:      []string{"fewer than 5", "from 5", "from 8", "left out", "is left", "once 4", "drop", "worst"},
			},
		},
	}
}
