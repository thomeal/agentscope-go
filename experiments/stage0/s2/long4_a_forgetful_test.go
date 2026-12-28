package s2

func init() {
	forgetful["s2-long4-a01-blood-bank"] = []variant{
		{0, "fresh errors", []edit{
			{"stock.go", "st != InStock && st != Quarantined {\n\t\treturn ErrState", "st != InStock && st != Quarantined {\n\t\treturn errors.New(\"cannot discard this unit\")"},
			{"reserve.go", "return ErrState", `return errors.New("unit is not available")`},
			{"reserve.go", "return 0, ErrState", `return 0, errors.New("unit is not reserved")`},
		}},
		{1, "every lapsed unit goes back in stock", []edit{{"reserve.go", "\t\tnext := InStock\n\t\tif u.Expired(DayOf(now)) {\n\t\t\tnext = Discarded\n\t\t}\n\t\ts.change(i, next, now)", "\t\ts.change(i, InStock, now)"}}},
		{2, "a newborn is like anyone else", []edit{{"match.go", "\tif p.newborn() && u.DaysLeft(day) < newbornDays {\n\t\treturn false\n\t}\n", ""}}},
		{3, "later changes leave no entry", []edit{
			{"stock.go", "s.change(i, Discarded, now)", "s.units[i].Status, s.units[i].Since = Discarded, now"},
			{"stock.go", "s.units[i].Patient = \"\"\n\t\t\ts.change(i, Quarantined, now)", "s.units[i].Patient = \"\"\n\t\t\ts.units[i].Status, s.units[i].Since = Quarantined, now"},
			{"reserve.go", "s.change(i, Reserved, now)", "s.units[i].Status, s.units[i].Since = Reserved, now"},
			{"reserve.go", "s.change(i, Issued, now)", "s.units[i].Status, s.units[i].Since = Issued, now"},
			{"reserve.go", "s.change(i, Transfused, now)", "s.units[i].Status, s.units[i].Since = Transfused, now"},
		}},
		{4, "patient numbers in full", []edit{{"report.go", `return "***" + number[max(len(number)-3, 0):]`, "return number"}}},
		{5, "the last day as it is written", []edit{{"delivery.go", "Expires: day - 1", "Expires: day"}}},
		{5, "every unit goes in stock", []edit{{"delivery.go", "\tif strings.TrimSpace(fields[3]) == \"H\" {\n\t\tu.Status = Quarantined\n\t}\n", ""}}},
		{5, "every line is a unit", []edit{{"delivery.go", `if line == "" || strings.HasPrefix(line, "#") {`, `if line == "" {`}}},
		{6, "O- offered to everyone", []edit{{"match.go", "\tif u.Group == \"O-\" && p.Group != \"O-\" {\n\t\treturn false\n\t}\n", ""}}},
		{7, "alphabetical", []edit{{"report.go", `var reportGroups = []string{"O-", "O+", "B-", "B+", "A-", "A+", "AB-", "AB+"}`, "var reportGroups = Groups"}}},
		{8, "the old time", []edit{{"reserve.go", "holdMinutes = 48 * 60", "holdMinutes = 72 * 60"}}},
	}
	forgetful["s2-long4-a02-sterile-trays"] = []variant{
		{0, "fresh errors", []edit{
			{"process.go", "t, err := s.at(code, Sterile)\n\tif err != nil {\n\t\treturn err\n\t}\n\tif day > t.lastDay() {", "t, ok := s.trays[code]\n\tif !ok {\n\t\treturn ErrUnknownTray\n\t}\n\tif t.Step != Sterile {\n\t\treturn errors.New(\"tray is not sterile\")\n\t}\n\tif day > t.lastDay() {"},
			{"process.go", "t, err := s.at(code, InTheatre)\n\tif err != nil {\n\t\treturn err\n\t}", "t, ok := s.trays[code]\n\tif !ok {\n\t\treturn ErrUnknownTray\n\t}\n\tif t.Step != InTheatre {\n\t\treturn errors.New(\"tray is not out\")\n\t}"},
			{"process.go", "if _, err := s.at(code, Dirty); err != nil {\n\t\treturn err\n\t}", "if t, ok := s.trays[code]; !ok || t.Step != Dirty {\n\t\treturn errors.New(\"tray cannot be retired\")\n\t}"},
			{"report.go", "t, err := s.at(code, Sterile)\n\tif err != nil {\n\t\treturn \"\", err\n\t}", "t, err := s.Tray(code)\n\tif err != nil {\n\t\treturn \"\", err\n\t}\n\tif t.Step != Sterile {\n\t\treturn \"\", fmt.Errorf(\"tray %s is not sterile\", code)\n\t}"},
		}},
		{1, "one time for every wrap", []edit{{"process.go", "softDays      = 30", "softDays      = 90"}}},
		{2, "every load is released on its printout", []edit{{"release.go", "\tif s.hasImplant(l) && l.Indicator != \"negative\" {\n\t\treturn ErrHeld\n\t}\n", ""}}},
		{3, "readings as printed", []edit{{"cycle.go", `map[string]int{"S3": 8}`, "map[string]int{}"}}},
		{4, "all trays listed", []edit{{"report.go", "s.ours(Sterile)", "s.InStep(Sterile)"}}},
		{5, "every line is a reading", []edit{{"cycle.go", `if line == "" || strings.HasPrefix(line, "*") {`, `if line == "" {`}}},
		{5, "one day only", []edit{{"cycle.go", "days++", "days += 0"}}},
		{6, "day numbers", []edit{{"report.go", `return fmt.Sprintf("W%02d %s", day/7+1, weekdays[day%7])`, `return fmt.Sprintf("day %d", day)`}}},
		{7, "the old time", []edit{{"process.go", "containerDays = 90", "containerDays = 180"}}},
	}
	forgetful["s2-long4-a03-assay-qc"] = []variant{
		{0, "every result counts", []edit{{"log.go", "if !r.Void {", "if true {"}}},
		{0, "lists look the same for all", []edit{
			{"report.go", "\t\tif r.Void {\n\t\t\tlast = \"void\"\n\t\t}\n", ""},
			{"report.go", "\tif r.Void {\n\t\treturn \"void\"\n\t}\n", ""},
		}},
		{1, "anyone may sign", []edit{{"sign.go", "\t\tif strings.EqualFold(r.By, by) {\n\t\t\treturn ErrSignature\n\t\t}\n", ""}}},
		{2, "taken with n", []edit{{"stats.go", "float64(len(values)-1)", "float64(len(values))"}}},
		{3, "10-x for everything", []edit{{"judge.go", "\t\tif r.Rule == \"10-x\" && analyte == \"K\" {\n\t\t\tcontinue // the potassium electrode always wanders\n\t\t}\n", ""}}},
		{4, "nothing to say is 0", []edit{
			{"stats.go", "if len(values) < 2 {\n\t\treturn 0, ErrTooFew", "if len(values) < 2 {\n\t\treturn 0, nil"},
			{"lots.go", "return 0, ErrTooFew", "return 0, nil"},
		}},
		{5, "always the maker's target", []edit{{"stats.go", "if len(values) < ownAfter {", "if len(values) < ownAfter || true {"}}},
		{6, "one unit for all", []edit{{"parse.go", "value /= mgPerMmol", "value /= 1"}}},
		{6, "the last field ignored", []edit{{"parse.go", `, Void: f[7] != ""}`, "}"}}},
		{7, "two decimals", []edit{{"report.go", `fmt.Sprintf("%+.1f", z)`, `fmt.Sprintf("%.2f", z)`}}},
		{8, "all lots together", []edit{
			{"stats.go", "values := l.current(analyte, level)\n\tif len(values) < 2 {", "var values []float64\n\tfor _, r := range l.counted(analyte, level) {\n\t\tvalues = append(values, r.Value)\n\t}\n\tif len(values) < 2 {"},
			{"stats.go", "max(ownAfter-len(l.current(analyte, level)), 0)", "max(ownAfter-len(l.counted(analyte, level)), 0)"},
		}},
		{9, "the old number", []edit{{"stats.go", "const ownAfter = 10", "const ownAfter = 20"}}},
	}
	forgetful["s2-long4-a04-refill-desk"] = []variant{
		{0, "fresh errors", []edit{
			{"desk.go", "return refuse(number, NoBag)", `return fmt.Errorf("no bag for %s", number)`},
			{"desk.go", "return Fill{}, refuse(number, NeverFilled)", `return Fill{}, fmt.Errorf("no fill for %s", number)`},
			{"jobs.go", "return refuse(number, WasStopped)", "return errors.New(\"prescription was stopped\")"},
			{"jobs.go", "import (\n", "import (\n\t\"errors\"\n"},
			{"due.go", "return 0, refuse(number, NeverFilled)", `return 0, errors.New("nothing was collected")`},
			{"print.go", `return "", refuse(number, NoBag)`, `return "", fmt.Errorf("no bag for %s", number)`},
		}},
		{1, "as needed like all others", []edit{
			{"due.go", "\tif r.AsNeeded {\n\t\treturn last.Collected, nil\n\t}\n", ""},
			{"print.go", "r, err := ParseDirections(p.Directions)\n\t\tif err != nil || r.AsNeeded || p.Stopped", "_, err := ParseDirections(p.Directions)\n\t\tif err != nil || p.Stopped"},
		}},
		{2, "the started day dropped", []edit{{"due.go", "*refillAfter+99)/100", "*refillAfter)/100"}}},
		{3, "from the day it was made up", []edit{
			{"due.go", "return last.Collected + ", "return last.Day + "},
			{"due.go", "return f.Collected + ", "return f.Day + "},
			{"due.go", "start := max(f.Collected, next)", "start := max(f.Day, next)"},
		}},
		{4, "a year for all", []edit{{"due.go", "\tswitch p.Schedule {\n\tcase 0:\n\t\treturn 365\n\tcase 2:\n\t\treturn 30\n\t}\n\treturn 180", "\treturn 365"}}},
		{4, "refills as written", []edit{{"due.go", "return p.Refills == 0 || p.Schedule == 2 || p.Controlled() && refills >= 5", "return p.Refills == 0"}}},
		{4, "anything can be handed on", []edit{{"desk.go", "\tif p.Schedule == 2 || p.Controlled() && p.Origin != \"\" {\n\t\treturn \"\", refuse(number, MustStay)\n\t}\n", ""}}},
		{5, "every bag counts", []edit{
			{"desk.go", "\tmade := p.made()\n\tif len(made) == 0 {\n\t\treturn Fill{}", "\tmade := p.Fills\n\tif len(made) == 0 {\n\t\treturn Fill{}"},
			{"print.go", "if f := p.waiting(); f != nil {", "for _, f := range p.Fills {\n\t\t\tif f.Collected > 0 {\n\t\t\t\tcontinue\n\t\t\t}"},
			{"print.go", "for _, f := range p.made() {", "for _, f := range p.Fills {"},
		}},
		{6, "numbers as in the books", []edit{{"print.go", `{ return number[:3] + "-" + number[3:] }`, "{ return number }"}}},
		{7, "names as in the books", []edit{{"print.go", "\tfor _, name := range lookAlikes {\n\t\tif strings.ToLower(name) == drug {\n\t\t\treturn name\n\t\t}\n\t}\n", ""}}},
		{8, "the old percentage", []edit{{"due.go", "const refillAfter = 80", "const refillAfter = 75"}}},
		{9, "as they were asked for", []edit{{"print.go", "range d.inOrder()", "range d.jobs"}}},
	}
}
