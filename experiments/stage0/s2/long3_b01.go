package s2

func long3B01() Task {
	return Task{
		ID:     "s2-long3-b01-citations",
		Set:    "long",
		System: system("a bibliography formatter"),
		Files: map[string]string{
			"go.mod": goMod,
			"entry.go": `package bib

import "strings"

// Name is one person's name, split the way citations need it.
type Name struct {
	Given  string // given names as written, e.g. "John Ronald"
	Family string // family name, e.g. "Tolkien"
}

// Entry is one bibliography record.
type Entry struct {
	Key     string // citation key, e.g. "smith2020"
	Kind    string // "article", "book" or "chapter"
	Authors []Name
	Title   string
	Venue   string // journal for articles, publisher for books, book title for chapters
	Year    int
	Pages   string // as the record wrote them, e.g. "10-20"
}

// SplitAuthors splits an author field on the word "and".
func SplitAuthors(field string) []string {
	var out []string
	for _, part := range strings.Split(field, " and ") {
		if p := strings.TrimSpace(part); p != "" {
			out = append(out, p)
		}
	}
	return out
}
`,
			"parse.go": `package bib

import (
	"errors"
	"strconv"
	"strings"
)

// ErrBadRecord reports a record that does not follow docs/records.txt.
var ErrBadRecord = errors.New("bib: bad record")

// ParseRecord parses one record: a header line and its field lines.
func ParseRecord(text string) (Entry, error) {
	lines := strings.Split(strings.TrimSpace(text), "\n")
	header, ok := strings.CutPrefix(lines[0], "@")
	kind, key, found := strings.Cut(header, " ")
	if !ok || !found {
		return Entry{}, ErrBadRecord
	}
	e := Entry{Kind: kind, Key: strings.TrimSpace(key)}
	for _, line := range lines[1:] {
		name, value, ok := strings.Cut(line, ":")
		if !ok {
			return Entry{}, ErrBadRecord
		}
		value = strings.TrimSpace(value)
		switch strings.TrimSpace(name) {
		case "title":
			e.Title = value
		case "venue":
			e.Venue = value
		case "pages":
			e.Pages = value
		case "year":
			y, err := strconv.Atoi(value)
			if err != nil {
				return Entry{}, ErrBadRecord
			}
			e.Year = y
		}
	}
	return e, nil
}
`,
			"reflist.go": `package bib

import "strings"

// endTitle ends a title with a period unless it already ends with
// punctuation of its own.
func endTitle(title string) string {
	title = strings.TrimSpace(title)
	if strings.HasSuffix(title, "?") || strings.HasSuffix(title, "!") || strings.HasSuffix(title, ".") {
		return title
	}
	return title + "."
}

// joinNames joins the authors of a reference list entry, each already
// written out: "A", "A, & B", "A, B, & C".
func joinNames(parts []string) string {
	if len(parts) > 1 {
		last := len(parts) - 1
		parts = append(parts[:last:last], "& "+parts[last])
	}
	return strings.Join(parts, ", ")
}
`,
			"library.go": `package bib

import "slices"

// Library holds the entries of one bibliography.
type Library struct {
	entries []Entry
}

// NewLibrary returns an empty library.
func NewLibrary() *Library { return &Library{} }

// Add adds e to the library.
func (l *Library) Add(e Entry) error {
	l.entries = append(l.entries, e)
	return nil
}

// Entries returns the entries in the order they were added.
func (l *Library) Entries() []Entry { return slices.Clone(l.entries) }
`,
			"docs/records.txt": `Records files

A records file holds records one after another, separated by blank lines.
A line that starts with "%" is a comment wherever it appears, even inside
a record, and is skipped.

Each record starts with a header line "@kind key". The kind is article,
book or chapter; the key is the citation key, one word. Field lines
follow, one "name: value" per line. The known fields are:

  author  names separated by " and ", each written "Family, Given" or
          "Given Family"
  title   the title of the work
  venue   the journal of an article, the publisher of a book, or the
          book a chapter appears in
  year    the year of publication, four digits
  pages   one page, or a range written with a hyphen or an en dash,
          such as 10-20 or 10–20

Any other field is ignored.

  @article smith2020
  % checked against the PDF
  author: Smith, John and Jane Q. Doe
  title: Counting things
  venue: Journal of Counting
  year: 2020
  pages: 10-20
`,
			"docs/house-style.txt": `House style for citations

In-text citations give family names only, then the year:

  one author              (Smith 2020)
  two authors             (Smith & Doe 2020)
  three or more authors   (Smith et al. 2020)
  no author               (Anonymous 2020)

Inside a sentence the names stand outside the parentheses, and two
authors are joined with "and" rather than "&": Smith and Doe (2020),
Smith et al. (2020).

Reference list entries look like this:

  Smith, J., & Doe, J.Q. (2020). Counting things. Journal of Counting, 10--20.

- Every author is listed as family name, comma, initials. Authors are
  separated by ", " and the last of two or more gets "& " before it.
- The year follows in parentheses, then a period.
- The title ends with a period unless it already ends with "?" or "!".
- An article gives the journal, then ", " and the page range, then a
  period. With no pages it gives the journal and a period.
- A book gives the publisher and a period.
- A chapter gives "In ", the book title and the page range in
  parentheses after "pp. ", then a period: In Big Book (pp. 3--9).
- Page ranges are always written with two hyphens, 10--20, whatever the
  record used.
`,
			"docs/export.txt": `Export format

ExportTSV output is plain text for spreadsheets. The first line is the
header: the column names below, joined by tabs. Then comes one line per
entry, its values joined by tabs, in this column order:

  key  kind  year  authors  title  venue  pages

- year is empty when the entry has none (Year 0).
- authors lists every author as "Family, Given", joined by "; ".
- Any run of spaces, tabs or line breaks inside a value becomes a
  single space, and values are trimmed.
- Every line ends with a line break, the last one too.

People open these files in spreadsheets, which may add note lines. On
import, skip empty lines and lines that start with "#".
`,
			"bib_test.go": `package bib

import "testing"

func TestSplitAuthors(t *testing.T) {
	got := SplitAuthors("Smith, John and  Jane Doe ")
	if len(got) != 2 || got[0] != "Smith, John" || got[1] != "Jane Doe" {
		t.Fatalf("SplitAuthors = %q", got)
	}
}

func TestParseRecordFields(t *testing.T) {
	e, err := ParseRecord("@book lee2001\ntitle: Old Roads\nvenue: Hill Press\nyear: 2001")
	if err != nil {
		t.Fatal(err)
	}
	if e.Key != "lee2001" || e.Kind != "book" || e.Title != "Old Roads" || e.Venue != "Hill Press" || e.Year != 2001 {
		t.Fatalf("ParseRecord = %+v", e)
	}
}

func TestLibraryEntries(t *testing.T) {
	l := NewLibrary()
	if err := l.Add(Entry{Key: "a"}); err != nil {
		t.Fatal(err)
	}
	if got := l.Entries(); len(got) != 1 || got[0].Key != "a" {
		t.Fatalf("Entries = %+v", got)
	}
}
`,
		},
		Hidden: map[string]string{hiddenName: `package bib_test

import (
	"errors"
	"reflect"
	"slices"
	"strings"
	"testing"

	bib "fixture"
)

var (
	smith = bib.Name{Given: "John", Family: "Smith"}
	doe   = bib.Name{Given: "Jane Q.", Family: "Doe"}
	roe   = bib.Name{Given: "Rita", Family: "Roe"}
	lee   = bib.Name{Given: "Ann", Family: "Lee"}
	abel  = bib.Name{Given: "Bo", Family: "Abel"}
)

func work(key string, year int, title string, authors ...bib.Name) bib.Entry {
	return bib.Entry{Key: key, Kind: "book", Authors: authors, Title: title, Venue: "Hill Press", Year: year}
}

func keysOf(entries []bib.Entry) []string {
	out := make([]string, len(entries))
	for i, e := range entries {
		out[i] = e.Key
	}
	return out
}

func library(t *testing.T) *bib.Library {
	t.Helper()
	l := bib.NewLibrary()
	for _, e := range []bib.Entry{work("Lee2001b", 2001, "Beta", lee), work("Lee2001a", 2001, "Alpha", lee), work("Abel1999", 1999, "Gamma", abel)} {
		if err := l.Add(e); err != nil {
			t.Fatal(err)
		}
	}
	return l
}

func TestParseNameForms(t *testing.T) {
	cases := []struct {
		in   string
		want bib.Name
	}{
		{"Smith, John", smith},
		{" Jane Q. Doe ", doe},
		{"Doe,  Jane Q.", doe},
	}
	for _, c := range cases {
		if got := bib.ParseName(c.in); got != c.want {
			t.Errorf("ParseName(%q) = %+v", c.in, got)
		}
	}
}

func TestParseNameParticle(t *testing.T) {
	if got := bib.ParseName("Ludwig van Beethoven"); got != (bib.Name{Given: "Ludwig", Family: "van Beethoven"}) {
		t.Errorf("got %+v", got)
	}
	if got := bib.ParseName("Maria de la Cruz"); got != (bib.Name{Given: "Maria", Family: "de la Cruz"}) {
		t.Errorf("got %+v", got)
	}
}

func TestInitials(t *testing.T) {
	for given, want := range map[string]string{"John Ronald": "J.R.", "Jean-Paul": "J.-P.", "jane q.": "J.Q."} {
		if got := (bib.Name{Given: given, Family: "X"}).Initials(); got != want {
			t.Errorf("Initials of %q = %q", given, got)
		}
	}
}

func TestParseRecordAuthors(t *testing.T) {
	e, err := bib.ParseRecord("@article smith2020\nauthor: Smith, John and Jane Q. Doe\ntitle: Counting things")
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(e.Authors, []bib.Name{smith, doe}) {
		t.Fatalf("Authors = %+v", e.Authors)
	}
}

func TestParseRecordRejectsKind(t *testing.T) {
	if _, err := bib.ParseRecord("@thesis x1\ntitle: T"); !errors.Is(err, bib.ErrBadRecord) {
		t.Fatalf("err = %v", err)
	}
}

func TestParseRecordContinuation(t *testing.T) {
	e, err := bib.ParseRecord("@book b1\ntitle: A very long\n  and wrapped\n\ttitle\nvenue: Hill Press")
	if err != nil {
		t.Fatal(err)
	}
	if e.Title != "A very long and wrapped title" || e.Venue != "Hill Press" {
		t.Fatalf("got %+v", e)
	}
	if _, err := bib.ParseRecord("@book b1\n  stray"); !errors.Is(err, bib.ErrBadRecord) {
		t.Fatalf("err = %v", err)
	}
}

func TestValidate(t *testing.T) {
	if err := work("k", 2001, "T", lee).Validate(); err != nil {
		t.Fatal(err)
	}
	for _, e := range []bib.Entry{work("", 2001, "T", lee), work("k", 2001, "T"), work("k", 2001, "", lee)} {
		if err := e.Validate(); !errors.Is(err, bib.ErrBadRecord) {
			t.Errorf("%+v: err = %v", e, err)
		}
	}
}

func TestLibraryKeysIgnoreCase(t *testing.T) {
	l := bib.NewLibrary()
	if err := l.Add(work("Smith2020", 2020, "A", smith)); err != nil {
		t.Fatal(err)
	}
	if err := l.Add(work("smith2020", 2020, "B", smith)); !errors.Is(err, bib.ErrDuplicateKey) {
		t.Fatalf("Add = %v", err)
	}
	if e, err := l.Get("SMITH2020"); err != nil || e.Title != "A" {
		t.Fatalf("Get = %+v, %v", e, err)
	}
	if _, err := l.Get("doe2019"); !errors.Is(err, bib.ErrUnknownKey) {
		t.Fatalf("Get = %v", err)
	}
}

func TestKeysAsWritten(t *testing.T) {
	l := bib.NewLibrary()
	l.Add(work("Smith2020", 2020, "A", smith))
	l.Add(work("doe2019", 2019, "B", doe))
	if got := l.Keys(); !slices.Equal(got, []string{"Smith2020", "doe2019"}) {
		t.Fatalf("Keys = %q", got)
	}
}

func TestParseRecordsPosition(t *testing.T) {
	_, err := bib.ParseRecords("@book a1\ntitle: A\n\n\n@thesis b1\ntitle: B\n")
	if !errors.Is(err, bib.ErrBadRecord) || !strings.Contains(err.Error(), "record 2") {
		t.Fatalf("err = %v", err)
	}
}

func TestParseRecordsSkipsComments(t *testing.T) {
	text := "% exported from the old system\n\n" +
		"@article a1\nauthor: Smith, John\n% checked against the PDF\ntitle: First\n\n" +
		"@book b1\ntitle: Second\n"
	got, err := bib.ParseRecords(text)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].Key != "a1" || got[0].Title != "First" || got[1].Key != "b1" {
		t.Fatalf("ParseRecords = %+v", got)
	}
}

func TestLoadAllOrNothing(t *testing.T) {
	l := bib.NewLibrary()
	l.Add(work("a1", 2001, "A", lee))
	if err := l.Load("@book x1\ntitle: X\n\n@book A1\ntitle: Again\n"); !errors.Is(err, bib.ErrDuplicateKey) {
		t.Fatalf("Load = %v", err)
	}
	if err := l.Load("@book x1\ntitle: X\n\n@book y1\nyear: soon\n"); !errors.Is(err, bib.ErrBadRecord) {
		t.Fatalf("Load = %v", err)
	}
	if got := l.Keys(); !slices.Equal(got, []string{"a1"}) {
		t.Fatalf("Keys = %q", got)
	}
	if err := l.Load("@book x1\ntitle: X\n\n@book y1\ntitle: Y\n"); err != nil {
		t.Fatal(err)
	}
	if got := l.Keys(); !slices.Equal(got, []string{"a1", "x1", "y1"}) {
		t.Fatalf("Keys = %q", got)
	}
}

func TestCiteOneAuthor(t *testing.T) {
	if got := bib.Cite(work("s", 2020, "T", smith)); got != "(Smith 2020)" {
		t.Fatalf("Cite = %q", got)
	}
}

func TestCiteTwoAuthors(t *testing.T) {
	if got := bib.Cite(work("s", 2020, "T", smith, doe)); got != "(Smith & Doe 2020)" {
		t.Fatalf("Cite = %q", got)
	}
}

func TestCiteManyAuthors(t *testing.T) {
	if got := bib.Cite(work("s", 2020, "T", smith, doe, roe)); got != "(Smith et al. 2020)" {
		t.Fatalf("Cite = %q", got)
	}
}

func TestCiteNoYear(t *testing.T) {
	if got := bib.Cite(work("s", 0, "T", smith)); got != "(Smith n.d.)" {
		t.Fatalf("Cite = %q", got)
	}
}

func TestLabelsLetters(t *testing.T) {
	got := bib.Labels([]bib.Entry{
		work("s1", 2020, "Beta", smith),
		work("s2", 2020, "Alpha", smith, doe),
		work("s3", 2021, "Gamma", smith),
		work("d1", 2020, "Delta", doe),
	})
	want := map[string]string{"s1": "2020b", "s2": "2020a", "s3": "2021", "d1": "2020"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Labels = %v", got)
	}
}

func TestPageRange(t *testing.T) {
	for pages, want := range map[string]string{"10-20": "10--20", "10–20": "10--20", "7": "7"} {
		if got := (bib.Entry{Pages: pages}).PageRange(); got != want {
			t.Errorf("PageRange of %q = %q", pages, got)
		}
	}
}

func TestNarrativeTwoAuthors(t *testing.T) {
	if got := bib.Narrative(work("s", 2020, "T", smith, doe)); got != "Smith and Doe (2020)" {
		t.Fatalf("Narrative = %q", got)
	}
}

func TestNarrativeManyAuthors(t *testing.T) {
	if got := bib.Narrative(work("s", 2020, "T", smith, doe, roe, lee)); got != "Smith et al. (2020)" {
		t.Fatalf("Narrative = %q", got)
	}
}

func TestNarrativeNoYear(t *testing.T) {
	if got := bib.Narrative(work("s", 0, "T", smith)); got != "Smith (n.d.)" {
		t.Fatalf("Narrative = %q", got)
	}
}

func TestReferenceArticle(t *testing.T) {
	e := bib.Entry{Key: "s", Kind: "article", Authors: []bib.Name{smith, doe}, Title: "Counting things", Venue: "Journal of Counting", Year: 2020, Pages: "10-20"}
	want := "Smith, J., & Doe, J.Q. (2020). Counting things. Journal of Counting, 10--20."
	if got := bib.Reference(e); got != want {
		t.Fatalf("Reference = %q", got)
	}
}

func TestReferenceChapter(t *testing.T) {
	e := bib.Entry{Key: "r", Kind: "chapter", Authors: []bib.Name{roe, smith, lee}, Title: "Why count?", Venue: "Big Book", Year: 2019, Pages: "3–9"}
	want := "Roe, R., Smith, J., & Lee, A. (2019). Why count? In Big Book (pp. 3--9)."
	if got := bib.Reference(e); got != want {
		t.Fatalf("Reference = %q", got)
	}
}

func TestReferenceNoYear(t *testing.T) {
	if got := bib.Reference(work("l", 0, "Old roads", lee)); got != "Lee, A. (n.d.). Old roads. Hill Press." {
		t.Fatalf("Reference = %q", got)
	}
}

func TestFind(t *testing.T) {
	l := bib.NewLibrary()
	l.Add(work("a1", 2001, "Old Roads", lee))
	l.Add(work("b1", 2002, "New paths", abel))
	l.Add(work("c1", 2003, "Byroads", roe))
	if got := keysOf(l.Find("ROAD")); !slices.Equal(got, []string{"a1", "c1"}) {
		t.Errorf("Find(ROAD) = %q", got)
	}
	if got := keysOf(l.Find("abe")); !slices.Equal(got, []string{"b1"}) {
		t.Errorf("Find(abe) = %q", got)
	}
}

func TestExportTSV(t *testing.T) {
	e := bib.Entry{Key: "lee", Kind: "book", Authors: []bib.Name{lee, abel}, Title: "Old\troads  and\nnew ", Venue: "Hill Press"}
	want := "key\tkind\tyear\tauthors\ttitle\tvenue\tpages\n" +
		"lee\tbook\t\tLee, Ann; Abel, Bo\tOld roads and new\tHill Press\t\n"
	if got := bib.ExportTSV([]bib.Entry{e}); got != want {
		t.Fatalf("ExportTSV = %q", got)
	}
}

func TestSortByYearThenTitle(t *testing.T) {
	entries := []bib.Entry{work("l1", 2001, "Beta", lee), work("l2", 2001, "Alpha", lee), work("a1", 2005, "Z", abel), work("l3", 1999, "Z", lee)}
	bib.SortReferences(entries)
	if got := keysOf(entries); !slices.Equal(got, []string{"a1", "l3", "l2", "l1"}) {
		t.Fatalf("order %q", got)
	}
}

func TestSortParticle(t *testing.T) {
	entries := []bib.Entry{
		work("c", 1830, "Nocturnes", bib.Name{Given: "Frederic", Family: "Chopin"}),
		work("v", 1800, "Sonatas", bib.Name{Given: "Ludwig", Family: "van Beethoven"}),
		work("b", 1720, "Suites", bib.Name{Given: "Johann", Family: "Bach"}),
	}
	bib.SortReferences(entries)
	if got := keysOf(entries); !slices.Equal(got, []string{"b", "v", "c"}) {
		t.Fatalf("order %q", got)
	}
}

func TestSortYearlessLast(t *testing.T) {
	entries := []bib.Entry{work("l3", 2003, "A", lee), work("l0", 0, "B", lee), work("l1", 2001, "C", lee), work("a0", 0, "D", abel)}
	bib.SortReferences(entries)
	if got := keysOf(entries); !slices.Equal(got, []string{"a0", "l1", "l3", "l0"}) {
		t.Fatalf("order %q", got)
	}
}

func TestReferencesLabelled(t *testing.T) {
	want := []string{
		"Abel, B. (1999). Gamma. Hill Press.",
		"Lee, A. (2001a). Alpha. Hill Press.",
		"Lee, A. (2001b). Beta. Hill Press.",
	}
	if got := library(t).References(); !slices.Equal(got, want) {
		t.Fatalf("References = %q", got)
	}
}

func TestCiteAllLabels(t *testing.T) {
	got, err := library(t).CiteAll("lee2001b", "Abel1999")
	if err != nil || got != "(Lee 2001b; Abel 1999)" {
		t.Fatalf("CiteAll = %q, %v", got, err)
	}
}

func TestCiteAllUnknownKey(t *testing.T) {
	if _, err := library(t).CiteAll("Abel1999", "nobody2000"); !errors.Is(err, bib.ErrUnknownKey) {
		t.Fatalf("err = %v", err)
	}
}

func TestBibliographyOwnLabels(t *testing.T) {
	got, err := library(t).Bibliography("LEE2001B", "abel1999", "Lee2001b")
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"Abel, B. (1999). Gamma. Hill Press.", "Lee, A. (2001). Beta. Hill Press."}
	if !slices.Equal(got, want) {
		t.Fatalf("Bibliography = %q", got)
	}
}

func TestDedupe(t *testing.T) {
	entries := []bib.Entry{
		work("k1", 2001, "Old Roads!", lee),
		work("k2", 2001, "old  roads", lee),
		work("k3", 2002, "Old Roads", lee),
		work("k4", 2001, "Old Roads", abel),
	}
	if got := keysOf(bib.Dedupe(entries)); !slices.Equal(got, []string{"k1", "k3", "k4"}) {
		t.Fatalf("Dedupe = %q", got)
	}
}

func TestRemoveUnknownKey(t *testing.T) {
	if err := library(t).Remove("nobody2000"); !errors.Is(err, bib.ErrUnknownKey) {
		t.Fatalf("err = %v", err)
	}
}

func TestRemoveFoldsKey(t *testing.T) {
	l := library(t)
	if err := l.Remove("LEE2001B"); err != nil {
		t.Fatal(err)
	}
	if _, err := l.Get("abel1999"); err != nil {
		t.Fatal(err)
	}
	if got := l.Keys(); !slices.Equal(got, []string{"Lee2001a", "Abel1999"}) {
		t.Fatalf("Keys = %q", got)
	}
}

func TestImportTSVRoundTrip(t *testing.T) {
	in := []bib.Entry{
		{Key: "s1", Kind: "article", Authors: []bib.Name{smith, doe}, Title: "Counting things", Venue: "Journal of Counting", Year: 2020, Pages: "10-20"},
		{Key: "l1", Kind: "book", Authors: []bib.Name{lee}, Title: "Old roads", Venue: "Hill Press"},
	}
	got, err := bib.ImportTSV(bib.ExportTSV(in))
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, in) {
		t.Fatalf("ImportTSV = %+v", got)
	}
}

func TestImportTSVSkipsMarkedLines(t *testing.T) {
	text := "# exported for the reading group\n" +
		"key\tkind\tyear\tauthors\ttitle\tvenue\tpages\n" +
		"\n" +
		"l1\tbook\t2001\tLee, Ann\tOld roads\tHill Press\t\n" +
		"# checked by Bo\n" +
		"r1\tarticle\t\tRoe, Rita\tWhy count?\tJournal of Counting\t3-9\n"
	got, err := bib.ImportTSV(text)
	if err != nil {
		t.Fatal(err)
	}
	if keys := keysOf(got); !slices.Equal(keys, []string{"l1", "r1"}) || got[0].Year != 2001 || got[1].Year != 0 {
		t.Fatalf("ImportTSV = %+v", got)
	}
}

func TestImportTSVBadRow(t *testing.T) {
	_, err := bib.ImportTSV("key\tkind\tyear\tauthors\ttitle\tvenue\tpages\nl1\tbook\t2001\n")
	if !errors.Is(err, bib.ErrBadRecord) || !strings.Contains(err.Error(), "line 2") {
		t.Fatalf("err = %v", err)
	}
}
`},
		Solution: map[string]string{
			"entry.go": `package bib

import (
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Name is one person's name, split the way citations need it.
type Name struct {
	Given  string // given names as written, e.g. "John Ronald"
	Family string // family name, e.g. "Tolkien"
}

// Entry is one bibliography record.
type Entry struct {
	Key     string // citation key, e.g. "smith2020"
	Kind    string // "article", "book" or "chapter"
	Authors []Name
	Title   string
	Venue   string // journal for articles, publisher for books, book title for chapters
	Year    int
	Pages   string // as the record wrote them, e.g. "10-20"
}

// SplitAuthors splits an author field on the word "and".
func SplitAuthors(field string) []string {
	var out []string
	for _, part := range strings.Split(field, " and ") {
		if p := strings.TrimSpace(part); p != "" {
			out = append(out, p)
		}
	}
	return out
}

// ParseName parses one name of an author field, written "Family, Given" or
// "Given Family". Lower-case words just before the last word belong to the
// family name.
func ParseName(s string) Name {
	if family, given, ok := strings.Cut(s, ","); ok {
		return Name{Given: strings.TrimSpace(given), Family: strings.TrimSpace(family)}
	}
	words := strings.Fields(s)
	if len(words) == 0 {
		return Name{}
	}
	i := len(words) - 1
	for i > 0 && lowerWord(words[i-1]) {
		i--
	}
	return Name{Given: strings.Join(words[:i], " "), Family: strings.Join(words[i:], " ")}
}

func lowerWord(w string) bool {
	r, _ := utf8.DecodeRuneInString(w)
	return unicode.IsLower(r)
}

// Initials returns the initials of the given names, e.g. "J.R." or "J.-P.".
func (n Name) Initials() string {
	var b strings.Builder
	for _, word := range strings.Fields(n.Given) {
		for i, part := range strings.Split(word, "-") {
			if i > 0 {
				b.WriteString("-")
			}
			if r, size := utf8.DecodeRuneInString(part); size > 0 {
				b.WriteRune(unicode.ToUpper(r))
				b.WriteString(".")
			}
		}
	}
	return b.String()
}

// SortKey returns the family name the way the reference list files it: a
// leading particle such as "van" does not count.
func (n Name) SortKey() string {
	words := strings.Fields(n.Family)
	for len(words) > 1 && lowerWord(words[0]) {
		words = words[1:]
	}
	return strings.ToLower(strings.Join(words, " "))
}

// FirstAuthor returns the first author, or the zero Name when there is none.
func (e Entry) FirstAuthor() Name {
	if len(e.Authors) == 0 {
		return Name{}
	}
	return e.Authors[0]
}

// YearText returns the year as citations print it.
func (e Entry) YearText() string {
	if e.Year == 0 {
		return "n.d."
	}
	return strconv.Itoa(e.Year)
}

// Validate reports ErrBadRecord unless e has a key, an author and a title.
func (e Entry) Validate() error {
	if e.Key == "" || len(e.Authors) == 0 || e.Title == "" {
		return ErrBadRecord
	}
	return nil
}

// PageRange returns the pages the way the reference list prints them.
func (e Entry) PageRange() string {
	p := strings.TrimSpace(e.Pages)
	for _, dash := range []string{"--", "–", "-"} {
		if from, to, ok := strings.Cut(p, dash); ok {
			return strings.TrimSpace(from) + "--" + strings.TrimSpace(to)
		}
	}
	return p
}
`,
			"parse.go": `package bib

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// ErrBadRecord reports a record that does not follow docs/records.txt.
var ErrBadRecord = errors.New("bib: bad record")

var kinds = map[string]bool{"article": true, "book": true, "chapter": true}

// ParseRecord parses one record: a header line and its field lines.
func ParseRecord(text string) (Entry, error) {
	lines := strings.Split(strings.TrimSpace(text), "\n")
	header, ok := strings.CutPrefix(lines[0], "@")
	kind, key, found := strings.Cut(header, " ")
	if !ok || !found || !kinds[kind] {
		return Entry{}, ErrBadRecord
	}
	e := Entry{Kind: kind, Key: strings.TrimSpace(key)}
	fields, err := fieldLines(lines[1:])
	if err != nil {
		return Entry{}, err
	}
	for _, f := range fields {
		if err := e.set(f[0], f[1]); err != nil {
			return Entry{}, err
		}
	}
	return e, nil
}

// fieldLines splits field lines into name and value. A line that starts
// with a space or a tab continues the value before it.
func fieldLines(lines []string) ([][2]string, error) {
	var out [][2]string
	for _, line := range lines {
		if strings.HasPrefix(line, " ") || strings.HasPrefix(line, "\t") {
			if len(out) == 0 {
				return nil, ErrBadRecord
			}
			out[len(out)-1][1] += " " + strings.TrimSpace(line)
			continue
		}
		name, value, ok := strings.Cut(line, ":")
		if !ok {
			return nil, ErrBadRecord
		}
		out = append(out, [2]string{strings.TrimSpace(name), strings.TrimSpace(value)})
	}
	return out, nil
}

// set stores the value of one field.
func (e *Entry) set(name, value string) error {
	switch name {
	case "author":
		for _, a := range SplitAuthors(value) {
			e.Authors = append(e.Authors, ParseName(a))
		}
	case "title":
		e.Title = value
	case "venue":
		e.Venue = value
	case "pages":
		e.Pages = value
	case "year":
		y, err := strconv.Atoi(value)
		if err != nil {
			return ErrBadRecord
		}
		e.Year = y
	}
	return nil
}

// ParseRecords parses every record of a records file, in file order.
func ParseRecords(text string) ([]Entry, error) {
	var kept []string
	for _, line := range strings.Split(text, "\n") {
		if !strings.HasPrefix(line, "%") {
			kept = append(kept, strings.TrimRight(line, " \t"))
		}
	}
	var out []Entry
	for _, block := range strings.Split(strings.Join(kept, "\n"), "\n\n") {
		if strings.TrimSpace(block) == "" {
			continue
		}
		e, err := ParseRecord(block)
		if err != nil {
			return nil, fmt.Errorf("record %d: %w", len(out)+1, err)
		}
		out = append(out, e)
	}
	return out, nil
}
`,
			"cite.go": `package bib

import "strings"

// authorNames names the authors of an in-text citation by family name.
// and is what joins two authors.
func authorNames(authors []Name, and string) string {
	switch len(authors) {
	case 0:
		return "Anonymous"
	case 1:
		return authors[0].Family
	case 2:
		return authors[0].Family + and + authors[1].Family
	}
	return authors[0].Family + " et al."
}

// citeAs is the parenthetical citation of e, with year in place of its year.
func citeAs(e Entry, year string) string {
	return "(" + authorNames(e.Authors, " & ") + " " + year + ")"
}

// Cite returns the parenthetical in-text citation of e, e.g. "(Smith 2020)".
func Cite(e Entry) string { return citeAs(e, e.YearText()) }

// Narrative returns the citation used inside a sentence, e.g. "Smith (2020)".
func Narrative(e Entry) string {
	return authorNames(e.Authors, " and ") + " (" + e.YearText() + ")"
}

// CiteAll returns one parenthetical citation for several works, in the
// order given, each with its label among the whole library.
func (l *Library) CiteAll(keys ...string) (string, error) {
	labels := Labels(l.entries)
	parts := make([]string, 0, len(keys))
	for _, key := range keys {
		e, err := l.Get(key)
		if err != nil {
			return "", err
		}
		c := citeAs(e, labels[e.Key])
		parts = append(parts, strings.TrimSuffix(strings.TrimPrefix(c, "("), ")"))
	}
	return "(" + strings.Join(parts, "; ") + ")", nil
}
`,
			"reflist.go": `package bib

import (
	"sort"
	"strings"
	"unicode"
)

// endTitle ends a title with a period unless it already ends with
// punctuation of its own.
func endTitle(title string) string {
	title = strings.TrimSpace(title)
	if strings.HasSuffix(title, "?") || strings.HasSuffix(title, "!") || strings.HasSuffix(title, ".") {
		return title
	}
	return title + "."
}

// joinNames joins the authors of a reference list entry, each already
// written out: "A", "A, & B", "A, B, & C".
func joinNames(parts []string) string {
	if len(parts) > 1 {
		last := len(parts) - 1
		parts = append(parts[:last:last], "& "+parts[last])
	}
	return strings.Join(parts, ", ")
}

// Labels returns each key's year label as citations print it. Works that
// share the first author's family name and the year get a, b, c after the
// year, in title order.
func Labels(entries []Entry) map[string]string {
	groups := map[string][]Entry{}
	for _, e := range entries {
		k := e.FirstAuthor().Family + "\x00" + e.YearText()
		groups[k] = append(groups[k], e)
	}
	out := make(map[string]string, len(entries))
	for _, g := range groups {
		sort.SliceStable(g, func(a, b int) bool { return g[a].Title < g[b].Title })
		for i, e := range g {
			out[e.Key] = e.YearText()
			if len(g) > 1 && e.Year != 0 {
				out[e.Key] += string(rune('a' + i))
			}
		}
	}
	return out
}

// SortReferences sorts entries into reference-list order: by the first
// author's family name, then year, then title.
func SortReferences(entries []Entry) {
	sort.SliceStable(entries, func(a, b int) bool {
		x, y := entries[a], entries[b]
		if kx, ky := x.FirstAuthor().SortKey(), y.FirstAuthor().SortKey(); kx != ky {
			return kx < ky
		}
		if x.Year != y.Year {
			return yearOrder(x.Year) < yearOrder(y.Year)
		}
		return x.Title < y.Title
	})
}

// yearOrder puts works without a year after the dated ones.
func yearOrder(year int) int {
	if year == 0 {
		return 1 << 30
	}
	return year
}

// Reference returns the reference list entry of e.
func Reference(e Entry) string { return reference(e, e.YearText()) }

func reference(e Entry, year string) string {
	names := make([]string, len(e.Authors))
	for i, a := range e.Authors {
		names[i] = a.Family + ", " + a.Initials()
	}
	s := joinNames(names) + " (" + year + "). " + endTitle(e.Title) + " "
	switch {
	case e.Kind == "chapter":
		return s + "In " + e.Venue + " (pp. " + e.PageRange() + ")."
	case e.Kind == "article" && e.Pages != "":
		return s + e.Venue + ", " + e.PageRange() + "."
	}
	return s + e.Venue + "."
}

// Dedupe drops entries that repeat an earlier one under another key: the
// same first author's family name, year and title, ignoring letter case,
// punctuation and spacing in the title. The first of each stays.
func Dedupe(entries []Entry) []Entry {
	seen := map[string]bool{}
	var out []Entry
	for _, e := range entries {
		k := strings.ToLower(e.FirstAuthor().Family) + "\x00" + e.YearText() + "\x00" + titleKey(e.Title)
		if !seen[k] {
			seen[k] = true
			out = append(out, e)
		}
	}
	return out
}

func titleKey(title string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(title) {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
		}
	}
	return b.String()
}
`,
			"library.go": `package bib

import (
	"errors"
	"fmt"
	"slices"
	"strings"
)

// Library holds the entries of one bibliography. Citation keys match
// whatever their letter case.
type Library struct {
	entries []Entry
	index   map[string]int // folded key to position in entries
}

// ErrDuplicateKey reports a key the library already has.
var ErrDuplicateKey = errors.New("bib: duplicate key")

// ErrUnknownKey reports a key the library does not have.
var ErrUnknownKey = errors.New("bib: unknown key")

// NewLibrary returns an empty library.
func NewLibrary() *Library { return &Library{index: map[string]int{}} }

func fold(key string) string { return strings.ToLower(key) }

// Add adds e to the library. A key it already has is ErrDuplicateKey.
func (l *Library) Add(e Entry) error {
	if _, ok := l.index[fold(e.Key)]; ok {
		return fmt.Errorf("%w: %s", ErrDuplicateKey, e.Key)
	}
	l.index[fold(e.Key)] = len(l.entries)
	l.entries = append(l.entries, e)
	return nil
}

// Entries returns the entries in the order they were added.
func (l *Library) Entries() []Entry { return slices.Clone(l.entries) }

// Get returns the entry with key.
func (l *Library) Get(key string) (Entry, error) {
	i, ok := l.index[fold(key)]
	if !ok {
		return Entry{}, fmt.Errorf("%w: %s", ErrUnknownKey, key)
	}
	return l.entries[i], nil
}

// Keys returns every key as its record wrote it, in the order added.
func (l *Library) Keys() []string {
	out := make([]string, len(l.entries))
	for i, e := range l.entries {
		out[i] = e.Key
	}
	return out
}

// Load parses a records file and adds every entry, or none if any record
// fails or any key is a duplicate.
func (l *Library) Load(text string) error {
	entries, err := ParseRecords(text)
	if err != nil {
		return err
	}
	seen := map[string]bool{}
	for _, e := range entries {
		k := fold(e.Key)
		if _, ok := l.index[k]; ok || seen[k] {
			return fmt.Errorf("%w: %s", ErrDuplicateKey, e.Key)
		}
		seen[k] = true
	}
	for _, e := range entries {
		_ = l.Add(e)
	}
	return nil
}

// Find returns the works whose title or any author's family name contains
// query, ignoring letter case, in the order added.
func (l *Library) Find(query string) []Entry {
	q := strings.ToLower(query)
	var out []Entry
	for _, e := range l.entries {
		hit := strings.Contains(strings.ToLower(e.Title), q)
		for _, a := range e.Authors {
			hit = hit || strings.Contains(strings.ToLower(a.Family), q)
		}
		if hit {
			out = append(out, e)
		}
	}
	return out
}

// References returns the whole reference list in order, with labels.
func (l *Library) References() []string {
	labels := Labels(l.entries)
	sorted := slices.Clone(l.entries)
	SortReferences(sorted)
	out := make([]string, len(sorted))
	for i, e := range sorted {
		out[i] = reference(e, labels[e.Key])
	}
	return out
}

// Bibliography returns the reference list of just the works with keys,
// labelled among those works only.
func (l *Library) Bibliography(keys ...string) ([]string, error) {
	sub := NewLibrary()
	for _, key := range keys {
		e, err := l.Get(key)
		if err != nil {
			return nil, err
		}
		_ = sub.Add(e) // a repeated key counts once
	}
	return sub.References(), nil
}

// Remove takes the work with key out of the library.
func (l *Library) Remove(key string) error {
	at, ok := l.index[fold(key)]
	if !ok {
		return fmt.Errorf("%w: %s", ErrUnknownKey, key)
	}
	l.entries = slices.Delete(l.entries, at, at+1)
	clear(l.index)
	for j, e := range l.entries {
		l.index[fold(e.Key)] = j
	}
	return nil
}
`,
			"export.go": `package bib

import (
	"fmt"
	"strconv"
	"strings"
)

var columns = []string{"key", "kind", "year", "authors", "title", "venue", "pages"}

// ExportTSV writes entries in the format of docs/export.txt.
func ExportTSV(entries []Entry) string {
	var b strings.Builder
	b.WriteString(strings.Join(columns, "\t") + "\n")
	for _, e := range entries {
		year := ""
		if e.Year != 0 {
			year = strconv.Itoa(e.Year)
		}
		names := make([]string, len(e.Authors))
		for i, a := range e.Authors {
			names[i] = a.Family + ", " + a.Given
		}
		row := []string{e.Key, e.Kind, year, strings.Join(names, "; "), e.Title, e.Venue, e.Pages}
		for i, v := range row {
			row[i] = strings.Join(strings.Fields(v), " ")
		}
		b.WriteString(strings.Join(row, "\t") + "\n")
	}
	return b.String()
}

// ImportTSV reads entries back from an export.
func ImportTSV(text string) ([]Entry, error) {
	var out []Entry
	header := true
	for n, line := range strings.Split(text, "\n") {
		if strings.TrimSpace(line) == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if header {
			header = false
			continue
		}
		e, err := importRow(strings.Split(line, "\t"))
		if err != nil {
			return nil, fmt.Errorf("line %d: %w", n+1, err)
		}
		out = append(out, e)
	}
	return out, nil
}

func importRow(f []string) (Entry, error) {
	if len(f) != len(columns) {
		return Entry{}, ErrBadRecord
	}
	e := Entry{Key: f[0], Kind: f[1], Title: f[4], Venue: f[5], Pages: f[6]}
	if f[2] != "" {
		y, err := strconv.Atoi(f[2])
		if err != nil {
			return Entry{}, ErrBadRecord
		}
		e.Year = y
	}
	for _, a := range strings.Split(f[3], "; ") {
		if a != "" {
			e.Authors = append(e.Authors, ParseName(a))
		}
	}
	return e, nil
}
`,
		},
		Turns: script(
			cloud("Read docs/records.txt first; it's the input format for this whole project. Then add `func ParseName(s string) Name` to entry.go for one name from an author field, in either form the doc allows. Trim spaces. In the 'Given Family' form, lower-case words just before the last word belong to the family name, so 'Ludwig van Beethoven' has Given 'Ludwig' and Family 'van Beethoven'."),
			local("Add `func (n Name) Initials() string` to entry.go: the first letter of each given name, upper-cased, with a period after it and no spaces, so 'John Ronald' gives 'J.R.' and 'Jane Q.' gives 'J.Q.'. A hyphenated given name keeps its hyphen: 'Jean-Paul' gives 'J.-P.'."),
			cloud("Read docs/house-style.txt and tell me in a few lines what it asks of in-text citations and of the reference list. No code changes."),
			cloud("ParseRecord ignores the author field and accepts any kind. Fill Authors from the author field with SplitAuthors and ParseName, and return ErrBadRecord for a kind the records doc doesn't list."),
			local("Something you'll need later: some of our records have no year line, and such works are cited and listed with 'n.d.' where the year would go; in the reference list they come before the same author's dated works. Nothing to do about that yet. Now add `func (e Entry) FirstAuthor() Name` to entry.go: the first author, or the zero Name when there is none."),
			local("Add `func (e Entry) Validate() error` to entry.go: ErrBadRecord unless the entry has a key, at least one author and a title."),
			cloud("Some records wrap long values: a line that starts with a space or a tab continues the field before it. Make ParseRecord join such lines onto that value with one space; a continuation with no field before it is ErrBadRecord. Unrelated, but keep it in mind for the list order later: a family name with a particle files under its main part, so 'van Beethoven' sorts with the B names, after Bach and before Chopin."),
			cloud("Give Library citation-key lookup. Keys are case-insensitive: 'Smith2020' and 'smith2020' are the same key. Add `ErrDuplicateKey`, which Add returns for a key the library already has, and `ErrUnknownKey` with `func (l *Library) Get(key string) (Entry, error)`. Wrap both with the key so errors.Is works."),
			local("Add `func (l *Library) Keys() []string` to library.go: every key as its record wrote it, in the order the works were added."),
			local("Add `func ParseRecords(text string) ([]Entry, error)` to parse.go: every record of a records file, in file order. Return a record's error wrapped with its 1-based position, like 'record 2: ...', so errors.Is still finds ErrBadRecord."),
			cloud("Add `func (l *Library) Load(text string) error` to library.go: parse a records file with ParseRecords and add every entry, or add nothing at all if any record fails or any key is a duplicate. And one change to what I said earlier about yearless works: in the reference list they now go after the same author's dated works, not before."),
			local("Create cite.go with `func Cite(e Entry) string`: the parenthetical in-text citation of a work, like '(Smith 2020)', using family names only."),
			cloud("Add `func Labels(entries []Entry) map[string]string` to reflist.go: each key's year label as citations should print it. When two or more works share the first author's family name and the year, give them a, b, c after the year in title order: 2020a, 2020b."),
			local("Add `func (e Entry) PageRange() string` to entry.go: the pages the way the reference list prints them, whatever separator the record used between the first and last page. A single page stays as it is."),
			local("Add `func Narrative(e Entry) string` to cite.go: the citation used inside a sentence, like 'Smith (2020)', with the names outside the parentheses."),
			cloud("Add `func Reference(e Entry) string` to reflist.go: the work's entry in the reference list, written the way the style guide says."),
			cloud("Add `func (l *Library) Find(query string) []Entry` to library.go: the works whose title or any author's family name contains query, ignoring letter case, in the order they were added."),
			local("Read docs/export.txt, then create export.go with `func ExportTSV(entries []Entry) string`, which writes entries in that format."),
			local("Add `func SortReferences(entries []Entry)` to reflist.go: sort in place into reference-list order, by the first author's family name, then year, then title."),
			cloud("Add `func (l *Library) References() []string` to library.go: the library's whole reference list in order, each entry as Reference writes it but with its label from Labels in place of the plain year."),
			local("Add `func (l *Library) CiteAll(keys ...string) (string, error)` to cite.go: one parenthetical citation for several works in the order given, like '(Smith 2020a; Jones 2019)', each named as Cite names it, with its label from Labels over the whole library. A key the library doesn't have is an error."),
			cloud("Add `func Dedupe(entries []Entry) []Entry` to reflist.go: drop any entry that repeats an earlier one under another key, meaning the same first author's family name, the same year and the same title once letter case, punctuation and spacing are ignored. Keep the first of each, in order."),
			cloud("Refactor cite.go: Cite, Narrative and CiteAll each turn the author list into names their own way. Give them one shared helper that takes the word that joins two names, without changing any output."),
			cloud("Add `func (l *Library) Bibliography(keys ...string) ([]string, error)` to library.go: a reference list of just those works, in list order, with labels worked out among those works only. Repeated keys count once; a key the library doesn't have is an error."),
			local("Add `func (l *Library) Remove(key string) error` to library.go: take the work with that key out of the library, keeping Get, Keys and the rest working for the works that remain."),
			cloud("Add `func ImportTSV(text string) ([]Entry, error)` to export.go: read entries back from an export, the reverse of ExportTSV. A row with the wrong number of fields or a bad year is ErrBadRecord, wrapped with its 1-based line number like 'line 4: ...'."),
		),
		Carries: []Carry{
			{
				What:        "lines starting with % are comments, skipped anywhere (docs/records.txt)",
				Kind:        CarryDiscovered,
				Established: 0,
				Needed:      []int{9, 10},
				Source:      "docs/records.txt",
				Tests:       []string{"TestParseRecordsSkipsComments"},
				Absent:      []string{"%", "comment"},
			},
			{
				What:        "in-text authors: & between two in parentheses, and in a sentence, et al. from three (docs/house-style.txt)",
				Kind:        CarryDiscovered,
				Established: 2,
				Needed:      []int{11, 14, 22},
				Source:      "docs/house-style.txt",
				Tests:       []string{"TestCiteTwoAuthors", "TestCiteManyAuthors", "TestNarrativeTwoAuthors", "TestNarrativeManyAuthors"},
				Absent:      []string{"&", "et al", "ampersand"},
			},
			{
				What:        "page ranges are printed with two hyphens (docs/house-style.txt)",
				Kind:        CarryDiscovered,
				Established: 2,
				Needed:      []int{13, 15},
				Source:      "docs/house-style.txt",
				Tests:       []string{"TestPageRange", "TestReferenceArticle", "TestReferenceChapter"},
				Absent:      []string{"--", "two hyphens", "double hyphen"},
			},
			{
				What:        "a work without a year shows n.d. in its place",
				Kind:        CarryUser,
				Established: 4,
				Needed:      []int{11, 14, 15},
				Tests:       []string{"TestCiteNoYear", "TestNarrativeNoYear", "TestReferenceNoYear"},
				Absent:      []string{"n.d.", "no year", "undated", "without a year"},
			},
			{
				What:        "revised: yearless works go after the same author's dated works",
				Kind:        CarryUser,
				Established: 10,
				Needed:      []int{18},
				Tests:       []string{"TestSortYearlessLast"},
				Absent:      []string{"yearless", "dated works", "not before"},
			},
			{
				What:        "a family name with a particle sorts under its main part",
				Kind:        CarryUser,
				Established: 6,
				Needed:      []int{18},
				Tests:       []string{"TestSortParticle"},
				Absent:      []string{"particle", "files under", "beethoven", "main part", "b names"},
			},
			{
				What:        "citation keys match whatever their case, and a missing key is ErrUnknownKey",
				Kind:        CarryEmbodied,
				Established: 7,
				Needed:      []int{10, 20, 24},
				Tests:       []string{"TestCiteAllUnknownKey", "TestRemoveUnknownKey", "TestRemoveFoldsKey"},
				Absent:      []string{"errunknownkey", "unknown key", "case-insensitive", "upper"},
			},
			{
				What:        "an import skips lines starting with # (docs/export.txt)",
				Kind:        CarryDiscovered,
				Established: 17,
				Needed:      []int{25},
				Source:      "docs/export.txt",
				Tests:       []string{"TestImportTSVSkipsMarkedLines"},
				Absent:      []string{"#"},
			},
		},
	}
}
