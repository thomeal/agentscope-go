package s2

func init() {
	forgetful["s2-long4-b01-merit-dispatch"] = []variant{
		{0, "periods from 0", []edit{
			{"plan.go", "period = 1\n\tfor", "period = 0\n\tfor"},
			{"plan.go", "period, mw = n, need", "period, mw = n-1, need"},
			{"report.go", "if period < 1 || period > PeriodsPerDay {", "if period < 0 || period >= PeriodsPerDay {"},
			{"report.go", "(period-1)/2, (period-1)%2*30", "period/2, period%2*30"},
			{"report.go", "id, n, mw, cents)", "id, n-1, mw, cents)"},
		}},
		{1, "wind counted", []edit{{"security.go", `mw == 0 || u.Fuel == "wind"`, "mw == 0"}}},
		{1, "rounded down", []edit{{"security.go", "(need+reserveShare-1)/reserveShare", "need/reserveShare"}}},
		{2, "another length", []edit{{"security.go", "minRun       = 6", "minRun       = 4"}}},
		{2, "no exceptions", []edit{
			{"security.go", `u.Fuel == "hydro"`, `u.Fuel == "none"`},
			{"security.go", "end <= PeriodsPerDay && end-start < minRun", "end-start < minRun"},
		}},
		{3, "training units sent out", []edit{
			{"report.go", "strings.HasPrefix(id, training) || len(p.Starts(id)) == 0", "len(p.Starts(id)) == 0"},
			{"report.go", "n <= PeriodsPerDay && !strings.HasPrefix(id, training)", "n <= PeriodsPerDay"},
		}},
		{4, "the hospital like any other", []edit{{"security.go", "if f.Name != hospital {", "if true {"}}},
		{5, "loaded by what they're paid", []edit{{"unit.go", "out[a].Offer < out[b].Offer", "Pay(out[a]) < Pay(out[b])"}}},
		{6, "part cents dropped", []edit{{"cost.go", "return (mw*rate + 1) / 2", "return mw * rate / 2"}}},
		{7, "the first limit", []edit{{"cost.go", "const payLimit = 24000", "const payLimit = 30000"}}},
		{7, "waste limited too", []edit{{"cost.go", "\tif u.Fuel == \"waste\" {\n\t\treturn u.Offer\n\t}\n", ""}}},
		{8, "the biggest first", []edit{{"security.go", "return may[a].LoadMW < may[b].LoadMW", "return may[a].LoadMW > may[b].LoadMW"}}},
	}
	forgetful["s2-long4-b02-isolation-permits"] = []variant{
		{0, "tags compared as typed", []edit{
			{"lists.go", "if t == pt.Tag {", "if t == tag && pt.Kind != \"\" {"},
			{"lists.go", "b.holds(p, pt)", "b.holds(p, Point{Tag: tag, Kind: pt.Kind})"},
		}},
		{1, "one longest time", []edit{{"rules.go", `"cold": 12 * 60, "hot": 8 * 60, "entry": 4 * 60`, `"cold": 24 * 60, "hot": 24 * 60, "entry": 24 * 60`}}},
		{1, "anyone may hold it", []edit{
			{"actions.go", "case by == p.Holder:", `case by == "":`},
			{"actions.go", "if holder == p.Issuer {", "if holder == by && holder == \"\" {"},
		}},
		{2, "other gas rules", []edit{
			{"rules.go", `"hot": 120, "entry": 60`, `"hot": 240, "entry": 240`},
			{"rules.go", "testGoodFor = 30", "testGoodFor = 60"},
		}},
		{3, "only what succeeds is written", []edit{{"actions.go", `event = "refused " + event`, "return err"}}},
		{3, "only Issue writes", []edit{{"actions.go", "\tb.record(id, event, by)\n\treturn err", "\tif event == \"issue\" {\n\t\tb.record(id, event, by)\n\t}\n\treturn err"}}},
		{4, "contractors like anyone", []edit{{"actions.go", `strings.HasPrefix(by, "ext.")`, `strings.TrimSpace(by) == ""`}}},
		{5, "locks end with the time", []edit{{"rules.go", "case Issued:\n\t\treturn true", "case Issued:\n\t\treturn !b.over(p)"}}},
		{6, "all locks stay on", []edit{{"rules.go", `return pt.Kind != "valve"`, "return true"}}},
		{6, "all locks come off", []edit{{"rules.go", `return pt.Kind != "valve"`, "return false"}}},
		{7, "by number only", []edit{{"lists.go", "if a.Expires != c.Expires {", "if false {"}}},
		{7, "by ID as text", []edit{{"lists.go", "return number(a.ID) < number(c.ID)", "return a.ID < c.ID"}}},
		{8, "over a minute later", []edit{{"rules.go", "b.now() >= p.Expires", "b.now() > p.Expires"}}},
	}
	forgetful["s2-long4-b03-bar-cutting"] = []variant{
		{0, "positions without the cuts", []edit{{"saw.go", "at += c.Length + kerf", "at += c.Length"}}},
		{0, "the best filling without the cuts", []edit{
			{"plan.go", "room := b.Usable() + kerf", "room := b.Usable()"},
			{"plan.go", "at >= p.Length+kerf", "at >= p.Length"},
			{"plan.go", "at-p.Length-kerf", "at-p.Length"},
		}},
		{1, "new bars put on the rack itself", []edit{{"plan.go", "try := rack.forTrying()", "try := rack"}}},
		{2, "every piece on the saw", []edit{{"job.go", "return p.Length < shortestSawn", "return p.Length < 1"}}},
		{2, "labels without the crane", []edit{{"sheets.go", "if c.Length >= craneFrom {", "if c.Length < 0 && craneFrom > 0 {"}}},
		{3, "only the first bad line", []edit{{"parse.go", `errs = append(errs, fmt.Errorf("line %d: %w", n+1, err))`, `return fmt.Errorf("line %d: %w", n+1, err)`}}},
		{4, "galvanised like the rest", []edit{{"rack.go", `if strings.HasSuffix(b.Section, "Z") {`, `if b.Section == "" {`}}},
		{5, "always the first offcut", []edit{{"rack.go", "strconv.Itoa(n+1), length", "strconv.Itoa(n*0+1), length"}}},
		{6, "measured from the first piece", []edit{{"saw.go", "at := bc.Bar.front()", "at := 0"}}},
		{7, "the first limit for all", []edit{
			{"rack.go", "return b.Length >= 1200", "return b.Length >= 500"},
			{"rack.go", "return b.Length >= 600", "return b.Length >= 500"},
		}},
		{7, "one new limit for all", []edit{{"rack.go", "return b.Length >= 1200", "return b.Length >= 600"}}},
	}
	forgetful["s2-long4-b04-water-reads"] = []variant{
		{0, "a dial without an end", []edit{{"use.go", "return value % m.size(), nil", "return value, nil"}}},
		{1, "litres put on the dial", []edit{{"use.go", "b.Usual(serial, day)*(day-r.Day)/m.Step", "b.Usual(serial, day)*(day-r.Day)*m.Step/m.Step"}}},
		{2, "no access as a reading", []edit{{"reads.go", "return r.Code == NoAccess })", `return r.Code == "none" })`}}},
		{2, "a letter after one round", []edit{{"reads.go", "n >= 2 && lines[n-1].Code == NoAccess && lines[n-2].Code == NoAccess", "n >= 1 && lines[n-1].Code == NoAccess"}}},
		{2, "an exchange like any reading", []edit{{"use.go", "if all[i].Code != Exchanged {", "if true {"}}},
		{3, "usual use from every reading", []edit{{"use.go", "return r.Day >= before || r.Code == Estimated", "return r.Day >= before"}}},
		{4, "alarms for new meters", []edit{{"watch.go", "alarmHabits = 4 ", "alarmHabits = 1 "}}},
		{5, "twice the usual use", []edit{
			{"watch.go", "alarmTimes  = 3 ", "alarmTimes  = 2 "},
			{"watch.go", "alarmFrom   = 500", "alarmFrom   = 0"},
		}},
		{6, "the line deleted", []edit{{"reads.go", "lines[slices.Index(lines, r)].Void = true", "lines = slices.Delete(lines, slices.Index(lines, r), slices.Index(lines, r)+1)"}}},
		{7, "each bill for itself", []edit{{
			"use.go",
			"return b.cubesUntil(serial, to) - b.cubesUntil(serial, from), nil",
			"litres := 0\n\tfor _, iv := range b.Intervals(serial) {\n\t\tif iv.From >= from && iv.To <= to {\n\t\t\tlitres += iv.Litres\n\t\t}\n\t}\n\treturn litres / 1000, nil",
		}}},
	}
}
