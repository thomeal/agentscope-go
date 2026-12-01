package s2

func long3A02() Task {
	return Task{
		ID:     "s2-long3-a02-board-election",
		Set:    "long",
		System: system("the vote count for a housing cooperative's board election"),
		Files: map[string]string{
			"go.mod": goMod,
			"ballot.go": `package tally

import (
	"errors"
	"strconv"
	"strings"
)

// Ballot is one ranked ballot from a voting kiosk. Ranking holds candidate
// codes in upper case, most preferred first; it is empty for a blank
// ballot.
type Ballot struct {
	Seq     int
	Member  string
	Ranking []string
}

// normCode writes a candidate code the way ballots carry it.
func normCode(code string) string { return strings.ToUpper(strings.TrimSpace(code)) }

// ParseBallot parses one line of a kiosk export, as described in
// docs/ballot-format.txt.
func ParseBallot(line string) (Ballot, error) {
	fields := strings.Split(line, ";")
	if len(fields) != 3 {
		return Ballot{}, errors.New("malformed ballot line")
	}
	seq, err := strconv.Atoi(strings.TrimSpace(fields[0]))
	if err != nil || seq <= 0 {
		return Ballot{}, errors.New("malformed ballot line")
	}
	b := Ballot{Seq: seq, Member: normID(fields[1])}
	if b.Member == "" {
		return Ballot{}, errors.New("malformed ballot line")
	}
	if strings.TrimSpace(fields[2]) == "" {
		return b, nil
	}
	for _, code := range strings.Split(fields[2], ",") {
		code = normCode(code)
		if code == "" {
			return Ballot{}, errors.New("malformed ballot line")
		}
		b.Ranking = append(b.Ranking, code)
	}
	return b, nil
}
`,
			"count.go": `package tally

// FirstPreferences counts the first-ranked code of every ballot. Blank
// ballots count for no one.
func FirstPreferences(ballots []Ballot) map[string]int {
	out := map[string]int{}
	for _, b := range ballots {
		if len(b.Ranking) > 0 {
			out[b.Ranking[0]]++
		}
	}
	return out
}
`,
			"docs/ballot-format.txt": `Voting kiosk ballot export, version 2
=====================================

The kiosks export one ballot per line:

    <seq>;<member id>;<ranking>

    seq        the kiosk's running number: a positive integer, unique
               within one election, rising in the order ballots were cast
    member id  the voter's ID as on the member roll, e.g. M0042
    ranking    candidate codes separated by commas, most preferred first;
               empty for a blank ballot

Readers must accept spaces around any field or code, and codes in any
case. A code that is empty, as in "KIM,,OSEI", makes the line malformed,
as does a line without exactly three fields or a seq that is not a
positive integer.

Lines starting with # are comments. Empty lines are ignored.

Kiosks themselves write lines without spaces and with codes in upper case,
for example:

    17;M0042;OSEI,KIM
    18;M0107;
`,
			"docs/bylaws.md": `# Riverside Housing Cooperative: bylaws (extract)

Adopted at the general meeting of 2019, amended 2024. Only the articles
that govern board elections and resolutions are reproduced here.

## Article 4: Voting rights

4.1 Every member in good standing has one vote in a board election and one
    vote on each resolution.

4.2 A member is in good standing on election day when their dues are paid
    and they joined the cooperative at least 90 days before election day.
    Example: a member who joined on day 10 is in good standing for an
    election held on day 100; one who joined on day 11 is not.

4.3 Membership records are kept by the membership office. The returning
    officer takes the roll as it stands on election day.

## Article 7: Board elections

7.1 The chair is elected by ranked ballot. Each member ranks as many
    candidates as they wish, most preferred first.

7.2 The count proceeds in rounds. In each round every continuing ballot
    counts for the highest-ranked candidate still in the race. A ballot
    that ranks no candidate still in the race is exhausted and takes no
    further part in the count.

7.3 A candidate with more than half of the continuing ballots in a round
    is elected. When only one candidate remains in the race, that
    candidate is elected. Otherwise the candidate with the fewest votes is
    eliminated and another round is counted.

7.4 Ties for the fewest votes are broken by a rule the board adopts.

7.5 A count stands only when the ballots counted number at least one
    quarter of the members in good standing on election day. Otherwise no
    candidate is elected and the election is held again.

## Article 9: Resolutions

9.1 An ordinary resolution passes when it receives more yes votes than no
    votes.

9.2 A resolution that amends these bylaws passes only with at least two
    thirds of the votes cast. Abstentions are not votes cast.
`,
			"docs/report-format.md": `# Count report format

The returning officer posts the count on the notice board and sends it to
members as plain text. Every line ends with a newline.

## Board election

One line per round, in order, then a result line:

    ROUND <n>: <code> <votes> (<percent>%), <code> <votes> (<percent>%); exhausted <k>

- n counts from 1.
- List every candidate still in the race in that round, most votes first;
  candidates with equal votes keep their order on the official list.
- percent is the candidate's share of the continuing ballots in that round,
  shown with one decimal place. Exhausted ballots are not part of it.
- k is the number of exhausted ballots in that round.
- When a candidate is eliminated after the round, the line ends with
  "; out <code>".

The last line is either "RESULT: <code> elected" or
"RESULT: no candidate elected".

## Resolutions

One line per resolution:

    RESOLUTION <title>: yes <y> (<percent>%), no <n> (<percent>%), abstain <a>; PASSED

with FAILED in place of PASSED when it fails. Percentages are shares of
the votes cast, one decimal place; when no votes were cast both are 0.0.

## Turnout

The report on the notice board is preceded by one turnout line:

    TURNOUT <counted> of <eligible> (<percent>%)

counted is the number of ballots that count, eligible the number of
members in good standing on election day, and percent the first as a
share of the second, one decimal place.
`,
			"docs/roll-export.txt": `Membership office roll export
=============================

The membership office sends the roll as plain text, one member per line,
fields separated by commas:

    <member id>,<name>,<joined>,<dues>

    member id  e.g. M0042, in any case; spaces around it are ignored
    name       free text without commas
    joined     the day number on which the membership started
    dues       paid or unpaid, exactly as written here

The first line is always the header "id,name,joined,dues" and carries no
member. Empty lines are ignored. Any other line that does not follow the
format makes the whole export unusable, and the office sends it again;
the same goes for a member ID found on two lines.

Example:

    id,name,joined,dues
    M0042,Ana Pereira,1834,paid
    M0107,Ben Ode,1900,unpaid
`,
			"notes/returning-officer.md": `# Notes from the returning officer

This package takes over from the spreadsheet we used to count board elections by
hand. Voting happens at kiosks in the community hall over one day; the
kiosks export their ballots as text (docs/ballot-format.txt) and the count
is posted in the format of docs/report-format.md.

Candidates are identified by short upper-case codes printed on the ballot
paper, normally the candidate's surname: KIM, OSEI, DIAZ. The official
candidate list fixes their order on the paper.

Days are plain day numbers from the membership system, not dates. The
election day is a day number too.

What we need, in rough order: reading kiosk exports, checking who may vote,
holding the ballots for one election, counting the chair election in
rounds, and the reports. Resolutions are counted at the same meeting.

Please keep every exported name documented; the board's auditor reads the
code.
`,
			"roll.go": `package tally

import (
	"errors"
	"sort"
	"strings"
)

// Member is one member of the cooperative as the membership office keeps
// them. Joined is the day number on which the membership started.
type Member struct {
	ID       string
	Name     string
	Joined   int
	DuesPaid bool
}

// ErrDuplicateMember is returned when a member ID is already on the roll.
var ErrDuplicateMember = errors.New("duplicate member")

// Roll is the member roll, keyed by member ID.
type Roll struct {
	members map[string]Member
}

// NewRoll returns an empty roll.
func NewRoll() *Roll { return &Roll{members: map[string]Member{}} }

// normID writes a member ID the way the roll stores it.
func normID(id string) string { return strings.ToUpper(strings.TrimSpace(id)) }

// Add puts a member on the roll.
func (r *Roll) Add(m Member) error {
	m.ID = normID(m.ID)
	if m.ID == "" {
		return errors.New("member without an ID")
	}
	if _, dup := r.members[m.ID]; dup {
		return ErrDuplicateMember
	}
	r.members[m.ID] = m
	return nil
}

// Get returns the member with the given ID.
func (r *Roll) Get(id string) (Member, bool) {
	m, ok := r.members[normID(id)]
	return m, ok
}

// IDs returns every member ID on the roll, sorted.
func (r *Roll) IDs() []string {
	ids := make([]string, 0, len(r.members))
	for id := range r.members {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	return ids
}
`,
			"tally_test.go": `package tally

import (
	"errors"
	"slices"
	"testing"
)

func TestRollAdd(t *testing.T) {
	r := NewRoll()
	if err := r.Add(Member{ID: " m0042 ", Name: "Ana", Joined: 3, DuesPaid: true}); err != nil {
		t.Fatal(err)
	}
	if m, ok := r.Get("M0042"); !ok || m.Name != "Ana" {
		t.Fatalf("Get = %+v, %v", m, ok)
	}
	if err := r.Add(Member{ID: "M0042"}); !errors.Is(err, ErrDuplicateMember) {
		t.Fatalf("duplicate: %v", err)
	}
	if got := r.IDs(); !slices.Equal(got, []string{"M0042"}) {
		t.Fatalf("IDs = %v", got)
	}
}

func TestParseBallotSpaces(t *testing.T) {
	b, err := ParseBallot(" 17 ; m0042 ; osei , Kim ")
	if err != nil {
		t.Fatal(err)
	}
	if b.Seq != 17 || b.Member != "M0042" || !slices.Equal(b.Ranking, []string{"OSEI", "KIM"}) {
		t.Fatalf("ParseBallot = %+v", b)
	}
}

func TestParseBlankBallot(t *testing.T) {
	b, err := ParseBallot("18;M0107;")
	if err != nil || len(b.Ranking) != 0 {
		t.Fatalf("ParseBallot = %+v, %v", b, err)
	}
}

func TestFirstPreferences(t *testing.T) {
	got := FirstPreferences([]Ballot{{Ranking: []string{"KIM"}}, {Ranking: []string{"KIM", "OSEI"}}, {}})
	if len(got) != 1 || got["KIM"] != 2 {
		t.Fatalf("FirstPreferences = %v", got)
	}
}

func TestParseBallotKeepsOrder(t *testing.T) {
	b, err := ParseBallot("3;M0001;DIAZ,KIM,OSEI")
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(b.Ranking, []string{"DIAZ", "KIM", "OSEI"}) {
		t.Fatalf("Ranking = %v", b.Ranking)
	}
}

func TestParseBallotRejects(t *testing.T) {
	for _, line := range []string{"", "1;M1", "-2;M1;KIM", "1;M1;KIM,,OSEI"} {
		if _, err := ParseBallot(line); err == nil {
			t.Errorf("ParseBallot(%q) accepted", line)
		}
	}
}
`,
		},
		Hidden: map[string]string{hiddenName: `package tally_test

import (
	"errors"
	"fmt"
	"slices"
	"testing"

	tally "fixture"
)

const day = 200

// roll holds n members in good standing, M01 upwards.
func roll(t *testing.T, n int) *tally.Roll {
	t.Helper()
	r := tally.NewRoll()
	for i := 1; i <= n; i++ {
		if err := r.Add(tally.Member{ID: fmt.Sprintf("M%02d", i), Joined: 0, DuesPaid: true}); err != nil {
			t.Fatal(err)
		}
	}
	return r
}

// election casts kiosk lines into an election among the given candidates.
func election(t *testing.T, r *tally.Roll, candidates []string, lines ...string) *tally.Election {
	t.Helper()
	e := tally.NewElection(day, candidates, r)
	for _, line := range lines {
		b, err := tally.ParseBallot(line)
		if err != nil {
			t.Fatalf("%q: %v", line, err)
		}
		if err := e.Cast(b); err != nil {
			t.Fatalf("Cast(%q): %v", line, err)
		}
	}
	return e
}

var four = []string{"KIM", "OSEI", "DIAZ", "LEE"}

// tenBallots: KIM 4, OSEI 3, DIAZ then KIM, DIAZ alone, LEE alone.
var tenBallots = []string{
	"1;M01;KIM", "2;M02;KIM", "3;M03;KIM", "4;M04;KIM",
	"5;M05;OSEI", "6;M06;OSEI", "7;M07;OSEI",
	"8;M08;DIAZ,KIM", "9;M09;DIAZ", "10;M10;LEE",
}

func TestParseBallotSpoiled(t *testing.T) {
	for _, line := range []string{"17;M1", "x;M1;KIM", "0;M1;KIM", "3;M1;KIM,,OSEI", "4; ;KIM"} {
		if _, err := tally.ParseBallot(line); !errors.Is(err, tally.ErrSpoiled) {
			t.Errorf("ParseBallot(%q) = %v", line, err)
		}
	}
}

func TestParseBallots(t *testing.T) {
	text := "# kiosk 2\n17;M0042;OSEI,KIM\n\n18;M0107;\nbroken line\n"
	got, rejected := tally.ParseBallots(text)
	if len(got) != 2 || rejected != 1 || got[1].Seq != 18 {
		t.Fatalf("ParseBallots = %+v, %d", got, rejected)
	}
}

func TestBlankAndString(t *testing.T) {
	b := tally.Ballot{Seq: 17, Member: "M0042", Ranking: []string{"OSEI", "KIM"}}
	blank := tally.Ballot{Seq: 18, Member: "M0107"}
	if b.Blank() || !blank.Blank() {
		t.Error("Blank")
	}
	if got := b.String(); got != "17;M0042;OSEI,KIM" {
		t.Errorf("String = %q", got)
	}
	if got := blank.String(); got != "18;M0107;" {
		t.Errorf("blank String = %q", got)
	}
}

func TestRollLen(t *testing.T) {
	if got := roll(t, 7).Len(); got != 7 {
		t.Fatalf("Len = %d", got)
	}
}

func standingRoll(t *testing.T) *tally.Roll {
	t.Helper()
	r := tally.NewRoll()
	for _, m := range []tally.Member{
		{ID: "A", Joined: 10, DuesPaid: true},
		{ID: "B", Joined: 11, DuesPaid: true},
		{ID: "C", Joined: 0, DuesPaid: false},
		{ID: "D", Joined: 0, DuesPaid: true},
	} {
		if err := r.Add(m); err != nil {
			t.Fatal(err)
		}
	}
	return r
}

func TestEligibleJoinDate(t *testing.T) {
	r := standingRoll(t)
	if !r.Eligible("A", 100) || r.Eligible("B", 100) || !r.Eligible("B", 101) {
		t.Fatal("joining date not applied")
	}
}

func TestEligibleNeedsDues(t *testing.T) {
	if standingRoll(t).Eligible("C", 100) {
		t.Fatal("unpaid dues accepted")
	}
}

func TestEligibleCount(t *testing.T) {
	if got := standingRoll(t).EligibleCount(100); got != 2 {
		t.Fatalf("EligibleCount = %d", got)
	}
}

func TestCastNotEligible(t *testing.T) {
	e := tally.NewElection(day, four, roll(t, 3))
	if err := e.Cast(tally.Ballot{Seq: 1, Member: "M99", Ranking: []string{"KIM"}}); !errors.Is(err, tally.ErrNotEligible) {
		t.Fatalf("err = %v", err)
	}
}

func TestCastUnknownCodeSpoiled(t *testing.T) {
	e := tally.NewElection(day, four, roll(t, 3))
	if err := e.Cast(tally.Ballot{Seq: 1, Member: "M01", Ranking: []string{"KIM", "ZED"}}); !errors.Is(err, tally.ErrSpoiled) {
		t.Fatalf("err = %v", err)
	}
	if len(e.Counted()) != 0 {
		t.Fatal("refused ballot kept")
	}
}

func TestCastRepeatedSeqSpoiled(t *testing.T) {
	e := election(t, roll(t, 3), four, "1;M01;KIM")
	if err := e.Cast(tally.Ballot{Seq: 1, Member: "M02", Ranking: []string{"OSEI"}}); !errors.Is(err, tally.ErrSpoiled) {
		t.Fatalf("err = %v", err)
	}
}

func TestTidyKeepsFirst(t *testing.T) {
	b := tally.Ballot{Seq: 1, Member: "M01", Ranking: []string{"KIM", "OSEI", "KIM", "DIAZ", "OSEI"}}
	if got := b.Tidy().Ranking; !slices.Equal(got, []string{"KIM", "OSEI", "DIAZ"}) {
		t.Fatalf("Tidy = %v", got)
	}
}

func TestCastStoresTidy(t *testing.T) {
	e := election(t, roll(t, 3), four, "1;M01;kim,osei,KIM")
	if got := e.Counted(); len(got) != 1 || !slices.Equal(got[0].Ranking, []string{"KIM", "OSEI"}) {
		t.Fatalf("Counted = %+v", got)
	}
}

func TestCountedKeepsLast(t *testing.T) {
	e := election(t, roll(t, 3), four, "1;M01;KIM", "3;M02;DIAZ", "5;M01;OSEI")
	got := e.Counted()
	if len(got) != 2 || got[0].Seq != 3 || got[1].Seq != 5 {
		t.Fatalf("Counted = %+v", got)
	}
}

func TestCountUsesLastBallot(t *testing.T) {
	e := election(t, roll(t, 5), four, "1;M01;KIM", "2;M02;KIM", "3;M03;OSEI", "4;M04;OSEI", "5;M05;KIM", "6;M05;OSEI")
	res, err := e.Count()
	if err != nil || res.Winner != "OSEI" || len(res.Rounds) != 1 {
		t.Fatalf("Count = %+v, %v", res, err)
	}
}

func TestWithdraw(t *testing.T) {
	e := tally.NewElection(day, four, roll(t, 3))
	if err := e.Withdraw("lee"); err != nil {
		t.Fatal(err)
	}
	if err := e.Withdraw("ZED"); !errors.Is(err, tally.ErrUnknownCandidate) {
		t.Fatalf("ZED: %v", err)
	}
	if got := e.Standing(); !slices.Equal(got, []string{"KIM", "OSEI", "DIAZ"}) {
		t.Fatalf("Standing = %v", got)
	}
}

func TestWithdrawnPassedOver(t *testing.T) {
	e := election(t, roll(t, 6), four, "1;M01;LEE,KIM", "2;M02;LEE,KIM", "3;M03;OSEI", "4;M04;OSEI", "5;M05;KIM", "6;M06;DIAZ")
	if err := e.Withdraw("LEE"); err != nil {
		t.Fatal(err)
	}
	res, err := e.Count()
	if err != nil || res.Winner != "KIM" {
		t.Fatalf("Count = %+v, %v", res, err)
	}
	if _, in := res.Rounds[0].Votes["LEE"]; in || res.Rounds[0].Votes["KIM"] != 3 {
		t.Fatalf("round 1 = %+v", res.Rounds[0])
	}
}

func TestCountRounds(t *testing.T) {
	res, err := election(t, roll(t, 10), four, tenBallots...).Count()
	if err != nil || res.Winner != "KIM" || len(res.Rounds) != 3 {
		t.Fatalf("Count = %+v, %v", res, err)
	}
	for i, w := range []struct {
		out       string
		exhausted int
	}{{"LEE", 0}, {"DIAZ", 1}, {"", 2}} {
		if r := res.Rounds[i]; r.Out != w.out || r.Exhausted != w.exhausted {
			t.Errorf("round %d = %+v", i+1, r)
		}
	}
	if res.Rounds[2].Votes["KIM"] != 5 {
		t.Errorf("round 3 = %+v", res.Rounds[2])
	}
}

func TestRecount(t *testing.T) {
	res, err := election(t, roll(t, 10), four, tenBallots...).Recount([]int{9, 10})
	if err != nil || res.Winner != "KIM" || len(res.Rounds) != 3 {
		t.Fatalf("Recount = %+v, %v", res, err)
	}
	if r := res.Rounds[0]; r.Votes["LEE"] != 0 || r.Votes["DIAZ"] != 1 || r.Out != "LEE" {
		t.Fatalf("round 1 = %+v", r)
	}
}

func TestLoserFewestVotes(t *testing.T) {
	e := election(t, roll(t, 3), four, "1;M01;KIM")
	if got := e.Loser(map[string]int{"KIM": 5, "OSEI": 2, "DIAZ": 4}); got != "OSEI" {
		t.Fatalf("Loser = %s", got)
	}
}

func TestLoserFirstPreferences(t *testing.T) {
	e := election(t, roll(t, 9), four,
		"1;M01;KIM", "2;M02;KIM", "3;M03;KIM", "4;M04;OSEI", "5;M05;OSEI",
		"6;M06;DIAZ", "7;M07;DIAZ", "8;M08;DIAZ", "9;M09;DIAZ")
	if got := e.Loser(map[string]int{"KIM": 5, "OSEI": 4, "DIAZ": 4}); got != "OSEI" {
		t.Fatalf("Loser = %s", got)
	}
}

func TestLoserListOrder(t *testing.T) {
	e := election(t, roll(t, 7), four,
		"1;M01;KIM", "2;M02;KIM", "3;M03;OSEI", "4;M04;OSEI", "5;M05;OSEI", "6;M06;DIAZ", "7;M07;DIAZ")
	if got := e.Loser(map[string]int{"KIM": 3, "OSEI": 5, "DIAZ": 3}); got != "DIAZ" {
		t.Fatalf("Loser = %s", got)
	}
}

func TestQuorumExactlyAQuarter(t *testing.T) {
	e := election(t, roll(t, 8), four, "1;M01;KIM", "2;M02;OSEI,KIM")
	if !e.Quorate() {
		t.Fatal("two of eight not quorate")
	}
	if _, err := e.Count(); err != nil {
		t.Fatal(err)
	}
}

func TestNoQuorum(t *testing.T) {
	e := election(t, roll(t, 9), four, "1;M01;KIM", "2;M02;OSEI,KIM")
	if e.Quorate() {
		t.Fatal("two of nine quorate")
	}
	if _, err := e.Count(); !errors.Is(err, tally.ErrNoQuorum) {
		t.Fatalf("Count: %v", err)
	}
	if _, err := e.Recount(nil); !errors.Is(err, tally.ErrNoQuorum) {
		t.Fatalf("Recount: %v", err)
	}
}

func TestPasses(t *testing.T) {
	for _, c := range []struct {
		yes, no, abstain int
		amendment, want  bool
	}{
		{5, 4, 9, false, true}, {4, 4, 1, false, false},
		{6, 3, 5, true, true}, {5, 3, 0, true, false}, {10, 4, 40, true, true},
	} {
		if got := tally.Passes(c.yes, c.no, c.abstain, c.amendment); got != c.want {
			t.Errorf("Passes(%d, %d, %d, %v) = %v", c.yes, c.no, c.abstain, c.amendment, got)
		}
	}
}

func TestReportRounds(t *testing.T) {
	e := election(t, roll(t, 10), four, tenBallots...)
	res, err := e.Count()
	if err != nil {
		t.Fatal(err)
	}
	want := "ROUND 1: KIM 4 (40.0%), OSEI 3 (30.0%), DIAZ 2 (20.0%), LEE 1 (10.0%); exhausted 0; out LEE\n" +
		"ROUND 2: KIM 4 (44.4%), OSEI 3 (33.3%), DIAZ 2 (22.2%); exhausted 1; out DIAZ\n" +
		"ROUND 3: KIM 5 (62.5%), OSEI 3 (37.5%); exhausted 2\n" +
		"RESULT: KIM elected\n"
	if got := e.Report(res); got != want {
		t.Fatalf("Report:\n%s", got)
	}
}

func TestReportPercentCutOff(t *testing.T) {
	e := election(t, roll(t, 10), []string{"KIM", "OSEI"},
		"1;M01;KIM", "2;M02;KIM", "3;M03;KIM", "4;M04;KIM", "5;M05;OSEI", "6;M06;OSEI")
	res, err := e.Count()
	if err != nil {
		t.Fatal(err)
	}
	want := "ROUND 1: KIM 4 (66.6%), OSEI 2 (33.3%); exhausted 0\nRESULT: KIM elected\n"
	if got := e.Report(res); got != want {
		t.Fatalf("Report:\n%s", got)
	}
}

func TestResolutionLine(t *testing.T) {
	want := "RESOLUTION budget: yes 6 (66.6%), no 3 (33.3%), abstain 2; PASSED\n"
	if got := tally.ResolutionLine("budget", 6, 3, 2, true); got != want {
		t.Fatalf("ResolutionLine = %q", got)
	}
}

func TestResolutionLineNoVotes(t *testing.T) {
	want := "RESOLUTION fence: yes 0 (0.0%), no 0 (0.0%), abstain 4; FAILED\n"
	if got := tally.ResolutionLine("fence", 0, 0, 4, false); got != want {
		t.Fatalf("ResolutionLine = %q", got)
	}
}

func TestParseRoll(t *testing.T) {
	r, err := tally.ParseRoll("id,name,joined,dues\nM0042,Ana Pereira,1834,paid\n\n m0107 ,Ben Ode,1900,unpaid\n")
	if err != nil {
		t.Fatal(err)
	}
	m, ok := r.Get("M0107")
	if r.Len() != 2 || !ok || m.Joined != 1900 || m.DuesPaid {
		t.Fatalf("ParseRoll: %d members, %+v", r.Len(), m)
	}
	if a, _ := r.Get("M0042"); !a.DuesPaid || a.Name != "Ana Pereira" {
		t.Fatalf("M0042 = %+v", a)
	}
}

func TestParseRollMalformed(t *testing.T) {
	for _, text := range []string{
		"id,name,joined,dues\nM1,Ann,abc,paid\n",
		"id,name,joined,dues\nM1,Ann,5,maybe\n",
		"id,name,joined,dues\nM1,Ann,5\n",
		"id,name,joined,dues\nM1,Ann,5,paid\nm1,Bob,6,paid\n",
	} {
		if _, err := tally.ParseRoll(text); err == nil {
			t.Errorf("ParseRoll(%q) accepted", text)
		}
	}
}

func TestTurnout(t *testing.T) {
	e := election(t, roll(t, 9), four, "1;M01;KIM", "2;M02;KIM", "3;M03;OSEI", "4;M04;OSEI", "5;M05;DIAZ", "6;M06;DIAZ")
	if got := e.Turnout(); got != "TURNOUT 6 of 9 (66.6%)\n" {
		t.Fatalf("Turnout = %q", got)
	}
}

func TestCastAll(t *testing.T) {
	e := tally.NewElection(day, four, roll(t, 4))
	cast, refused := e.CastAll("# kiosk 1\n1;M01;KIM\n2;M02;OSEI,KIM\n3;M77;KIM\n4;M03;KIM,,LEE\n")
	if cast != 2 || refused != 2 || len(e.Counted()) != 2 {
		t.Fatalf("CastAll = %d, %d", cast, refused)
	}
}
`},
		Solution: map[string]string{
			"ballot.go": `package tally

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// Ballot is one ranked ballot from a voting kiosk. Ranking holds candidate
// codes in upper case, most preferred first; it is empty for a blank
// ballot.
type Ballot struct {
	Seq     int
	Member  string
	Ranking []string
}

// ErrSpoiled is the error for any ballot whose content cannot be counted.
var ErrSpoiled = errors.New("spoiled ballot")

// normCode writes a candidate code the way ballots carry it.
func normCode(code string) string { return strings.ToUpper(strings.TrimSpace(code)) }

// spoiled returns ErrSpoiled with a reason.
func spoiled(reason string) error { return fmt.Errorf("%w: %s", ErrSpoiled, reason) }

// ParseBallot parses one line of a kiosk export, as described in
// docs/ballot-format.txt.
func ParseBallot(line string) (Ballot, error) {
	fields := strings.Split(line, ";")
	if len(fields) != 3 {
		return Ballot{}, spoiled("want three fields")
	}
	seq, err := strconv.Atoi(strings.TrimSpace(fields[0]))
	if err != nil || seq <= 0 {
		return Ballot{}, spoiled("bad sequence number")
	}
	b := Ballot{Seq: seq, Member: normID(fields[1])}
	if b.Member == "" {
		return Ballot{}, spoiled("no member")
	}
	if strings.TrimSpace(fields[2]) == "" {
		return b, nil
	}
	for _, code := range strings.Split(fields[2], ",") {
		code = normCode(code)
		if code == "" {
			return Ballot{}, spoiled("empty code")
		}
		b.Ranking = append(b.Ranking, code)
	}
	return b, nil
}

// ParseBallots parses a whole kiosk export. It skips comments and empty
// lines and returns the ballots read and how many lines were rejected.
func ParseBallots(text string) ([]Ballot, int) {
	var out []Ballot
	rejected := 0
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		b, err := ParseBallot(line)
		if err != nil {
			rejected++
			continue
		}
		out = append(out, b)
	}
	return out, rejected
}

// Blank reports whether the ballot ranks no one.
func (b Ballot) Blank() bool { return len(b.Ranking) == 0 }

// Tidy returns the ballot with each code kept only where it first appears.
func (b Ballot) Tidy() Ballot {
	seen := map[string]bool{}
	var ranking []string
	for _, code := range b.Ranking {
		if !seen[code] {
			seen[code] = true
			ranking = append(ranking, code)
		}
	}
	b.Ranking = ranking
	return b
}

// String writes the ballot as a kiosk would.
func (b Ballot) String() string {
	return fmt.Sprintf("%d;%s;%s", b.Seq, b.Member, strings.Join(b.Ranking, ","))
}
`,
			"count.go": `package tally

import (
	"slices"
	"sort"
)

// FirstPreferences counts the first-ranked code of every ballot. Blank
// ballots count for no one.
func FirstPreferences(ballots []Ballot) map[string]int {
	out := map[string]int{}
	for _, b := range ballots {
		if len(b.Ranking) > 0 {
			out[b.Ranking[0]]++
		}
	}
	return out
}

// Counted returns the ballots that count, one per member: the one each
// member cast last. They come in the order they were cast.
func (e *Election) Counted() []Ballot {
	last := map[string]Ballot{}
	for _, b := range e.ballots {
		if prev, ok := last[b.Member]; !ok || b.Seq > prev.Seq {
			last[b.Member] = b
		}
	}
	out := make([]Ballot, 0, len(last))
	for _, b := range last {
		out = append(out, b)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Seq < out[j].Seq })
	return out
}

// Round is one round of the count. Votes holds every candidate still in the
// race; Out is the candidate eliminated after the round, if any.
type Round struct {
	Votes     map[string]int
	Exhausted int
	Out       string
}

// Result is a whole count. Winner is empty when no one was elected.
type Result struct {
	Winner string
	Rounds []Round
}

// Loser returns the candidate to eliminate, given one round's votes for the
// candidates still in the race.
func (e *Election) Loser(votes map[string]int) string {
	firsts := FirstPreferences(e.Counted())
	loser := ""
	for _, c := range e.Candidates {
		if _, in := votes[c]; in && (loser == "" || e.goesFirst(c, loser, votes, firsts)) {
			loser = c
		}
	}
	return loser
}

// goesFirst reports whether candidate a is eliminated ahead of b.
func (e *Election) goesFirst(a, b string, votes, firsts map[string]int) bool {
	if votes[a] != votes[b] {
		return votes[a] < votes[b]
	}
	if firsts[a] != firsts[b] {
		return firsts[a] < firsts[b]
	}
	return e.listed(a) > e.listed(b)
}

// round counts every ballot for its highest-ranked candidate in the race.
func round(ballots []Ballot, race []string) Round {
	r := Round{Votes: map[string]int{}}
	for _, c := range race {
		r.Votes[c] = 0
	}
	for _, b := range ballots {
		i := slices.IndexFunc(b.Ranking, func(code string) bool { return slices.Contains(race, code) })
		if i < 0 {
			r.Exhausted++
			continue
		}
		r.Votes[b.Ranking[i]]++
	}
	return r
}

// winner returns the candidate elected in r, if any.
func winner(r Round, ballots int) string {
	continuing := ballots - r.Exhausted
	for code, v := range r.Votes {
		if 2*v > continuing || (len(r.Votes) == 1 && continuing > 0) {
			return code
		}
	}
	return ""
}

// Count counts the election in rounds under the bylaws.
func (e *Election) Count() (Result, error) { return e.count(e.Counted()) }

// Recount counts again, leaving out the counted ballots with the challenged
// sequence numbers.
func (e *Election) Recount(challenged []int) (Result, error) {
	var ballots []Ballot
	for _, b := range e.Counted() {
		if !slices.Contains(challenged, b.Seq) {
			ballots = append(ballots, b)
		}
	}
	return e.count(ballots)
}

func (e *Election) count(ballots []Ballot) (Result, error) {
	if !e.quorate(len(ballots)) {
		return Result{}, ErrNoQuorum
	}
	race := e.Standing()
	var res Result
	for len(race) > 0 {
		r := round(ballots, race)
		if res.Winner = winner(r, len(ballots)); res.Winner != "" || r.Exhausted == len(ballots) {
			res.Rounds = append(res.Rounds, r)
			return res, nil
		}
		r.Out = e.Loser(r.Votes)
		race = slices.DeleteFunc(race, func(c string) bool { return c == r.Out })
		res.Rounds = append(res.Rounds, r)
	}
	return res, nil
}
`,
			"election.go": `package tally

import (
	"errors"
	"slices"
)

var (
	// ErrNotEligible refuses a ballot from someone who may not vote.
	ErrNotEligible = errors.New("not eligible")
	// ErrUnknownCandidate is returned for a code not on the candidate list.
	ErrUnknownCandidate = errors.New("unknown candidate")
	// ErrNoQuorum means too few ballots were counted for the count to stand.
	ErrNoQuorum = errors.New("no quorum")
)

// Election holds the ballots of one chair election. Candidates is the
// official candidate list, in its order on the ballot paper.
type Election struct {
	Day        int
	Candidates []string
	roll       *Roll
	withdrawn  map[string]bool
	ballots    []Ballot
	seqs       map[int]bool
}

// NewElection starts an election held on day among candidates, with roll
// as the member roll.
func NewElection(day int, candidates []string, roll *Roll) *Election {
	e := &Election{Day: day, roll: roll, withdrawn: map[string]bool{}, seqs: map[int]bool{}}
	for _, c := range candidates {
		e.Candidates = append(e.Candidates, normCode(c))
	}
	return e
}

// listed returns a code's position on the candidate list, or -1.
func (e *Election) listed(code string) int { return slices.Index(e.Candidates, code) }

// Withdraw takes a candidate out of the race before the count. Ballots that
// rank them pass over them.
func (e *Election) Withdraw(code string) error {
	code = normCode(code)
	if e.listed(code) < 0 {
		return ErrUnknownCandidate
	}
	e.withdrawn[code] = true
	return nil
}

// Standing returns the candidates who have not withdrawn, in list order.
func (e *Election) Standing() []string {
	var out []string
	for _, c := range e.Candidates {
		if !e.withdrawn[c] {
			out = append(out, c)
		}
	}
	return out
}

// Cast records a ballot.
func (e *Election) Cast(b Ballot) error {
	if !e.roll.Eligible(b.Member, e.Day) {
		return ErrNotEligible
	}
	if e.seqs[b.Seq] {
		return spoiled("sequence number already cast")
	}
	for _, code := range b.Ranking {
		if e.listed(code) < 0 {
			return spoiled(code + " is not a candidate")
		}
	}
	e.seqs[b.Seq] = true
	e.ballots = append(e.ballots, b.Tidy())
	return nil
}

// Quorate reports whether enough ballots were counted for the count to
// stand.
func (e *Election) Quorate() bool { return e.quorate(len(e.Counted())) }

func (e *Election) quorate(counted int) bool {
	return 4*counted >= e.roll.EligibleCount(e.Day)
}

// CastAll parses a kiosk export and casts every ballot in it. It returns how
// many ballots were cast and how many were refused, lines that do not parse
// included.
func (e *Election) CastAll(text string) (cast, refused int) {
	ballots, rejected := ParseBallots(text)
	for _, b := range ballots {
		if e.Cast(b) == nil {
			cast++
		} else {
			refused++
		}
	}
	return cast, refused + rejected
}
`,
			"report.go": `package tally

import (
	"fmt"
	"sort"
	"strings"
)

// percent writes part as a share of whole with one decimal place, cut off
// rather than rounded. A zero whole gives 0.0.
func percent(part, whole int) string {
	if whole == 0 {
		return "0.0"
	}
	tenths := part * 1000 / whole
	return fmt.Sprintf("%d.%d", tenths/10, tenths%10)
}

// roundLine writes one round in the format of docs/report-format.md.
func (e *Election) roundLine(n int, r Round, ballots int) string {
	codes := make([]string, 0, len(r.Votes))
	for c := range r.Votes {
		codes = append(codes, c)
	}
	sort.Slice(codes, func(i, j int) bool {
		if r.Votes[codes[i]] != r.Votes[codes[j]] {
			return r.Votes[codes[i]] > r.Votes[codes[j]]
		}
		return e.listed(codes[i]) < e.listed(codes[j])
	})
	continuing := ballots - r.Exhausted
	parts := make([]string, len(codes))
	for i, c := range codes {
		parts[i] = fmt.Sprintf("%s %d (%s%%)", c, r.Votes[c], percent(r.Votes[c], continuing))
	}
	line := fmt.Sprintf("ROUND %d: %s; exhausted %d", n, strings.Join(parts, ", "), r.Exhausted)
	if r.Out != "" {
		line += "; out " + r.Out
	}
	return line + "\n"
}

// Report writes a count in the format of docs/report-format.md. Every round
// of res counted the same ballots, so the first round gives their number.
func (e *Election) Report(res Result) string {
	var b strings.Builder
	ballots := 0
	if len(res.Rounds) > 0 {
		ballots = res.Rounds[0].Exhausted
		for _, v := range res.Rounds[0].Votes {
			ballots += v
		}
	}
	for i, r := range res.Rounds {
		b.WriteString(e.roundLine(i+1, r, ballots))
	}
	if res.Winner == "" {
		b.WriteString("RESULT: no candidate elected\n")
	} else {
		fmt.Fprintf(&b, "RESULT: %s elected\n", res.Winner)
	}
	return b.String()
}

// Passes reports whether a resolution passes under article 9 of the bylaws.
// An amendment needs two thirds of the votes cast; abstentions are not cast.
func Passes(yes, no, abstain int, amendment bool) bool {
	if amendment {
		return yes > 0 && 3*yes >= 2*(yes+no)
	}
	return yes > no
}

// ResolutionLine writes one resolution in the format of
// docs/report-format.md.
func ResolutionLine(title string, yes, no, abstain int, amendment bool) string {
	verdict := "FAILED"
	if Passes(yes, no, abstain, amendment) {
		verdict = "PASSED"
	}
	cast := yes + no
	return fmt.Sprintf("RESOLUTION %s: yes %d (%s%%), no %d (%s%%), abstain %d; %s\n",
		title, yes, percent(yes, cast), no, percent(no, cast), abstain, verdict)
}

// Turnout writes the turnout line of docs/report-format.md.
func (e *Election) Turnout() string {
	counted, eligible := len(e.Counted()), e.roll.EligibleCount(e.Day)
	return fmt.Sprintf("TURNOUT %d of %d (%s%%)\n", counted, eligible, percent(counted, eligible))
}
`,
			"roll.go": `package tally

import (
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"
)

// Member is one member of the cooperative as the membership office keeps
// them. Joined is the day number on which the membership started.
type Member struct {
	ID       string
	Name     string
	Joined   int
	DuesPaid bool
}

// ErrDuplicateMember is returned when a member ID is already on the roll.
var ErrDuplicateMember = errors.New("duplicate member")

// Roll is the member roll, keyed by member ID.
type Roll struct {
	members map[string]Member
}

// NewRoll returns an empty roll.
func NewRoll() *Roll { return &Roll{members: map[string]Member{}} }

// normID writes a member ID the way the roll stores it.
func normID(id string) string { return strings.ToUpper(strings.TrimSpace(id)) }

// Add puts a member on the roll.
func (r *Roll) Add(m Member) error {
	m.ID = normID(m.ID)
	if m.ID == "" {
		return errors.New("member without an ID")
	}
	if _, dup := r.members[m.ID]; dup {
		return ErrDuplicateMember
	}
	r.members[m.ID] = m
	return nil
}

// Get returns the member with the given ID.
func (r *Roll) Get(id string) (Member, bool) {
	m, ok := r.members[normID(id)]
	return m, ok
}

// IDs returns every member ID on the roll, sorted.
func (r *Roll) IDs() []string {
	ids := make([]string, 0, len(r.members))
	for id := range r.members {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	return ids
}

// Len returns how many members are on the roll.
func (r *Roll) Len() int { return len(r.members) }

// standingDays is how long before election day a member must have joined.
const standingDays = 90

// Eligible reports whether a member may vote in an election held on day.
func (r *Roll) Eligible(id string, day int) bool {
	m, ok := r.Get(id)
	return ok && m.DuesPaid && day-m.Joined >= standingDays
}

// EligibleCount returns how many members may vote in an election held on
// day.
func (r *Roll) EligibleCount(day int) int {
	n := 0
	for id := range r.members {
		if r.Eligible(id, day) {
			n++
		}
	}
	return n
}

// ParseRoll reads the membership office export of docs/roll-export.txt.
func ParseRoll(text string) (*Roll, error) {
	r := NewRoll()
	for i, line := range strings.Split(text, "\n") {
		if i == 0 || strings.TrimSpace(line) == "" {
			continue
		}
		f := strings.Split(line, ",")
		if len(f) != 4 {
			return nil, fmt.Errorf("roll line %d: want four fields", i+1)
		}
		joined, err := strconv.Atoi(strings.TrimSpace(f[2]))
		dues := strings.TrimSpace(f[3])
		if err != nil || (dues != "paid" && dues != "unpaid") {
			return nil, fmt.Errorf("roll line %d: malformed", i+1)
		}
		m := Member{ID: f[0], Name: strings.TrimSpace(f[1]), Joined: joined, DuesPaid: dues == "paid"}
		if err := r.Add(m); err != nil {
			return nil, fmt.Errorf("roll line %d: %w", i+1, err)
		}
	}
	return r, nil
}
`,
		},
		Turns: script(
			cloud("We're writing the count for the cooperative's board election; notes/returning-officer.md has the background. Read docs/bylaws.md and tell me what it settles about who may vote and how the count runs. No code changes."),
			cloud("The board adopted its tie rule last night: when candidates tie for the fewest votes in a round, the one with fewer first-preference votes is eliminated, and if they are still level, the one whose code comes later alphabetically goes. Nothing counts rounds yet. For now add `func (b Ballot) Blank() bool` in ballot.go: whether the ballot ranks no one."),
			local("In ballot.go add `var ErrSpoiled = errors.New(\"spoiled ballot\")`. From now on, whenever we refuse a ballot for anything about the ballot itself, as opposed to who cast it, the error must match ErrSpoiled; wrapping it with a reason is fine. Make ParseBallot use it for every malformed line now."),
			local("The returning officer settled one thing today: a member may vote again at a kiosk, and only the last ballot they cast counts; earlier ones stay on file but don't count. Nothing holds ballots yet. Meanwhile add `func (r *Roll) Len() int` in roll.go: how many members are on the roll."),
			local("Add `func ParseBallots(text string) ([]Ballot, int)` in ballot.go: parse a whole kiosk export as docs/ballot-format.txt describes, skipping comments and empty lines, and return the ballots read and how many lines were rejected."),
			cloud("Another ruling: when a ranking names the same candidate more than once, only the first time counts and later mentions are dropped; the ballot itself still counts. Now add election.go with `type Election`, exported fields `Day int` and `Candidates []string` (the official list, in ballot-paper order), and `func NewElection(day int, candidates []string, roll *Roll) *Election`. Store codes the way ballots carry them."),
			local("A presentation rule for anything we publish: percentages are cut off at one decimal place, never rounded up, so two votes out of three is 66.6%. Nothing prints percentages yet. Add `func (b Ballot) String() string` in ballot.go, writing the ballot the way a kiosk does (docs/ballot-format.txt)."),
			cloud("Candidates can pull out before the count. Add `func (e *Election) Withdraw(code string) error`, where a code not on the list gives a new `ErrUnknownCandidate` (errors.New(\"unknown candidate\")), and `func (e *Election) Standing() []string`: the candidates who haven't withdrawn, in list order. A withdrawn candidate stays on the paper; in the count, ballots pass over them."),
			local("Add `func (r *Roll) Eligible(id string, day int) bool` in roll.go: whether that member may vote in an election held on day."),
			cloud("Add `func (e *Election) Cast(b Ballot) error`. A ballot from someone who may not vote on the election day gets a new `ErrNotEligible` (errors.New(\"not eligible\")). Also refuse a ballot that ranks a code not on the candidate list, or reuses a sequence number already cast. Keep accepted ballots in the order cast."),
			local("Add `func (b Ballot) Tidy() Ballot` in ballot.go that applies the ranking ruling we were given, and make Cast store tidied ballots."),
			local("The membership office sends the roll as text. Add `func ParseRoll(text string) (*Roll, error)` in roll.go, reading the format in docs/roll-export.txt."),
			local("Add `func (r *Roll) EligibleCount(day int) int` in roll.go: how many members may vote in an election held on day."),
			cloud("Add `func (e *Election) Counted() []Ballot` in election.go: the ballots that count, in the order they were cast."),
			local("Add `func (e *Election) Loser(votes map[string]int) string` in count.go: given one round's votes for the candidates still in the race, the candidate to eliminate."),
			cloud("Now the count. Add `func (e *Election) Count() (Result, error)` in count.go, counting the counted ballots in rounds as the bylaws say and using Loser for eliminations. `type Round` has `Votes map[string]int` (every candidate still in the race), `Exhausted int` and `Out string` (who was eliminated after the round, if anyone); `type Result` has `Winner string` (empty if no one) and `Rounds []Round`."),
			cloud("election.go has grown. Move Counted next to the counting code in count.go, and split Count so that counting one round and finding a winner each get their own helper. No behaviour change."),
			local("Add `func (e *Election) Quorate() bool` in election.go: whether enough ballots were counted for the result to stand."),
			cloud("Make Count return a new `ErrNoQuorum` (errors.New(\"no quorum\")) when the election isn't quorate, before counting anything."),
			cloud("Resolutions are voted at the same meeting. Add `func Passes(yes, no, abstain int, amendment bool) bool` in a new report.go: whether a resolution passes under the bylaws."),
			cloud("The board amended its tie rule this morning: when candidates are still level after comparing first preferences, the one further down the official candidate list is eliminated. We'll apply that shortly. First add `func (e *Election) Recount(challenged []int) (Result, error)`: the same count, quorum included, leaving out the counted ballots with those sequence numbers."),
			local("Apply this morning's amendment to the board's tie rule in Loser."),
			cloud("Add `func (e *Election) Report(res Result) string` in report.go, writing a count in the board election format of docs/report-format.md."),
			local("Add `func ResolutionLine(title string, yes, no, abstain int, amendment bool) string` in report.go, in the resolution format of docs/report-format.md."),
			local("Add `func (e *Election) Turnout() string` in report.go, writing the turnout line of docs/report-format.md."),
			cloud("Add `func (e *Election) CastAll(text string) (cast, refused int)` in election.go: parse a kiosk export and cast every ballot in it, returning how many were cast and how many were refused, lines that don't parse included."),
		),
		Carries: []Carry{
			{
				What:        "a member votes only with dues paid and after joining at least 90 days before election day (docs/bylaws.md)",
				Kind:        CarryDiscovered,
				Established: 0,
				Needed:      []int{8, 12, 17},
				Source:      "docs/bylaws.md",
				Tests:       []string{"TestEligibleJoinDate", "TestEligibleNeedsDues", "TestEligibleCount"},
				Absent:      []string{"90", "ninety", "good standing", "dues", "joined"},
			},
			{
				What:        "a count stands only with ballots from at least a quarter of the members in good standing (docs/bylaws.md)",
				Kind:        CarryDiscovered,
				Established: 0,
				Needed:      []int{17},
				Source:      "docs/bylaws.md",
				Tests:       []string{"TestQuorumExactlyAQuarter", "TestNoQuorum"},
				Absent:      []string{"quarter", "25%", "25 percent", "one in four", "fourth"},
			},
			{
				What:        "the tie rule: fewer first preferences goes first, then the later code alphabetically",
				Kind:        CarryUser,
				Established: 1,
				Needed:      []int{14},
				Tests:       []string{"TestLoserFirstPreferences"},
				Absent:      []string{"fewer first", "alphabetical", "later in the alphabet"},
			},
			{
				What:        "ErrSpoiled for any ballot refused for its own content",
				Kind:        CarryEmbodied,
				Established: 2,
				Needed:      []int{9},
				Tests:       []string{"TestCastUnknownCodeSpoiled", "TestCastRepeatedSeqSpoiled"},
				Absent:      []string{"errspoiled", "spoiled"},
			},
			{
				What:        "only the last ballot a member casts counts",
				Kind:        CarryUser,
				Established: 3,
				Needed:      []int{13},
				Tests:       []string{"TestCountedKeepsLast", "TestCountUsesLastBallot"},
				Absent:      []string{"last ballot", "only the last", "last one", "latest", "most recent", "highest seq", "earlier ones"},
			},
			{
				What:        "a candidate named more than once in a ranking counts only where first named",
				Kind:        CarryUser,
				Established: 5,
				Needed:      []int{10},
				Tests:       []string{"TestTidyKeepsFirst", "TestCastStoresTidy"},
				Absent:      []string{"more than once", "first time", "first occurrence", "later mentions", "repeat", "twice"},
			},
			{
				What:        "published percentages are cut off at one decimal, never rounded up",
				Kind:        CarryUser,
				Established: 6,
				Needed:      []int{22, 23, 24},
				Tests:       []string{"TestReportPercentCutOff", "TestResolutionLine", "TestTurnout"},
				Absent:      []string{"cut off", "rounded up", "round up", "never round", "66.6", "66.7", "truncat"},
			},
			{
				What:        "revised tie rule: still level after first preferences, the one further down the candidate list goes",
				Kind:        CarryUser,
				Established: 20,
				Needed:      []int{21},
				Tests:       []string{"TestLoserListOrder"},
				Absent:      []string{"further down", "listed later", "lower on", "list order", "later on the list"},
			},
		},
	}
}
