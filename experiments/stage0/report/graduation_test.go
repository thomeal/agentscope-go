package report

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// gradTS is the end of every session's scripted turns in these fixtures.
var gradTS = time.Date(2026, 11, 26, 10, 0, 0, 0, time.UTC)

// gradSession is one S2 session of a graduation arm. With repaired set, its scripted turns
// ended on a build failure at gradTS, and the final score is after repairs.
type gradSession struct {
	score    float64
	repaired bool
	// before and after are the cloud USD the ledger holds before and after gradTS.
	before, after float64
}

func gradRows(arm string, tasks, repeats int, f func(task, rep int) gradSession) (scores, ledger []row) {
	for task := range tasks {
		for rep := range repeats {
			id := fmt.Sprintf("s2-long2-t%02d", task)
			if rep > 0 {
				id += fmt.Sprintf("%s%d", repeatSep, rep)
			}
			s := f(task, rep)
			out := row{"passed": int(math.Round(s.score * 40)), "total": 40}
			if s.repaired {
				out["first"] = row{"passed": 0, "total": 40, "at": gradTS.Format(time.RFC3339Nano)}
				out["repair_rounds"] = 2
			}
			scores = append(scores, row{"arm": arm, "session": id, "set": "s2long2", "retention": s.score, "s2": out, "error": ""})
			b := ledgerRow(arm, id, "cloud", "main", 1000, 0, 0, 10, s.before)
			b["ts"] = gradTS.Add(-time.Minute).Format(time.RFC3339Nano)
			b["credits"], b["quota_pct"] = 47000.5-float64(task), 2.0
			a := ledgerRow(arm, id, "cloud", "main", 1000, 0, 0, 10, s.after)
			a["ts"] = gradTS.Add(time.Minute).Format(time.RFC3339Nano)
			a["credits"], a["quota_pct"] = 46000.25-float64(task), 3.0
			local := ledgerRow(arm, id, "local", "main", 1000, 0, 0, 10, 0)
			ledger = append(ledger, b, a, local)
		}
	}
	return scores, ledger
}

func gradData(t *testing.T, tasks int, mt, a4, a3 func(task, rep int) gradSession) *Data {
	t.Helper()
	var scores, ledger []row
	for _, arm := range []struct {
		name string
		f    func(int, int) gradSession
	}{{GradMT, mt}, {GradA4, a4}, {GradA3, a3}} {
		s, l := gradRows(arm.name, tasks, 3, arm.f)
		scores, ledger = append(scores, s...), append(ledger, l...)
	}
	d, err := Load(writeRun(t, scores, ledger))
	if err != nil {
		t.Fatal(err)
	}
	return d
}

// spread varies a value by task, so CIs are not degenerate.
func spread(base float64, task int) float64 { return base + 0.02*float64(task%4) }

func verdicts(g Graduation) string {
	var vs []string
	for _, c := range g.Conditions {
		vs = append(vs, string(c.Verdict))
	}
	return strings.Join(vs, ",")
}

func TestGraduationPassesWhenAllThreeHold(t *testing.T) {
	d := gradData(t, 12,
		func(task, _ int) gradSession {
			return gradSession{score: spread(.85, task), before: spread(.10, task), after: .01}
		},
		func(task, _ int) gradSession {
			return gradSession{score: spread(.60, task) - .03*float64(task%3), before: spread(.10, task+1), after: .01}
		},
		func(task, _ int) gradSession {
			return gradSession{score: spread(.80, task+2), before: spread(.10, task+2), after: .01}
		},
	)
	g, err := d.Graduate(seed, Readings[23])
	if err != nil {
		t.Fatal(err)
	}
	if g.Verdict != Pass {
		t.Fatalf("verdict %s (%s): %s", g.Verdict, verdicts(g), g.Reason)
	}
	if g.AfterVsA4.N != 12 || g.CostVsA4.N != 12 {
		t.Errorf("units: score %d, cost %d; want 12 tasks, the repeats averaged", g.AfterVsA4.N, g.CostVsA4.N)
	}
}

func TestGraduationFailsOnAClearExtraCost(t *testing.T) {
	d := gradData(t, 12,
		func(task, _ int) gradSession {
			return gradSession{score: spread(.85, task), before: spread(.12, task), after: .01}
		},
		func(task, _ int) gradSession {
			return gradSession{score: spread(.60, task), before: spread(.10, task), after: .01}
		},
		func(task, _ int) gradSession {
			return gradSession{score: spread(.80, task), before: spread(.12, task), after: .01}
		},
	)
	g, err := d.Graduate(seed, Readings[23])
	if err != nil {
		t.Fatal(err)
	}
	if g.Verdict != Fail || g.Conditions[0].Verdict != Pass || g.Conditions[2].Verdict != Fail || g.Conditions[3].Verdict != Pass {
		t.Fatalf("verdict %s (%s), want FAIL on 3a alone: %s", g.Verdict, verdicts(g), g.Reason)
	}
	if r := *g.CostVsA4.Ratio; math.Abs(r-(spread(.12, 0)+.01+spread(.12, 1)+.01+spread(.12, 2)+.01+spread(.12, 3)+.01)/(spread(.10, 0)+.01+spread(.10, 1)+.01+spread(.10, 2)+.01+spread(.10, 3)+.01)) > 1e-9 {
		t.Errorf("ratio %v is not the ratio of the mean session costs", r)
	}
}

func TestGraduationFailsG2OnASmallLeadAndALossToTheSharedHistory(t *testing.T) {
	d := gradData(t, 12,
		func(task, _ int) gradSession { return gradSession{score: spread(.62, task), before: .1, after: .01} },
		func(task, _ int) gradSession { return gradSession{score: spread(.60, task), before: .1, after: .01} },
		func(task, _ int) gradSession { return gradSession{score: spread(.80, task), before: .1, after: .01} },
	)
	g, err := d.Graduate(seed, Readings[23])
	if err != nil {
		t.Fatal(err)
	}
	if g.Verdict != Fail || g.Conditions[0].Verdict != Fail || g.Conditions[1].Verdict != Fail {
		t.Fatalf("verdict %s (%s), want 1 and 2 to fail: %s", g.Verdict, verdicts(g), g.Reason)
	}
}

func TestGraduationIsInsufficientOnFewTasks(t *testing.T) {
	good := func(task, _ int) gradSession { return gradSession{score: spread(.85, task), before: .1, after: .01} }
	low := func(task, _ int) gradSession { return gradSession{score: spread(.50, task), before: .1, after: .01} }
	d := gradData(t, MinPairs-1, good, low, low)
	g, err := d.Graduate(seed, Readings[23])
	if err != nil {
		t.Fatal(err)
	}
	if g.Verdict != Insufficient {
		t.Fatalf("verdict %s (%s) on %d tasks, want INSUFFICIENT", g.Verdict, verdicts(g), MinPairs-1)
	}
	for _, w := range g.BeforeWords {
		if w != "insufficient" {
			t.Errorf("before-repair word %q on too few tasks", w)
		}
	}
}

// Before repairs, a session that was repaired scores 0 and costs only what it spent before
// its scripted turns ended; a session with no repairs keeps its score and whole cost.
func TestBeforeRepairsUsesTheFirstScoreAndTheCostUpToIt(t *testing.T) {
	d := gradData(t, 12,
		func(task, _ int) gradSession {
			return gradSession{score: spread(.85, task), repaired: true, before: spread(.10, task), after: .05}
		},
		func(task, _ int) gradSession {
			return gradSession{score: spread(.60, task), before: spread(.10, task), after: .05}
		},
		func(task, _ int) gradSession {
			return gradSession{score: spread(.70, task), before: spread(.10, task), after: .05}
		},
	)
	g, err := d.Graduate(seed, Readings[23])
	if err != nil {
		t.Fatal(err)
	}
	if m := *g.BeforeVsA4.Mean; math.Abs(m+.63) > 1e-9 {
		t.Errorf("before-repair MT - A4 mean %v, want -0.63: a repaired session scores 0 before its repairs", m)
	}
	if g.BeforeWords[GradMT+" - "+GradA4] != "reversed" {
		t.Errorf("before-repair word %q, want reversed", g.BeforeWords[GradMT+" - "+GradA4])
	}
	if m := *g.AfterVsA4.Mean; math.Abs(m-.25) > 1e-9 {
		t.Errorf("after-repair mean %v, want 0.25", m)
	}
	// MT's cost before repairs leaves out the row after gradTS; A4 was not repaired, so its
	// whole cost counts on both readings.
	if a, b := *g.CostBeforeVsA4.MeanA, *g.CostBeforeVsA4.MeanB; math.Abs(a-(b-.05)) > 1e-9 {
		t.Errorf("before-repair costs %v and %v, want MT's to lack its $0.05 repair row", a, b)
	}
	if a, b := *g.CostVsA4.MeanA, *g.CostVsA4.MeanB; math.Abs(a-b) > 1e-9 {
		t.Errorf("whole-session costs %v and %v, want them equal", a, b)
	}
}

func TestGraduationReadsThePlanUsage(t *testing.T) {
	same := func(task, _ int) gradSession { return gradSession{score: .7, before: .1, after: .01} }
	d := gradData(t, 12, same, same, same)
	g, err := d.Graduate(seed, Readings[23])
	if err != nil {
		t.Fatal(err)
	}
	if g.CreditsFirst == nil || *g.CreditsFirst != 47000.5 || *g.CreditsLast != 46000.25-11 || g.QuotaMaxPct != 3 {
		t.Errorf("credits %s to %s, quota %v", fnum(g.CreditsFirst, 2), fnum(g.CreditsLast, 2), g.QuotaMaxPct)
	}
	// The run's first balance is task 0's before-row. Task 1's before-row, stamped at the same
	// time, is already lower, so the fall dates from that time.
	if g.CreditsFallFrom == nil || !g.CreditsFallFrom.Equal(gradTS.Add(-time.Minute)) {
		t.Errorf("credits fell from %v", g.CreditsFallFrom)
	}
	if g.SubscriptionRows != 3*12*3*2 || g.CloudRowsNoCredits != 0 {
		t.Errorf("rows with plan usage %d, without %d", g.SubscriptionRows, g.CloudRowsNoCredits)
	}
	if md := g.Markdown(); !strings.Contains(md, "Graduation reading") || !strings.Contains(md, "Before repairs, not a gate") {
		t.Errorf("markdown lacks its sections:\n%s", md)
	}
}

func TestRatioCIIsDeterministicAndBracketsTheRatio(t *testing.T) {
	a := []float64{.10, .12, .15, .09, .11, .13, .10, .14, .12, .10, .11, .16}
	b := []float64{.09, .10, .12, .10, .10, .11, .09, .12, .11, .09, .10, .13}
	lo, hi := ratioCI(a, b, seed, Resamples)
	lo2, hi2 := ratioCI(a, b, seed, Resamples)
	if lo != lo2 || hi != hi2 {
		t.Fatal("the same seed gave another CI")
	}
	sa, sb := 0.0, 0.0
	for i := range a {
		sa, sb = sa+a[i], sb+b[i]
	}
	if r := sa / sb; lo > r || hi < r || lo >= hi {
		t.Errorf("CI [%v, %v] does not bracket %v", lo, hi, r)
	}
}

// A stop leaves an interrupted attempt's ledger rows behind, and the resumed run appends
// the rerun's rows under the same session; only the scored attempt's rows count.
func TestLoadLeavesOutAnInterruptedAttempt(t *testing.T) {
	started := gradTS.Add(-time.Hour)
	score := row{"arm": GradA4, "session": "s2-long2-t00", "set": "s2long2", "retention": .5,
		"s2": row{"passed": 20, "total": 40}, "error": "", "started": started.Format(time.RFC3339Nano)}
	old := ledgerRow(GradA4, "s2-long2-t00", "cloud", "main", 1000, 0, 0, 10, .5)
	old["ts"] = started.Add(-time.Minute).Format(time.RFC3339Nano)
	kept := ledgerRow(GradA4, "s2-long2-t00", "cloud", "main", 1000, 0, 0, 10, .1)
	kept["ts"] = started.Add(time.Minute).Format(time.RFC3339Nano)
	d, err := Load(writeRun(t, []row{score}, []row{old, kept}))
	if err != nil {
		t.Fatal(err)
	}
	rows := d.Ledger[GradA4]["s2-long2-t00"]
	if len(rows) != 1 || rows[0].CostUSD != .1 {
		t.Fatalf("session rows %+v; want the scored attempt's alone", rows)
	}
	if d.Stats.EarlierAttemptRows != 1 || d.Stats.EarlierAttemptUSD != .5 {
		t.Errorf("stats %d rows, $%v", d.Stats.EarlierAttemptRows, d.Stats.EarlierAttemptUSD)
	}
}

func TestCheckGraduationRefusesOtherSetsAndUncommittedCode(t *testing.T) {
	write := func(set, commit string) string {
		dir := writeBareRun(t, []row{{"arm": GradA4, "session": "s2-long2-t00", "set": "s2long2", "retention": .5, "s2": row{"passed": 1, "total": 2}, "error": ""}}, nil)
		raw, _ := json.Marshal(Manifest{Run: filepath.Base(dir), Set: set, Commit: commit, Budgets: map[string]any{"repair_rounds": 3}})
		if err := os.WriteFile(filepath.Join(dir, ManifestFile), raw, 0o644); err != nil {
			t.Fatal(err)
		}
		return dir
	}
	for name, tc := range map[string]struct {
		dirs []string
		want string
	}{
		"clean":       {[]string{write("s2long2", "abc"), write("s2long2", "abc")}, ""},
		"another set": {[]string{write("s2long2", "abc"), write("s2long", "abc")}, "set s2long"},
		"dirty":       {[]string{write("s2long2", "abc-dirty")}, "uncommitted"},
		"other code":  {[]string{write("s2long2", "abc"), write("s2long2", "def")}, "different code"},
		"no manifest": {[]string{writeBareRun(t, []row{{"arm": GradA4, "session": "x", "set": "s2long2", "error": ""}}, nil)}, "no manifest"},
	} {
		d, err := Load(tc.dirs...)
		if err != nil {
			t.Fatal(err)
		}
		err = d.CheckGraduation(Readings[23])
		if tc.want == "" && err != nil || tc.want != "" && (err == nil || !strings.Contains(err.Error(), tc.want)) {
			t.Errorf("%s: %v, want %q", name, err, tc.want)
		}
	}
}

func TestGraduationListsSessionsWithBackendFailures(t *testing.T) {
	same := func(task, _ int) gradSession { return gradSession{score: .7, before: .1, after: .01} }
	var scores, ledger []row
	for _, arm := range []string{GradMT, GradA4, GradA3} {
		s, l := gradRows(arm, 12, 3, same)
		scores, ledger = append(scores, s...), append(ledger, l...)
	}
	limit := ledgerRow(GradA4, "s2-long2-t03", "cloud", "main", 0, 0, 0, 0, 0)
	limit["http"], limit["ts"] = 429, gradTS.Format(time.RFC3339Nano)
	// A dropped connection, a body cut short and a server error after the transport's
	// attempts are failures too. A call its session's context ended, a call that
	// succeeded on a retry, and a 400 that answers what the scheme sent are not.
	dropped := ledgerRow(GradMT, "s2-long2-t05", "cloud", "main", 0, 0, 0, 0, 0)
	dropped["attempt"], dropped["http"], dropped["error"] = 9, 0, "Post \"https://example\": EOF"
	cut := ledgerRow(GradA4, "s2-long2-t06", "cloud", "brief", 0, 0, 0, 0, 0)
	cut["attempt"], cut["error"] = 9, "unexpected EOF"
	server := ledgerRow(GradA3, "s2-long2-t07", "cloud", "fork", 0, 0, 0, 0, 0)
	server["attempt"], server["http"] = 9, 503
	canceled := ledgerRow(GradMT, "s2-long2-t08", "cloud", "main", 0, 0, 0, 0, 0)
	canceled["http"], canceled["error"] = 0, "context canceled"
	timedOut := ledgerRow(GradA3, "s2-long2-t08", "cloud", "main", 0, 0, 0, 0, 0)
	timedOut["http"], timedOut["error"] = 0, "context deadline exceeded"
	retried := ledgerRow(GradA4, "s2-long2-t09", "cloud", "main", 10, 0, 0, 1, .001)
	retried["attempt"] = 5
	refused := ledgerRow(GradMT, "s2-long2-t10", "cloud", "main", 0, 0, 0, 0, 0)
	refused["http"], refused["error"] = 400, `{"error":{"code":"context_length_exceeded"}}`
	ledger = append(ledger, limit, dropped, cut, server, canceled, timedOut, retried, refused)
	d, err := Load(writeRun(t, scores, ledger))
	if err != nil {
		t.Fatal(err)
	}
	g, err := d.Graduate(seed, Readings[23])
	if err != nil {
		t.Fatal(err)
	}
	want := []string{GradA3 + " s2-long2-t07", GradA4 + " s2-long2-t03", GradA4 + " s2-long2-t06", GradMT + " s2-long2-t05"}
	if !slices.Equal(g.BackendFailures, want) || !strings.Contains(g.Markdown(), "Not final") {
		t.Errorf("backend failures %v, want %v", g.BackendFailures, want)
	}

	// Before the rerun, nothing is left out.
	if left, err := d.LeaveOutBackendFailures(); err == nil || !strings.Contains(err.Error(), "rerun them") || left != nil {
		t.Fatalf("leaving out first-run failures: %v, %v", left, err)
	}
	// A rerun whose rows fail again: Amendment 26 then leaves those sessions out, and each
	// comparison pairs on the sessions both schemes still have, over the same 12 tasks.
	failed := map[string]bool{}
	for _, s := range want {
		failed[s] = true
	}
	var rerunScores, rerunLedger []row
	for _, r := range scores {
		if failed[r["arm"].(string)+" "+r["session"].(string)] {
			rerunScores = append(rerunScores, r)
		}
	}
	for _, r := range ledger {
		if failed[r["arm"].(string)+" "+r["session"].(string)] {
			rerunLedger = append(rerunLedger, r)
		}
	}
	if d, err = Load(writeRun(t, scores, ledger), writeRun(t, rerunScores, rerunLedger)); err != nil {
		t.Fatal(err)
	}
	left, err := d.LeaveOutBackendFailures()
	if err != nil || !slices.Equal(left, want) {
		t.Fatalf("left out %v (%v), want %v", left, err, want)
	}
	g, err = d.Graduate(seed, Readings[26])
	if err != nil {
		t.Fatal(err)
	}
	g.LeftOut = left
	if len(g.BackendFailures) != 0 || g.AfterVsA4.N != 12 || g.AfterVsA4.Rows != 33 || g.AfterVsA3.Rows != 34 {
		t.Errorf("after leaving out: failures %v, MT-A4 %d tasks %d rows, MT-A3 %d rows",
			g.BackendFailures, g.AfterVsA4.N, g.AfterVsA4.Rows, g.AfterVsA3.Rows)
	}
	if md := g.Markdown(); strings.Contains(md, "Not final") || !strings.Contains(md, "**Left out.** 4 sessions") {
		t.Errorf("markdown:\n%s", md)
	}
}

// TestAmendment26ReportsTheCostAgainstTheSharedHistory: on rows where MT-planned clearly
// costs more than A3-8K-own and passes everything else, Amendment 23's reading fails on 3b,
// and Amendment 26's passes on its three conditions and reports 3b's failure beside them.
func TestAmendment26ReportsTheCostAgainstTheSharedHistory(t *testing.T) {
	d := gradData(t, 12,
		func(task, _ int) gradSession {
			return gradSession{score: spread(.85, task), before: spread(.10, task), after: .01}
		},
		func(task, _ int) gradSession {
			return gradSession{score: spread(.60, task), before: spread(.10, task+1), after: .01}
		},
		func(task, _ int) gradSession {
			return gradSession{score: spread(.80, task+2), before: spread(.05, task), after: .005}
		},
	)
	g23, err := d.Graduate(seed, Readings[23])
	if err != nil {
		t.Fatal(err)
	}
	if g23.Verdict != Fail || len(g23.Conditions) != 4 || g23.Conditions[3].Verdict != Fail || len(g23.Reported) != 0 {
		t.Fatalf("Amendment 23: verdict %s (%s), %d reported", g23.Verdict, verdicts(g23), len(g23.Reported))
	}
	g26, err := d.Graduate(seed, Readings[26])
	if err != nil {
		t.Fatal(err)
	}
	if g26.Verdict != Pass || verdicts(g26) != "PASS,PASS,PASS" {
		t.Fatalf("Amendment 26: verdict %s (%s): %s", g26.Verdict, verdicts(g26), g26.Reason)
	}
	if len(g26.Reported) != 1 || g26.Reported[0].Verdict != "" || !strings.HasPrefix(g26.Reported[0].Name, "3b.") ||
		g26.Reported[0].Value == nil || *g26.Reported[0].Value != *g26.CostVsA3.Ratio {
		t.Fatalf("Amendment 26 reports %+v, want 3b's ratio without a verdict", g26.Reported)
	}
	md := g26.Markdown()
	_, line, _ := strings.Cut(md, "Reported, not a condition: 3b.")
	line, _, _ = strings.Cut(line, "\n")
	if !strings.Contains(md, "# Graduation reading (Amendment 26)") || line == "" ||
		strings.Contains(line, "PASS") || strings.Contains(line, "FAIL") || strings.Contains(line, "wholly") {
		t.Errorf("markdown:\n%s", md)
	}
	if g26.Amendment != 26 || g26.Set != "s2long3" {
		t.Errorf("reading names Amendment %d on %s", g26.Amendment, g26.Set)
	}
}

// TestCheckGraduationReadsEachAmendmentOnItsOwnSet: Amendment 26 reads the third long set
// alone, and Amendment 23 the second.
func TestCheckGraduationReadsEachAmendmentOnItsOwnSet(t *testing.T) {
	write := func(set string) string {
		dir := writeBareRun(t, []row{{"arm": GradA4, "session": "s2-long3-t00", "set": set, "retention": .5, "s2": row{"passed": 1, "total": 2}, "error": ""}}, nil)
		raw, _ := json.Marshal(Manifest{Run: filepath.Base(dir), Set: set, Commit: "abc", Budgets: map[string]any{"repair_rounds": 3}})
		if err := os.WriteFile(filepath.Join(dir, ManifestFile), raw, 0o644); err != nil {
			t.Fatal(err)
		}
		return dir
	}
	for _, tc := range []struct {
		amendment int
		set, want string
	}{
		{26, "s2long3", ""},
		{26, "s2long2", "read on s2long3 alone"},
		{27, "s2long3", ""},
		{27, "s2long2", "read on s2long3 alone"},
		{23, "s2long3", "read on s2long2 alone"},
		{29, "s2long4", ""},
		{29, "s2long3", "read on s2long4 alone"},
	} {
		d, err := Load(write(tc.set))
		if err != nil {
			t.Fatal(err)
		}
		err = d.CheckGraduation(Readings[tc.amendment])
		if tc.want == "" && err != nil || tc.want != "" && (err == nil || !strings.Contains(err.Error(), tc.want)) {
			t.Errorf("Amendment %d on %s: %v, want %q", tc.amendment, tc.set, err, tc.want)
		}
	}
}
