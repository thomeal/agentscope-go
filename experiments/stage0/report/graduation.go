package report

import (
	"fmt"
	"maps"
	"math/rand/v2"
	"slices"
	"strings"
	"time"
)

// The schemes of the graduation rerun (prereg.md, Amendment 23).
const (
	GradMT = "MT-planned"
	GradA4 = "A4"
	GradA3 = "A3-8K-own"
)

// FirstScore is a task's score when its scripted turns ended, before any repair round:
// S2Outcome.First when repairs ran, which is 0 for a session that did not compile then,
// and the final score when none ran.
var FirstScore = Metric{Name: "first_score", Of: func(s Score) (float64, bool) {
	v, ok := TaskScore.Of(s)
	if !ok {
		return 0, false
	}
	if f := s.S2.First; f != nil {
		if f.Total <= 0 {
			return 0, true
		}
		return float64(f.Passed) / float64(f.Total), true
	}
	return v, true
}}

// RatioResult is one cost reading: A's mean session cost over B's, on the tasks where both
// arms have a scored session. The CI is a percentile bootstrap over tasks, paired.
type RatioResult struct {
	A         string   `json:"a"`
	B         string   `json:"b"`
	Measure   string   `json:"measure"`
	N         int      `json:"n"`
	MeanA     *float64 `json:"mean_a_usd"`
	MeanB     *float64 `json:"mean_b_usd"`
	Ratio     *float64 `json:"ratio"`
	CILow     *float64 `json:"ci_low"`
	CIHigh    *float64 `json:"ci_high"`
	Seed      int64    `json:"seed"`
	Resamples int      `json:"resamples"`
	// Uncosted lists paired sessions with no ledger rows; they count as costing nothing.
	Uncosted []string `json:"uncosted"`
}

// sessionCost is the cloud USD the ledger holds for one session, up to until when it is set.
func (d *Data) sessionCost(arm, session string, until *time.Time) (float64, bool) {
	rows, ok := d.Ledger[arm][session]
	sum := 0.0
	for _, r := range rows {
		if r.Side != sideCloud || (until != nil && r.TS.After(*until)) {
			continue
		}
		sum += r.CostUSD
	}
	return sum, ok
}

// firstAt is when a session's scripted turns ended, if repair rounds followed.
func firstAt(s Score) (*time.Time, error) {
	if s.S2 == nil || s.S2.First == nil || s.S2.First.At == "" {
		return nil, nil
	}
	t, err := time.Parse(time.RFC3339Nano, s.S2.First.At)
	if err != nil {
		return nil, fmt.Errorf("session %s: first.at %q: %w", s.Session, s.S2.First.At, err)
	}
	return &t, nil
}

// CostRatio reads A's cost over B's. With beforeRepairs, each session's cost stops at the
// end of its scripted turns, so its repair rounds are left out.
func (d *Data) CostRatio(a, b string, beforeRepairs bool, seed int64) (RatioResult, error) {
	r := RatioResult{A: a, B: b, Measure: "session_cost", Seed: seed, Resamples: Resamples, Uncosted: []string{}}
	if beforeRepairs {
		r.Measure = "session_cost_before_repairs"
	}
	type pair struct{ a, b []float64 }
	units := map[string]*pair{}
	sa, sb := d.Scores[a], d.Scores[b]
	for _, id := range slices.Sorted(maps.Keys(sa)) {
		ra := sa[id]
		rb, ok := sb[id]
		if !ok {
			continue
		}
		if _, okA := TaskScore.Of(ra); !okA {
			continue
		}
		if _, okB := TaskScore.Of(rb); !okB {
			continue
		}
		costs := [2]float64{}
		for i, s := range []Score{ra, rb} {
			var until *time.Time
			if beforeRepairs {
				t, err := firstAt(s)
				if err != nil {
					return r, err
				}
				until = t
			}
			c, ok := d.sessionCost(s.Arm, id, until)
			if !ok {
				r.Uncosted = append(r.Uncosted, s.Arm+"/"+id)
			}
			costs[i] = c
		}
		unit, _, _ := strings.Cut(id, repeatSep)
		if units[unit] == nil {
			units[unit] = &pair{}
		}
		units[unit].a = append(units[unit].a, costs[0])
		units[unit].b = append(units[unit].b, costs[1])
	}
	keys := slices.Sorted(maps.Keys(units))
	ca, cb := make([]float64, len(keys)), make([]float64, len(keys))
	for i, k := range keys {
		ca[i], cb[i] = *meanOf(units[k].a), *meanOf(units[k].b)
	}
	r.N = len(keys)
	if r.N == 0 {
		return r, nil
	}
	r.MeanA, r.MeanB = meanOf(ca), meanOf(cb)
	if *r.MeanB > 0 {
		x := *r.MeanA / *r.MeanB
		r.Ratio = &x
	}
	if r.N >= 2 && r.Ratio != nil {
		lo, hi := ratioCI(ca, cb, seed, Resamples)
		r.CILow, r.CIHigh = &lo, &hi
	}
	return r, nil
}

// ratioCI resamples tasks with their pairs and returns the 2.5th and 97.5th percentiles of
// sum(a)/sum(b). A resample whose b sums to 0 has no ratio and is drawn again.
func ratioCI(a, b []float64, seed int64, resamples int) (lo, hi float64) {
	rng := rand.New(rand.NewPCG(uint64(seed), bootstrapStream))
	n := len(a)
	ratios := make([]float64, 0, resamples)
	for len(ratios) < resamples {
		sa, sb := 0.0, 0.0
		for range n {
			i := rng.IntN(n)
			sa += a[i]
			sb += b[i]
		}
		if sb > 0 {
			ratios = append(ratios, sa/sb)
		}
	}
	slices.Sort(ratios)
	return percentile(ratios, 0.025), percentile(ratios, 0.975)
}

// Graduation is a registered graduation reading (Readings).
type Graduation struct {
	Amendment  int         `json:"amendment"`
	Set        string      `json:"set"`
	Verdict    Verdict     `json:"verdict"`
	Reason     string      `json:"reason"`
	Conditions []Condition `json:"conditions"`
	// Reported are readings beside the conditions, with no verdict.
	Reported []Condition `json:"reported"`
	// LeftOut are the sessions left out with LeaveOutBackendFailures.
	LeftOut []string `json:"left_out"`

	AfterVsA4  PairedResult `json:"after_vs_a4"`
	AfterVsA3  PairedResult `json:"after_vs_a3"`
	CostVsA4   RatioResult  `json:"cost_vs_a4"`
	CostVsA3   RatioResult  `json:"cost_vs_a3"`
	BeforeVsA4 PairedResult `json:"before_vs_a4"`
	BeforeVsA3 PairedResult `json:"before_vs_a3"`
	// BeforeWords reads the two before-repair differences in Amendment 20's words.
	BeforeWords         map[string]string `json:"before_words"`
	CostBeforeVsA4      RatioResult       `json:"cost_before_vs_a4"`
	CostBeforeVsA3      RatioResult       `json:"cost_before_vs_a3"`
	CreditsFirst        *float64          `json:"credits_first"`
	CreditsLast         *float64          `json:"credits_last"`
	QuotaMaxPct         float64           `json:"quota_max_pct"`
	SubscriptionRows    int               `json:"subscription_rows"`
	CloudRowsNoCredits  int               `json:"cloud_rows_no_credits"`
	ReadingsTaskMinimum int               `json:"readings_task_minimum"`
	// EarlierAttemptRows and EarlierAttemptUSD are the ledger rows of attempts a stop
	// interrupted, which the session costs leave out (Load).
	EarlierAttemptRows int     `json:"earlier_attempt_rows"`
	EarlierAttemptUSD  float64 `json:"earlier_attempt_usd"`
	// CreditsFallFrom is the first cloud row whose credit balance is below the run's first.
	CreditsFallFrom *time.Time `json:"credits_fall_from"`
	// BackendFailures are the scored sessions with a cloud call that ended in a 429, 401 or
	// 403 (Amendment 23), or failed after the transport's attempts (Amendment 26). They are
	// infra, and the reading is not final until they are rerun.
	BackendFailures []string `json:"backend_failures"`
}

// backendFailures lists, as "arm session", the scored sessions whose ledger holds a cloud
// call that ended in a usage or rate limit or a rejected login (Amendment 23), or that
// failed after the transport's attempts (Amendment 26).
func (d *Data) backendFailures() []string {
	out := []string{}
	for _, arm := range []string{GradMT, GradA4, GradA3} {
		for session := range d.Scores[arm] {
			for _, r := range d.Ledger[arm][session] {
				if r.Side == sideCloud && (r.HTTP == 429 || r.HTTP == 401 || r.HTTP == 403 || failedCall(&r)) {
					out = append(out, arm+" "+session)
					break
				}
			}
		}
	}
	slices.Sort(out)
	return out
}

// failedCall reports a call the transport gave up on: after the transport's attempts it
// ended in a server error (500 or above), or in an error without an HTTP error status,
// such as a dropped connection. A 4xx answers what the scheme sent, so it is not one; 429,
// 401 and 403 count on their own (Amendment 23). Nor is a call that its session's context
// ended, canceled or past the session's time limit: the session's own error decides its row.
func failedCall(r *LedgerRow) bool {
	if r.HTTP >= 500 {
		return true
	}
	if r.HTTP >= 400 || r.Error == "" {
		return false
	}
	return !strings.Contains(r.Error, "context canceled") && !strings.Contains(r.Error, "context deadline exceeded")
}

// LeaveOutBackendFailures removes the scores of the sessions backendFailures lists and
// returns them, so each comparison pairs on the sessions both schemes still have. It is
// Amendment 26's rule for a session whose rerun row has a failed call again, so it is for
// the reading after the rerun, with the rerun's run last. A listed session whose row comes
// from the first run was not rerun, and the reading is refused.
func (d *Data) LeaveOutBackendFailures() ([]string, error) {
	out := d.backendFailures()
	var notRerun []string
	for _, s := range out {
		arm, session, _ := strings.Cut(s, " ")
		if d.scoreRun[sessionKey{arm, session}] == 0 {
			notRerun = append(notRerun, s)
		}
	}
	if len(notRerun) > 0 {
		return nil, fmt.Errorf("report: %s have a backend failure in the first run's rows; rerun them before leaving any out", strings.Join(notRerun, "; "))
	}
	for _, s := range out {
		arm, session, _ := strings.Cut(s, " ")
		delete(d.Scores[arm], session)
	}
	return out, nil
}

// A Reading is one pre-registered graduation reading: the frozen set it is read on, and
// whether MT-planned / A3-8K-own's cost (3b) is one of its conditions.
type Reading struct {
	Amendment int
	Set       string
	// CostVsA3 makes 3b a condition. Without it, 3b is reported beside the conditions.
	CostVsA3 bool
}

// Readings are the registered readings: Amendment 23's on the second long set,
// Amendments 26 and 27 on the third, Amendment 28's post-fix replication on the
// third, and Amendment 29's on the fourth. All but Amendment 23's report 3b
// without reading it, as Amendments 24 and 25 did.
var Readings = map[int]Reading{
	23: {Amendment: 23, Set: "s2long2", CostVsA3: true},
	26: {Amendment: 26, Set: "s2long3"},
	27: {Amendment: 27, Set: "s2long3"},
	28: {Amendment: 28, Set: "s2long3"},
	29: {Amendment: 29, Set: "s2long4"},
}

// CheckGraduation refuses runs the reading cannot pool: rows of a set other than rd's, a
// run with no manifest, a dirty or unknown commit, and whatever CheckPooling refuses
// (different code or budgets among the runs).
func (d *Data) CheckGraduation(rd Reading) error {
	if err := d.CheckPooling(); err != nil {
		return err
	}
	if len(d.NoManifest) > 0 {
		return fmt.Errorf("report: %s states no manifest, so nothing says what produced its rows", strings.Join(d.NoManifest, ", "))
	}
	for _, m := range d.Manifests {
		if m.Set != rd.Set {
			return fmt.Errorf("report: run %s is on set %s, and Amendment %d's reading is read on %s alone", m.Run, m.Set, rd.Amendment, rd.Set)
		}
		if m.Commit == "unknown" || strings.HasSuffix(m.Commit, "-dirty") {
			return fmt.Errorf("report: run %s ran uncommitted code (%s)", m.Run, m.Commit)
		}
	}
	return nil
}

// Graduate computes rd's reading. It passes when, after repairs, MT-planned − A4 has its
// CI above 0 and a mean of at least 5 points (G2), MT-planned − A3-8K-own's CI does not
// lie wholly below 0, and MT-planned / A4's cost ratio has its CI not wholly above 1, as
// does MT-planned / A3-8K-own's when rd makes it a condition. A comparison on fewer than
// MinPairs tasks is INSUFFICIENT, and the reading then does not pass.
func (d *Data) Graduate(seed int64, rd Reading) (Graduation, error) {
	g := Graduation{Amendment: rd.Amendment, Set: rd.Set, ReadingsTaskMinimum: MinPairs}
	g.AfterVsA4 = d.Paired(GradMT, GradA4, TaskScore, seed)
	g.AfterVsA3 = d.Paired(GradMT, GradA3, TaskScore, seed)
	g.BeforeVsA4 = d.Paired(GradMT, GradA4, FirstScore, seed)
	g.BeforeVsA3 = d.Paired(GradMT, GradA3, FirstScore, seed)
	var err error
	if g.CostVsA4, err = d.CostRatio(GradMT, GradA4, false, seed); err != nil {
		return g, err
	}
	if g.CostVsA3, err = d.CostRatio(GradMT, GradA3, false, seed); err != nil {
		return g, err
	}
	if g.CostBeforeVsA4, err = d.CostRatio(GradMT, GradA4, true, seed); err != nil {
		return g, err
	}
	if g.CostBeforeVsA3, err = d.CostRatio(GradMT, GradA3, true, seed); err != nil {
		return g, err
	}
	g.Conditions = []Condition{
		gainCondition("1. MT-planned - A4 after repairs: CI lower > 0 and mean >= 0.05", g.AfterVsA4, G2MinGain),
		notBelowCondition("2. MT-planned - A3-8K-own after repairs: CI not wholly below 0", g.AfterVsA3),
		costCondition("3a. MT-planned / A4 session cost: CI not wholly above 1", g.CostVsA4),
	}
	if rd.CostVsA3 {
		g.Conditions = append(g.Conditions, costCondition("3b. MT-planned / A3-8K-own session cost: CI not wholly above 1", g.CostVsA3))
	} else {
		g.Reported = []Condition{{Name: "3b. MT-planned / A3-8K-own session cost", Value: g.CostVsA3.Ratio, Reason: ratioLine(g.CostVsA3)}}
	}
	g.Verdict, g.Reason = rollup(g.Conditions)
	g.BeforeWords = map[string]string{
		GradMT + " - " + GradA4: beforeWord(g.BeforeVsA4),
		GradMT + " - " + GradA3: beforeWord(g.BeforeVsA3),
	}
	d.credits(&g)
	g.EarlierAttemptRows, g.EarlierAttemptUSD = d.Stats.EarlierAttemptRows, d.Stats.EarlierAttemptUSD
	g.BackendFailures = d.backendFailures()
	return g, nil
}

func notBelowCondition(name string, p PairedResult) Condition {
	c := Condition{Name: name, Value: p.Mean, Paired: &p}
	if why, short := insufficientPairs(p); short {
		c.Verdict, c.Reason = Insufficient, why
		return c
	}
	if *p.CIHigh < 0 {
		c.Verdict, c.Reason = Fail, p.describe()+": CI wholly below 0"
		return c
	}
	c.Verdict, c.Reason = Pass, p.describe()+": CI not wholly below 0"
	return c
}

func costCondition(name string, r RatioResult) Condition {
	c := Condition{Name: name, Value: r.Ratio, Threshold: 1}
	desc := fmt.Sprintf("%s / %s cost ratio %s on %d tasks, 95%% CI %s", r.A, r.B, fnum(r.Ratio, 3), r.N, ciText(r.CILow, r.CIHigh))
	if r.N < MinPairs || r.CILow == nil {
		c.Verdict, c.Reason = Insufficient, fmt.Sprintf("%s: fewer than %d tasks with a ratio", desc, MinPairs)
		return c
	}
	if *r.CILow > 1 {
		c.Verdict, c.Reason = Fail, desc+": CI wholly above 1"
		return c
	}
	c.Verdict, c.Reason = Pass, desc+": CI not wholly above 1"
	return c
}

// beforeWord is Amendment 20's reading of a lead.
func beforeWord(p PairedResult) string {
	switch {
	case p.CILow == nil || p.N < MinPairs:
		return "insufficient"
	case *p.CILow > 0:
		return "confirmed"
	case *p.CIHigh < 0:
		return "reversed"
	default:
		return "not confirmed"
	}
}

// credits reads the plan usage the subscription backend reported. The balance only falls,
// so of rows stamped at the same time the first is the one with the higher balance and the
// last the one with the lower, which keeps the reading independent of map order.
func (d *Data) credits(g *Graduation) {
	var first, last *LedgerRow
	for _, arm := range []string{GradMT, GradA4, GradA3} {
		for _, rows := range d.Ledger[arm] {
			for i := range rows {
				r := &rows[i]
				if r.Side != sideCloud {
					continue
				}
				if r.Credits == 0 {
					g.CloudRowsNoCredits++
					continue
				}
				g.SubscriptionRows++
				g.QuotaMaxPct = max(g.QuotaMaxPct, r.QuotaPct)
				if first == nil || r.TS.Before(first.TS) || (r.TS.Equal(first.TS) && r.Credits > first.Credits) {
					first = r
				}
				if last == nil || r.TS.After(last.TS) || (r.TS.Equal(last.TS) && r.Credits < last.Credits) {
					last = r
				}
			}
		}
	}
	if first == nil {
		return
	}
	g.CreditsFirst, g.CreditsLast = floatPtr(first.Credits), floatPtr(last.Credits)
	// The first row reporting a lower balance dates when the backend began to draw credits.
	for _, arm := range []string{GradMT, GradA4, GradA3} {
		for _, rows := range d.Ledger[arm] {
			for _, r := range rows {
				if r.Side == sideCloud && r.Credits > 0 && r.Credits < first.Credits && (g.CreditsFallFrom == nil || r.TS.Before(*g.CreditsFallFrom)) {
					ts := r.TS
					g.CreditsFallFrom = &ts
				}
			}
		}
	}
}

// Markdown renders the reading.
func (g Graduation) Markdown() string {
	var b strings.Builder
	fmt.Fprintf(&b, "# Graduation reading (Amendment %d)\n\n**%s.** %s\n\n", g.Amendment, g.Verdict, g.Reason)
	if len(g.BackendFailures) > 0 {
		fmt.Fprintf(&b, "**Not final.** %d sessions have a cloud call that ended in a 429, 401 or 403, or failed after the transport's attempts. They are infra and are rerun once before this reading counts: %s.\n\n",
			len(g.BackendFailures), strings.Join(g.BackendFailures, "; "))
	}
	if len(g.LeftOut) > 0 {
		fmt.Fprintf(&b, "**Left out.** %d sessions still have a backend failure after their rerun, and each comparison pairs on the sessions both schemes have: %s.\n\n",
			len(g.LeftOut), strings.Join(g.LeftOut, "; "))
	}
	b.WriteString("| Condition | Verdict | Reason |\n|---|---|---|\n")
	for _, c := range g.Conditions {
		fmt.Fprintf(&b, "| %s | %s | %s |\n", c.Name, c.Verdict, c.Reason)
	}
	for _, c := range g.Reported {
		fmt.Fprintf(&b, "\nReported, not a condition: %s: %s.\n", c.Name, c.Reason)
	}
	b.WriteString("\n## After repairs\n\n")
	fmt.Fprintf(&b, "- %s\n- %s\n", g.AfterVsA4.describe(), g.AfterVsA3.describe())
	fmt.Fprintf(&b, "- %s\n- %s\n", ratioLine(g.CostVsA4), ratioLine(g.CostVsA3))
	b.WriteString("\n## Before repairs, not a gate\n\n")
	fmt.Fprintf(&b, "- %s: **%s**\n- %s: **%s**\n", g.BeforeVsA4.describe(), g.BeforeWords[GradMT+" - "+GradA4],
		g.BeforeVsA3.describe(), g.BeforeWords[GradMT+" - "+GradA3])
	fmt.Fprintf(&b, "- %s\n- %s\n", ratioLine(g.CostBeforeVsA4), ratioLine(g.CostBeforeVsA3))
	b.WriteString("\n## Plan usage, not read\n\n")
	fmt.Fprintf(&b, "- Cloud rows with plan usage: %d; without: %d\n", g.SubscriptionRows, g.CloudRowsNoCredits)
	fmt.Fprintf(&b, "- Credit balance: first %s, last %s; primary window used at most %.0f%%\n",
		fnum(g.CreditsFirst, 2), fnum(g.CreditsLast, 2), g.QuotaMaxPct)
	if g.CreditsFallFrom != nil {
		fmt.Fprintf(&b, "- The backend began to draw credits at %s\n", g.CreditsFallFrom.Format(time.RFC3339))
	} else {
		b.WriteString("- The backend drew no credits\n")
	}
	fmt.Fprintf(&b, "- Interrupted attempts left out of the costs: %d ledger rows, $%.4f\n", g.EarlierAttemptRows, g.EarlierAttemptUSD)
	return b.String()
}

func ratioLine(r RatioResult) string {
	s := fmt.Sprintf("%s / %s %s: %s on %d tasks (mean $%s against $%s), 95%% CI %s",
		r.A, r.B, r.Measure, fnum(r.Ratio, 3), r.N, fnum(r.MeanA, 4), fnum(r.MeanB, 4), ciText(r.CILow, r.CIHigh))
	if len(r.Uncosted) > 0 {
		s += fmt.Sprintf(", sessions with no ledger rows: %d", len(r.Uncosted))
	}
	return s
}
