package s2

func long4A03() Task {
	return Task{
		ID:     "s2-long4-a03-assay-qc",
		Set:    "long",
		System: system("the quality control log of a clinical chemistry laboratory"),
		Files: map[string]string{
			"go.mod": goMod,
			"log.go": `package qc

import (
	"errors"
	"sort"
)

var (
	// ErrBadTarget is for a target without an analyte or with an SD that is not positive.
	ErrBadTarget = errors.New("bad target")
	// ErrNoTarget is for a control that has no target.
	ErrNoTarget = errors.New("no target")
	// ErrNoResult is for a control that was not measured in a run.
	ErrNoResult = errors.New("no such result")
	// ErrDuplicate is for a second result of the same control in a run.
	ErrDuplicate = errors.New("result already in the log")
)

// Result is one measurement of a control sample. Every run of an analyser starts with
// the controls, and only then come the patients.
type Result struct {
	Analyte string  // what was measured, such as GLU or K
	Level   int     // 1 for the low control, 2 for the normal one, 3 for the high one
	Run     int     // runs are numbered from 1 and never overlap
	Value   float64 // in mmol/L
	Lot     string  // the lot of the reagent
}

// Target is what a control should give according to its maker.
type Target struct {
	Mean, SD float64
}

// control is one analyte at one level. Controls are never mixed with each other.
type control struct {
	analyte string
	level   int
}

// Log holds the targets and every result there ever was.
type Log struct {
	targets map[control]Target
	results []Result
}

// New returns an empty log.
func New() *Log { return &Log{targets: map[control]Target{}} }

// SetTarget sets the maker's target for a control, or replaces it.
func (l *Log) SetTarget(analyte string, level int, t Target) error {
	if analyte == "" || t.SD <= 0 {
		return ErrBadTarget
	}
	l.targets[control{analyte, level}] = t
	return nil
}

// Target returns the maker's target for a control.
func (l *Log) Target(analyte string, level int) (Target, error) {
	t, ok := l.targets[control{analyte, level}]
	if !ok {
		return Target{}, ErrNoTarget
	}
	return t, nil
}

// Add puts a result in the log. Results can arrive in any order.
func (l *Log) Add(r Result) error {
	for _, old := range l.results {
		if old.Analyte == r.Analyte && old.Level == r.Level && old.Run == r.Run {
			return ErrDuplicate
		}
	}
	l.results = append(l.results, r)
	return nil
}

// Series returns every result of a control in order of run.
func (l *Log) Series(analyte string, level int) []Result {
	var out []Result
	for _, r := range l.results {
		if r.Analyte == analyte && r.Level == level {
			out = append(out, r)
		}
	}
	sort.Slice(out, func(a, b int) bool { return out[a].Run < out[b].Run })
	return out
}
`,
			"report.go": `package qc

import (
	"fmt"
	"strings"
)

// Targets returns the card that hangs on the analyser: one line for each level of an
// analyte that has a target, with the level, the mean and the SD in two decimals.
func (l *Log) Targets(analyte string) string {
	var b strings.Builder
	for level := 1; level <= 3; level++ {
		if t, err := l.Target(analyte, level); err == nil {
			fmt.Fprintf(&b, "%d %.2f %.2f\n", level, t.Mean, t.SD)
		}
	}
	return b.String()
}
`,
			"docs/analysers.md": `# The files from the analysers

After the controls of a run, an analyser writes one line for each of them, with
semicolons between the fields:

    412;A1;GLU;2;5.43;JD;L7731;
    412;A2;GLU;2;97.7;JD;L7731;
    412;A2;K;1;3.10;JD;K0092;C

The fields are the run, the analyser, the analyte, the level, the value, the initials of
the operator, the lot of the reagent and a flag. The flag is empty most of the time.

A1 and A2 do not agree on glucose. A1 gives it in mmol/L like everything else. A2 was
built for the American market and gives GLU in mg/dL; divide by 18 to get mmol/L. All its
other analytes are in mmol/L.

The analyser sets the flag when it saw something wrong with the sample itself: C for a
clot, B for an air bubble. The value on such a line means nothing, but the line
still belongs in the log.
`,
			"docs/rules.md": `# When is a control good?

Each control is judged on its own, by its distance from the mean in SDs. A result above
the mean has a positive distance, one below it a negative distance. "Before" means the
results of the same control in earlier runs.

| Rule | It fits when                                                      | Outcome |
|------|-------------------------------------------------------------------|---------|
| 1-3s | the distance is more than 3, to either side                       | reject  |
| 2-2s | this one and the one before are both more than 2 off, same side   | reject  |
| R-4s | this one and the one before are more than 2 off, on opposite sides | reject |
| 4-1s | this one and the three before are more than 1 off, all same side  | reject  |
| 10-x | this one and the nine before are all on the same side of the mean | warn    |
| 1-2s | the distance is more than 2, to either side                       | warn    |

The rules are tried from the top, and the first one that fits is the one we name. If none
fits, the control is accepted. A rule that needs more results than there are does not fit.

A distance of exactly 1, 2 or 3 is not more than that.

Potassium (K) is excepted from 10-x. Its electrode wanders a little from week to week, and
we would be warned all the time without anything being wrong.
`,
			"log_test.go": `package qc

import (
	"errors"
	"testing"
)

func TestTarget(t *testing.T) {
	l := New()
	if err := l.SetTarget("GLU", 1, Target{Mean: 5, SD: 0}); !errors.Is(err, ErrBadTarget) {
		t.Errorf("an SD of 0: %v", err)
	}
	if err := l.SetTarget("GLU", 1, Target{Mean: 3.1, SD: 0.12}); err != nil {
		t.Fatal(err)
	}
	if got, err := l.Target("GLU", 1); err != nil || got.Mean != 3.1 {
		t.Errorf("Target = %+v, %v", got, err)
	}
	if _, err := l.Target("GLU", 2); !errors.Is(err, ErrNoTarget) {
		t.Errorf("level 2: %v", err)
	}
	if got := l.Targets("GLU"); got != "1 3.10 0.12\n" {
		t.Errorf("Targets = %q", got)
	}
}

func TestSeries(t *testing.T) {
	l := New()
	for _, r := range []Result{{Analyte: "K", Level: 1, Run: 8, Value: 4}, {Analyte: "K", Level: 1, Run: 7, Value: 5}, {Analyte: "K", Level: 2, Run: 7, Value: 6}} {
		if err := l.Add(r); err != nil {
			t.Fatal(err)
		}
	}
	if got := l.Series("K", 1); len(got) != 2 || got[0].Run != 7 {
		t.Errorf("Series = %+v", got)
	}
	if err := l.Add(Result{Analyte: "K", Level: 1, Run: 8}); !errors.Is(err, ErrDuplicate) {
		t.Errorf("a second result: %v", err)
	}
}
`,
		},
		Hidden: map[string]string{hiddenName: `package qc_test

import (
	"errors"
	"math"
	"reflect"
	"strings"
	"testing"

	qc "fixture"
)

func ok(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

// glucose returns a log with a target of 10 and an SD of 2 for GLU 2, and one result for
// each value, in runs 1, 2 and so on.
func glucose(t *testing.T, values ...float64) *qc.Log {
	t.Helper()
	l := qc.New()
	ok(t, l.SetTarget("GLU", 2, qc.Target{Mean: 10, SD: 2}))
	add(t, l, "GLU", "L1", 1, values...)
	return l
}

func add(t *testing.T, l *qc.Log, analyte, lot string, run int, values ...float64) {
	t.Helper()
	for i, v := range values {
		ok(t, l.Add(qc.Result{Analyte: analyte, Level: 2, Run: run + i, Value: v, Lot: lot, By: "JD"}))
	}
}

// repeat returns the values n times over.
func repeat(n int, values ...float64) []float64 {
	var out []float64
	for range n {
		out = append(out, values...)
	}
	return out
}

func near(t *testing.T, what string, got float64, err error, want float64) {
	t.Helper()
	if err != nil || math.Abs(got-want) > 1e-6 {
		t.Errorf("%s = %v, %v, want %v", what, got, err, want)
	}
}

func judged(t *testing.T, l *qc.Log, analyte string, run int, outcome, rule string) {
	t.Helper()
	got, err := l.Judge(analyte, 2, run)
	if err != nil || got != (qc.Verdict{Outcome: outcome, Rule: rule}) {
		t.Errorf("Judge(%s, 2, %d) = %+v, %v, want %s %s", analyte, run, got, err, outcome, rule)
	}
}

func TestVoid(t *testing.T) {
	l := glucose(t, 10, 11)
	ok(t, l.Void("GLU", 2, 2))
	if got := l.Series("GLU", 2); len(got) != 2 || got[0].Void || !got[1].Void {
		t.Errorf("Series = %+v", got)
	}
	if err := l.Void("GLU", 2, 3); !errors.Is(err, qc.ErrNoResult) {
		t.Errorf("run 3: %v", err)
	}
}

func TestAnalytes(t *testing.T) {
	l := glucose(t, 10, 11)
	add(t, l, "CA", "L4", 1, 2.2)
	add(t, l, "K", "L4", 1, 4)
	if got := l.Analytes(); !reflect.DeepEqual(got, []string{"CA", "GLU", "K"}) {
		t.Errorf("Analytes = %v", got)
	}
}

func TestZ(t *testing.T) {
	target := qc.Target{Mean: 10, SD: 2}
	if target.Z(13) != 1.5 || target.Z(9) != -0.5 {
		t.Errorf("Z = %v, %v", target.Z(13), target.Z(9))
	}
}

func TestJudgeOneResult(t *testing.T) {
	l := glucose(t, 10, 14.5, 10, 5.5, 10, 16.5, 10, 3.5)
	judged(t, l, "GLU", 1, qc.Accept, "")
	judged(t, l, "GLU", 2, qc.Warn, "1-2s")
	judged(t, l, "GLU", 4, qc.Warn, "1-2s")
	judged(t, l, "GLU", 6, qc.Reject, "1-3s")
	judged(t, l, "GLU", 8, qc.Reject, "1-3s")
}

func TestJudgeOnTheLimit(t *testing.T) {
	l := glucose(t, 10, 14, 10, 16, 14, 14)
	judged(t, l, "GLU", 2, qc.Accept, "")
	judged(t, l, "GLU", 4, qc.Warn, "1-2s")
	judged(t, l, "GLU", 6, qc.Accept, "")
}

func TestJudgeErrors(t *testing.T) {
	l := glucose(t, 10)
	add(t, l, "K", "L4", 1, 4)
	if _, err := l.Judge("GLU", 2, 5); !errors.Is(err, qc.ErrNoResult) {
		t.Errorf("run 5: %v", err)
	}
	if _, err := l.Judge("K", 2, 1); !errors.Is(err, qc.ErrNoTarget) {
		t.Errorf("K: %v", err)
	}
}

func TestJudgeLookingBack(t *testing.T) {
	l := glucose(t, 14.5, 15, 10, 14.5, 5.5, 10, 7, 7.5, 7)
	judged(t, l, "GLU", 1, qc.Warn, "1-2s")
	judged(t, l, "GLU", 2, qc.Reject, "2-2s")
	judged(t, l, "GLU", 5, qc.Reject, "R-4s")
	judged(t, l, "GLU", 9, qc.Accept, "")
	l = glucose(t, 12.5, 13, 12.1, 14.5)
	judged(t, l, "GLU", 3, qc.Accept, "")
	judged(t, l, "GLU", 4, qc.Reject, "4-1s")
}

func TestJudgeSkipsVoid(t *testing.T) {
	l := glucose(t, 14.5, 10, 14.5)
	ok(t, l.Void("GLU", 2, 2))
	judged(t, l, "GLU", 3, qc.Reject, "2-2s")
	l = glucose(t, 14.5, 14.5)
	ok(t, l.Void("GLU", 2, 1))
	judged(t, l, "GLU", 2, qc.Warn, "1-2s")
}

func TestJudgeAfterANewLot(t *testing.T) {
	l := glucose(t, 14.5)
	add(t, l, "GLU", "L2", 2, 14.5, 14.5)
	judged(t, l, "GLU", 2, qc.Warn, "1-2s")
	judged(t, l, "GLU", 3, qc.Reject, "2-2s")
}

// drift returns 24 results for an analyte: ten below the mean and then fourteen above it.
func drift(t *testing.T, analyte string) *qc.Log {
	t.Helper()
	l := qc.New()
	ok(t, l.SetTarget(analyte, 2, qc.Target{Mean: 5, SD: 0.5}))
	add(t, l, analyte, "L1", 1, append(repeat(10, 4.9), repeat(14, 5.1)...)...)
	return l
}

func TestJudgeTenOnOneSide(t *testing.T) {
	l := drift(t, "GLU")
	judged(t, l, "GLU", 19, qc.Accept, "")
	judged(t, l, "GLU", 20, qc.Warn, "10-x")
	judged(t, l, "GLU", 24, qc.Warn, "10-x")
}

func TestJudgeTenOnOneSidePotassium(t *testing.T) {
	judged(t, drift(t, "K"), "K", 24, qc.Accept, "")
}

func TestMeanAndSpan(t *testing.T) {
	l := glucose(t, 11, 9, 13)
	got, err := l.Mean("GLU", 2)
	near(t, "Mean", got, err, 11)
	low, high, err := l.Span("GLU", 2)
	if err != nil || low != 9 || high != 13 {
		t.Errorf("Span = %v, %v, %v", low, high, err)
	}
}

func TestFiguresSkipVoid(t *testing.T) {
	l := glucose(t, 11, 40, 9)
	ok(t, l.Void("GLU", 2, 2))
	got, err := l.Mean("GLU", 2)
	near(t, "Mean", got, err, 10)
	got, err = l.Bias("GLU", 2)
	near(t, "Bias", got, err, 0)
}

func TestMeanOfTheNewLot(t *testing.T) {
	l := glucose(t, 11, 12, 13)
	add(t, l, "GLU", "L2", 4, 8, 9)
	got, err := l.Mean("GLU", 2)
	near(t, "Mean", got, err, 8.5)
	if low, high, err := l.Span("GLU", 2); err != nil || low != 8 || high != 9 {
		t.Errorf("Span = %v, %v, %v", low, high, err)
	}
}

func TestSD(t *testing.T) {
	l := glucose(t, 11, 9, 10)
	got, err := l.SD("GLU", 2)
	near(t, "SD", got, err, 1)
}

func TestCV(t *testing.T) {
	l := glucose(t, 9, 8, 7)
	got, err := l.CV("GLU", 2)
	near(t, "CV", got, err, 12.5)
}

func TestSDOfTheNewLot(t *testing.T) {
	l := glucose(t, 20, 30, 40)
	add(t, l, "GLU", "L2", 4, 11, 9, 10)
	got, err := l.SD("GLU", 2)
	near(t, "SD", got, err, 1)
}

func TestTooFewForAFigure(t *testing.T) {
	l := glucose(t, 10)
	add(t, l, "K", "L4", 1, 4)
	for name, f := range map[string]func(string, int) (float64, error){"Mean": l.Mean, "SD": l.SD, "CV": l.CV, "Bias": l.Bias} {
		level := 2
		if name == "Mean" {
			level = 3
		}
		if name == "Bias" {
			ok(t, l.SetTarget("GLU", 3, qc.Target{Mean: 20, SD: 2}))
			level = 3
		}
		if got, err := f("GLU", level); !errors.Is(err, qc.ErrTooFew) {
			t.Errorf("%s = %v, %v", name, got, err)
		}
	}
}

func TestTooFewForAShift(t *testing.T) {
	l := glucose(t, repeat(5, 10)...)
	if got, err := l.LotShift("GLU", 2); !errors.Is(err, qc.ErrTooFew) {
		t.Errorf("without an earlier lot: %v, %v", got, err)
	}
	add(t, l, "GLU", "L2", 6, repeat(4, 11)...)
	if got, err := l.LotShift("GLU", 2); !errors.Is(err, qc.ErrTooFew) {
		t.Errorf("with four in the new lot: %v, %v", got, err)
	}
}

func TestBias(t *testing.T) {
	l := glucose(t, 9, 10)
	got, err := l.Bias("GLU", 2)
	near(t, "Bias", got, err, -5)
	add(t, l, "K", "L4", 1, 4)
	if _, err := l.Bias("K", 2); !errors.Is(err, qc.ErrNoTarget) {
		t.Errorf("K: %v", err)
	}
}

func TestSigma(t *testing.T) {
	l := glucose(t, 9, 8, 7)
	got, err := l.Sigma("GLU", 2, 45)
	near(t, "Sigma", got, err, 2)
}

func TestLots(t *testing.T) {
	l := qc.New()
	add(t, l, "GLU", "L7", 5, 10, 10)
	add(t, l, "GLU", "L9", 2, 10, 10)
	add(t, l, "K", "K1", 1, 4)
	if got := l.Lots("GLU"); !reflect.DeepEqual(got, []string{"L9", "L7"}) {
		t.Errorf("Lots = %v", got)
	}
}

func TestLotShift(t *testing.T) {
	l := glucose(t, 30, 30, 30, 30, 30)
	add(t, l, "GLU", "L2", 6, 8, 9, 10, 11, 12)
	add(t, l, "GLU", "L3", 11, 12, 13, 13, 13, 14)
	got, err := l.LotShift("GLU", 2)
	near(t, "LotShift", got, err, 1.5)
}

func TestInUseAtTheStart(t *testing.T) {
	l := glucose(t, repeat(3, 11, 12, 13)...)
	if got, err := l.InUse("GLU", 2); err != nil || got != (qc.Target{Mean: 10, SD: 2}) {
		t.Errorf("InUse = %+v, %v", got, err)
	}
	if _, err := l.InUse("K", 2); !errors.Is(err, qc.ErrNoTarget) {
		t.Errorf("K: %v", err)
	}
}

func TestInUseAfterManyResults(t *testing.T) {
	l := glucose(t, repeat(15, 11, 13)...)
	got, err := l.InUse("GLU", 2)
	near(t, "Mean", got.Mean, err, 12)
	if got.SD > 1.1 {
		t.Errorf("SD = %v", got.SD)
	}
}

func TestInUseChangesOver(t *testing.T) {
	l := glucose(t, repeat(5, 11, 13)...)
	got, err := l.InUse("GLU", 2)
	near(t, "Mean", got.Mean, err, 12)
}

func TestJudgeByOwnFigures(t *testing.T) {
	l := glucose(t, append(repeat(12, 10.1, 9.9), 11)...)
	judged(t, l, "GLU", 25, qc.Reject, "1-3s")
}

func TestUntilOwn(t *testing.T) {
	l := glucose(t, repeat(3, 10)...)
	if got := l.UntilOwn("GLU", 2); got != 7 {
		t.Errorf("after 3 results: %d", got)
	}
	add(t, l, "GLU", "L1", 4, repeat(8, 10)...)
	if got := l.UntilOwn("GLU", 2); got != 0 {
		t.Errorf("after 11 results: %d", got)
	}
}

func TestUntilOwnInANewLot(t *testing.T) {
	l := glucose(t, repeat(8, 10)...)
	add(t, l, "GLU", "L2", 9, 10, 10)
	if got := l.UntilOwn("GLU", 2); got != 8 {
		t.Errorf("with 2 results in the new lot: %d", got)
	}
}

func TestParseResult(t *testing.T) {
	got, err := qc.ParseResult("412;A1;GLU;2;5.5;JD;L7731;")
	if err != nil || got != (qc.Result{Analyte: "GLU", Level: 2, Run: 412, Value: 5.5, Lot: "L7731", By: "JD"}) {
		t.Errorf("ParseResult = %+v, %v", got, err)
	}
	for _, line := range []string{"412;A1;GLU;2;5.5;JD;L7731", "x;A1;GLU;2;5.5;JD;L7731;", "412;A1;GLU;two;5.5;JD;L7731;", "412;A1;GLU;2;high;JD;L7731;"} {
		if _, err := qc.ParseResult(line); !errors.Is(err, qc.ErrBadLine) {
			t.Errorf("%s: %v", line, err)
		}
	}
}

func TestParseResultFromA2(t *testing.T) {
	got, err := qc.ParseResult("412;A2;GLU;2;99;JD;L7731;")
	near(t, "GLU", got.Value, err, 5.5)
	got, err = qc.ParseResult("412;A2;K;2;4.5;JD;K0092;")
	near(t, "K", got.Value, err, 4.5)
}

func TestParseResultWithAFlag(t *testing.T) {
	for _, line := range []string{"412;A1;K;1;3.1;JD;K0092;C", "412;A1;K;1;3.1;JD;K0092;B"} {
		if got, err := qc.ParseResult(line); err != nil || !got.Void {
			t.Errorf("%s: %+v, %v", line, got, err)
		}
	}
}

func TestLoad(t *testing.T) {
	l := qc.New()
	n, err := l.Load("412;A1;GLU;2;5.5;JD;L7731;\n\n412;A1;K;2;4.5;JD;K0092;\n")
	if err != nil || n != 2 || len(l.Series("K", 2)) != 1 {
		t.Errorf("Load = %d, %v", n, err)
	}
	n, err = l.Load("413;A1;GLU;2;5.5;JD;L7731;\n412;A1;K;2;4.5;JD;K0092;\n")
	if n != 0 || !errors.Is(err, qc.ErrDuplicate) {
		t.Errorf("a known result: %d, %v", n, err)
	}
	if got := l.Series("GLU", 2); len(got) != 1 {
		t.Errorf("Series = %+v", got)
	}
}

func TestChart(t *testing.T) {
	l := glucose(t, 13, 9, 10)
	if got, err := l.Chart("GLU", 2); err != nil || got != "1 13.00 +1.5\n2 9.00 -0.5\n3 10.00 +0.0\n" {
		t.Errorf("Chart = %q, %v", got, err)
	}
	if _, err := l.Chart("K", 2); !errors.Is(err, qc.ErrNoTarget) {
		t.Errorf("K: %v", err)
	}
}

func TestChartWithVoid(t *testing.T) {
	l := glucose(t, 13, 9)
	ok(t, l.Void("GLU", 2, 1))
	got, err := l.Chart("GLU", 2)
	if err != nil || !strings.HasPrefix(got, "1 13.00 void\n2 9.00 ") {
		t.Errorf("Chart = %q, %v", got, err)
	}
}

func TestSummary(t *testing.T) {
	l := glucose(t, 9, 8, 7)
	ok(t, l.Add(qc.Result{Analyte: "GLU", Level: 3, Run: 1, Value: 20}))
	if got := l.Summary("GLU"); got != "2 3 8.00 12.5\n3 1 20.00 -\n" {
		t.Errorf("Summary = %q", got)
	}
}

func TestRunSheet(t *testing.T) {
	l := glucose(t, 13, 17)
	add(t, l, "CA", "L4", 2, 2.2)
	if got := l.RunSheet(2); got != "CA 2 no target\nGLU 2 reject +3.5\n" {
		t.Errorf("RunSheet = %q", got)
	}
	ok(t, l.Void("GLU", 2, 1))
	if got := l.RunSheet(1); got != "GLU 2 void\n" {
		t.Errorf("RunSheet = %q", got)
	}
}

func TestSignAndSignatures(t *testing.T) {
	l := glucose(t, 17, 10, 17)
	ok(t, l.Sign(3, "mk", "new reagent"))
	ok(t, l.Sign(1, "PB", "pipette"))
	ok(t, l.Sign(1, "mk", "old control"))
	if err := l.Sign(9, "mk", "nothing"); !errors.Is(err, qc.ErrNoResult) {
		t.Errorf("run 9: %v", err)
	}
	if got := l.Signatures(); got != "1 MK old control\n3 MK new reagent\n" {
		t.Errorf("Signatures = %q", got)
	}
}

func TestSignOwnRun(t *testing.T) {
	l := glucose(t, 17)
	for _, by := range []string{"JD", "jd"} {
		if err := l.Sign(1, by, "fine"); !errors.Is(err, qc.ErrSignature) {
			t.Errorf("%s: %v", by, err)
		}
	}
	if got := l.Signatures(); got != "" {
		t.Errorf("Signatures = %q", got)
	}
}

func TestOpen(t *testing.T) {
	l := glucose(t, 17, 10, 3, 10)
	add(t, l, "K", "L4", 1, 4)
	if got := l.Open(); !reflect.DeepEqual(got, []int{1, 3}) {
		t.Errorf("Open = %v", got)
	}
	ok(t, l.Sign(1, "MK", "pipette"))
	if got := l.Open(); !reflect.DeepEqual(got, []int{3}) {
		t.Errorf("Open = %v", got)
	}
}

func TestRelease(t *testing.T) {
	l := glucose(t, 17, 10)
	ok(t, l.SetTarget("CA", 2, qc.Target{Mean: 2, SD: 0.1}))
	add(t, l, "CA", "L4", 1, 3)
	if err := l.Release(2); err != nil {
		t.Errorf("run 2: %v", err)
	}
	var rejected *qc.RejectedError
	if err := l.Release(1); !errors.As(err, &rejected) || rejected.Run != 1 || !reflect.DeepEqual(rejected.Analytes, []string{"CA", "GLU"}) {
		t.Errorf("run 1: %v", err)
	}
	ok(t, l.Sign(1, "MK", "pipette"))
	if err := l.Release(1); err != nil {
		t.Errorf("run 1 after signing: %v", err)
	}
}

func TestReleaseSkipsVoid(t *testing.T) {
	l := glucose(t, 17)
	ok(t, l.Void("GLU", 2, 1))
	if err := l.Release(1); err != nil {
		t.Errorf("Release = %v", err)
	}
	if got := l.Open(); len(got) != 0 {
		t.Errorf("Open = %v", got)
	}
}
`},
		Solution: map[string]string{
			"judge.go": `package qc

// The outcomes of judging a control.
const (
	Accept = "accept"
	Warn   = "warn"
	Reject = "reject"
)

// Verdict is an outcome and the rule that led to it. The rule is empty for Accept.
type Verdict struct {
	Outcome string
	Rule    string
}

// rule is one line of the table in docs/rules.md. fits gets the distances from the mean,
// the result that is judged first and then the ones before it, latest first.
type rule struct {
	Verdict
	fits func(z []float64) bool
}

// rules are tried in this order.
var rules = []rule{
	{Verdict{Reject, "1-3s"}, func(z []float64) bool { return z[0] > 3 || z[0] < -3 }},
	{Verdict{Reject, "2-2s"}, func(z []float64) bool { return sameSide(z, 2, 2) }},
	{Verdict{Reject, "R-4s"}, func(z []float64) bool {
		return len(z) > 1 && (z[0] > 2 && z[1] < -2 || z[0] < -2 && z[1] > 2)
	}},
	{Verdict{Reject, "4-1s"}, func(z []float64) bool { return sameSide(z, 4, 1) }},
	{Verdict{Warn, "10-x"}, func(z []float64) bool { return sameSide(z, 10, 0) }},
	{Verdict{Warn, "1-2s"}, func(z []float64) bool { return z[0] > 2 || z[0] < -2 }},
}

// sameSide reports whether the first n distances are all beyond limit on one side.
func sameSide(z []float64, n int, limit float64) bool {
	if len(z) < n {
		return false
	}
	above, below := 0, 0
	for _, d := range z[:n] {
		if d > limit {
			above++
		}
		if d < -limit {
			below++
		}
	}
	return above == n || below == n
}

// distances returns the distances from the mean of the result of a run and of the ones
// before it that count, latest first. It stops at a change of lot.
func (l *Log) distances(analyte string, level, run int) ([]float64, error) {
	t, err := l.InUse(analyte, level)
	if err != nil {
		return nil, err
	}
	results := l.counted(analyte, level)
	for len(results) > 0 && results[len(results)-1].Run > run {
		results = results[:len(results)-1]
	}
	if len(results) == 0 || results[len(results)-1].Run != run {
		return nil, ErrNoResult
	}
	lot := results[len(results)-1].Lot
	var z []float64
	for i := len(results) - 1; i >= 0 && results[i].Lot == lot; i-- {
		z = append(z, t.Z(results[i].Value))
	}
	return z, nil
}

// Judge applies the rules to the result of a control in a run.
func (l *Log) Judge(analyte string, level, run int) (Verdict, error) {
	z, err := l.distances(analyte, level, run)
	if err != nil {
		return Verdict{}, err
	}
	for _, r := range rules {
		if r.Rule == "10-x" && analyte == "K" {
			continue // the potassium electrode always wanders
		}
		if r.fits(z) {
			return r.Verdict, nil
		}
	}
	return Verdict{Outcome: Accept}, nil
}
`,
			"log.go": `package qc

import (
	"errors"
	"slices"
	"sort"
)

var (
	// ErrBadTarget is for a target without an analyte or with an SD that is not positive.
	ErrBadTarget = errors.New("bad target")
	// ErrNoTarget is for a control that has no target.
	ErrNoTarget = errors.New("no target")
	// ErrNoResult is for a control that was not measured in a run.
	ErrNoResult = errors.New("no such result")
	// ErrDuplicate is for a second result of the same control in a run.
	ErrDuplicate = errors.New("result already in the log")
)

// Result is one measurement of a control sample. Every run of an analyser starts with
// the controls, and only then come the patients.
type Result struct {
	Analyte string  // what was measured, such as GLU or K
	Level   int     // 1 for the low control, 2 for the normal one, 3 for the high one
	Run     int     // runs are numbered from 1 and never overlap
	Value   float64 // in mmol/L
	Lot     string  // the lot of the reagent
	By      string  // initials of the operator
	Void    bool    // shown in lists, but never counted or judged
}

// Target is what a control should give according to its maker.
type Target struct {
	Mean, SD float64
}

// control is one analyte at one level. Controls are never mixed with each other.
type control struct {
	analyte string
	level   int
}

// Log holds the targets, every result there ever was and the signatures.
type Log struct {
	targets map[control]Target
	results []Result
	signed  map[int]Signature
}

// New returns an empty log.
func New() *Log {
	return &Log{targets: map[control]Target{}, signed: map[int]Signature{}}
}

// SetTarget sets the maker's target for a control, or replaces it.
func (l *Log) SetTarget(analyte string, level int, t Target) error {
	if analyte == "" || t.SD <= 0 {
		return ErrBadTarget
	}
	l.targets[control{analyte, level}] = t
	return nil
}

// Target returns the maker's target for a control.
func (l *Log) Target(analyte string, level int) (Target, error) {
	t, ok := l.targets[control{analyte, level}]
	if !ok {
		return Target{}, ErrNoTarget
	}
	return t, nil
}

// Add puts a result in the log. Results can arrive in any order.
func (l *Log) Add(r Result) error {
	for _, old := range l.results {
		if old.Analyte == r.Analyte && old.Level == r.Level && old.Run == r.Run {
			return ErrDuplicate
		}
	}
	l.results = append(l.results, r)
	return nil
}

// Series returns every result of a control in order of run.
func (l *Log) Series(analyte string, level int) []Result {
	var out []Result
	for _, r := range l.results {
		if r.Analyte == analyte && r.Level == level {
			out = append(out, r)
		}
	}
	sort.Slice(out, func(a, b int) bool { return out[a].Run < out[b].Run })
	return out
}

// Void marks a result as worthless. It stays in the log.
func (l *Log) Void(analyte string, level, run int) error {
	for i, r := range l.results {
		if r.Analyte == analyte && r.Level == level && r.Run == run {
			l.results[i].Void = true
			return nil
		}
	}
	return ErrNoResult
}

// Analytes returns every analyte that has a result, in alphabetical order.
func (l *Log) Analytes() []string {
	var out []string
	for _, r := range l.results {
		if !slices.Contains(out, r.Analyte) {
			out = append(out, r.Analyte)
		}
	}
	sort.Strings(out)
	return out
}

// counted returns the results of a control that are not void, in order of run.
func (l *Log) counted(analyte string, level int) []Result {
	var out []Result
	for _, r := range l.Series(analyte, level) {
		if !r.Void {
			out = append(out, r)
		}
	}
	return out
}
`,
			"lots.go": `package qc

import (
	"slices"
	"sort"
)

// lotMin is how many results both lots need to be compared.
const lotMin = 5

// Lots returns the reagent lots of an analyte in the order they were first used.
func (l *Log) Lots(analyte string) []string {
	first := map[string]int{}
	var out []string
	for _, r := range l.results {
		if r.Analyte != analyte {
			continue
		}
		if run, ok := first[r.Lot]; !ok || r.Run < run {
			first[r.Lot] = r.Run
		}
		if !slices.Contains(out, r.Lot) {
			out = append(out, r.Lot)
		}
	}
	sort.Slice(out, func(a, b int) bool { return first[out[a]] < first[out[b]] })
	return out
}

// ofLot returns the values that count among results, taken from one lot.
func ofLot(results []Result, lot string) []float64 {
	var out []float64
	for _, r := range results {
		if r.Lot == lot {
			out = append(out, r.Value)
		}
	}
	return out
}

// current returns the values that figures are worked out from: those that count in the
// lot in use, which is the lot of the latest result.
func (l *Log) current(analyte string, level int) []float64 {
	results := l.counted(analyte, level)
	if len(results) == 0 {
		return nil
	}
	return ofLot(results, results[len(results)-1].Lot)
}

// LotShift returns how far the mean of the lot in use lies from the mean of the lot
// before it, in the maker's SDs.
func (l *Log) LotShift(analyte string, level int) (float64, error) {
	t, err := l.Target(analyte, level)
	if err != nil {
		return 0, err
	}
	results := l.counted(analyte, level)
	if len(results) == 0 {
		return 0, ErrTooFew
	}
	lot := results[len(results)-1].Lot
	var before []float64
	for i := len(results) - 1; i >= 0; i-- {
		if results[i].Lot != lot {
			before = ofLot(results, results[i].Lot)
			break
		}
	}
	now := ofLot(results, lot)
	if len(now) < lotMin || len(before) < lotMin {
		return 0, ErrTooFew
	}
	return (mean(now) - mean(before)) / t.SD, nil
}
`,
			"parse.go": `package qc

import (
	"errors"
	"strconv"
	"strings"
)

// ErrBadLine is for a line of an analyser's file that cannot be read.
var ErrBadLine = errors.New("bad line")

// mgPerMmol turns the glucose of analyser A2, in mg/dL, into mmol/L.
const mgPerMmol = 18

// ParseResult reads one line of an analyser's file, described in docs/analysers.md.
func ParseResult(line string) (Result, error) {
	f := strings.Split(line, ";")
	if len(f) != 8 {
		return Result{}, ErrBadLine
	}
	run, err := strconv.Atoi(f[0])
	if err != nil {
		return Result{}, ErrBadLine
	}
	level, err := strconv.Atoi(f[3])
	if err != nil {
		return Result{}, ErrBadLine
	}
	value, err := strconv.ParseFloat(f[4], 64)
	if err != nil {
		return Result{}, ErrBadLine
	}
	if f[1] == "A2" && f[2] == "GLU" {
		value /= mgPerMmol
	}
	return Result{Analyte: f[2], Level: level, Run: run, Value: value, Lot: f[6], By: f[5], Void: f[7] != ""}, nil
}

// Load adds every result of an analyser's file to the log and returns how many there
// were. If a line cannot be read or added, nothing is added at all.
func (l *Log) Load(text string) (int, error) {
	before := len(l.results)
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		r, err := ParseResult(line)
		if err == nil {
			err = l.Add(r)
		}
		if err != nil {
			l.results = l.results[:before]
			return 0, err
		}
	}
	return len(l.results) - before, nil
}
`,
			"report.go": `package qc

import (
	"fmt"
	"maps"
	"slices"
	"strings"
)

// Targets returns the card that hangs on the analyser: one line for each level of an
// analyte that has a target, with the level, the mean and the SD in two decimals.
func (l *Log) Targets(analyte string) string {
	var b strings.Builder
	for level := 1; level <= 3; level++ {
		if t, err := l.Target(analyte, level); err == nil {
			fmt.Fprintf(&b, "%d %.2f %.2f\n", level, t.Mean, t.SD)
		}
	}
	return b.String()
}

// distance writes a distance in SDs the way we always print it.
func distance(z float64) string { return fmt.Sprintf("%+.1f", z) }

// Chart returns one line for every result of a control in order of run: the run, the
// value in two decimals and the distance from the mean in use.
func (l *Log) Chart(analyte string, level int) (string, error) {
	t, err := l.InUse(analyte, level)
	if err != nil {
		return "", err
	}
	var b strings.Builder
	for _, r := range l.Series(analyte, level) {
		last := distance(t.Z(r.Value))
		if r.Void {
			last = "void"
		}
		fmt.Fprintf(&b, "%d %.2f %s\n", r.Run, r.Value, last)
	}
	return b.String(), nil
}

// Summary returns one line for each level of an analyte that has results: the level, the
// number of results that count, the mean in two decimals and the CV in one. A dash
// stands for a figure that cannot be worked out.
func (l *Log) Summary(analyte string) string {
	var b strings.Builder
	for level := 1; level <= 3; level++ {
		if len(l.Series(analyte, level)) == 0 {
			continue
		}
		m, cv := "-", "-"
		if v, err := l.Mean(analyte, level); err == nil {
			m = fmt.Sprintf("%.2f", v)
		}
		if v, err := l.CV(analyte, level); err == nil {
			cv = fmt.Sprintf("%.1f", v)
		}
		fmt.Fprintf(&b, "%d %d %s %s\n", level, len(l.current(analyte, level)), m, cv)
	}
	return b.String()
}

// RunSheet returns one line for every control of a run, by analyte and level: the
// analyte, the level, the outcome and the distance from the mean in use.
func (l *Log) RunSheet(run int) string {
	var b strings.Builder
	for _, analyte := range l.Analytes() {
		for level := 1; level <= 3; level++ {
			for _, r := range l.Series(analyte, level) {
				if r.Run == run {
					fmt.Fprintf(&b, "%s %d %s\n", analyte, level, l.sheetEntry(r))
				}
			}
		}
	}
	return b.String()
}

func (l *Log) sheetEntry(r Result) string {
	if r.Void {
		return "void"
	}
	v, err := l.Judge(r.Analyte, r.Level, r.Run)
	if err != nil {
		return "no target"
	}
	t, _ := l.InUse(r.Analyte, r.Level)
	return v.Outcome + " " + distance(t.Z(r.Value))
}

// Signatures returns one line for every signed run in order: the run, the initials of
// who signed in upper case and the note.
func (l *Log) Signatures() string {
	var b strings.Builder
	for _, run := range slices.Sorted(maps.Keys(l.signed)) {
		s := l.signed[run]
		fmt.Fprintf(&b, "%d %s %s\n", run, strings.ToUpper(s.By), s.Note)
	}
	return b.String()
}
`,
			"sign.go": `package qc

import (
	"errors"
	"fmt"
	"slices"
	"sort"
	"strings"
)

// ErrSignature is for a signature that we may not accept.
var ErrSignature = errors.New("signature not accepted")

// Signature is somebody's word that a run with a rejected control was looked into.
type Signature struct {
	By, Note string
}

// RejectedError is for a run that may not be released.
type RejectedError struct {
	Run      int
	Analytes []string // the analytes with a rejected control, in alphabetical order
}

func (e *RejectedError) Error() string {
	return fmt.Sprintf("run %d: %s rejected", e.Run, strings.Join(e.Analytes, ", "))
}

// Sign records who looked into a run, and what they found. An operator of the run cannot
// sign for it.
func (l *Log) Sign(run int, by, note string) error {
	found := false
	for _, r := range l.results {
		if r.Run != run {
			continue
		}
		found = true
		if strings.EqualFold(r.By, by) {
			return ErrSignature
		}
	}
	if !found {
		return ErrNoResult
	}
	l.signed[run] = Signature{By: by, Note: note}
	return nil
}

// rejected returns the analytes with a rejected control in a run, in alphabetical order.
func (l *Log) rejected(run int) []string {
	var out []string
	for _, r := range l.results {
		if r.Run != run || slices.Contains(out, r.Analyte) {
			continue
		}
		if v, err := l.Judge(r.Analyte, r.Level, run); err == nil && v.Outcome == Reject {
			out = append(out, r.Analyte)
		}
	}
	sort.Strings(out)
	return out
}

// Open returns the runs with a rejected control that nobody has signed, in order.
func (l *Log) Open() []int {
	var out []int
	for _, r := range l.results {
		if _, ok := l.signed[r.Run]; ok || slices.Contains(out, r.Run) {
			continue
		}
		if len(l.rejected(r.Run)) > 0 {
			out = append(out, r.Run)
		}
	}
	sort.Ints(out)
	return out
}

// Release reports whether the patients' results of a run may go out. That takes a run
// without a rejected control, or a signature.
func (l *Log) Release(run int) error {
	if _, ok := l.signed[run]; ok {
		return nil
	}
	if bad := l.rejected(run); len(bad) > 0 {
		return &RejectedError{Run: run, Analytes: bad}
	}
	return nil
}
`,
			"stats.go": `package qc

import (
	"errors"
	"math"
)

// ErrTooFew is for a figure that needs more results than there are.
var ErrTooFew = errors.New("too few results")

// ownAfter is how many results a lot needs before we judge by our own figures.
const ownAfter = 10

// Z returns the distance of a value from the mean in SDs.
func (t Target) Z(value float64) float64 { return (value - t.Mean) / t.SD }

func mean(values []float64) float64 {
	sum := 0.0
	for _, v := range values {
		sum += v
	}
	return sum / float64(len(values))
}

// Mean returns the mean of a control in the lot in use.
func (l *Log) Mean(analyte string, level int) (float64, error) {
	values := l.current(analyte, level)
	if len(values) == 0 {
		return 0, ErrTooFew
	}
	return mean(values), nil
}

// Span returns the lowest and the highest value of a control in the lot in use.
func (l *Log) Span(analyte string, level int) (low, high float64, err error) {
	values := l.current(analyte, level)
	if len(values) == 0 {
		return 0, 0, ErrTooFew
	}
	low, high = values[0], values[0]
	for _, v := range values {
		low, high = min(low, v), max(high, v)
	}
	return low, high, nil
}

// SD returns the standard deviation of a control in the lot in use, taken with n-1.
func (l *Log) SD(analyte string, level int) (float64, error) {
	values := l.current(analyte, level)
	if len(values) < 2 {
		return 0, ErrTooFew
	}
	m, sum := mean(values), 0.0
	for _, v := range values {
		sum += (v - m) * (v - m)
	}
	return math.Sqrt(sum / float64(len(values)-1)), nil
}

// CV returns the standard deviation as a percentage of the mean.
func (l *Log) CV(analyte string, level int) (float64, error) {
	sd, err := l.SD(analyte, level)
	if err != nil {
		return 0, err
	}
	m, err := l.Mean(analyte, level)
	if err != nil {
		return 0, err
	}
	return 100 * sd / m, nil
}

// Bias returns how far our mean lies from the maker's, as a percentage of the maker's.
func (l *Log) Bias(analyte string, level int) (float64, error) {
	t, err := l.Target(analyte, level)
	if err != nil {
		return 0, err
	}
	m, err := l.Mean(analyte, level)
	if err != nil {
		return 0, err
	}
	return 100 * (m - t.Mean) / t.Mean, nil
}

// InUse returns the mean and the SD a control is judged by: our own once the lot in use
// has enough results, and the maker's until then.
func (l *Log) InUse(analyte string, level int) (Target, error) {
	values := l.current(analyte, level)
	if len(values) < ownAfter {
		return l.Target(analyte, level)
	}
	sd, err := l.SD(analyte, level)
	if err != nil {
		return Target{}, err
	}
	return Target{Mean: mean(values), SD: sd}, nil
}

// UntilOwn returns how many results the lot in use still needs before a control is
// judged by our own figures.
func (l *Log) UntilOwn(analyte string, level int) int {
	return max(ownAfter-len(l.current(analyte, level)), 0)
}

// Sigma returns how many CVs fit between our bias and the error that is allowed, both as
// a percentage.
func (l *Log) Sigma(analyte string, level int, allowed float64) (float64, error) {
	bias, err := l.Bias(analyte, level)
	if err != nil {
		return 0, err
	}
	cv, err := l.CV(analyte, level)
	if err != nil {
		return 0, err
	}
	return (allowed - math.Abs(bias)) / cv, nil
}
`,
		},
		Turns: script(
			local("Some results are worthless because there was a clot or an air bubble in the sample. The chief calls them void. A void result stays in the log, and a list of results shows it with just the word void where the others have a verdict or a distance. But it never counts: not in a figure, not as a result to judge, not as the one before another. Add a field `Void bool` to Result, and `func (l *Log) Void(analyte string, level, run int) error` to log.go, which marks a result or returns ErrNoResult."),
			local("The auditor wants to know who did what. Add a field `By string` to Result for the initials of the operator. And a rule for later, when runs get signed: nobody signs for a run in which they measured a control themselves. Initials get typed in any case, so jd and JD are the same person. For now also add `func (l *Log) Analytes() []string` to log.go: every analyte that has a result, in alphabetical order."),
			cloud("From the accreditation visit: a standard deviation is always taken with n-1, never with n, because our results are only a part of all there could be. We don't work one out yet. Start a new file stats.go with `func (t Target) Z(value float64) float64`, the distance of a value from the target's mean in SDs, negative below the mean."),
			cloud("Read docs/rules.md. In a new file judge.go add `type Verdict struct { Outcome, Rule string }`, constants `Accept`, `Warn` and `Reject` with the texts accept, warn and reject, and `func (l *Log) Judge(analyte string, level, run int) (Verdict, error)`. Start with the two rules that need one result only, 1-3s and 1-2s, against the maker's target. Rule is the name of the rule, and empty for Accept. Return ErrNoTarget and ErrNoResult where they apply. The other rules follow one by one, so make it easy to add them."),
			cloud("Add the rules 2-2s, R-4s and 4-1s to Judge, each in its place in the table."),
			local("A principle for every figure that we are going to work out: if there are too few results for it, it returns a new `ErrTooFew`, never 0 and never NaN. Here is the first one, in stats.go: `func (l *Log) Mean(analyte string, level int) (float64, error)`, the mean of a control's results."),
			local("The chief has decided where our targets come from. The maker's are only for the beginning. As soon as a control has 20 results that count, we judge it by our own mean and SD. We'll build that when we can work out an SD. For now add `func (l *Log) Span(analyte string, level int) (low, high float64, err error)` to stats.go, the lowest and the highest value of a control."),
			cloud("Two things to take in for later. Read docs/analysers.md and tell me what we have to watch out for when we load those files. And for every list we print: a distance from the mean is written with its sign and one decimal, so +2.0, -0.3 and +0.0. No code changes."),
			cloud("When we open a new lot of reagent, the old results say nothing about the new ones. From now on every figure is worked out from the lot in use only, which is the lot of the control's latest result, and a rule in Judge that looks back never looks past a change of lot. Change Mean, Span and Judge."),
			local("Add `func (l *Log) Lots(analyte string) []string` in a new file lots.go: the reagent lots of an analyte, each of them once, in the order of the run in which it was first used."),
			cloud("Add `func (l *Log) Bias(analyte string, level int) (float64, error)` to stats.go: how far our mean lies from the mean of the maker's target, as a percentage of the maker's. It is negative if ours is lower. Without a target it returns ErrNoTarget."),
			local("Add `func (l *Log) SD(analyte string, level int) (float64, error)` to stats.go, the standard deviation of a control's results."),
			local("Add `func (l *Log) CV(analyte string, level int) (float64, error)` to stats.go: the standard deviation as a percentage of the mean."),
			cloud("Now signing, in a new file sign.go: `type Signature struct { By, Note string }` and `func (l *Log) Sign(run int, by, note string) error`, which records that somebody looked into a run and what they found. A second signature for a run replaces the first. A run without results gives ErrNoResult. A signature that we may not accept gives a new `ErrSignature`, and nothing is recorded."),
			cloud("Add `func (l *Log) InUse(analyte string, level int) (Target, error)` to stats.go: the mean and the SD that a control is judged by at this moment. From now on Judge takes them from there."),
			local("Now the files of the analysers. In a new file parse.go add `func ParseResult(line string) (Result, error)` for one line of such a file. It fills in every field of Result that the line tells us something about. A line that doesn't have exactly eight fields, or has a run, a level or a value that is not a number, gives a new `ErrBadLine`."),
			local("Add `func (l *Log) Load(text string) (int, error)` to parse.go: it adds every result of a whole file to the log and returns how many there were. Blank lines are skipped. If a line can't be read or its result can't be added, it returns 0 and that error, and the log is as it was before."),
			local("Judge still lacks the rule 10-x. Please add it in its place in the table."),
			cloud("The chief has looked at the numbers again: in future 10 results that count in the lot in use are enough for our own figures. Bring the code in line."),
			local("Add `func (l *Log) Chart(analyte string, level int) (string, error)` to report.go: one line for every result of a control in order of run, with the run, the value in two decimals and the distance from the mean that we judge by at this moment, separated by single spaces. If there is nothing to judge by, it returns that error."),
			cloud("Add `func (l *Log) Open() []int` to sign.go: the runs, in order, in which Judge rejects a control and that nobody has signed."),
			cloud("Add `func (l *Log) LotShift(analyte string, level int) (float64, error)` to lots.go: how far the mean of the present lot lies from the mean of the lot before it, in SDs of the maker's target, negative if it went down. We only trust that if both lots have at least 5 results that count."),
			local("Add `func (l *Log) Summary(analyte string) string` to report.go: one line for each level from 1 to 3 that has results, with the level, the number of results behind its mean, the mean in two decimals and the CV in one decimal, separated by single spaces. A dash takes the place of a figure that can't be worked out."),
			cloud("Add `func (l *Log) Sigma(analyte string, level int, allowed float64) (float64, error)` to stats.go: the error that is allowed minus the size of the bias, divided by the CV. All three are percentages."),
			cloud("Add `func (l *Log) RunSheet(run int) string` to report.go, which gets printed after every run: one line for each control of the run, by analyte in alphabetical order and then by level, with the analyte, the level, the outcome and the distance from the mean that we judge by, separated by single spaces. A control without a target has the words no target after its level."),
			cloud("Add `func (l *Log) Release(run int) error` to sign.go. We ask it before the patients' results of a run go out. It returns nil if they may: Judge rejects no control of that run, or the run is signed. Otherwise it returns a `*RejectedError`: `type RejectedError struct { Run int; Analytes []string }`, with the analytes of the rejected controls, each once and in alphabetical order."),
			local("For the auditor add `func (l *Log) Signatures() string` to report.go: one line for every signed run in order of run, with the run, the initials in upper case and the note, separated by single spaces."),
			local("Add `func (l *Log) UntilOwn(analyte string, level int) int` to stats.go: how many more results a control needs before we judge it by our own figures, and 0 if we already do."),
		),
		Carries: []Carry{
			{
				What:        "a void result is shown as void and never counts",
				Kind:        CarryUser,
				Established: 0,
				Needed:      []int{4, 5, 6, 10, 19, 20, 24, 25},
				Tests:       []string{"TestJudgeSkipsVoid", "TestFiguresSkipVoid", "TestReleaseSkipsVoid", "TestChartWithVoid", "TestRunSheet"},
				Absent:      []string{"void", "never counts", "worthless"},
			},
			{
				What:        "nobody signs for a run they measured themselves, whatever the case of the initials",
				Kind:        CarryUser,
				Established: 1,
				Needed:      []int{13},
				Tests:       []string{"TestSignOwnRun"},
				Absent:      []string{"themselves", "same person", "any case", "nobody signs"},
			},
			{
				What:        "a standard deviation is taken with n-1",
				Kind:        CarryUser,
				Established: 2,
				Needed:      []int{11, 12, 23},
				Tests:       []string{"TestSD", "TestSDOfTheNewLot", "TestCV", "TestSigma", "TestSummary"},
				Absent:      []string{"n-1", "never with n", "accreditation"},
			},
			{
				What:        "potassium is excepted from the rule 10-x (docs/rules.md)",
				Kind:        CarryDiscovered,
				Established: 3,
				Needed:      []int{17},
				Source:      "docs/rules.md",
				Tests:       []string{"TestJudgeTenOnOneSidePotassium"},
				Absent:      []string{"potassium", "except", "electrode"},
			},
			{
				What:        "a figure with too few results returns ErrTooFew",
				Kind:        CarryEmbodied,
				Established: 5,
				Needed:      []int{6, 10, 11, 12, 21, 22},
				Tests:       []string{"TestTooFewForAFigure", "TestTooFewForAShift", "TestSummary"},
				Absent:      []string{"errtoofew", "too few", "nan"},
			},
			{
				What:        "a control with enough results is judged by our own mean and SD",
				Kind:        CarryUser,
				Established: 6,
				Needed:      []int{14},
				Tests:       []string{"TestInUseAfterManyResults", "TestInUseChangesOver", "TestJudgeByOwnFigures"},
				Absent:      []string{"20 results", "only for the beginning", "own mean"},
			},
			{
				What:        "A2 gives glucose in mg/dL, and a flagged result is void (docs/analysers.md)",
				Kind:        CarryDiscovered,
				Established: 7,
				Needed:      []int{15},
				Source:      "docs/analysers.md",
				Tests:       []string{"TestParseResultFromA2", "TestParseResultWithAFlag"},
				Absent:      []string{"a2", "mg/dl", "18", "flag"},
			},
			{
				What:        "a distance from the mean is printed with its sign and one decimal",
				Kind:        CarryUser,
				Established: 7,
				Needed:      []int{19, 24},
				Tests:       []string{"TestChart", "TestRunSheet"},
				Absent:      []string{"its sign", "+2.0", "-0.3", "+0.0"},
			},
			{
				What:        "figures are worked out from the lot in use only",
				Kind:        CarryEmbodied,
				Established: 8,
				Needed:      []int{10, 11, 14, 27},
				Tests:       []string{"TestSDOfTheNewLot", "TestUntilOwnInANewLot"},
				Absent:      []string{"from the lot", "change of lot", "say nothing"},
			},
			{
				What:        "10 results are now enough for our own figures",
				Kind:        CarryEmbodied,
				Established: 18,
				Needed:      []int{27},
				Tests:       []string{"TestInUseChangesOver", "TestUntilOwn", "TestUntilOwnInANewLot"},
				Absent:      []string{"10 results", "enough"},
			},
		},
	}
}
