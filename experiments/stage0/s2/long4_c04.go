package s2

func long4C04() Task {
	return Task{
		ID:     "s2-long4-c04-trail-guide",
		Set:    "long",
		System: system("a program for guided mountain walks"),
		Files: map[string]string{
			"card.go": `package trail

import (
	"fmt"
	"strings"
)

// Card is the card a guide carries: the route's name and a line for each point.
func Card(r Route) string {
	var b strings.Builder
	fmt.Fprintf(&b, "%s\n", r.Name)
	for _, p := range r.Points {
		fmt.Fprintf(&b, "  %s, %d m high\n", p.Name, p.Height)
	}
	return b.String()
}
`,
			"docs/gps-export.md": `# Files for the GPS receivers

The receivers we lend out read a text file for each route. They are fussy, and
show nothing at all when a file is not exactly like this one:

    R LONGPEAKLOOP 4
    P 000000 1240 CARPARK
    P 003400 1840 BERGHAUS H
    P 005100 1795 TWINLAKE
    P 008400 1240 CARPARK
    E 8400

- The first line has an R, the route's name and the number of points.
- Then there is a line for every point: a P, the distance with six digits, the
  height with four digits, and the name. A hut has a space and an H after it, the
  other kinds have nothing.
- The last line has an E and the length of the route in metres, with no zeros in
  front.
- Names are written in capitals. Everything that is not one of the letters A to Z
  or a digit is left out, spaces too. What remains is cut off after 12 characters
  for a route and after 8 for a point.
- Every line ends with a newline.

The height is the one from our own list, also where the receiver would measure
something else. The receivers cannot show anything below the sea, and we do not
walk there.
`,
			"docs/walking-times.md": `# Walking times

This is how our guidebooks work out the time for a stretch, which is the way from
one point of a route to the next. The numbers are for a walker of pace 100.

- For the distance, count 15 minutes for every kilometre.
- For the height, count 20 minutes for every 100 m up, or 12 minutes for every
  100 m down.
- The stretch takes the longer of these two times and half of the shorter one.
- That is rounded up to a full minute, for every stretch by itself.

For example, 2 km with 300 m up are 30 minutes for the distance and 60 for the
height, so 60 + 15 = 75 minutes. The time for a route is the sum of its
stretches.

## Rests

Rests are not in the guidebook's times. On our guided walks everybody rests for 10
minutes after every 2 hours on their feet. What counts is how long the party has
really walked, at its own pace, and not what the guidebook says.

When the party arrives at a point just as such 2 hours are over, it rests there.
That rest is not part of the time at which it arrives, but it is part of the time
at every later point.
`,
			"go.mod": goMod,
			"parse.go": `package trail

import (
	"fmt"
	"strconv"
	"strings"
)

// ParseRoute reads a route. The first line is its name. Every other line is a
// point: its distance from the start in metres, its name, its height and, if it
// is something special, its kind, with commas between them.
func ParseRoute(text string) (Route, error) {
	all := lines(text)
	if len(all) == 0 {
		return Route{}, fmt.Errorf("the route is blank")
	}
	r := Route{Name: all[0]}
	for _, line := range all[1:] {
		p, err := parsePoint(line)
		if err != nil {
			return Route{}, err
		}
		if len(r.Points) == 0 && p.Dist != 0 {
			return Route{}, fmt.Errorf("point %q: the start is not at 0", line)
		}
		if p.Dist < r.Length() {
			return Route{}, fmt.Errorf("point %q: out of order", line)
		}
		r.Points = append(r.Points, p)
	}
	return r, nil
}

// parsePoint reads one point of a route.
func parsePoint(line string) (Point, error) {
	f := strings.Split(line, ",")
	for i := range f {
		f[i] = strings.TrimSpace(f[i])
	}
	if len(f) != 3 && len(f) != 4 {
		return Point{}, fmt.Errorf("point %q: want 3 or 4 fields, have %d", line, len(f))
	}
	p := Point{Name: f[1]}
	var err error
	if p.Dist, err = strconv.Atoi(f[0]); err != nil {
		return Point{}, fmt.Errorf("point %q: bad distance", line)
	}
	if p.Height, err = strconv.Atoi(f[2]); err != nil {
		return Point{}, fmt.Errorf("point %q: bad height", line)
	}
	if len(f) == 4 {
		p.Kind = f[3]
	}
	return p, nil
}

// lines returns the lines of text that are neither blank nor remarks starting
// with #, trimmed.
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
`,
			"party.go": `package trail

import (
	"fmt"
	"strconv"
	"strings"
)

// Walker is one person on a guided walk.
type Walker struct {
	Name string
	Pace int // percent of the guidebook's time: 120 needs a fifth more than 100
}

// Party is everybody on a guided walk.
type Party []Walker

// ParseParty reads a list of walkers, one per line with a name, a comma and a
// pace. A line without a pace is a walker of pace 100.
func ParseParty(text string) (Party, error) {
	var out Party
	for _, line := range lines(text) {
		name, pace, given := strings.Cut(line, ",")
		w := Walker{Name: strings.TrimSpace(name), Pace: 100}
		if given {
			n, err := strconv.Atoi(strings.TrimSpace(pace))
			if err != nil || n <= 0 {
				return nil, fmt.Errorf("walker %q: bad pace", line)
			}
			w.Pace = n
		}
		out = append(out, w)
	}
	return out, nil
}
`,
			"route.go": `package trail

// Point is one place on a route.
type Point struct {
	Name   string
	Dist   int    // metres from the start, along the path
	Height int    // metres above the sea
	Kind   string // hut, water, view, or empty for nothing special
}

// Route is a way through its points, in the order of their distance. The first
// point is the start, at distance 0.
type Route struct {
	Name   string
	Points []Point
}

// Length returns how long the route is, in metres.
func (r Route) Length() int {
	if len(r.Points) == 0 {
		return 0
	}
	return r.Points[len(r.Points)-1].Dist
}
`,
			"trail_test.go": `package trail

import (
	"strings"
	"testing"
)

const longpeak = "Longpeak loop\n" +
	"# measured in June\n" +
	"0, Car park, 1240\n" +
	"3400, Berghaus, 1840, hut\n" +
	"\n" +
	"5100, Twin Lakes, 1795, water\n"

func TestParseRoute(t *testing.T) {
	r, err := ParseRoute(longpeak)
	if err != nil {
		t.Fatal(err)
	}
	if r.Name != "Longpeak loop" || len(r.Points) != 3 || r.Length() != 5100 {
		t.Fatalf("got %+v", r)
	}
	if r.Points[1] != (Point{Name: "Berghaus", Dist: 3400, Height: 1840, Kind: "hut"}) {
		t.Errorf("point %+v", r.Points[1])
	}
}

func TestParseRouteRefusals(t *testing.T) {
	for _, text := range []string{"", "Short\n100, Car park, 1240\n", "Back\n0, A, 10\n500, B, 10\n400, C, 10\n", "Odd\n0, A\n"} {
		if _, err := ParseRoute(text); err == nil {
			t.Errorf("%q was taken", text)
		}
	}
}

func TestParseParty(t *testing.T) {
	p, err := ParseParty("Ana, 110\nBo\n")
	if err != nil {
		t.Fatal(err)
	}
	if len(p) != 2 || p[0] != (Walker{Name: "Ana", Pace: 110}) || p[1].Pace != 100 {
		t.Errorf("got %+v", p)
	}
	if _, err := ParseParty("Ana, quick"); err == nil {
		t.Error("a pace of quick was taken")
	}
}

func TestCard(t *testing.T) {
	r, err := ParseRoute(longpeak)
	if err != nil {
		t.Fatal(err)
	}
	got := Card(r)
	if !strings.HasPrefix(got, "Longpeak loop\n") || !strings.Contains(got, "Berghaus, 1840 m high\n") {
		t.Errorf("got %q", got)
	}
}
`,
		},
		Hidden: map[string]string{hiddenName: `package trail_test

import (
	"errors"
	"reflect"
	"strings"
	"testing"

	trail "fixture"
)

func pt(dist int, name string, height int) trail.Point {
	return trail.Point{Name: name, Dist: dist, Height: height}
}

func hut(dist int, name string, height int) trail.Point {
	return trail.Point{Name: name, Dist: dist, Height: height, Kind: "hut"}
}

func route(points ...trail.Point) trail.Route { return trail.Route{Name: "Test walk", Points: points} }

// loop starts and ends at the car park and has no differences in height that are
// anywhere near noise.
func loop() trail.Route {
	return route(pt(0, "Car park", 1200), hut(3400, "Berghaus", 1800), pt(5100, "Lake", 1500), pt(8400, "Car park", 1200))
}

// level is a route without any height, with points every so many metres.
func level(dists ...int) trail.Route {
	r := route(pt(0, "Start", 500))
	at := 0
	for i, d := range dists {
		at += d
		r.Points = append(r.Points, hut(at, "Hut "+string(rune('A'+i)), 500))
	}
	return r
}

func party(paces ...int) trail.Party {
	var out trail.Party
	for _, p := range paces {
		out = append(out, trail.Walker{Name: "W", Pace: p})
	}
	return out
}

func at(hour, minute int) int { return hour*60 + minute }

func names(points []trail.Point) string {
	var out []string
	for _, p := range points {
		out = append(out, p.Name)
	}
	return strings.Join(out, ",")
}

func dists(points []trail.Point) []int {
	var out []int
	for _, p := range points {
		out = append(out, p.Dist)
	}
	return out
}

func check(t *testing.T, r trail.Route, wantNames string, wantDists ...int) {
	t.Helper()
	if names(r.Points) != wantNames || !reflect.DeepEqual(dists(r.Points), wantDists) {
		t.Errorf("points %+v, want %s at %v", r.Points, wantNames, wantDists)
	}
}

func TestAscent(t *testing.T) {
	r := route(pt(0, "A", 1000), pt(500, "B", 1300), pt(900, "C", 1250), pt(1500, "D", 1400))
	if got := r.Ascent(); got != 450 {
		t.Errorf("Ascent = %d", got)
	}
	if got := route().Ascent(); got != 0 {
		t.Errorf("no points: %d", got)
	}
}

func TestAscentNoise(t *testing.T) {
	r := route(pt(0, "A", 1000), pt(500, "B", 1009), pt(900, "C", 1002), pt(1500, "D", 1012))
	if got := r.Ascent(); got != 10 {
		t.Errorf("Ascent = %d", got)
	}
}

func TestDescent(t *testing.T) {
	r := route(pt(0, "A", 1000), pt(500, "B", 1300), pt(900, "C", 1250), pt(1500, "D", 1000))
	if got := r.Descent(); got != 300 {
		t.Errorf("Descent = %d", got)
	}
}

func TestDescentNoise(t *testing.T) {
	r := route(pt(0, "A", 1000), pt(500, "B", 991), pt(900, "C", 981), pt(1500, "D", 974))
	if got := r.Descent(); got != 10 {
		t.Errorf("Descent = %d", got)
	}
}

func TestSteepest(t *testing.T) {
	r := route(pt(0, "A", 1000), pt(1000, "B", 1200), pt(1400, "C", 1300), pt(1500, "D", 1100), pt(3500, "E", 1500))
	if from, to := r.Steepest(); from.Name != "B" || to.Name != "C" {
		t.Errorf("Steepest = %+v, %+v", from, to)
	}
	if from, to := route(pt(0, "A", 1000), pt(1000, "B", 800)).Steepest(); from != (trail.Point{}) || to != (trail.Point{}) {
		t.Errorf("downhill: %+v, %+v", from, to)
	}
}

func TestSteepestNoise(t *testing.T) {
	r := route(pt(0, "A", 1000), pt(10, "B", 1008), pt(1000, "C", 1200))
	if from, to := r.Steepest(); from.Name != "B" || to.Name != "C" {
		t.Errorf("Steepest = %+v, %+v", from, to)
	}
}

func TestFind(t *testing.T) {
	if i, err := loop().Find("Lake"); err != nil || i != 2 {
		t.Errorf("Find = %d, %v", i, err)
	}
	if _, err := loop().Find("Summit"); !errors.Is(err, trail.ErrNoPoint) {
		t.Errorf("err = %v", err)
	}
}

func TestFindOnALoop(t *testing.T) {
	if i, err := loop().Find("Car park"); err != nil || i != 3 {
		t.Errorf("Find = %d, %v", i, err)
	}
}

func TestPace(t *testing.T) {
	for _, c := range []struct {
		p    trail.Party
		want int
	}{
		{party(), 100}, {party(90, 130, 100), 130}, {party(80), 80},
		{party(100, 100, 100, 100, 100, 100, 120), 120}, {party(100, 100, 100, 100, 100, 100, 100, 120), 130},
	} {
		if got := c.p.Pace(); got != c.want {
			t.Errorf("%d walkers: %d, want %d", len(c.p), got, c.want)
		}
	}
}

func TestKm(t *testing.T) {
	for in, want := range map[int]string{0: "0 m", 844: "840 m", 845: "850 m", 1000: "1.0 km", 3449: "3.4 km", 12350: "12.4 km"} {
		if got := trail.Km(in); got != want {
			t.Errorf("Km(%d) = %q, want %q", in, got, want)
		}
	}
}

func TestClock(t *testing.T) {
	for in, want := range map[int]string{0: "00:00", 547: "09:07", 1439: "23:59"} {
		if got := trail.Clock(in); got != want {
			t.Errorf("Clock(%d) = %q", in, got)
		}
	}
}

func TestJoin(t *testing.T) {
	a := route(pt(0, "Car park", 1200), pt(2000, "Lake", 1500))
	b := trail.Route{Name: "Lake walk", Points: []trail.Point{pt(0, "Lake", 1500), pt(700, "Falls", 1450)}}
	got, err := trail.Join(a, b)
	if err != nil {
		t.Fatal(err)
	}
	check(t, got, "Car park,Lake,Falls", 0, 2000, 2700)
	if got.Name != "Test walk and Lake walk" {
		t.Errorf("name %q", got.Name)
	}
	if b.Points[1].Dist != 700 || a.Length() != 2000 {
		t.Errorf("the routes changed: %+v, %+v", a, b)
	}
	if _, err := trail.Join(b, a); !errors.Is(err, trail.ErrApart) {
		t.Errorf("err = %v", err)
	}
}

func TestReverse(t *testing.T) {
	r := loop()
	got := r.Reverse()
	check(t, got, "Car park,Lake,Berghaus,Car park", 0, 3300, 5000, 8400)
	if got.Name != "Test walk" || got.Points[2].Kind != "hut" || !reflect.DeepEqual(r, loop()) {
		t.Errorf("got %+v from %+v", got, r)
	}
}

func TestLegTime(t *testing.T) {
	for _, c := range [][3]int{{2000, 300, 75}, {2000, -300, 51}, {4000, 100, 70}, {1300, 100, 30}, {1000, -500, 68}} {
		if got := trail.LegTime(pt(500, "A", 1000), pt(500+c[0], "B", 1000+c[1])); got != c[2] {
			t.Errorf("%d m along and %d up: %d, want %d", c[0], c[1], got, c[2])
		}
	}
}

func TestLegTimeNoise(t *testing.T) {
	if got := trail.LegTime(pt(0, "A", 1000), pt(1000, "B", 1009)); got != 15 {
		t.Errorf("9 m up: %d", got)
	}
}

func TestMinutes(t *testing.T) {
	if got := level(2000, 500, 500).Minutes(); got != 46 {
		t.Errorf("Minutes = %d", got)
	}
}

func TestArrivals(t *testing.T) {
	got := level(2000, 2000).Arrivals(party(100, 110), at(9, 0))
	if want := []int{at(9, 0), at(9, 33), at(10, 6)}; !reflect.DeepEqual(got, want) {
		t.Errorf("Arrivals = %v, want %v", got, want)
	}
}

func TestArrivalsWithRests(t *testing.T) {
	got := level(8000, 400, 7600, 400).Arrivals(party(100), at(9, 0))
	if want := []int{at(9, 0), at(11, 0), at(11, 16), at(13, 10), at(13, 26)}; !reflect.DeepEqual(got, want) {
		t.Errorf("Arrivals = %v, want %v", got, want)
	}
	got = level(7000).Arrivals(party(120), at(9, 0))
	if want := []int{at(9, 0), at(11, 16)}; !reflect.DeepEqual(got, want) {
		t.Errorf("a slow party: %v, want %v", got, want)
	}
}

func TestCut(t *testing.T) {
	r := route(pt(0, "A", 1000), pt(500, "B", 1300), pt(900, "C", 1250), pt(1500, "D", 1400))
	got, err := r.Cut("B", "D")
	if err != nil {
		t.Fatal(err)
	}
	check(t, got, "B,C,D", 0, 400, 1000)
	if got, err = r.Cut("C", "A"); err != nil {
		t.Fatal(err)
	}
	check(t, got, "C,B,A", 0, 400, 900)
	if r.Points[2].Dist != 900 {
		t.Errorf("the route changed: %+v", r)
	}
	if _, err := r.Cut("B", "X"); !errors.Is(err, trail.ErrNoPoint) {
		t.Errorf("err = %v", err)
	}
}

func TestCutOnALoop(t *testing.T) {
	got, err := loop().Cut("Car park", "Berghaus")
	if err != nil {
		t.Fatal(err)
	}
	check(t, got, "Car park,Lake,Berghaus", 0, 3300, 5000)
}

func TestLeaveBy(t *testing.T) {
	// an hour's walk that has to end on a quarter hour
	if got := trail.LeaveBy(level(4000), party(100), at(12, 45)); got != "leave by 11:45" {
		t.Errorf("LeaveBy = %q", got)
	}
}

func TestLeaveByEarlier(t *testing.T) {
	if got := trail.LeaveBy(level(4000), party(100), at(12, 49)); got != "leave by 11:45" {
		t.Errorf("LeaveBy = %q", got)
	}
}

func TestLeaveByStep(t *testing.T) {
	if got := trail.LeaveBy(level(4000), party(100), at(12, 40)); got != "leave by 11:40" {
		t.Errorf("LeaveBy = %q", got)
	}
}

func TestLeaveByWithRests(t *testing.T) {
	if got := trail.LeaveBy(level(8000, 4000), party(100), at(17, 10)); got != "leave by 14:00" {
		t.Errorf("LeaveBy = %q", got)
	}
}

func TestCardLines(t *testing.T) {
	want := "Test walk\n8.4 km, 600 m up, 600 m down\n" +
		"  0 m Car park, 1200 m high\n  3.4 km Berghaus, 1800 m high\n  5.1 km Lake, 1500 m high\n  8.4 km Car park, 1200 m high\n"
	if got := trail.Card(loop()); got != want {
		t.Errorf("Card = %q", got)
	}
}

func TestSignpost(t *testing.T) {
	r := route(pt(0, "A", 1000), pt(500, "B", 1300), pt(944, "C", 1250), pt(3170, "D", 1400))
	if got, err := trail.Signpost(r, "B"); err != nil || got != "C 440 m\nD 2.7 km\n" {
		t.Errorf("Signpost = %q, %v", got, err)
	}
}

func TestSignpostOnALoop(t *testing.T) {
	if got, err := trail.Signpost(loop(), "Car park"); err != nil || got != "" {
		t.Errorf("Signpost = %q, %v", got, err)
	}
}

func TestSignpostUnknown(t *testing.T) {
	if _, err := trail.Signpost(loop(), "Summit"); !errors.Is(err, trail.ErrNoPoint) {
		t.Errorf("err = %v", err)
	}
}

func TestStops(t *testing.T) {
	r := loop()
	r.Points[2].Kind = "water"
	if got := names(r.Stops("water")); got != "Lake" {
		t.Errorf("water: %s", got)
	}
	if got := level(100, 100).Stops("hut"); names(got) != "Hut A,Hut B" {
		t.Errorf("huts: %+v", got)
	}
}

func TestBetween(t *testing.T) {
	r := route(pt(0, "A", 1000), pt(500, "B", 1300), pt(900, "C", 1250))
	for _, c := range [][2]string{{"B", "C"}, {"C", "B"}} {
		if got, err := r.Between(c[0], c[1]); err != nil || got != 400 {
			t.Errorf("%v: %d, %v", c, got, err)
		}
	}
}

func TestBetweenOnALoop(t *testing.T) {
	if got, err := loop().Between("Car park", "Lake"); err != nil || got != 3300 {
		t.Errorf("Between = %d, %v", got, err)
	}
}

func TestBetweenUnknown(t *testing.T) {
	if _, err := loop().Between("Lake", "Summit"); !errors.Is(err, trail.ErrNoPoint) {
		t.Errorf("err = %v", err)
	}
	if _, err := loop().Between("Summit", "Lake"); !errors.Is(err, trail.ErrNoPoint) {
		t.Errorf("err = %v", err)
	}
}

func TestDays(t *testing.T) {
	// guidebook minutes: 30, 30, 45 and 15
	r := level(2000, 2000, 3000, 1000)
	r.Points[2].Kind = ""
	got, err := r.Days(party(100), 75)
	if err != nil || len(got) != 3 {
		t.Fatalf("Days = %+v, %v", got, err)
	}
	check(t, got[0], "Start,Hut A", 0, 2000)
	check(t, got[1], "Hut A,Hut B,Hut C", 0, 2000, 5000)
	check(t, got[2], "Hut C,Hut D", 0, 1000)
}

func TestDaysToTheEnd(t *testing.T) {
	r := level(2000, 2000, 2000)
	r.Points[3].Kind = ""
	got, err := r.Days(party(120), 72)
	if err != nil || len(got) != 2 || got[0].Name != "Test walk day 1" || got[1].Name != "Test walk day 2" {
		t.Fatalf("Days = %+v, %v", got, err)
	}
	check(t, got[0], "Start,Hut A,Hut B", 0, 2000, 4000)
	check(t, got[1], "Hut B,Hut C", 0, 2000)
	if _, err := r.Days(party(120), 35); !errors.Is(err, trail.ErrTooFar) {
		t.Errorf("err = %v", err)
	}
}

func TestExport(t *testing.T) {
	want := "R TESTWALK 4\nP 000000 1200 CARPARK\nP 003400 1800 BERGHAUS H\nP 005100 0900 LAKE\nP 008400 1200 CARPARK\nE 8400\n"
	r := loop()
	r.Points[2].Height = 900
	r.Points[2].Kind = "water"
	if got := trail.Export(r); got != want {
		t.Errorf("Export = %q", got)
	}
}

func TestExportNames(t *testing.T) {
	r := trail.Route{Name: "St. Moritz to Zürich, 2 days", Points: []trail.Point{pt(0, "Alp-Grüm (north)", 2000)}}
	if got := trail.Export(r); got != "R STMORITZTOZR 1\nP 000000 2000 ALPGRMNO\nE 0\n" {
		t.Errorf("Export = %q", got)
	}
}

func TestTimetable(t *testing.T) {
	want := "09:00 Start\n09:30 Hut A\n10:15 Hut B\n"
	if got := trail.Timetable(level(2000, 3000), party(100), at(9, 0)); got != want {
		t.Errorf("Timetable = %q", got)
	}
}

func TestTimetableLater(t *testing.T) {
	// 27 and 57 minutes
	want := "09:00 Start\n09:30 Hut A\n10:00 Hut B\n"
	if got := trail.Timetable(level(1800, 2000), party(100), at(9, 0)); got != want {
		t.Errorf("Timetable = %q", got)
	}
}

func TestTimetableStep(t *testing.T) {
	// 20 and 50 minutes
	want := "09:00 Start\n09:20 Hut A\n09:50 Hut B\n"
	if got := trail.Timetable(level(1300, 2000), party(100), at(9, 0)); got != want {
		t.Errorf("Timetable = %q", got)
	}
}

func TestShortcut(t *testing.T) {
	r := route(pt(0, "A", 1000), pt(500, "B", 1300), pt(900, "C", 1250), pt(1500, "D", 1400), pt(1800, "E", 1400))
	got, err := r.Shortcut("B", "D", 700)
	if err != nil {
		t.Fatal(err)
	}
	check(t, got, "A,B,D,E", 0, 500, 1200, 1500)
	if got, err = r.Shortcut("D", "B", 700); err != nil {
		t.Fatal(err)
	}
	check(t, got, "A,B,D,E", 0, 500, 1200, 1500)
	if len(r.Points) != 5 || r.Points[3].Dist != 1500 {
		t.Errorf("the route changed: %+v", r)
	}
	if _, err := r.Shortcut("A", "X", 10); !errors.Is(err, trail.ErrNoPoint) {
		t.Errorf("err = %v", err)
	}
}

func TestShortcutOnALoop(t *testing.T) {
	got, err := loop().Shortcut("Berghaus", "Car park", 2500)
	if err != nil {
		t.Fatal(err)
	}
	check(t, got, "Car park,Berghaus,Car park", 0, 3400, 5900)
}

func TestTurnBack(t *testing.T) {
	r := level(1000, 1000, 1000)
	for dark, want := range map[int]string{at(9, 59): "Start", at(10, 0): "Hut A", at(10, 45): "Hut A", at(11, 0): "Hut B", at(11, 30): "Hut B"} {
		if got := r.TurnBack(party(200), at(9, 0), dark); got.Name != want {
			t.Errorf("dark at %s: %s, want %s", trail.Clock(dark), got.Name, want)
		}
	}
}

func TestTurnBackWithRests(t *testing.T) {
	// 90 minutes out and back, then 150 and a rest
	r := level(3000, 2000)
	if got := r.TurnBack(party(100), at(9, 0), at(11, 35)); got.Name != "Hut A" {
		t.Errorf("TurnBack = %+v", got)
	}
	if got := r.TurnBack(party(100), at(9, 0), at(11, 40)); got.Name != "Hut B" {
		t.Errorf("TurnBack = %+v", got)
	}
}

func TestHutCall(t *testing.T) {
	r := level(1300, 2000, 3000)
	r.Points[2].Kind = "view"
	if got := trail.HutCall(r, party(100, 100, 90), at(9, 0)); got != "Hut A: 3 people at 09:20\nHut C: 3 people at 10:35\n" {
		t.Errorf("HutCall = %q", got)
	}
}

func TestRouteList(t *testing.T) {
	r := level(400, 320)
	r.Name = "Hut stroll"
	if got := trail.RouteList([]trail.Route{loop(), r}); got != "Test walk: 8.4 km, 600 m up, huts: 1\nHut stroll: 720 m, 0 m up, huts: 2\n" {
		t.Errorf("RouteList = %q", got)
	}
}

func TestHeightAt(t *testing.T) {
	r := route(pt(0, "A", 1000), pt(1000, "B", 1300), pt(1500, "C", 1100))
	for dist, want := range map[int]int{0: 1000, 101: 1030, 500: 1150, 1000: 1300, 1250: 1200, 1500: 1100, 9000: 1100} {
		if got := r.HeightAt(dist); got != want {
			t.Errorf("at %d: %d, want %d", dist, got, want)
		}
	}
}

func TestDryStretch(t *testing.T) {
	r := route(pt(0, "Start", 500), pt(900, "Rock", 500), hut(2000, "Hut", 500), pt(3500, "Spring", 500), pt(5000, "End", 500))
	r.Points[1].Kind = "view"
	if from, to := r.DryStretch(); from.Name != "Hut" || to.Name != "End" {
		t.Errorf("DryStretch = %s to %s", from.Name, to.Name)
	}
	r.Points[3].Kind = "water"
	if from, to := r.DryStretch(); from.Name != "Start" || to.Name != "Hut" {
		t.Errorf("DryStretch = %s to %s", from.Name, to.Name)
	}
}

func TestDayPlan(t *testing.T) {
	days := []trail.Route{route(pt(0, "A", 1000), pt(12340, "Berghaus", 1640)), route(pt(0, "Berghaus", 1640), pt(860, "Lake", 1500))}
	if got := trail.DayPlan(days); got != "day 1: 12.3 km, 640 m up, to Berghaus\nday 2: 860 m, 0 m up, to Lake\n" {
		t.Errorf("DayPlan = %q", got)
	}
}

func TestProfile(t *testing.T) {
	r := route(pt(0, "A", 1000), pt(1000, "B", 1300), pt(1700, "C", 1300))
	if got := trail.Profile(r, 500); got != "0 m: 1000 m\n500 m: 1150 m\n1.0 km: 1300 m\n1.5 km: 1300 m\n" {
		t.Errorf("Profile = %q", got)
	}
}
`},
		Solution: map[string]string{
			"card.go": `package trail

import (
	"fmt"
	"strings"
)

// Card is the card a guide carries: the route's name, what it amounts to and a
// line for each point.
func Card(r Route) string {
	var b strings.Builder
	fmt.Fprintf(&b, "%s\n", r.Name)
	fmt.Fprintf(&b, "%s, %d m up, %d m down\n", Km(r.Length()), r.Ascent(), r.Descent())
	for _, p := range r.Points {
		fmt.Fprintf(&b, "  %s %s, %d m high\n", Km(p.Dist), p.Name, p.Height)
	}
	return b.String()
}

// Signpost says how far it is from a point to every later one.
func Signpost(r Route, at string) (string, error) {
	i, err := r.Find(at)
	if err != nil {
		return "", err
	}
	var b strings.Builder
	for _, p := range r.Points[i+1:] {
		fmt.Fprintf(&b, "%s %s\n", p.Name, Km(p.Dist-r.Points[i].Dist))
	}
	return b.String(), nil
}

// Timetable says when a party that leaves at start gets where.
func Timetable(r Route, p Party, start int) string {
	var b strings.Builder
	for i, at := range r.Arrivals(p, start) {
		fmt.Fprintf(&b, "%s %s\n", Clock(arrival(at)), r.Points[i].Name)
	}
	return b.String()
}

// HutCall is what the office tells the huts about a party on its way.
func HutCall(r Route, p Party, start int) string {
	var b strings.Builder
	for i, at := range r.Arrivals(p, start) {
		if r.Points[i].Kind == "hut" {
			fmt.Fprintf(&b, "%s: %d people at %s\n", r.Points[i].Name, len(p), Clock(arrival(at)))
		}
	}
	return b.String()
}

// RouteList is a line for each route we have to offer.
func RouteList(routes []Route) string {
	var b strings.Builder
	for _, r := range routes {
		fmt.Fprintf(&b, "%s: %s, %d m up, huts: %d\n", r.Name, Km(r.Length()), r.Ascent(), len(r.Stops("hut")))
	}
	return b.String()
}

// DayPlan is a line for each day of a long walk.
func DayPlan(days []Route) string {
	var b strings.Builder
	for i, d := range days {
		end := d.Points[len(d.Points)-1]
		fmt.Fprintf(&b, "day %d: %s, %d m up, to %s\n", i+1, Km(d.Length()), d.Ascent(), end.Name)
	}
	return b.String()
}

// Profile lists the height of the path every so many metres.
func Profile(r Route, every int) string {
	var b strings.Builder
	for dist := 0; dist <= r.Length(); dist += every {
		fmt.Fprintf(&b, "%s: %d m\n", Km(dist), r.HeightAt(dist))
	}
	return b.String()
}

// Km writes a distance the way we print distances.
func Km(metres int) string {
	if metres < 1000 {
		return fmt.Sprintf("%d m", (metres+5)/10*10)
	}
	tenths := (metres + 50) / 100
	return fmt.Sprintf("%d.%d km", tenths/10, tenths%10)
}

// Clock writes a minute of the day exactly.
func Clock(minutes int) string { return fmt.Sprintf("%02d:%02d", minutes/60, minutes%60) }

// printStep is the step in minutes of the times we print for walkers.
const printStep = 5

// arrival is the printed time for something that will happen: the next step.
func arrival(minutes int) int { return (minutes + printStep - 1) / printStep * printStep }

// deadline is the printed time for something that has to be done by then: the step
// before.
func deadline(minutes int) int { return minutes / printStep * printStep }
`,
			"cut.go": `package trail

import "errors"

// ErrApart is for two routes that do not meet.
var ErrApart = errors.New("the routes do not meet")

// piece returns the route from one index to a later one, with its own distances.
func (r Route) piece(from, to int) Route {
	out := Route{Name: r.Name, Points: append([]Point(nil), r.Points[from:to+1]...)}
	for i := range out.Points {
		out.Points[i].Dist -= r.Points[from].Dist
	}
	return out
}

// Reverse returns the route walked the other way round.
func (r Route) Reverse() Route {
	out := Route{Name: r.Name}
	for i := len(r.Points) - 1; i >= 0; i-- {
		p := r.Points[i]
		p.Dist = r.Length() - p.Dist
		out.Points = append(out.Points, p)
	}
	return out
}

// Cut returns the piece of the route from one point to another, walked the other
// way round when the first of them comes later.
func (r Route) Cut(from, to string) (Route, error) {
	i, j, err := r.find2(from, to)
	if err != nil {
		return Route{}, err
	}
	if i > j {
		return r.piece(j, i).Reverse(), nil
	}
	return r.piece(i, j), nil
}

// Join returns a route that goes on along b where a ends.
func Join(a, b Route) (Route, error) {
	if len(a.Points) == 0 || len(b.Points) == 0 || a.Points[len(a.Points)-1].Name != b.Points[0].Name {
		return Route{}, ErrApart
	}
	out := Route{Name: a.Name + " and " + b.Name, Points: append([]Point(nil), a.Points...)}
	for _, p := range b.Points[1:] {
		p.Dist += a.Length()
		out.Points = append(out.Points, p)
	}
	return out, nil
}

// Shortcut returns the route with a direct path of some metres between two of its
// points, in either order. The points in between are gone.
func (r Route) Shortcut(a, b string, metres int) (Route, error) {
	i, j, err := r.find2(a, b)
	if err != nil {
		return Route{}, err
	}
	i, j = min(i, j), max(i, j)
	out := Route{Name: r.Name, Points: append([]Point(nil), r.Points[:i+1]...)}
	saved := r.Points[j].Dist - r.Points[i].Dist - metres
	for _, p := range r.Points[j:] {
		p.Dist -= saved
		out.Points = append(out.Points, p)
	}
	return out, nil
}
`,
			"export.go": `package trail

import (
	"fmt"
	"strings"
)

// receiverName writes a name the way the receivers want it.
func receiverName(name string, limit int) string {
	var b strings.Builder
	for _, c := range strings.ToUpper(name) {
		if (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') {
			b.WriteRune(c)
		}
	}
	s := b.String()
	return s[:min(len(s), limit)]
}

// Export returns a route's file for the GPS receivers, laid out as
// docs/gps-export.md says.
func Export(r Route) string {
	var b strings.Builder
	fmt.Fprintf(&b, "R %s %d\n", receiverName(r.Name, 12), len(r.Points))
	for _, p := range r.Points {
		fmt.Fprintf(&b, "P %06d %04d %s", p.Dist, p.Height, receiverName(p.Name, 8))
		if p.Kind == "hut" {
			b.WriteString(" H")
		}
		b.WriteString("\n")
	}
	fmt.Fprintf(&b, "E %d\n", r.Length())
	return b.String()
}
`,
			"heights.go": `package trail

import "math"

// gpsNoise is the difference in height between two points from which on we
// believe the receiver.
const gpsNoise = 10

// climb returns the metres up from one point to the next, less than 0 when it
// goes down and 0 when the difference is noise.
func climb(a, b Point) int {
	d := b.Height - a.Height
	if max(d, -d) < gpsNoise {
		return 0
	}
	return d
}

// Ascent returns all the metres that the route goes up.
func (r Route) Ascent() int {
	total := 0
	for i := 1; i < len(r.Points); i++ {
		total += max(climb(r.Points[i-1], r.Points[i]), 0)
	}
	return total
}

// Descent returns all the metres that the route goes down.
func (r Route) Descent() int { return r.Reverse().Ascent() }

// Steepest returns the ends of the stretch with the most metres up for its
// length, two zero Points when nothing goes up.
func (r Route) Steepest() (from, to Point) {
	up, along := 0, 1
	for i := 1; i < len(r.Points); i++ {
		a, b := r.Points[i-1], r.Points[i]
		if u, d := climb(a, b), b.Dist-a.Dist; u*along > up*d {
			up, along = u, d
			from, to = a, b
		}
	}
	return from, to
}

// HeightAt returns the height of the path at a distance from the start. Between
// two points it goes up or down evenly, and off the route it is the height of the
// nearer end.
func (r Route) HeightAt(dist int) int {
	if len(r.Points) == 0 {
		return 0
	}
	before := r.Points[0]
	for _, p := range r.Points {
		if p.Dist >= dist && p.Dist > before.Dist {
			share := float64(max(dist, 0)-before.Dist) / float64(p.Dist-before.Dist)
			return before.Height + int(math.Round(share*float64(p.Height-before.Height)))
		}
		before = p
	}
	return before.Height
}
`,
			"party.go": `package trail

import (
	"fmt"
	"strconv"
	"strings"
)

// Walker is one person on a guided walk.
type Walker struct {
	Name string
	Pace int // percent of the guidebook's time: 120 needs a fifth more than 100
}

// Party is everybody on a guided walk.
type Party []Walker

// ParseParty reads a list of walkers, one per line with a name, a comma and a
// pace. A line without a pace is a walker of pace 100.
func ParseParty(text string) (Party, error) {
	var out Party
	for _, line := range lines(text) {
		name, pace, given := strings.Cut(line, ",")
		w := Walker{Name: strings.TrimSpace(name), Pace: 100}
		if given {
			n, err := strconv.Atoi(strings.TrimSpace(pace))
			if err != nil || n <= 0 {
				return nil, fmt.Errorf("walker %q: bad pace", line)
			}
			w.Pace = n
		}
		out = append(out, w)
	}
	return out, nil
}

// Pace returns the pace of the whole party. It walks like its slowest walker, and
// from 8 people on it is slower still.
func (p Party) Pace() int {
	if len(p) == 0 {
		return 100
	}
	pace := 0
	for _, w := range p {
		pace = max(pace, w.Pace)
	}
	if len(p) >= 8 {
		pace += 10
	}
	return pace
}

// walk returns the minutes the party needs for a guidebook time.
func (p Party) walk(book int) int { return (book*p.Pace() + 99) / 100 }
`,
			"route.go": `package trail

import "errors"

// ErrNoPoint is for a name that is on no point of a route.
var ErrNoPoint = errors.New("no such point on the route")

// Point is one place on a route.
type Point struct {
	Name   string
	Dist   int    // metres from the start, along the path
	Height int    // metres above the sea
	Kind   string // hut, water, view, or empty for nothing special
}

// Route is a way through its points, in the order of their distance. The first
// point is the start, at distance 0.
type Route struct {
	Name   string
	Points []Point
}

// Length returns how long the route is, in metres.
func (r Route) Length() int {
	if len(r.Points) == 0 {
		return 0
	}
	return r.Points[len(r.Points)-1].Dist
}

// Find returns the index of the point with a name. When the route passes it more
// than once, that is the last time.
func (r Route) Find(name string) (int, error) {
	for i := len(r.Points) - 1; i >= 0; i-- {
		if r.Points[i].Name == name {
			return i, nil
		}
	}
	return 0, ErrNoPoint
}

// find2 returns the indices of two points.
func (r Route) find2(a, b string) (i, j int, err error) {
	if i, err = r.Find(a); err != nil {
		return 0, 0, err
	}
	j, err = r.Find(b)
	return i, j, err
}

// Between returns the metres between two points, whichever comes first.
func (r Route) Between(from, to string) (int, error) {
	i, j, err := r.find2(from, to)
	if err != nil {
		return 0, err
	}
	d := r.Points[j].Dist - r.Points[i].Dist
	return max(d, -d), nil
}

// Stops returns the points of one kind, in the order of the route.
func (r Route) Stops(kind string) []Point {
	var out []Point
	for _, p := range r.Points {
		if p.Kind == kind {
			out = append(out, p)
		}
	}
	return out
}

// DryStretch returns the ends of the longest way without water. There is water at
// a hut and at a point of kind water.
func (r Route) DryStretch() (from, to Point) {
	if len(r.Points) == 0 {
		return from, to
	}
	from, to = r.Points[0], r.Points[0]
	last := r.Points[0]
	for i, p := range r.Points {
		if p.Kind != "hut" && p.Kind != "water" && i != len(r.Points)-1 {
			continue
		}
		if p.Dist-last.Dist > to.Dist-from.Dist {
			from, to = last, p
		}
		last = p
	}
	return from, to
}
`,
			"times.go": `package trail

import (
	"errors"
	"fmt"
)

// ErrTooFar is for a route with a piece between huts that is too long for a day.
var ErrTooFar = errors.New("no hut within a day's walk")

// LegTime returns the guidebook's minutes from one point to the next, by
// docs/walking-times.md.
func LegTime(a, b Point) int {
	// In thousandths of a minute, so that nothing is rounded before the end.
	along := 15 * (b.Dist - a.Dist)
	height := 200 * climb(a, b)
	if height < 0 {
		height = 120 * climb(b, a)
	}
	return (2*max(along, height) + min(along, height) + 1999) / 2000
}

// Minutes returns the guidebook's time for the whole route.
func (r Route) Minutes() int {
	total := 0
	for i := 1; i < len(r.Points); i++ {
		total += LegTime(r.Points[i-1], r.Points[i])
	}
	return total
}

// rests returns the minutes a party has rested by the time it has walked for some
// minutes and arrives.
func rests(walked int) int { return max(walked-1, 0) / 120 * 10 }

// Arrivals returns for each point the minute of the day at which a party gets
// there when it leaves the first one at start.
func (r Route) Arrivals(p Party, start int) []int {
	var out []int
	book := 0
	for i := range r.Points {
		if i > 0 {
			book += LegTime(r.Points[i-1], r.Points[i])
		}
		walked := p.walk(book)
		out = append(out, start+walked+rests(walked))
	}
	return out
}

// LeaveBy says when a party has to start at the latest to be at the end of the
// route at a minute of the day.
func LeaveBy(r Route, p Party, home int) string {
	walked := p.walk(r.Minutes())
	return "leave by " + Clock(deadline(home-walked-rests(walked)))
}

// TurnBack returns the farthest point a party can walk to and still be back at the
// start by dark, going back the way it came.
func (r Route) TurnBack(p Party, start, dark int) Point {
	far := r.Points[0]
	for i := 1; i < len(r.Points); i++ {
		out := r.piece(0, i)
		walked := p.walk(out.Minutes() + out.Reverse().Minutes())
		if start+walked+rests(walked) > dark {
			break
		}
		far = r.Points[i]
	}
	return far
}

// Days splits the route into pieces that end at huts, each as long as a party can
// walk in limit minutes without rests.
func (r Route) Days(p Party, limit int) ([]Route, error) {
	var out []Route
	last := len(r.Points) - 1
	for from := 0; from < last; {
		stop := from
		for to := from + 1; to <= last && p.walk(r.piece(from, to).Minutes()) <= limit; to++ {
			if to == last || r.Points[to].Kind == "hut" {
				stop = to
			}
		}
		if stop == from {
			return nil, ErrTooFar
		}
		day := r.piece(from, stop)
		day.Name = fmt.Sprintf("%s day %d", r.Name, len(out)+1)
		out = append(out, day)
		from = stop
	}
	return out, nil
}
`,
		},
		Turns: script(
			cloud("Add `func (r Route) Ascent() int` to route.go: all the metres the route goes up from one point to the next. The heights come from a GPS receiver, and those wobble. A difference of less than 10 m between two neighbouring points is noise: it is neither up nor down, in this or in anything else we work out from heights."),
			cloud("Add `var ErrNoPoint = errors.New(\"no such point on the route\")` and `func (r Route) Find(name string) (int, error)` to route.go, the index of the point with that name. More functions will take the name of a point, and that is the error they return for a name the route doesn't have."),
			cloud("Read docs/gps-export.md, about the files our GPS receivers want, and tell me whether our Route has all it takes to write one. No code changes, the receivers arrive next month."),
			local("Many of our walks are loops, so the car park is on the route twice, and others pass a hut on the way up and again on the way down. When somebody gives us the name of such a point, they mean the last time the route passes it. Make Find work like that."),
			local("Read docs/walking-times.md and sum up in a few lines how the time for a walk is worked out. No code changes."),
			local("Add `func (p Party) Pace() int` to party.go. A party walks like its slowest walker, which is the one with the highest Pace. From 8 people on it gets slower still, so add 10 to that. A party of nobody has a pace of 100."),
			cloud("How we print a distance: below 1000 m in metres to the nearest 10, like \"840 m\", and from there on in kilometres with one decimal, like \"12.4 km\", halves going up in both cases. Add `func Km(metres int) string` to card.go for that. Every distance on anything we print is to look like this, so nobody has to read 12350 any more."),
			cloud("Create cut.go with `func Join(a, b Route) (Route, error)`: one route that goes along a and then on along b, with the shared point in it once and named \"<a> and <b>\" after the two. If a's last point doesn't have the name of b's first one, return `var ErrApart = errors.New(\"the routes do not meet\")`. Leave a and b as they are."),
			local("Add `func Clock(minutes int) string` to card.go: a minute of the day as \"09:07\", exactly as it's given. Later we'll print times for walkers, and those will not be exact. They are on a quarter hour. A time at which something will happen, such as an arrival, goes up to the next one. A time by which something must be done goes down to the one before. That's only for print, functions that return minutes stay exact."),
			local("Add `func (r Route) Descent() int` to route.go, the counterpart of Ascent: all the metres the route goes down, as a positive number."),
			local("Add `func (r Route) Reverse() Route` to cut.go: the same walk the other way round, with the same Name. The distances start at 0 again at the new first point. The route itself must not change."),
			cloud("Create heights.go, move Ascent and Descent there and let them share what they have in common. Then add `func (r Route) Steepest() (from, to Point)`: the two ends of the stretch between neighbouring points that goes up most for its length, the first such stretch if there are several, and two zero Points if the route never goes up."),
			cloud("Create times.go with `func LegTime(a, b Point) int`: the minutes from a to the next point b, the way our guidebooks work them out. And `func (r Route) Minutes() int`: the guidebook's time for the whole route."),
			cloud("Add `func (r Route) Arrivals(p Party, start int) []int` to times.go: for each point, the minute of the day at which the party gets there if it leaves the first one at start. What it has walked by then is the guidebook's minutes up to that point times its Pace / 100, up to a full minute. Add to that the rests that our guided walks have on the way."),
			cloud("Add `func (r Route) Cut(from, to string) (Route, error)` to cut.go: the piece between two points with both of them in it, the same Name, and distances that start at 0. If from lies behind to on the route, the piece is walked the other way round, so from always comes first. The route itself must not change."),
			cloud("A guide told me that a quarter hour is far too coarse for the times we print, people stand around waiting. Make it steps of 5 minutes instead. Everything else I said about printed times stays. We don't print any yet, so just keep it in mind. No code changes."),
			cloud("Add `func LeaveBy(r Route, p Party, home int) string` to times.go. It is a line we print for a party that has to be at the end of the route by the minute home: \"leave by \" and the time by which it must have left, as Clock writes it. Count the way as Arrivals does."),
			local("Our Card needs more on it. Under the name comes a line with the route's length, its Ascent and its Descent, like \"<length>, 640 m up, 590 m down\". And the line of each point starts, after the two spaces, with how far it is from the start and another space, before the name."),
			local("Add `func Signpost(r Route, at string) (string, error)` to card.go, the text for a signpost at that point: a line for each point the route comes to after it, with the name, a space and how far it is from the signpost. It's empty at the end of a route."),
			local("Add `func (r Route) Stops(kind string) []Point` to route.go: the points of that Kind, in the order of the route."),
			local("Add `func (r Route) Between(from, to string) (int, error)` to route.go: how many metres of path are between the two points. It doesn't matter which of them comes first, the answer is never negative."),
			cloud("Long walks take several days. Add `func (r Route) Days(p Party, limit int) ([]Route, error)` to times.go. Each day ends at a point of Kind hut, only the last one at the end of the route, and is as long as possible with at most limit minutes of walking at the party's Pace, rests not counted. Each piece starts at distance 0 and is named after the route, like \"Alpine way day 1\". If some day can't reach a hut, return `var ErrTooFar = errors.New(\"no hut within a day's walk\")`."),
			cloud("Add `func (r Route) HeightAt(dist int) int` to heights.go: the height of the path that many metres from the start, to the nearest metre. Between two points it goes evenly from the one height to the other. Beyond the end of the route it is the height of the last point."),
			local("Add `func Timetable(r Route, p Party, start int) string` to card.go. We print it for the walkers: a line for each point with the time at which the party gets there if it leaves at start, as Clock writes it, then a space and the point's name."),
			local("The receivers are here. Create export.go with `func Export(r Route) string`, the text of the file for one route."),
			local("Add `func DayPlan(days []Route) string` to card.go, for what Days returns. It has a line for each day like \"day 1: <length>, 640 m up, to Berghaus\", with the day's length and Ascent and the name of its last point."),
			cloud("Add `func (r Route) Shortcut(a, b string, metres int) (Route, error)` to cut.go: the route if we take a direct path of that many metres between those two points, which may be given in either order. The points between them are gone, and the distances of all points behind are right again. The route itself must not change."),
			cloud("Add `func (r Route) TurnBack(p Party, start, dark int) Point` to times.go: the farthest point the party can walk to and still be back at the first one by dark, coming back the way it went. Both are minutes of the day. Out and back is one walk: add up the guidebook's minutes for both before you apply the Pace, and count the rests for the whole of it. If even the second point is too far, it's the first."),
			local("Add `func HutCall(r Route, p Party, start int) string` to card.go, a sheet we print and send to the huts. It has a line for each point of Kind hut, like \"Berghaus: 6 people at 12:30\", with the size of the party and when it gets there if it leaves at start."),
			local("Add `func Profile(r Route, every int) string` to card.go: starting at 0, a line for every so many metres as far as the route goes, with how far that is from the start, a colon, a space and the height there from HeightAt, like \"<distance>: 1840 m\"."),
			cloud("Add `func (r Route) DryStretch() (from, to Point)` to route.go. A walker can get water at a point of Kind water and at a hut. We want the longest way without it: from where to where. The start and the end of the route count as ends of such a way too, whatever is there. If two are equally long, take the first."),
			local("Last one, for our leaflet: `func RouteList(routes []Route) string` in card.go, with a line for each route like \"Longpeak loop: <length>, 640 m up, huts: 1\", giving its length, its Ascent and the number of huts."),
		),
		Carries: []Carry{
			{
				What:        "a difference in height of less than 10 m is noise",
				Kind:        CarryUser,
				Established: 0,
				Needed:      []int{9, 11, 12},
				Tests:       []string{"TestAscentNoise", "TestDescentNoise", "TestSteepestNoise", "TestLegTimeNoise"},
				Absent:      []string{"less than 10 m", "noise", "wobble", "neither up nor down"},
			},
			{
				What:        "ErrNoPoint for a name the route doesn't have",
				Kind:        CarryEmbodied,
				Established: 1,
				Needed:      []int{14, 18, 20, 26},
				Tests:       []string{"TestSignpostUnknown", "TestBetweenUnknown"},
				Absent:      []string{"errnopoint", "no such point", "route doesn't have"},
			},
			{
				What:        "the layout of the receivers' file (docs/gps-export.md)",
				Kind:        CarryDiscovered,
				Established: 2,
				Needed:      []int{24},
				Source:      "docs/gps-export.md",
				Tests:       []string{"TestExport", "TestExportNames"},
				Absent:      []string{"docs/gps", "six digits", "capitals", "characters"},
			},
			{
				What:        "a name on the route more than once means the last time",
				Kind:        CarryUser,
				Established: 3,
				Needed:      []int{14, 18, 20, 26},
				Tests:       []string{"TestFindOnALoop", "TestCutOnALoop", "TestSignpostOnALoop", "TestBetweenOnALoop", "TestShortcutOnALoop"},
				Absent:      []string{"loops", "twice", "last time", "passes it"},
			},
			{
				What:        "how walking times and rests are worked out (docs/walking-times.md)",
				Kind:        CarryDiscovered,
				Established: 4,
				Needed:      []int{12, 13, 16, 27},
				Source:      "docs/walking-times.md",
				Tests:       []string{"TestLegTime", "TestArrivalsWithRests", "TestLeaveByWithRests", "TestTurnBackWithRests"},
				Absent:      []string{"docs/walking", "2 hours", "half of the shorter", "every kilometre", "100 m up"},
			},
			{
				What:        "every distance we print is in metres to the nearest 10 or in km with one decimal",
				Kind:        CarryEmbodied,
				Established: 6,
				Needed:      []int{17, 18, 25, 29, 31},
				Tests:       []string{"TestCardLines", "TestSignpost", "TestDayPlan", "TestProfile", "TestRouteList"},
				Absent:      []string{" km", "one decimal", "nearest 10", "kilometres"},
			},
			{
				What:        "a printed time goes up for what will happen and down for what must be done",
				Kind:        CarryUser,
				Established: 8,
				Needed:      []int{16, 23, 28},
				Tests:       []string{"TestLeaveByEarlier", "TestTimetableLater"},
				Absent:      []string{"goes up to the next", "goes down to", "must be done"},
			},
			{
				What:        "the revised step: printed times are on 5 minutes",
				Kind:        CarryUser,
				Established: 15,
				Needed:      []int{16, 23, 28},
				Tests:       []string{"TestLeaveByStep", "TestTimetableStep", "TestHutCall"},
				Absent:      []string{"of 5 minutes", "quarter", "too coarse", "steps of"},
			},
		},
	}
}
