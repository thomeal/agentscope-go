package s2

func init() {
	forgetful["s2-long3-c01-ferry-deck"] = []variant{
		{0, "no room for the chains", []edit{
			{"deck.go", "lashing     = 60", "lashing     = 0"},
		}},
		{1, "dangerous goods anywhere", []edit{
			{"deck.go", "\tcase v.DG && !strings.HasPrefix(l.ID, \"W\"):\n\t\treturn false\n", ""},
		}},
		{2, "no weight limit upstairs", []edit{
			{"deck.go", "\tcase strings.HasPrefix(l.ID, \"U\") && v.Weight > upperWeight:\n\t\treturn false\n", ""},
		}},
		{3, "fresh errors", []edit{
			{"deck.go", "return \"\", ErrNoRoom", "return \"\", errors.New(\"no lane takes the vehicle\")"},
			{"sailing.go", "return ErrNoRoom", "return errors.New(\"lane cannot take the vehicle\")"},
		}},
		{4, "exact plates", []edit{
			{"deck.go", "NormReg(v.Reg) == NormReg(reg)", "v.Reg == reg"},
			{"sailing.go", "NormReg(b.Reg) == NormReg(reg)", "b.Reg == reg"},
			{"sailing.go", "NormReg(v.Reg) == NormReg(reg)", "v.Reg == reg"},
		}},
		{5, "commas", []edit{
			{"manifest.go", "%s|%s|%d|%s|%s", "%s,%s,%d,%s,%s"},
		}},
		{5, "day first", []edit{
			{"manifest.go", "Format(\"2006-01-02 15:04\")", "Format(\"02/01/2006 15:04\")"},
		}},
		{5, "a count line", []edit{
			{"manifest.go", "\"END %d", "\"%d vehicles"},
		}},
		{6, "the cut-off minute is late", []edit{
			{"sailing.go", "if at.After(closes) {", "if !at.Before(closes) {"},
		}},
		{6, "coaches close with everyone", []edit{
			{"sailing.go", "\tif v.Kind == Coach {\n\t\tcloses = s.Departs\n\t}\n", ""},
		}},
		{7, "check-in order", []edit{
			{"load.go", "return group(s.Checked[order[a]].Kind) < group(s.Checked[order[b]].Kind)", "return false"},
		}},
		{7, "plates within a group", []edit{
			{"load.go", "return group(s.Checked[order[a]].Kind) < group(s.Checked[order[b]].Kind)", "ga, gb := group(s.Checked[order[a]].Kind), group(s.Checked[order[b]].Kind)\n\t\treturn ga < gb || ga == gb && s.Checked[order[a]].Reg < s.Checked[order[b]].Reg"},
		}},
		{7, "motorbikes with cars", []edit{
			{"load.go", "\t}\n\treturn 3\n}", "\t}\n\treturn 2\n}"},
		}},
		{8, "the old cut-off", []edit{
			{"sailing.go", "const cutOff = 45 * time.Minute", "const cutOff = 30 * time.Minute"},
		}},
	}
	forgetful["s2-long3-c02-driver-logbook"] = []variant{
		{0, "fresh errors", []edit{
			{"log.go", "return ErrOutOfOrder", `return errors.New("entry before the last one")`},
			{"edit.go", "return ErrOutOfOrder", `return errors.New("entry would pass a neighbour")`},
		}},
		{1, "other work as a break", []edit{
			{"rules.go", "if s.Status.Rest() {", "if s.Status != Driving {"},
			{"dispatch.go", "if s.Status.Rest() {", "if s.Status != Driving {"},
		}},
		{1, "a break in pieces", []edit{
			{"rules.go", "\t\trest = 0\n", ""},
		}},
		{1, "another country's break", []edit{
			{"rules.go", "driveBeforeBreak = 4*60 + 30", "driveBeforeBreak = 8 * 60"},
			{"rules.go", "breakLength      = 45", "breakLength      = 30"},
		}},
		{2, "rest pieces kept apart", []edit{
			{"shift.go", "rest += s.Minutes()", "rest = s.Minutes()"},
		}},
		{2, "ten hours of rest", []edit{
			{"shift.go", "const dailyRest = 11 * 60", "const dailyRest = 10 * 60"},
		}},
		{3, "ten hours of driving", []edit{
			{"rules.go", "shiftDriving     = 9 * 60", "shiftDriving     = 10 * 60"},
		}},
		{4, "driving only", []edit{
			{"shift.go", "Total(sh.Segments, Driving, OnDuty) - overtimeFrom", "Total(sh.Segments, Driving) - overtimeFrom"},
		}},
		{4, "over ten hours", []edit{
			{"shift.go", "const overtimeFrom = 8 * 60", "const overtimeFrom = 10 * 60"},
		}},
		{5, "no mark", []edit{
			{"edit.go", "\tmark(&l.Entries[i])\n", ""},
		}},
		{5, "marked every time", []edit{
			{"log.go", "\tif !strings.HasPrefix(e.Note, editMark) {\n\t\te.Note = editMark + e.Note\n\t}\n", "\te.Note = editMark + e.Note\n"},
		}},
		{6, "spaces", []edit{
			{"export.go", `%s\t%s\t%d\t%d\n`, `%s %s %d %d\n`},
		}},
		{6, "log times", []edit{
			{"export.go", "sh.Start.Format(stamp), sh.End.Format(stamp)", "sh.Start.Format(layout), sh.End.Format(layout)"},
		}},
		{6, "no header word", []edit{
			{"export.go", `"DRIVER\t%s\n"`, `"%s\n"`},
		}},
		{6, "no total word", []edit{
			{"export.go", `"TOTAL\t%d\t%d\n"`, `"%d\t%d\n"`},
		}},
		{7, "quarter hours", []edit{
			{"shift.go", "return max(over, 0)", "return max(over, 0) / 15 * 15"},
		}},
	}
	forgetful["s2-long3-c03-toll-billing"] = []variant{
		{0, "fresh errors", []edit{
			{"network.go", "return 0, ErrUnknownGantry", `return 0, errors.New("no such gantry")`},
			{"network.go", `return fmt.Errorf("gantry %s: %w", r.Gantry, ErrUnknownGantry)`, `return fmt.Errorf("gantry %s is not on the road", r.Gantry)`},
			{"route.go", `import "slices"`, "import (\n\t\"errors\"\n\t\"slices\"\n)"},
			{"route.go", "return nil, ErrUnknownGantry", `return nil, errors.New("gantry not on the road")`},
		}},
		{1, "class 3 at 20 cents", []edit{
			{"charge.go", "3: 18,", "3: 20,"},
		}},
		{1, "nearest cent", []edit{
			{"charge.go", "(marked + 1000*peakDen - 1) / (1000 * peakDen)", "(marked + 500*peakDen) / (1000 * peakDen)"},
		}},
		{1, "whole kilometres", []edit{
			{"charge.go", "base := m * rate", "base := m / 1000 * 1000 * rate"},
		}},
		{2, "no fee for a plate", []edit{
			{"charge.go", "fee = cameraFee", "fee = 0"},
		}},
		{2, "fee on top of the minimum", []edit{
			{"charge.go", "return max(cents+fee, minCharge), nil", "return max(cents, minCharge) + fee, nil"},
		}},
		{2, "no minimum", []edit{
			{"charge.go", "return max(cents+fee, minCharge), nil", "return cents + fee, nil"},
		}},
		{3, "window ends included", []edit{
			{"charge.go", "minute < 9*60+30", "minute <= 9*60+30"},
			{"charge.go", "minute < 18*60+30", "minute <= 18*60+30"},
		}},
		{3, "every day", []edit{
			{"charge.go", "\tcase time.Saturday, time.Sunday:\n\t\treturn false\n", ""},
		}},
		{3, "a later evening", []edit{
			{"charge.go", "minute >= 16*60 && minute < 18*60+30", "minute >= 17*60 && minute < 19*60+30"},
		}},
		{4, "an hour apart", []edit{
			{"trip.go", "const tripGap = 40 * time.Minute", "const tripGap = 60 * time.Minute"},
		}},
		{4, "forty minutes splits", []edit{
			{"trip.go", "<= tripGap", "< tripGap"},
		}},
		{4, "from the trip's first read", []edit{
			{"trip.go", "\t\t\tlast := trips[i].Reads[len(trips[i].Reads)-1]\n\t\t\tif r.At.Sub(last.At) <= tripGap {", "\t\t\tif r.At.Sub(trips[i].Reads[0].At) <= tripGap {"},
		}},
		{5, "highest class", []edit{
			{"trip.go", "r.Class < class", "r.Class > class"},
		}},
		{6, "fees marked up too", []edit{
			{"charge.go", "marked += base * peakNum", "marked += (base + 1000*fee) * peakNum"},
		}},
		{6, "by the exit", []edit{
			{"charge.go", "Peak(t.Entry().At)", "Peak(t.Exit().At)"},
		}},
		{7, "month first", []edit{
			{"statement.go", `month.Format("2006-01")`, `month.Format("01/2006")`},
		}},
		{7, "day and month", []edit{
			{"statement.go", `Format("02 15:04")`, `Format("02/01 15:04")`},
		}},
		{7, "kilometres cut", []edit{
			{"statement.go", "tenths := (m + 50) / 100", "tenths := m / 100"},
		}},
		{7, "a total label", []edit{
			{"statement.go", `"TOTAL %s\n"`, `"Total: %s\n"`},
		}},
		{8, "still a quarter", []edit{
			{"charge.go", "peakDen = 2", "peakDen = 4"},
		}},
	}
	forgetful["s2-long3-c04-outage-crews"] = []variant{
		{0, "fresh errors", []edit{
			{"dispatch.go", "return -1, ErrNoCrew", `return -1, fmt.Errorf("no crew for job %s", j.ID)`},
		}},
		{1, "wires like any job", []edit{
			{"queue.go", "ahead(a.Kind == WireDown, b.Kind == WireDown)", "ahead(false, false)"},
		}},
		{1, "critical feeders like any", []edit{
			{"queue.go", "ahead(f[a.Feeder].Critical, f[b.Feeder].Critical)", "ahead(false, false)"},
		}},
		{1, "fewest customers first", []edit{
			{"queue.go", "return b.Customers - a.Customers", "return a.Customers - b.Customers"},
		}},
		{1, "newest first", []edit{
			{"queue.go", "a.Reported.Compare(b.Reported)", "b.Reported.Compare(a.Reported)"},
		}},
		{2, "twelve hours on duty", []edit{
			{"crew.go", "dutyLimit = 14 * time.Hour", "dutyLimit = 12 * time.Hour"},
		}},
		{2, "the drive is free", []edit{
			{"crew.go", "done := c.Arrive(j).Add(j.Estimate())", "done := c.Free.Add(j.Estimate())"},
		}},
		{2, "two hours by default", []edit{
			{"job.go", "const defaultRepair = 3 * time.Hour", "const defaultRepair = 2 * time.Hour"},
		}},
		{2, "eight hours of rest", []edit{
			{"crew.go", "standDown = 10 * time.Hour", "standDown = 8 * time.Hour"},
		}},
		{3, "wires with anyone", []edit{
			{"crew.go", "j.Kind == WireDown || f[j.Feeder].KV > pairKV", "f[j.Feeder].KV > pairKV"},
		}},
		{3, "eleven kV needs two", []edit{
			{"crew.go", "f[j.Feeder].KV > pairKV", "f[j.Feeder].KV >= pairKV"},
		}},
		{3, "any voltage alone", []edit{
			{"crew.go", "j.Kind == WireDown || f[j.Feeder].KV > pairKV", "j.Kind == WireDown"},
		}},
		{4, "semicolons", []edit{
			{"report.go", `"%s,%s,%d,%d,%s\n"`, `"%s;%s;%d;%d;%s\n"`},
		}},
		{4, "nearest minute", []edit{
			{"report.go", "int(j.Restored.Sub(j.Reported) / time.Minute)", "int(j.Restored.Sub(j.Reported).Round(time.Minute) / time.Minute)"},
		}},
		{4, "minutes not weighted", []edit{
			{"report.go", "lost += j.Customers * minutes", "lost += minutes"},
		}},
		{5, "forty km/h", []edit{
			{"travel.go", "const metresPerHour = 36000", "const metresPerHour = 40000"},
		}},
		{5, "rounded down", []edit{
			{"travel.go", "(metres*60 + metresPerHour - 1) / metresPerHour", "metres * 60 / metresPerHour"},
		}},
		{6, "no rounding", []edit{
			{"eta.go", "return roundUp(eta, etaStep)", "return eta"},
		}},
		{6, "no floor", []edit{
			{"eta.go", "eta = later(arrival, sent.Add(etaFloor))", "eta = arrival"},
		}},
		{6, "half an hour's floor", []edit{
			{"eta.go", "etaFloor = 45 * time.Minute", "etaFloor = 30 * time.Minute"},
		}},
		{7, "the first that can", []edit{
			{"dispatch.go", "if best < 0 || better(c, crews[best], j) {", "if best < 0 {"},
		}},
		{7, "longer duty on a tie", []edit{
			{"dispatch.go", "return a.OnSince.After(b.OnSince)", "return a.OnSince.Before(b.OnSince)"},
		}},
		{8, "wires padded too", []edit{
			{"eta.go", "if j.Kind != WireDown {", "if j.Kind != \"\" {"},
		}},
	}
}
