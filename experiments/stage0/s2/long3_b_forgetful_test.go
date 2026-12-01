package s2

func init() {
	forgetful["s2-long3-b01-citations"] = []variant{
		{0, "comments parsed", []edit{{"parse.go", `if !strings.HasPrefix(line, "%") {`, "if true {"}}},
		{1, "and in citations", []edit{{"cite.go", `authorNames(e.Authors, " & ")`, `authorNames(e.Authors, " and ")`}}},
		{1, "ampersand in sentences", []edit{{"cite.go", `authorNames(e.Authors, " and ") + " ("`, `authorNames(e.Authors, " & ") + " ("`}}},
		{1, "every author named", []edit{{
			"cite.go",
			"\treturn authors[0].Family + \" et al.\"\n",
			"\tnames := make([]string, len(authors))\n\tfor i, a := range authors {\n\t\tnames[i] = a.Family\n\t}\n\treturn strings.Join(names[:len(names)-1], \", \") + and + names[len(names)-1]\n",
		}}},
		{2, "one hyphen", []edit{{"entry.go", `strings.TrimSpace(from) + "--" + strings.TrimSpace(to)`, `strings.TrimSpace(from) + "-" + strings.TrimSpace(to)`}}},
		{3, "year zero printed", []edit{{"entry.go", "\tif e.Year == 0 {\n\t\treturn \"n.d.\"\n\t}\n", ""}}},
		{4, "yearless first, as first said", []edit{{"reflist.go", "\tif year == 0 {\n\t\treturn 1 << 30\n\t}\n", ""}}},
		{5, "particle counted", []edit{{
			"reflist.go",
			"x.FirstAuthor().SortKey(), y.FirstAuthor().SortKey()",
			"strings.ToLower(x.FirstAuthor().Family), strings.ToLower(y.FirstAuthor().Family)",
		}}},
		{6, "fresh errors", []edit{
			{"cite.go", `import "strings"`, "import (\n\t\"errors\"\n\t\"strings\"\n)"},
			{"cite.go", "\t\t\treturn \"\", err\n", "\t\t\treturn \"\", errors.New(\"no such work: \" + key)\n"},
			{"library.go", "\t\treturn fmt.Errorf(\"%w: %s\", ErrUnknownKey, key)\n", "\t\treturn fmt.Errorf(\"no work with key %s\", key)\n"},
		}},
		{6, "exact keys", []edit{
			{"library.go", "at, ok := l.index[fold(key)]", "at, ok := l.index[key]"},
			{"library.go", "l.index[fold(e.Key)] = j", "l.index[e.Key] = j"},
		}},
		{7, "note lines read", []edit{{"export.go", ` || strings.HasPrefix(line, "#")`, ""}}},
	}
	forgetful["s2-long3-b02-translation-catalog"] = []variant{
		{0, "tags as given", []edit{
			{"catalog.go", "\tlocale = NormalizeTag(locale)\n", ""},
			{"locale.go", "\tlocale = NormalizeTag(locale)\n", ""},
			{"locale.go", "\tfrom, to = NormalizeTag(from), NormalizeTag(to)\n", ""},
			{"po.go", "\tlocale = NormalizeTag(locale)\n", ""},
			{"locale.go", "t := NormalizeTag(tag)", "t := tag"},
		}},
		{1, "doubled braces kept", []edit{{"placeholder.go", "b.WriteString(unbrace.Replace(s.text))", "b.WriteString(s.text)"}}},
		{2, "English rules everywhere", []edit{{"plural.go", "\tswitch lang {\n\tcase \"ja\":", "\tswitch lang + \"?\" {\n\tcase \"ja\":"}}},
		{3, "exact locale only", []edit{{"catalog.go", "range Fallbacks(locale) {", "range Fallbacks(locale)[:1] {"}}},
		{4, "fuzzy counted", []edit{{"locale.go", `t.Text != "" && !t.Fuzzy`, `t.Text != ""`}}},
		{5, "source shown, as first said", []edit{{"catalog.go", `return "[[" + id + "]]"`, "return m.Source"}}},
		{6, "msgid ignored", []edit{{"po.go", "Fuzzy: e.fuzzy || e.id != m.Source}", "Fuzzy: e.fuzzy}"}}},
		{6, "empty msgstr stored", []edit{{"po.go", "\t\tif e.str == \"\" {\n\t\t\tcontinue\n\t\t}\n", ""}}},
	}
	forgetful["s2-long3-b03-photo-library"] = []variant{
		{0, "stored size scaled", []edit{{"size.go", "sw, sh := p.Size()", "sw, sh := p.Width, p.Height"}}},
		{0, "stored size in thumbnails", []edit{{"size.go", "\tw, h := p.Size()\n\treturn Fit(", "\tw, h := p.Width, p.Height\n\treturn Fit("}}},
		{0, "stored size cropped", []edit{{"size.go", "\tw, h := p.Size()\n\tcw, ch", "\tw, h := p.Width, p.Height\n\tcw, ch"}}},
		{0, "stored aspect ratio", []edit{{"photo.go", "\tw, h := p.Size()\n\ta, b := w, h", "\tw, h := p.Width, p.Height\n\ta, b := w, h"}}},
		{0, "stored size listed", []edit{{"photo.go", "\t\tw, h := p.Size()\n\t\ttaken", "\t\tw, h := p.Width, p.Height\n\t\ttaken"}}},
		{0, "stored portrait", []edit{{"photo.go", "\tw, h := p.Size()\n\treturn h > w", "\tw, h := p.Width, p.Height\n\treturn h > w"}}},
		{0, "stored landscape", []edit{{"search.go", "w, h := p.Size(); return w > h", "return p.Width > p.Height"}}},
		{1, "small images enlarged", []edit{{"size.go", "\tif w <= boxW && h <= boxH {\n\t\treturn w, h\n\t}\n", ""}}},
		{1, "scaled past full size", []edit{{"size.go", "\tpercent = min(percent, 100)\n", ""}}},
		{2, "Fit to the nearest, as first said", []edit{
			{"size.go", "return boxW, max(h*boxW/w, 1)", "return boxW, max((2*h*boxW+w)/(2*w), 1)"},
			{"size.go", "return max(w*boxH/h, 1), boxH", "return max((2*w*boxH+h)/(2*h), 1), boxH"},
		}},
		{2, "Scale to the nearest, as first said", []edit{{"size.go", "max(sw*percent/100, 1), max(sh*percent/100, 1)", "max((sw*percent+50)/100, 1), max((sh*percent+50)/100, 1)"}}},
		{2, "srcset heights to the nearest", []edit{{"naming.go", "th := max(h*tw/w, 1)", "th := max((2*h*tw+w)/(2*w), 1)"}}},
		{2, "crop centered to the nearest", []edit{{"size.go", "Rect{X: (w - cw) / 2, Y: (h - ch) / 2,", "Rect{X: (w - cw + 1) / 2, Y: (h - ch + 1) / 2,"}}},
		{3, "thumbnail names as given", []edit{{"naming.go", "return clean(strings.TrimSuffix(p.Name, path.Ext(p.Name)))", "return strings.TrimSuffix(p.Name, path.Ext(p.Name))"}}},
		{3, "sheet names as given", []edit{{"naming.go", "return clean(album) + ", "return album + "}}},
		{4, "tags as typed", []edit{{"tags.go", "return strings.ToLower(strings.TrimPrefix(strings.TrimSpace(tag), \"#\"))", "return strings.TrimSpace(tag)"}}},
		{5, "any camera", []edit{{"group.go", "p.Camera == prev.Camera && ", ""}}},
		{5, "five seconds", []edit{{"group.go", "<= 2*time.Second", "<= 5*time.Second"}}},
		{6, "rows without captions", []edit{{"sheet.go", "(i/cols)*(cell+caption+gap)", "(i/cols)*(cell+gap)"}}},
	}
	forgetful["s2-long3-b04-print-imposition"] = []variant{
		{0, "A3 press sheets", []edit{{"layout.go", "var pressSheet = Size{W: 907, H: 1276}", "var pressSheet = Size{W: 842, H: 1191}"}}},
		{1, "no bleed", []edit{{"layout.go", "const bleed = 9", "const bleed = 0"}}},
		{2, "blanks as -1", []edit{{"booklet.go", "const blank = 0", "const blank = -1"}}},
		{3, "blanks at the end, as first said", []edit{{
			"booklet.go",
			"\tfor p := 1; p < pages; p++ {\n\t\tout = append(out, p)\n\t}\n\tfor len(out) < n-1 {\n\t\tout = append(out, blank)\n\t}\n\treturn append(out, pages)\n",
			"\tfor p := 1; p <= pages; p++ {\n\t\tout = append(out, p)\n\t}\n\tfor len(out) < n {\n\t\tout = append(out, blank)\n\t}\n\treturn out\n",
		}}},
		{4, "comment lines read", []edit{{"ticket.go", `if line == "" || strings.HasPrefix(line, "#") {`, `if line == "" {`}}},
		{4, "keys as written", []edit{{"ticket.go", "strings.ToLower(strings.TrimSpace(key))", "strings.TrimSpace(key)"}}},
		{4, "no default copies", []edit{{"ticket.go", `j := Job{Copies: 1, Binding: "none"}`, `j := Job{Binding: "none"}`}}},
		{4, "keys set twice", []edit{{"ticket.go", "if !ok || seen[key] {", "if !ok {"}}},
		{4, "every key written", []edit{{
			"ticket.go",
			"\tif j.Copies != 1 {\n\t\tfmt.Fprintf(&b, \"copies: %d\\n\", j.Copies)\n\t}\n",
			"\tfmt.Fprintf(&b, \"copies: %d\\n\", j.Copies)\n",
		}}},
		{5, "upper-case front matter", []edit{{"labels.go", "strings.ToLower(Roman(p))", "Roman(p)"}}},
		{5, "body numbered by page", []edit{{"labels.go", "strconv.Itoa(p - front)", "strconv.Itoa(p)"}}},
		{5, "blank label empty", []edit{{"labels.go", `out[i] = "(blank)"`, `out[i] = ""`}}},
		{6, "exact size names", []edit{{"size.go", "strings.EqualFold(key, name)", "key == name"}}},
	}
}
