package s2

func init() {
	forgetful["s2-long4-c01-regatta-scoring"] = []variant{
		{0, "fresh error", []edit{
			{"boat.go", "return nil, ErrNoBoat", `return nil, errors.New("no such boat")`},
			{"score.go", "import \"sort\"\n", "import (\n\t\"errors\"\n\t\"sort\"\n)\n"},
			{"score.go", "return nil, ErrNoBoat", `return nil, errors.New("no such boat")`},
		}},
		{1, "every code scores the same", []edit{
			{"score.go", "coded[i].Points = 10 * (came + 1)", "coded[i].Points = 10 * (entered + 1)"},
		}},
		{1, "an invented code for a missing boat", []edit{
			{"score.go", `Score{Sail: boat.Sail, Code: "DNC"}`, `Score{Sail: boat.Sail, Code: "DNS"}`},
		}},
		{1, "a disqualified boat is last in the fleet", []edit{
			{"score.go", "limit := 10 * (len(scores) + 1) // the scores cover every boat entered", "limit := 10 * len(scores)"},
		}},
		{2, "sail numbers as typed", []edit{
			{"boat.go", "return sailKey(a) == sailKey(b)", "return a == b"},
		}},
		{3, "slices changed in place", []edit{
			{"boat.go", "out := append(Entries(nil), e[:i]...)", "out := e[:i]"},
			{"race.go", "\tr.Finishes = append([]Finish(nil), r.Finishes...)\n", ""},
			{"score.go", "out := append([]Score(nil), scores...)", "out := scores"},
			{"series.go", "\tvar out []Race\n", "\tsort.SliceStable(races, func(i, j int) bool { return races[i].Number < races[j].Number })\n\tvar out []Race\n"},
		}},
		{4, "whole points without the decimal", []edit{
			{"board.go", `return fmt.Sprintf("%d.%d", tenths/10, tenths%10)`, `return strings.TrimSuffix(fmt.Sprintf("%d.%d", tenths/10, tenths%10), ".0")`},
		}},
		{5, "a layout of its own", []edit{
			{"feed.go", `"fleet|%s|%d\n"`, `"%s, %d boats\n"`},
			{"feed.go", "\tfmt.Fprintf(&b, \"end|%s\\n\", fleet)\n", ""},
			{"feed.go", "sailKey(s.Boat.Sail)", "s.Boat.Sail"},
			{"feed.go", `strings.ReplaceAll(s.Boat.Name, "|", "/")`, "s.Boat.Name"},
		}},
		{6, "the latest of equal scores goes", []edit{
			{"series.go", "p > scores[worst]", "p >= scores[worst]"},
		}},
		{7, "level boats in entry order", []edit{
			{"series.go", "return better(table[i].Scores, table[j].Scores)", "return false"},
		}},
		{7, "only the latest race separates them", []edit{
			{"series.go", "for i := len(a) - 1; i >= 0; i-- {", "for i := len(a) - 1; i == len(a)-1 && i >= 0; i-- {"},
		}},
		{8, "the first numbers still hold", []edit{
			{"series.go", "\tcase races >= 8:\n\t\treturn 2\n\tcase races >= 5:", "\tcase races >= 4:"},
		}},
	}
	forgetful["s2-long4-c02-ski-hire"] = []variant{
		{0, "fresh errors", []edit{
			{"moves.go", "if err := s.check(tags, Bench); err != nil {\n\t\treturn err", "if err := s.check(tags, Bench); err != nil {\n\t\treturn errors.New(\"not in the workshop\")"},
			{"moves.go", "if err := s.check(tags, Rack, Bench); err != nil {\n\t\treturn err", "if err := s.check(tags, Rack, Bench); err != nil {\n\t\treturn errors.New(\"not in the shop\")"},
			{"desk.go", "return \"\", ErrNoTag", `return "", fmt.Errorf("no piece %s", tag)`},
		}},
		{1, "hires piece by piece", []edit{
			{"moves.go", "\tif err := s.check(tags, Rack); err != nil {\n\t\treturn err\n\t}\n\tfor _, tag := range tags {\n", "\tfor _, tag := range tags {\n\t\tif err := s.check([]string{tag}, Rack); err != nil {\n\t\t\treturn err\n\t\t}\n"},
			{"moves.go", "\tif err := s.check(tags, Out); err != nil {\n\t\treturn err\n\t}\n\tfor _, tag := range tags {\n", "\tfor _, tag := range tags {\n\t\tif err := s.check([]string{tag}, Out); err != nil {\n\t\t\treturn err\n\t\t}\n"},
		}},
		{1, "workshop moves piece by piece", []edit{
			{"moves.go", "\tif err := s.check(tags, Bench); err != nil {\n\t\treturn err\n\t}\n\tfor _, tag := range tags {\n", "\tfor _, tag := range tags {\n\t\tif err := s.check([]string{tag}, Bench); err != nil {\n\t\t\treturn err\n\t\t}\n"},
			{"moves.go", "\tif err := s.check(tags, Rack, Bench); err != nil {\n\t\treturn err\n\t}\n\tfor _, tag := range tags {\n", "\tfor _, tag := range tags {\n\t\tif err := s.check([]string{tag}, Rack, Bench); err != nil {\n\t\t\treturn err\n\t\t}\n"},
		}},
		{1, "a swap that stops halfway", []edit{
			{"moves.go", "\tif err := s.check([]string{new}, Rack); err != nil {\n\t\treturn err\n\t}\n", ""},
		}},
		{2, "one interval for everything", []edit{
			{"moves.go", `map[string]int{"ski": 5, "boot": 12}`, `map[string]int{"ski": 10, "boot": 10, "pole": 10, "helmet": 10}`},
			{"moves.go", "\t\tit.Trips = 0\n", ""},
		}},
		{3, "later moves write no line", []edit{
			{"moves.go", "s.move(day, it, Rack)", "it.State = Rack"},
			{"moves.go", "s.move(day, s.find(tag), Gone)", "s.find(tag).State = Gone"},
			{"moves.go", "\treturn s.HandOut(day, new)\n", "\tit := s.find(new)\n\tit.Trips++\n\tit.State = Out\n\treturn nil\n"},
		}},
		{4, "full price for a late child", []edit{
			{"price.go", "payable(cost(g, kinds, 1) * hours / 5)", "payable(cost(Guest{Age: 30}, kinds, 1) * hours / 5)"},
		}},
		{5, "exact cents", []edit{
			{"price.go", "return (cents + 49) / 50 * 50", "return cents"},
		}},
		{5, "rounded for every guest", []edit{
			{"price.go", "total += cost(g, kinds, days)", "total += Quote(g, kinds, days)"},
		}},
		{6, "a rule of thumb", []edit{
			{"fit.go", "{25, 10}, {35, 15}, {45, 20}, {55, 25}, {65, 35}, {75, 45}, {90, 55}, {0, 70},", "{20, 10}, {30, 15}, {40, 20}, {50, 30}, {60, 35}, {70, 40}, {80, 50}, {0, 60},"},
			{"fit.go", "\trow += g.Level - 1\n\tif g.Age <= 9 || g.Age >= 50 {\n\t\trow--\n\t}\n", ""},
		}},
		{7, "a layout of its own", []edit{
			{"desk.go", "const rollWidth = 32", "const rollWidth = 40"},
			{"desk.go", "strings.ToUpper(h.Guest.Name)", "h.Guest.Name"},
		}},
		{8, "the old age", []edit{
			{"price.go", "return g.Age < 15", "return g.Age < 12"},
		}},
	}
	forgetful["s2-long4-c03-wine-cellar"] = []variant{
		{0, "pieces instead of bottles", []edit{
			{"cellar.go", "\t\tif n, _ := c.Stock(w.Code); n < limit {", "\t\tn := 0\n\t\tfor _, l := range c.Lots {\n\t\t\tif l.Wine == w.Code && l.Owner == \"\" {\n\t\t\t\tn += l.Count\n\t\t\t}\n\t\t}\n\t\tif n < limit {"},
			{"board.go", "n += l.Count * halves[l.Size]", "n += 2 * l.Count"},
		}},
		{1, "fresh errors", []edit{
			{"shelf.go", "\t\"cmp\"\n", "\t\"cmp\"\n\t\"errors\"\n"},
			{"shelf.go", "return ErrNoWine", `return errors.New("wine not in the register")`},
			{"shelf.go", "return ErrShort", `return errors.New("not that many there")`},
		}},
		{2, "everything in stock is offered", []edit{
			{"sell.go", "if n, _ := c.Available(w.Code); n > 0 {", "if n, _ := c.Stock(w.Code); n > 0 {"},
		}},
		{2, "waiters draw all there is", []edit{
			{"draw.go", "free, err := c.Available(code)", "free, err := c.Stock(code)"},
		}},
		{3, "a layout of its own", []edit{
			{"stocktake.go", `"%d,%02d"`, `"%d.%02d"`},
		}},
		{4, "one window for each colour", []edit{
			{"wine.go", "\tif w.Cost >= 4000 {\n\t\ts.last += 5\n\t}\n", ""},
			{"wine.go", "s, ok := regionSpan[[2]string{w.Colour, w.Region}]\n\tif !ok {\n\t\ts = colourSpan[w.Colour]\n\t}", "s := colourSpan[w.Colour]"},
			{"wine.go", `"sparkling": {2, 7}, "white": {1, 5}, "rose": {1, 2}, "red": {3, 10},`, `"sparkling": {1, 3}, "white": {1, 3}, "rose": {0, 2}, "red": {2, 8},`},
		}},
		{5, "guests' bottles in the new functions", []edit{
			{"shelf.go", `l.Wine == code && l.Owner == "" && !slices`, "l.Wine == code && !slices"},
			{"stocktake.go", `if l.Owner == "" {`, "if l.Count > 0 {"},
			{"board.go", `w.Colour == colour && l.Owner == ""`, "w.Colour == colour"},
		}},
		{5, "guests' bottles drawn", []edit{
			{"draw.go", `l.Size == size && l.Owner == ""`, "l.Size == size"},
		}},
		{6, "exact prices", []edit{
			{"sell.go", "wholeEuros(ListPrice(w) * 60 / 100)", "ListPrice(w) * 60 / 100"},
			{"sell.go", "wholeEuros(ListPrice(w) * 220 / 100)", "ListPrice(w) * 220 / 100"},
			{"sell.go", "wholeEuros(ListPrice(w) / 5)", "ListPrice(w) / 5"},
		}},
		{7, "no vintage sorts as year 0", []edit{
			{"wine.go", "\tif (a.Vintage == 0) != (b.Vintage == 0) {\n\t\treturn cmp.Compare(b.Vintage, a.Vintage)\n\t}\n", ""},
		}},
		{8, "bins as text", []edit{
			{"shelf.go", `if a == "" || b == "" || a[0] != b[0] {`, "if a != b {"},
		}},
		{9, "the old six", []edit{
			{"cellar.go", "\tif w.Colour == \"sparkling\" {\n\t\treturn 0\n\t}\n\treturn 3\n", "\treturn 6\n"},
		}},
	}
	forgetful["s2-long4-c04-trail-guide"] = []variant{
		{0, "every metre counts", []edit{
			{"heights.go", "\tif max(d, -d) < gpsNoise {\n\t\treturn 0\n\t}\n", ""},
		}},
		{1, "fresh errors", []edit{
			{"card.go", "return \"\", err", `return "", fmt.Errorf("no signpost at %s", at)`},
			{"route.go", "i, j, err := r.find2(from, to)\n\tif err != nil {\n\t\treturn 0, err", "i, j, err := r.find2(from, to)\n\tif err != nil {\n\t\treturn 0, errors.New(\"bad name\")"},
		}},
		{2, "a layout of its own", []edit{
			{"export.go", "P %06d %04d %s", "P %d %d %s"},
			{"export.go", "return s[:min(len(s), limit)]", "return s[:min(len(s), 20)]"},
		}},
		{3, "the first of two points", []edit{
			{"route.go", "for i := len(r.Points) - 1; i >= 0; i-- {\n\t\tif r.Points[i].Name == name", "for i := range r.Points {\n\t\tif r.Points[i].Name == name"},
		}},
		{4, "distance and height added up, no rests", []edit{
			{"times.go", "2*max(along, height) + min(along, height)", "2*along + 2*height"},
			{"times.go", "return max(walked-1, 0) / 120 * 10", "return 0"},
		}},
		{5, "plain metres", []edit{
			{"card.go", "Km(r.Length())", `fmt.Sprintf("%d m", r.Length())`},
			{"card.go", "Km(d.Length())", `fmt.Sprintf("%d m", d.Length())`},
			{"card.go", "Km(p.Dist-r.Points[i].Dist)", `fmt.Sprintf("%d m", p.Dist-r.Points[i].Dist)`},
			{"card.go", "Km(p.Dist)", `fmt.Sprintf("%d m", p.Dist)`},
			{"card.go", "Km(dist)", `fmt.Sprintf("%d m", dist)`},
		}},
		{6, "arrivals down and deadlines up", []edit{
			{"card.go", "func arrival(minutes int) int { return (minutes + printStep - 1) / printStep * printStep }", "func arrival(minutes int) int { return minutes / printStep * printStep }"},
			{"card.go", "func deadline(minutes int) int { return minutes / printStep * printStep }", "func deadline(minutes int) int { return (minutes + printStep - 1) / printStep * printStep }"},
		}},
		{7, "the old quarter hour", []edit{
			{"card.go", "const printStep = 5", "const printStep = 15"},
		}},
	}
}
