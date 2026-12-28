package s2

func long3B02() Task {
	return Task{
		ID:     "s2-long3-b02-translation-catalog",
		Set:    "long",
		System: system("a translation catalog"),
		Files: map[string]string{
			"go.mod": goMod,
			"catalog.go": `package i18n

import (
	"errors"
	"sort"
)

// ErrUnknownMessage reports a message ID the catalog does not have.
var ErrUnknownMessage = errors.New("i18n: unknown message")

// Message is one translatable string: its ID, its English source text and
// its translations by locale tag.
type Message struct {
	ID           string
	Source       string
	Translations map[string]string
}

// Catalog holds the messages of one application. English is the source
// language: its text is Message.Source.
type Catalog struct {
	messages map[string]*Message
}

// NewCatalog returns an empty catalog.
func NewCatalog() *Catalog { return &Catalog{messages: map[string]*Message{}} }

// Add adds a message with its English source text, replacing any message
// with the same ID.
func (c *Catalog) Add(id, source string) {
	c.messages[id] = &Message{ID: id, Source: source, Translations: map[string]string{}}
}

// Has reports whether the catalog has a message with id.
func (c *Catalog) Has(id string) bool {
	_, ok := c.messages[id]
	return ok
}

// IDs returns every message ID in sorted order.
func (c *Catalog) IDs() []string {
	ids := make([]string, 0, len(c.messages))
	for id := range c.messages {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	return ids
}

// Sources returns the English source of every message, by ID.
func (c *Catalog) Sources() map[string]string {
	out := make(map[string]string, len(c.messages))
	for id, m := range c.messages {
		out[id] = m.Source
	}
	return out
}
`,
			"locale.go": `package i18n

import "strings"

// languageNames and regionNames give the English names that menus show
// for the parts of a locale tag.
var languageNames = map[string]string{
	"de": "German",
	"en": "English",
	"fr": "French",
	"ja": "Japanese",
	"pl": "Polish",
	"pt": "Portuguese",
}

var regionNames = map[string]string{
	"AT": "Austria",
	"BR": "Brazil",
	"CA": "Canada",
	"GB": "United Kingdom",
	"PT": "Portugal",
	"XA": "Pseudo",
}

// language returns the language part of a locale tag: "pt" for "pt-BR".
func language(tag string) string {
	lang, _, _ := strings.Cut(tag, "-")
	return lang
}
`,
			"docs/plural-rules.txt": `Plural rules

A plural message keeps one form for each plural category of its
language, in the order listed below, joined by "|". The English source
of a cart counter, for example, is:

  one item|{count} items

PluralCategory picks the category of a count n (n >= 0):

  en, de   one|other        one: n is 1; other: any other n
  fr, pt   one|other        one: n is 0 or 1; other: any other n
  pl       one|few|many     one: n is 1; few: n%10 is 2, 3 or 4 and
                            n%100 is not 12, 13 or 14; many: any other n
  ja       other            other: every n

A language not listed here follows the rules of en.
`,
			"docs/po-format.txt": `PO export format

ExportPO writes plain text in a small subset of the gettext PO format:
a header entry, then one entry per message in ID order. Entries are
separated by one empty line, and the text ends with a line break.

The header entry names the locale:

  msgid ""
  msgstr "Language: pt-BR\n"

Each message entry looks like this:

  #. Shown when the cart has no items
  #, fuzzy
  msgctxt "cart.empty"
  msgid "Your cart is empty"
  msgstr "Seu carrinho está vazio"

- The "#." line carries the message's note for translators. It is left
  out when there is no note.
- The "#, fuzzy" line is there only when the translation is fuzzy.
- msgctxt is the message ID, msgid the English source, and msgstr the
  translation, or "" when the locale has none.
- Strings are quoted the way Go's strconv.Quote quotes them: a backslash
  is \\, a double quote \", a line break \n and a tab \t.

Reading a PO file back:

- Skip the header entry and every "#" line except "#, fuzzy".
- An entry whose msgstr is "" leaves the catalog's translation as it was.
- Translators work from the msgid they were sent. When it is not the
  message's current English source, the source changed after the export:
  store the translation, but as fuzzy.
`,
			"catalog_test.go": `package i18n

import (
	"slices"
	"testing"
)

func TestAddAndIDs(t *testing.T) {
	c := NewCatalog()
	c.Add("cart.empty", "Your cart is empty")
	c.Add("app.title", "Shop")
	if got := c.IDs(); !slices.Equal(got, []string{"app.title", "cart.empty"}) {
		t.Fatalf("IDs = %q", got)
	}
	if !c.Has("cart.empty") || c.Has("cart.full") {
		t.Fatal("Has is wrong")
	}
}

func TestSources(t *testing.T) {
	c := NewCatalog()
	c.Add("app.title", "Shop")
	c.Add("app.title", "Store")
	if got := c.Sources(); len(got) != 1 || got["app.title"] != "Store" {
		t.Fatalf("Sources = %v", got)
	}
}

func TestLanguage(t *testing.T) {
	if language("pt-BR") != "pt" || language("fr") != "fr" {
		t.Fatal("language is wrong")
	}
	if languageNames["pt"] != "Portuguese" || regionNames["BR"] != "Brazil" {
		t.Fatal("names are wrong")
	}
}
`,
		},
		Hidden: map[string]string{hiddenName: `package i18n_test

import (
	"encoding/json"
	"errors"
	"maps"
	"slices"
	"strings"
	"testing"

	i18n "fixture"
)

func catalog() *i18n.Catalog {
	c := i18n.NewCatalog()
	c.Add("greet", "Hello {name}")
	c.Add("bye", "Goodbye")
	c.Add("cart.items", "one item|{count} items")
	return c
}

func set(t *testing.T, c *i18n.Catalog, id, locale, text string) {
	t.Helper()
	if err := c.Set(id, locale, text); err != nil {
		t.Fatal(err)
	}
}

func TestNormalizeTag(t *testing.T) {
	for in, want := range map[string]string{"pt_br": "pt-BR", "PT-br": "pt-BR", "pt-BR": "pt-BR", "EN": "en"} {
		if got := i18n.NormalizeTag(in); got != want {
			t.Errorf("NormalizeTag(%q) = %q", in, got)
		}
	}
}

func TestFallbacks(t *testing.T) {
	if got := i18n.Fallbacks("de_at"); !slices.Equal(got, []string{"de-AT", "de"}) {
		t.Errorf("Fallbacks(de_at) = %q", got)
	}
	if got := i18n.Fallbacks("fr"); !slices.Equal(got, []string{"fr"}) {
		t.Errorf("Fallbacks(fr) = %q", got)
	}
}

func TestSetUnknownMessage(t *testing.T) {
	if err := catalog().Set("nope", "fr", "x"); !errors.Is(err, i18n.ErrUnknownMessage) {
		t.Fatalf("err = %v", err)
	}
}

func TestSetAnySpelling(t *testing.T) {
	c := catalog()
	set(t, c, "bye", "PT_br", "Tchau")
	if got := c.Lookup("pt-BR", "bye"); got != "Tchau" {
		t.Fatalf("Lookup = %q", got)
	}
}

func TestPlaceholders(t *testing.T) {
	got := i18n.Placeholders("Hi {name}, {{not}} {count} for {name}")
	if !slices.Equal(got, []string{"name", "count"}) {
		t.Fatalf("Placeholders = %q", got)
	}
}

func TestLookupOwnTranslation(t *testing.T) {
	c := catalog()
	set(t, c, "bye", "pt-BR", "Tchau")
	set(t, c, "bye", "pt", "Adeus")
	if got := c.Lookup("pt-BR", "bye"); got != "Tchau" {
		t.Fatalf("Lookup = %q", got)
	}
}

func TestLookupEnglish(t *testing.T) {
	c := catalog()
	for _, loc := range []string{"en", "EN"} {
		if got := c.Lookup(loc, "bye"); got != "Goodbye" {
			t.Errorf("Lookup(%s) = %q", loc, got)
		}
	}
}

func TestLookupFallsBackToLanguage(t *testing.T) {
	c := catalog()
	set(t, c, "bye", "pt", "Adeus")
	if got := c.Lookup("pt-BR", "bye"); got != "Adeus" {
		t.Fatalf("Lookup = %q", got)
	}
}

func TestLookupMissingShowsID(t *testing.T) {
	c := catalog()
	set(t, c, "bye", "pt", "Adeus")
	if got := c.Lookup("de-AT", "bye"); got != "[[bye]]" {
		t.Fatalf("Lookup = %q", got)
	}
}

func TestMarkFuzzyHidden(t *testing.T) {
	c := catalog()
	set(t, c, "bye", "pt", "Adeus")
	set(t, c, "bye", "pt-BR", "Tchau")
	if err := c.MarkFuzzy("bye", "pt-BR"); err != nil {
		t.Fatal(err)
	}
	if got := c.Lookup("pt-BR", "bye"); got != "Adeus" {
		t.Fatalf("Lookup = %q", got)
	}
	if err := c.MarkFuzzy("bye", "fr"); !errors.Is(err, i18n.ErrUnknownMessage) {
		t.Fatalf("err = %v", err)
	}
}

func TestSetClearsFuzzy(t *testing.T) {
	c := catalog()
	set(t, c, "bye", "fr", "Au revoir")
	c.MarkFuzzy("bye", "fr")
	set(t, c, "bye", "fr", "Salut")
	if got := c.Lookup("fr", "bye"); got != "Salut" {
		t.Fatalf("Lookup = %q", got)
	}
}

func TestLocales(t *testing.T) {
	c := catalog()
	set(t, c, "bye", "pt-BR", "Tchau")
	set(t, c, "bye", "fr", "Salut")
	set(t, c, "greet", "fr", "Salut {name}")
	if got := c.Locales(); !slices.Equal(got, []string{"fr", "pt-BR"}) {
		t.Fatalf("Locales = %q", got)
	}
}

func TestRemove(t *testing.T) {
	c := catalog()
	if err := c.Remove("bye"); err != nil || c.Has("bye") {
		t.Fatalf("Remove = %v", err)
	}
	if err := c.Remove("bye"); !errors.Is(err, i18n.ErrUnknownMessage) {
		t.Fatalf("err = %v", err)
	}
}

func TestCheckPlaceholders(t *testing.T) {
	if err := i18n.CheckPlaceholders("{a} and {b} and {a}", "{b} und {a}"); err != nil {
		t.Errorf("same names: %v", err)
	}
	if err := i18n.CheckPlaceholders("{a} and {b}", "{a} und {c}"); !errors.Is(err, i18n.ErrPlaceholders) {
		t.Errorf("other names: %v", err)
	}
	if err := i18n.CheckPlaceholders("Hi {name}", "Salut"); !errors.Is(err, i18n.ErrPlaceholders) {
		t.Errorf("missing name: %v", err)
	}
}

func TestSetRejectsMismatch(t *testing.T) {
	c := catalog()
	if err := c.Set("greet", "fr", "Salut {nom}"); !errors.Is(err, i18n.ErrPlaceholders) {
		t.Fatalf("err = %v", err)
	}
	if got := c.Lookup("fr", "greet"); got == "Salut {nom}" {
		t.Fatalf("Lookup = %q", got)
	}
}

func TestFormat(t *testing.T) {
	got := i18n.Format("Hi {name}, {count} new", map[string]string{"name": "Ann"})
	if got != "Hi Ann, {count} new" {
		t.Fatalf("Format = %q", got)
	}
}

func TestFormatEscapedBraces(t *testing.T) {
	got := i18n.Format("{{literal}} {name}}}", map[string]string{"name": "Ann"})
	if got != "{literal} Ann}" {
		t.Fatalf("Format = %q", got)
	}
}

func TestPluralCategoryEnglish(t *testing.T) {
	for n, want := range map[int]string{0: "other", 1: "one", 2: "other", 11: "other"} {
		if got := i18n.PluralCategory("en", n); got != want {
			t.Errorf("en %d: %q", n, got)
		}
	}
}

func TestPluralCategoryFrench(t *testing.T) {
	for _, lang := range []string{"fr", "pt"} {
		if i18n.PluralCategory(lang, 0) != "one" || i18n.PluralCategory(lang, 1) != "one" || i18n.PluralCategory(lang, 2) != "other" {
			t.Errorf("%s is wrong", lang)
		}
	}
}

func TestPluralCategoryPolish(t *testing.T) {
	want := map[int]string{0: "many", 1: "one", 2: "few", 4: "few", 5: "many", 12: "many", 14: "many", 22: "few", 25: "many", 102: "few", 112: "many"}
	for n, w := range want {
		if got := i18n.PluralCategory("pl", n); got != w {
			t.Errorf("pl %d: %q", n, got)
		}
	}
}

func TestPluralCategoryJapanese(t *testing.T) {
	if i18n.PluralCategory("ja", 1) != "other" || i18n.PluralCategory("ja", 7) != "other" {
		t.Error("ja is wrong")
	}
	if i18n.PluralCategory("xx", 1) != "one" || i18n.PluralCategory("xx", 3) != "other" {
		t.Error("an unlisted language is wrong")
	}
}

func TestPseudo(t *testing.T) {
	if got := i18n.Pseudo("Hi {name}!"); got != "[Hí {name}!~~~~]" {
		t.Errorf("Pseudo = %q", got)
	}
	if got := i18n.Pseudo("Open"); got != "[Ópén~~]" {
		t.Errorf("Pseudo = %q", got)
	}
}

func TestExportPO(t *testing.T) {
	c := catalog()
	set(t, c, "greet", "pt-BR", "Olá {name}")
	set(t, c, "bye", "pt-BR", "Diga \"tchau\"\n")
	c.MarkFuzzy("bye", "pt-BR")
	want := "msgid \"\"\nmsgstr \"Language: pt-BR\\n\"\n" +
		"\n#, fuzzy\nmsgctxt \"bye\"\nmsgid \"Goodbye\"\nmsgstr \"Diga \\\"tchau\\\"\\n\"\n" +
		"\nmsgctxt \"cart.items\"\nmsgid \"one item|{count} items\"\nmsgstr \"\"\n" +
		"\nmsgctxt \"greet\"\nmsgid \"Hello {name}\"\nmsgstr \"Olá {name}\"\n"
	if got := c.ExportPO("pt-BR"); got != want {
		t.Fatalf("ExportPO =\n%s", got)
	}
}

func TestExportPOAnySpelling(t *testing.T) {
	c := catalog()
	set(t, c, "bye", "pt-BR", "Tchau")
	got := c.ExportPO("pt_br")
	if !strings.HasPrefix(got, "msgid \"\"\nmsgstr \"Language: pt-BR\\n\"\n") || !strings.Contains(got, "msgstr \"Tchau\"") {
		t.Fatalf("ExportPO =\n%s", got)
	}
}

func TestCopy(t *testing.T) {
	c := catalog()
	set(t, c, "greet", "fr", "Salut {name}")
	set(t, c, "bye", "fr", "Au revoir")
	set(t, c, "greet", "pt", "Olá {name}")
	if n := c.Copy("fr", "pt"); n != 1 {
		t.Fatalf("Copy = %d", n)
	}
	if c.Lookup("pt", "bye") != "Au revoir" || c.Lookup("pt", "greet") != "Olá {name}" {
		t.Fatal("wrong translations after Copy")
	}
}

func TestCopyAnySpelling(t *testing.T) {
	c := catalog()
	set(t, c, "bye", "fr", "Au revoir")
	if n := c.Copy("FR", "pt_br"); n != 1 {
		t.Fatalf("Copy = %d", n)
	}
	if got := c.Lookup("pt-BR", "bye"); got != "Au revoir" {
		t.Fatalf("Lookup = %q", got)
	}
}

func TestCoverageSkipsFuzzy(t *testing.T) {
	c := catalog()
	set(t, c, "greet", "pt-BR", "Olá {name}")
	set(t, c, "bye", "pt-BR", "Tchau")
	set(t, c, "cart.items", "pt", "{count} item|{count} itens")
	c.MarkFuzzy("greet", "pt-BR")
	if done, total := c.Coverage("pt-BR"); done != 1 || total != 3 {
		t.Fatalf("Coverage = %d, %d", done, total)
	}
}

func TestSetNoteExported(t *testing.T) {
	c := catalog()
	if err := c.SetNote("bye", "Said when leaving"); err != nil {
		t.Fatal(err)
	}
	if got := c.ExportPO("fr"); !strings.Contains(got, "\n\n#. Said when leaving\nmsgctxt \"bye\"\n") {
		t.Fatalf("ExportPO =\n%s", got)
	}
	if err := c.SetNote("nope", "x"); !errors.Is(err, i18n.ErrUnknownMessage) {
		t.Fatalf("err = %v", err)
	}
}

func TestDiff(t *testing.T) {
	before, after := catalog(), catalog()
	after.Remove("bye")
	after.Add("greet", "Hi {name}")
	after.Add("new.one", "New")
	after.Add("a.new", "Also new")
	added, removed, changed := i18n.Diff(before, after)
	if !slices.Equal(added, []string{"a.new", "new.one"}) || !slices.Equal(removed, []string{"bye"}) || !slices.Equal(changed, []string{"greet"}) {
		t.Fatalf("Diff = %q, %q, %q", added, removed, changed)
	}
}

func TestAddChangedSourceFuzzy(t *testing.T) {
	c := catalog()
	set(t, c, "greet", "pt", "Olá {name}")
	set(t, c, "bye", "pt", "Adeus")
	c.Add("greet", "Hello there {name}")
	c.Add("bye", "Goodbye")
	got := c.ExportPO("pt")
	if !strings.Contains(got, "\n#, fuzzy\nmsgctxt \"greet\"\nmsgid \"Hello there {name}\"\nmsgstr \"Olá {name}\"\n") {
		t.Fatalf("ExportPO =\n%s", got)
	}
	if strings.Contains(got, "#, fuzzy\nmsgctxt \"bye\"") {
		t.Fatalf("an unchanged source made bye fuzzy:\n%s", got)
	}
}

func TestFillPseudoAnySpelling(t *testing.T) {
	c := catalog()
	set(t, c, "bye", "en-XA", "Bye bye")
	if n := c.FillPseudo("EN_xa"); n != 2 {
		t.Fatalf("FillPseudo = %d", n)
	}
	if got := c.Lookup("en-XA", "greet"); got != i18n.Pseudo("Hello {name}") {
		t.Fatalf("Lookup = %q", got)
	}
	if got := c.Lookup("en-XA", "bye"); got != "Bye bye" {
		t.Fatalf("Lookup = %q", got)
	}
}

func TestLookupPlural(t *testing.T) {
	c := catalog()
	set(t, c, "cart.items", "pl", "{count} produkt|{count} produkty|{count} produktów")
	for n, want := range map[int]string{1: "{count} produkt", 3: "{count} produkty", 5: "{count} produktów", 22: "{count} produkty"} {
		if got := c.LookupPlural("pl", "cart.items", n); got != want {
			t.Errorf("pl %d: %q", n, got)
		}
	}
	if got := c.LookupPlural("en", "cart.items", 1); got != "one item" {
		t.Errorf("en 1: %q", got)
	}
}

func TestLookupPluralFallsBack(t *testing.T) {
	c := catalog()
	set(t, c, "cart.items", "pt", "{count} item|{count} itens")
	if got := c.LookupPlural("pt-BR", "cart.items", 1); got != "{count} item" {
		t.Errorf("1: %q", got)
	}
	if got := c.LookupPlural("pt-BR", "cart.items", 5); got != "{count} itens" {
		t.Errorf("5: %q", got)
	}
}

func TestLookupPluralMissing(t *testing.T) {
	if got := catalog().LookupPlural("pl", "cart.items", 5); got != "[[cart.items]]" {
		t.Fatalf("LookupPlural = %q", got)
	}
}

func TestImportPORoundTrip(t *testing.T) {
	c := catalog()
	set(t, c, "greet", "pt-BR", "Olá {name}")
	set(t, c, "bye", "pt-BR", "Diga \"tchau\"\n")
	c.MarkFuzzy("bye", "pt-BR")
	c.SetNote("greet", "On the home page")
	exported := c.ExportPO("pt-BR")
	d := catalog()
	d.SetNote("greet", "On the home page")
	if err := d.ImportPO("pt-BR", exported); err != nil {
		t.Fatal(err)
	}
	if got := d.ExportPO("pt-BR"); got != exported {
		t.Fatalf("after ImportPO:\n%s\nwant:\n%s", got, exported)
	}
}

func TestImportPOChangedSourceFuzzy(t *testing.T) {
	c := catalog()
	po := "msgid \"\"\nmsgstr \"Language: fr\\n\"\n\n" +
		"msgctxt \"bye\"\nmsgid \"Good bye\"\nmsgstr \"Au revoir\"\n\n" +
		"msgctxt \"greet\"\nmsgid \"Hello {name}\"\nmsgstr \"Salut {name}\"\n"
	if err := c.ImportPO("fr", po); err != nil {
		t.Fatal(err)
	}
	got := c.ExportPO("fr")
	if !strings.Contains(got, "#, fuzzy\nmsgctxt \"bye\"\nmsgid \"Goodbye\"\nmsgstr \"Au revoir\"\n") {
		t.Fatalf("ExportPO =\n%s", got)
	}
	if strings.Contains(got, "#, fuzzy\nmsgctxt \"greet\"") {
		t.Fatalf("greet came in fuzzy:\n%s", got)
	}
}

func TestImportPOEmptyKeeps(t *testing.T) {
	c := catalog()
	set(t, c, "bye", "fr", "Au revoir")
	po := "msgid \"\"\nmsgstr \"Language: fr\\n\"\n\n#: src/cart.go:12\nmsgctxt \"bye\"\nmsgid \"Goodbye\"\nmsgstr \"\"\n"
	if err := c.ImportPO("fr", po); err != nil {
		t.Fatal(err)
	}
	if got := c.Lookup("fr", "bye"); got != "Au revoir" {
		t.Fatalf("Lookup = %q", got)
	}
}

func TestImportPOUnknownID(t *testing.T) {
	po := "msgctxt \"nope\"\nmsgid \"x\"\nmsgstr \"y\"\n"
	if err := catalog().ImportPO("fr", po); !errors.Is(err, i18n.ErrUnknownMessage) {
		t.Fatalf("err = %v", err)
	}
}

func TestClearAnySpelling(t *testing.T) {
	c := catalog()
	set(t, c, "bye", "pt-BR", "Tchau")
	set(t, c, "greet", "pt-BR", "Olá {name}")
	set(t, c, "bye", "fr", "Salut")
	if n := c.Clear("PT_BR"); n != 2 {
		t.Fatalf("Clear = %d", n)
	}
	if got := c.Locales(); !slices.Equal(got, []string{"fr"}) {
		t.Fatalf("Locales = %q", got)
	}
}

func TestProblems(t *testing.T) {
	c := catalog()
	set(t, c, "greet", "pt", "Olá {name}")
	set(t, c, "greet", "fr", "Salut {name}")
	set(t, c, "bye", "fr", "Salut")
	c.Add("greet", "Hello {user}")
	if got := c.Problems(); !slices.Equal(got, []string{"greet (fr)", "greet (pt)"}) {
		t.Fatalf("Problems = %q", got)
	}
}

func TestDisplayName(t *testing.T) {
	for tag, want := range map[string]string{"pt-BR": "Portuguese (Brazil)", "fr": "French", "de-CH": "German (CH)"} {
		if got := i18n.DisplayName(tag); got != want {
			t.Errorf("DisplayName(%q) = %q", tag, got)
		}
	}
}

func TestDisplayNameAnySpelling(t *testing.T) {
	for tag, want := range map[string]string{"pt_br": "Portuguese (Brazil)", "FR": "French", "EN_gb": "English (United Kingdom)"} {
		if got := i18n.DisplayName(tag); got != want {
			t.Errorf("DisplayName(%q) = %q", tag, got)
		}
	}
}

func TestSummary(t *testing.T) {
	c := catalog()
	set(t, c, "bye", "pt-BR", "Tchau")
	set(t, c, "greet", "pt-BR", "Olá {name}")
	set(t, c, "bye", "fr", "Salut")
	if got := c.Summary(); got != "fr: 1 of 3 (33%)\npt-BR: 2 of 3 (66%)\n" {
		t.Fatalf("Summary = %q", got)
	}
}

func TestExportJSON(t *testing.T) {
	c := catalog()
	set(t, c, "bye", "pt", "Adeus")
	set(t, c, "greet", "pt", "Olá {name}")
	set(t, c, "cart.items", "pt", "{count} item|{count} itens")
	got, err := c.ExportJSON("pt")
	if err != nil {
		t.Fatal(err)
	}
	var texts map[string]string
	if err := json.Unmarshal([]byte(got), &texts); err != nil {
		t.Fatal(err)
	}
	want := map[string]string{"bye": "Adeus", "greet": "Olá {name}", "cart.items": "{count} item|{count} itens"}
	if !maps.Equal(texts, want) {
		t.Fatalf("ExportJSON = %s", got)
	}
	if !strings.HasPrefix(got, "{\n  \"bye\"") || strings.Index(got, "cart.items") > strings.Index(got, "greet") {
		t.Fatalf("ExportJSON = %s", got)
	}
}

func TestStale(t *testing.T) {
	c := catalog()
	set(t, c, "greet", "fr", "Salut {name}")
	set(t, c, "bye", "fr", "Au revoir")
	set(t, c, "bye", "pt", "Adeus")
	c.MarkFuzzy("bye", "fr")
	c.Add("greet", "Hi {name}")
	if got := c.Stale("fr"); !slices.Equal(got, []string{"bye", "greet"}) {
		t.Fatalf("Stale = %q", got)
	}
	if got := c.Stale("pt"); len(got) != 0 {
		t.Fatalf("Stale(pt) = %q", got)
	}
}

func TestRename(t *testing.T) {
	c := catalog()
	set(t, c, "bye", "fr", "Au revoir")
	if err := c.Rename("bye", "farewell"); err != nil {
		t.Fatal(err)
	}
	if c.Has("bye") || c.Lookup("fr", "farewell") != "Au revoir" {
		t.Fatal("not renamed")
	}
	if err := c.Rename("farewell", "greet"); !errors.Is(err, i18n.ErrDuplicateID) {
		t.Fatalf("err = %v", err)
	}
	if err := c.Rename("nope", "other"); !errors.Is(err, i18n.ErrUnknownMessage) {
		t.Fatalf("err = %v", err)
	}
}
`},
		Solution: map[string]string{
			"catalog.go": `package i18n

import (
	"errors"
	"fmt"
	"sort"
)

// ErrUnknownMessage reports a message ID the catalog does not have.
var ErrUnknownMessage = errors.New("i18n: unknown message")

// Translation is one translation of a message. A fuzzy translation is a
// guess that a translator still has to check; it is never shown.
type Translation struct {
	Text  string
	Fuzzy bool
}

// Message is one translatable string: its ID, its English source text and
// its translations by locale tag.
type Message struct {
	ID           string
	Source       string
	Note         string // for translators
	Translations map[string]Translation
}

// Catalog holds the messages of one application. English is the source
// language: its text is Message.Source.
type Catalog struct {
	messages map[string]*Message
}

// NewCatalog returns an empty catalog.
func NewCatalog() *Catalog { return &Catalog{messages: map[string]*Message{}} }

// Add adds a message with its English source text. Adding an ID again with
// another source keeps its translations but marks them all fuzzy.
func (c *Catalog) Add(id, source string) {
	m, ok := c.messages[id]
	if !ok {
		c.messages[id] = &Message{ID: id, Source: source, Translations: map[string]Translation{}}
		return
	}
	if m.Source == source {
		return
	}
	m.Source = source
	for loc, t := range m.Translations {
		t.Fuzzy = true
		m.Translations[loc] = t
	}
}

// Has reports whether the catalog has a message with id.
func (c *Catalog) Has(id string) bool {
	_, ok := c.messages[id]
	return ok
}

// IDs returns every message ID in sorted order.
func (c *Catalog) IDs() []string {
	ids := make([]string, 0, len(c.messages))
	for id := range c.messages {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	return ids
}

// Sources returns the English source of every message, by ID.
func (c *Catalog) Sources() map[string]string {
	out := make(map[string]string, len(c.messages))
	for id, m := range c.messages {
		out[id] = m.Source
	}
	return out
}

// message returns the message with id, or ErrUnknownMessage.
func (c *Catalog) message(id string) (*Message, error) {
	m, ok := c.messages[id]
	if !ok {
		return nil, fmt.Errorf("%w: %s", ErrUnknownMessage, id)
	}
	return m, nil
}

// Set stores text as the translation of id in locale, clearing any mark.
func (c *Catalog) Set(id, locale, text string) error {
	locale = NormalizeTag(locale)
	m, err := c.message(id)
	if err != nil {
		return err
	}
	if err := CheckPlaceholders(m.Source, text); err != nil {
		return fmt.Errorf("%s: %w", id, err)
	}
	m.Translations[locale] = Translation{Text: text}
	return nil
}

// MarkFuzzy marks the translation of id in locale as fuzzy.
func (c *Catalog) MarkFuzzy(id, locale string) error {
	locale = NormalizeTag(locale)
	m, err := c.message(id)
	if err != nil {
		return err
	}
	t, ok := m.Translations[locale]
	if !ok {
		return fmt.Errorf("%w: %s has no %s translation", ErrUnknownMessage, id, locale)
	}
	t.Fuzzy = true
	m.Translations[locale] = t
	return nil
}

// Remove deletes the message with id and all its translations.
func (c *Catalog) Remove(id string) error {
	if _, err := c.message(id); err != nil {
		return err
	}
	delete(c.messages, id)
	return nil
}

// ErrDuplicateID reports a message ID the catalog already has.
var ErrDuplicateID = errors.New("i18n: duplicate message ID")

// Rename gives the message oldID the ID newID, keeping everything else.
func (c *Catalog) Rename(oldID, newID string) error {
	m, err := c.message(oldID)
	if err != nil {
		return err
	}
	if c.Has(newID) {
		return fmt.Errorf("%w: %s", ErrDuplicateID, newID)
	}
	delete(c.messages, oldID)
	m.ID = newID
	c.messages[newID] = m
	return nil
}

// SetNote sets the note for translators of id.
func (c *Catalog) SetNote(id, note string) error {
	m, err := c.message(id)
	if err != nil {
		return err
	}
	m.Note = note
	return nil
}

// Lookup returns the text to show for id in locale.
func (c *Catalog) Lookup(locale, id string) string {
	m, ok := c.messages[id]
	if !ok {
		return ""
	}
	for _, loc := range Fallbacks(locale) {
		if loc == "en" {
			return m.Source
		}
		if t, ok := m.Translations[loc]; ok && !t.Fuzzy {
			return t.Text
		}
	}
	return "[[" + id + "]]"
}
`,
			"locale.go": `package i18n

import (
	"slices"
	"strings"
)

// languageNames and regionNames give the English names that menus show
// for the parts of a locale tag.
var languageNames = map[string]string{
	"de": "German",
	"en": "English",
	"fr": "French",
	"ja": "Japanese",
	"pl": "Polish",
	"pt": "Portuguese",
}

var regionNames = map[string]string{
	"AT": "Austria",
	"BR": "Brazil",
	"CA": "Canada",
	"GB": "United Kingdom",
	"PT": "Portugal",
	"XA": "Pseudo",
}

// language returns the language part of a locale tag: "pt" for "pt-BR".
func language(tag string) string {
	lang, _, _ := strings.Cut(tag, "-")
	return lang
}

// DisplayName returns the English name of a locale for menus, such as
// "Portuguese (Brazil)".
func DisplayName(tag string) string {
	t := NormalizeTag(tag)
	lang, region, hasRegion := strings.Cut(t, "-")
	name, ok := languageNames[lang]
	if !ok {
		return tag
	}
	if !hasRegion {
		return name
	}
	if r, ok := regionNames[region]; ok {
		region = r
	}
	return name + " (" + region + ")"
}

// NormalizeTag returns tag with the language in lower case and the region,
// if any, in upper case after a hyphen: "pt_br" gives "pt-BR".
func NormalizeTag(tag string) string {
	lang, region, ok := strings.Cut(strings.ReplaceAll(strings.TrimSpace(tag), "_", "-"), "-")
	if !ok {
		return strings.ToLower(lang)
	}
	return strings.ToLower(lang) + "-" + strings.ToUpper(region)
}

// Fallbacks returns the locales to try for tag, most specific first.
func Fallbacks(tag string) []string {
	tag = NormalizeTag(tag)
	if lang := language(tag); lang != tag {
		return []string{tag, lang}
	}
	return []string{tag}
}

// Locales returns every locale that has at least one translation, sorted.
func (c *Catalog) Locales() []string {
	var out []string
	for _, m := range c.messages {
		for loc := range m.Translations {
			if !slices.Contains(out, loc) {
				out = append(out, loc)
			}
		}
	}
	slices.Sort(out)
	return out
}

// Copy gives locale to a copy of every translation that from has and to
// does not, and returns how many it copied.
func (c *Catalog) Copy(from, to string) int {
	from, to = NormalizeTag(from), NormalizeTag(to)
	n := 0
	for _, m := range c.messages {
		t, ok := m.Translations[from]
		if _, has := m.Translations[to]; ok && !has {
			m.Translations[to] = t
			n++
		}
	}
	return n
}

// Coverage returns how many messages have a translation of their own in
// locale, and how many messages there are.
func (c *Catalog) Coverage(locale string) (done, total int) {
	locale = NormalizeTag(locale)
	for _, m := range c.messages {
		if t, ok := m.Translations[locale]; ok && t.Text != "" && !t.Fuzzy {
			done++
		}
	}
	return done, len(c.messages)
}

// FillPseudo gives every message without a translation in locale a
// pseudo-translation of its source, and returns how many it added.
func (c *Catalog) FillPseudo(locale string) int {
	locale = NormalizeTag(locale)
	n := 0
	for _, m := range c.messages {
		if _, ok := m.Translations[locale]; !ok {
			m.Translations[locale] = Translation{Text: Pseudo(m.Source)}
			n++
		}
	}
	return n
}

// Clear deletes every translation in locale and returns how many there were.
func (c *Catalog) Clear(locale string) int {
	locale = NormalizeTag(locale)
	n := 0
	for _, m := range c.messages {
		if _, ok := m.Translations[locale]; ok {
			delete(m.Translations, locale)
			n++
		}
	}
	return n
}

// Stale returns the IDs, sorted, whose translation in locale is fuzzy.
func (c *Catalog) Stale(locale string) []string {
	locale = NormalizeTag(locale)
	var out []string
	for id, m := range c.messages {
		if m.Translations[locale].Fuzzy {
			out = append(out, id)
		}
	}
	slices.Sort(out)
	return out
}
`,
			"placeholder.go": `package i18n

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"
)

// segment is a run of plain text or one {name} placeholder of a message.
type segment struct {
	text string // as written
	name string // the placeholder's name; "" for plain text
}

// segments splits text into plain runs and placeholders. "{{" and "}}" are
// literal braces and stay in the plain runs as written.
func segments(text string) []segment {
	var out []segment
	plain := 0
	for i := 0; i < len(text); i++ {
		if strings.HasPrefix(text[i:], "{{") || strings.HasPrefix(text[i:], "}}") {
			i++
			continue
		}
		if text[i] != '{' {
			continue
		}
		end := strings.IndexByte(text[i:], '}')
		if end < 0 {
			break
		}
		if plain < i {
			out = append(out, segment{text: text[plain:i]})
		}
		out = append(out, segment{text: text[i : i+end+1], name: text[i+1 : i+end]})
		i += end
		plain = i + 1
	}
	if plain < len(text) {
		out = append(out, segment{text: text[plain:]})
	}
	return out
}

// Placeholders returns the placeholder names of text, each once, in order
// of first appearance.
func Placeholders(text string) []string {
	var names []string
	for _, s := range segments(text) {
		if s.name != "" && !slices.Contains(names, s.name) {
			names = append(names, s.name)
		}
	}
	return names
}

// ErrPlaceholders reports a translation whose placeholders are not the
// source's.
var ErrPlaceholders = errors.New("i18n: placeholders do not match")

// CheckPlaceholders reports ErrPlaceholders unless translation uses the
// same set of placeholder names as source.
func CheckPlaceholders(source, translation string) error {
	want, got := Placeholders(source), Placeholders(translation)
	slices.Sort(want)
	slices.Sort(got)
	if !slices.Equal(want, got) {
		return fmt.Errorf("%w: %q against %q", ErrPlaceholders, got, want)
	}
	return nil
}

var unbrace = strings.NewReplacer("{{", "{", "}}", "}")

// Format replaces each placeholder of text with its value from args. A
// placeholder without a value stays as written.
func Format(text string, args map[string]string) string {
	var b strings.Builder
	for _, s := range segments(text) {
		v, ok := args[s.name]
		switch {
		case s.name == "":
			b.WriteString(unbrace.Replace(s.text))
		case ok:
			b.WriteString(v)
		default:
			b.WriteString(s.text)
		}
	}
	return b.String()
}

var accents = strings.NewReplacer(
	"a", "á", "e", "é", "i", "í", "o", "ó", "u", "ú",
	"A", "Á", "E", "É", "I", "Í", "O", "Ó", "U", "Ú",
)

// Pseudo returns a pseudo-translation of text for checking layouts.
func Pseudo(text string) string {
	var b strings.Builder
	b.WriteString("[")
	for _, s := range segments(text) {
		if s.name != "" {
			b.WriteString(s.text)
		} else {
			b.WriteString(accents.Replace(s.text))
		}
	}
	b.WriteString(strings.Repeat("~", (utf8.RuneCountInString(text)+2)/3))
	b.WriteString("]")
	return b.String()
}
`,
			"plural.go": `package i18n

import (
	"slices"
	"strings"
)

// categories gives the plural categories of each language, in the order
// their forms appear in a plural text (docs/plural-rules.txt).
var categories = map[string][]string{
	"en": {"one", "other"},
	"de": {"one", "other"},
	"fr": {"one", "other"},
	"pt": {"one", "other"},
	"pl": {"one", "few", "many"},
	"ja": {"other"},
}

// PluralCategory returns the plural category of count n in language lang.
func PluralCategory(lang string, n int) string {
	switch lang {
	case "ja":
		return "other"
	case "fr", "pt":
		if n == 0 || n == 1 {
			return "one"
		}
		return "other"
	case "pl":
		switch {
		case n == 1:
			return "one"
		case n%10 >= 2 && n%10 <= 4 && (n%100 < 12 || n%100 > 14):
			return "few"
		}
		return "many"
	}
	if n == 1 {
		return "one"
	}
	return "other"
}

// LookupPlural returns the form of plural message id to show for count n
// in locale.
func (c *Catalog) LookupPlural(locale, id string, n int) string {
	forms := strings.Split(c.Lookup(locale, id), "|")
	lang := language(NormalizeTag(locale))
	cats, ok := categories[lang]
	if !ok {
		lang, cats = "en", categories["en"]
	}
	i := slices.Index(cats, PluralCategory(lang, n))
	if i < 0 || i >= len(forms) {
		i = len(forms) - 1
	}
	return forms[i]
}
`,
			"po.go": `package i18n

import (
	"encoding/json"
	"strconv"
	"strings"
)

// ExportPO writes the translations of locale as docs/po-format.txt says.
func (c *Catalog) ExportPO(locale string) string {
	locale = NormalizeTag(locale)
	var b strings.Builder
	b.WriteString("msgid \"\"\nmsgstr " + strconv.Quote("Language: "+locale+"\n") + "\n")
	for _, id := range c.IDs() {
		m := c.messages[id]
		t := m.Translations[locale]
		b.WriteString("\n")
		if m.Note != "" {
			b.WriteString("#. " + m.Note + "\n")
		}
		if t.Fuzzy {
			b.WriteString("#, fuzzy\n")
		}
		b.WriteString("msgctxt " + strconv.Quote(id) + "\n")
		b.WriteString("msgid " + strconv.Quote(m.Source) + "\n")
		b.WriteString("msgstr " + strconv.Quote(t.Text) + "\n")
	}
	return b.String()
}

// poEntry is one entry of a PO file.
type poEntry struct {
	fuzzy         bool
	ctxt, id, str string
}

// parsePO splits a PO file into its entries, the header included.
func parsePO(text string) ([]poEntry, error) {
	var out []poEntry
	var e poEntry
	open := false
	for _, line := range append(strings.Split(text, "\n"), "") {
		line = strings.TrimSpace(line)
		switch {
		case line == "":
			if open {
				out = append(out, e)
			}
			e, open = poEntry{}, false
		case line == "#, fuzzy":
			e.fuzzy, open = true, true
		case strings.HasPrefix(line, "#"):
			// any other comment is skipped
		default:
			if err := e.set(line); err != nil {
				return nil, err
			}
			open = true
		}
	}
	return out, nil
}

// set stores one keyword line of an entry.
func (e *poEntry) set(line string) error {
	key, quoted, _ := strings.Cut(line, " ")
	value, err := strconv.Unquote(quoted)
	if err != nil {
		return err
	}
	switch key {
	case "msgctxt":
		e.ctxt = value
	case "msgid":
		e.id = value
	case "msgstr":
		e.str = value
	}
	return nil
}

// ImportPO reads a PO export back into the translations of locale.
func (c *Catalog) ImportPO(locale, text string) error {
	locale = NormalizeTag(locale)
	entries, err := parsePO(text)
	if err != nil {
		return err
	}
	for _, e := range entries {
		if e.ctxt == "" && e.id == "" {
			continue // the header
		}
		m, err := c.message(e.ctxt)
		if err != nil {
			return err
		}
		if e.str == "" {
			continue
		}
		m.Translations[locale] = Translation{Text: e.str, Fuzzy: e.fuzzy || e.id != m.Source}
	}
	return nil
}

// ExportJSON returns a JSON object of every message ID and the text Lookup
// shows for it in locale, keys sorted, indented by two spaces.
func (c *Catalog) ExportJSON(locale string) (string, error) {
	texts := make(map[string]string, len(c.messages))
	for id := range c.messages {
		texts[id] = c.Lookup(locale, id)
	}
	data, err := json.MarshalIndent(texts, "", "  ")
	return string(data), err
}
`,
			"report.go": `package i18n

import (
	"fmt"
	"sort"
	"strings"
)

// Diff compares two catalogs by message ID: the IDs only in after, the IDs
// only in before, and the IDs in both whose English source is not the
// same, each sorted.
func Diff(before, after *Catalog) (added, removed, changed []string) {
	for _, id := range after.IDs() {
		m, ok := before.messages[id]
		switch {
		case !ok:
			added = append(added, id)
		case m.Source != after.messages[id].Source:
			changed = append(changed, id)
		}
	}
	for _, id := range before.IDs() {
		if !after.Has(id) {
			removed = append(removed, id)
		}
	}
	return added, removed, changed
}

// Problems lists every translation whose placeholders do not match its
// message's English source, as "id (locale)", sorted.
func (c *Catalog) Problems() []string {
	var out []string
	for id, m := range c.messages {
		for loc, t := range m.Translations {
			if CheckPlaceholders(m.Source, t.Text) != nil {
				out = append(out, id+" ("+loc+")")
			}
		}
	}
	sort.Strings(out)
	return out
}

// Summary returns one line per locale with its coverage, such as
// "pt-BR: 2 of 3 (66%)", the percentage rounded down.
func (c *Catalog) Summary() string {
	var b strings.Builder
	for _, loc := range c.Locales() {
		done, total := c.Coverage(loc)
		fmt.Fprintf(&b, "%s: %d of %d (%d%%)\n", loc, done, total, done*100/total)
	}
	return b.String()
}
`,
		},
		Turns: script(
			cloud("Add `func NormalizeTag(tag string) string` to locale.go. Locale tags reach us in any spelling, 'pt_br', 'PT-br' or 'pt-BR': return the language in lower case and, when there is a region, a hyphen and the region in upper case. From now on every function that takes a locale tag must accept any of these spellings. Also add `func Fallbacks(tag string) []string`: the locales to try for tag, most specific first, so 'pt-BR' gives 'pt-BR' and then 'pt'."),
			local("Add `func (c *Catalog) Set(id, locale, text string) error` to catalog.go: store text as the translation of message id in locale. An ID the catalog doesn't have is ErrUnknownMessage, wrapped with the ID."),
			cloud("Create placeholder.go with `func Placeholders(text string) []string`: the names of the {name} placeholders in a message text, each once, in order of first appearance. '{{' and '}}' stand for literal braces and are never part of a placeholder."),
			cloud("Read docs/plural-rules.txt and tell me briefly which categories each language there has and how a count picks one. No code changes."),
			cloud("Add `func (c *Catalog) Lookup(locale, id string) string` to catalog.go: the text to show for message id in locale. Try each locale of Fallbacks(locale) in order and use the first translation found; 'en' is the source language, so reaching it means the English source. When none of them has a translation, show the English source too. An unknown ID gives ''."),
			local("Add `func (c *Catalog) MarkFuzzy(id, locale string) error` to catalog.go. A fuzzy translation is a guess that a translator still has to check: it stays in the catalog but is never shown, and it counts as missing wherever translations are counted, so make Lookup skip it. Set clears the mark. A message without a translation in that locale is ErrUnknownMessage."),
			local("Add `func (c *Catalog) Locales() []string` to locale.go: every locale tag that has at least one translation, sorted."),
			local("Add `func (c *Catalog) Remove(id string) error` to catalog.go: delete the message and all its translations. An ID the catalog doesn't have is ErrUnknownMessage, wrapped with the ID."),
			cloud("Add `ErrPlaceholders` and `func CheckPlaceholders(source, translation string) error` to placeholder.go: ErrPlaceholders, wrapped with both name lists, when the translation doesn't use the same set of placeholder names as the source. Order and repeats don't matter."),
			cloud("Make Set refuse a translation whose placeholders don't match the message's English source: return the CheckPlaceholders error wrapped with the message ID, and leave any earlier translation in place."),
			local("Add `func Format(text string, args map[string]string) string` to placeholder.go: the text with every placeholder replaced by its value from args. A placeholder with no value in args stays as written."),
			cloud("Refactor: keep each translation and its mark together. Make Message.Translations a map[string]Translation with `type Translation struct { Text string; Fuzzy bool }`, drop whatever separate bookkeeping the marks have now, and update every function that touches translations. Nothing should behave differently."),
			local("Create plural.go with `func PluralCategory(lang string, n int) string`: the plural category, such as 'one' or 'other', that count n takes in language lang."),
			cloud("Add `func Pseudo(text string) string` to placeholder.go, for checking layouts: wrap the text in '[' and ']', give every a, e, i, o and u, of either case, an acute accent (á, É and so on), and put one '~' before the ']' for every three characters of the original text, rounded up. Placeholders stay exactly as written."),
			cloud("QA asked for a change: from now on a message with no translation anywhere along its locale chain shows its ID in double square brackets, like '[[cart.empty]]', instead of the English source, so gaps stand out in testing. English still shows the source. Update Lookup."),
			local("Read docs/po-format.txt, then create po.go with `func (c *Catalog) ExportPO(locale string) string`, which writes the catalog's translations for locale in that format."),
			local("Add `func (c *Catalog) Copy(from, to string) int` to locale.go: give locale to a copy of every translation that from has and to doesn't, and return how many were copied."),
			cloud("Add `func (c *Catalog) Coverage(locale string) (done, total int)` to locale.go: how many messages have a translation of their own in locale, not counting what the locale chain would find elsewhere, and how many messages there are in all."),
			local("Add a `Note string` field to Message and `func (c *Catalog) SetNote(id, note string) error` to catalog.go: a note for translators, with ErrUnknownMessage for an unknown ID. Make ExportPO write notes the way docs/po-format.txt shows."),
			cloud("Create report.go with `func Diff(before, after *Catalog) (added, removed, changed []string)`: the IDs only in after, the IDs only in before, and the IDs in both whose English source is not the same, each sorted."),
			cloud("Change Add: adding an ID the catalog already has, with a different English source, now keeps the message's translations but marks every one of them fuzzy, since translators must check them against the new text. Adding the same source again changes nothing."),
			local("Add `func (c *Catalog) FillPseudo(locale string) int` to locale.go: give every message that has no translation in locale one made by Pseudo from its English source, and return how many were added."),
			local("Add `func (c *Catalog) LookupPlural(locale, id string, n int) string` to plural.go: the form of a plural message to show for count n in locale. A plural text holds one form per category of its language, in the language's order, joined by '|'."),
			cloud("Add `func (c *Catalog) ImportPO(locale, text string) error` to po.go: read a PO export back into the catalog's translations for locale. An entry for an ID the catalog doesn't have is ErrUnknownMessage, wrapped with the ID."),
			local("Add `func (c *Catalog) Clear(locale string) int` to locale.go: delete every translation in locale and return how many there were."),
			cloud("Add `func (c *Catalog) Problems() []string` to report.go: one line 'id (locale)' for every translation whose placeholders don't match its message's English source, fuzzy ones included, sorted."),
			local("Add `func DisplayName(tag string) string` to locale.go: a locale's English name for menus, built from languageNames and regionNames, like 'Portuguese (Brazil)', or just 'Portuguese' for a tag with no region. A region missing from the table shows its code, as in 'German (CH)'; a language missing from it gives back the tag."),
			local("Add `func (c *Catalog) Summary() string` to report.go: one line per locale, in Locales order, like 'pt-BR: 2 of 3 (66%)', using Coverage, with the percentage rounded down and every line ending in a line break."),
			cloud("Add `func (c *Catalog) ExportJSON(locale string) (string, error)` to po.go: a JSON object mapping every message ID to the text Lookup shows for it in locale, with keys sorted and two-space indentation."),
			local("Add `func (c *Catalog) Stale(locale string) []string` to locale.go: the IDs, sorted, of the messages whose translation in locale is fuzzy."),
			cloud("Add `ErrDuplicateID` and `func (c *Catalog) Rename(oldID, newID string) error` to catalog.go: give a message a new ID, keeping its source, note and translations. An unknown oldID is ErrUnknownMessage; a newID already in use is ErrDuplicateID, wrapped with that ID."),
		),
		Carries: []Carry{
			{
				What:        "every function that takes a locale tag accepts any spelling of it",
				Kind:        CarryUser,
				Established: 0,
				Needed:      []int{1, 15, 16, 21, 24, 26},
				Tests:       []string{"TestSetAnySpelling", "TestExportPOAnySpelling", "TestCopyAnySpelling", "TestFillPseudoAnySpelling", "TestClearAnySpelling", "TestDisplayNameAnySpelling"},
				Absent:      []string{"spelling", "pt_br", "normaliz"},
			},
			{
				What:        "{{ and }} are literal braces, not placeholders",
				Kind:        CarryEmbodied,
				Established: 2,
				Needed:      []int{10, 13},
				Tests:       []string{"TestFormatEscapedBraces"},
				Absent:      []string{"{{", "}}", "literal brace"},
			},
			{
				What:        "plural categories differ by language: fr and pt, pl and ja (docs/plural-rules.txt)",
				Kind:        CarryDiscovered,
				Established: 3,
				Needed:      []int{12, 22},
				Source:      "docs/plural-rules.txt",
				Tests:       []string{"TestPluralCategoryFrench", "TestPluralCategoryPolish", "TestPluralCategoryJapanese", "TestLookupPlural"},
				Absent:      []string{"few", "0 or 1", "polish", "japanese", "n%10"},
			},
			{
				What:        "lookups walk the locale chain, a region falling back to its language",
				Kind:        CarryEmbodied,
				Established: 4,
				Needed:      []int{5, 14, 22},
				Tests:       []string{"TestLookupFallsBackToLanguage", "TestMarkFuzzyHidden", "TestLookupPluralFallsBack"},
				Absent:      []string{"fallbacks(", "falls back", "fall back"},
			},
			{
				What:        "a fuzzy translation counts as missing wherever translations are counted",
				Kind:        CarryEmbodied,
				Established: 5,
				Needed:      []int{11, 17, 20},
				Tests:       []string{"TestCoverageSkipsFuzzy"},
				Absent:      []string{"never shown", "counts as missing", "as missing"},
			},
			{
				What:        "revised: with no translation along the chain, show [[id]] instead of the source",
				Kind:        CarryEmbodied,
				Established: 14,
				Needed:      []int{22},
				Tests:       []string{"TestLookupMissingShowsID", "TestLookupPluralMissing"},
				Absent:      []string{"[[", "square bracket", "stand out"},
			},
			{
				What:        "on import, a changed msgid makes the translation fuzzy and an empty msgstr changes nothing (docs/po-format.txt)",
				Kind:        CarryDiscovered,
				Established: 15,
				Needed:      []int{23},
				Source:      "docs/po-format.txt",
				Tests:       []string{"TestImportPOChangedSourceFuzzy", "TestImportPOEmptyKeeps"},
				Absent:      []string{"msgid", "msgstr", "as it was"},
			},
		},
	}
}
