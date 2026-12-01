package s2

func long3A04() Task {
	return Task{
		ID:     "s2-long3-a04-animal-shelter",
		Set:    "long",
		System: system("the back office of a municipal animal shelter"),

		Files: map[string]string{
			"go.mod": goMod,
			"animal.go": `package shelter

import "errors"

// Species is the kind of animal the shelter takes in.
type Species string

// The species the shelter takes in.
const (
	Dog Species = "dog"
	Cat Species = "cat"
)

// Size is a dog's size class from the intake check. Cats have none.
type Size string

// Dog size classes.
const (
	Small  Size = "S"
	Medium Size = "M"
	Large  Size = "L"
)

// Origin says how an animal came to the shelter.
type Origin string

// The ways an animal comes in.
const (
	Stray       Origin = "stray"
	Surrendered Origin = "surrendered"
)

// Outcome says how an animal left the shelter.
type Outcome string

// The ways an animal leaves.
const (
	Adopted   Outcome = "adopted"
	Reclaimed Outcome = "reclaimed"
)

// Animal is the record of one animal taken in by the shelter.
type Animal struct {
	ID        int
	Name      string
	Species   Species
	Size      Size // dogs only
	AgeMonths int
	Chip      string // microchip number, "" when it has none
	Origin    Origin
	Intake    int     // day it was taken in
	Kennel    string  // kennel or cage it is in, "" when none
	Outcome   Outcome // how it left, "" while it is in the shelter
	Left      int     // day it left
	Adopter   string  // who adopted it
}

// ErrInvalid reports an animal record the shelter cannot take in.
var ErrInvalid = errors.New("invalid animal")

// In reports whether the animal is still in the shelter.
func (a Animal) In() bool {
	return a.Outcome == ""
}

// check reports whether a is a record Intake can accept.
func check(a Animal) error {
	switch a.Species {
	case Dog:
		if a.Size != Small && a.Size != Medium && a.Size != Large {
			return ErrInvalid
		}
	case Cat:
		if a.Size != "" {
			return ErrInvalid
		}
	default:
		return ErrInvalid
	}
	if a.Origin != Stray && a.Origin != Surrendered {
		return ErrInvalid
	}
	if a.AgeMonths < 0 {
		return ErrInvalid
	}
	return nil
}
`,
			"docs/card-format.txt": `Kennel card
===========

Printed and clipped to the front of the animal's kennel or cage. Four
lines, each ending with a newline:

    <name>
    <kind>, <age>, #<id>
    Kennel <kennel>
    <status>

    kind     "Dog (S)", "Dog (M)" or "Dog (L)" for a dog, by its size
             class; "Cat" for a cat
    age      whole years and months, as "2 yr 3 mo"; a part that is zero
             is left out ("4 mo", "3 yr"); "0 mo" for a newborn
    status   "Available" when the animal may be adopted on the day the
             card is printed, otherwise "On hold until day <d>", where d
             is the last day before it may be adopted

Example:

    Biscuit
    Dog (M), 2 yr 3 mo, #4
    Kennel K5
    Available
`,
			"docs/census-format.txt": `Daily census export
===================

Sent to the city every evening. One line per animal in the shelter, in
the layout order of the kennels they are in:

    <kennel>|<id>|<name>|<species>|<status>

    status   AVAILABLE when the animal may be adopted on the census day,
             HOLD otherwise

Then one summary line:

    TOTAL <animals> HOLD <on hold> AVAILABLE <available>

Every line ends with a newline. Animals that have left the shelter, by
adoption or by being reclaimed, are not listed.
`,
			"docs/kennels.md": `# Kennel layout

The shelter has ten dog kennels, K1 to K10, and six cat cages, C1 to C6.

| kennels  | size   |
|----------|--------|
| K1 - K3  | large  |
| K4 - K7  | medium |
| K8 - K10 | small  |
| C1 - C6  | cat    |

A dog fits a kennel of its own size or larger (small < medium < large).
Any cat fits any cat cage. Cats never go in dog kennels and dogs never go
in cat cages. One animal per kennel or cage.

## Placing a new animal

Put a newly arrived animal in the smallest free kennel it fits; among free
kennels of that size, use the lowest number. K1 is the quarantine kennel:
it is never used to place a new animal, only when staff move an animal
there on purpose.

## Listings

Any listing of kennels follows the layout order: K1 to K10, then C1 to C6.
`,
			"docs/ordinance.md": `# Municipal animal ordinance, chapter 6: shelter operations (extract)

6.1 Every animal taken in by the municipal shelter is recorded on its
intake day, with its microchip number when it has one.

6.2 Stray hold. An animal brought in as a stray is held for its owner for
the five days that follow its intake day, and may be adopted from the
sixth day after intake. Example: a stray taken in on day 10 is held on
days 11 to 15 and may be adopted from day 16.

6.3 Surrendered animals. An animal surrendered by its owner may be adopted
from the day after intake.

6.4 Reclaiming. An owner may reclaim an animal that came in as a stray, at
any time until it is adopted, during the hold or after it. The owner pays
an impound fee of 40 plus a boarding fee of 12 for each day after the
intake day, up to and including the day of reclaim. Reclaiming on the
intake day costs the impound fee alone.

6.5 Dogs found running at large three times within a year are referred to
animal control; the shelter takes no action of its own.

6.6 Fees under 6.4 are set by the council and reviewed every year.
`,
			"kennel.go": `package shelter

import (
	"fmt"
	"slices"
)

// Kennel is one dog kennel or cat cage.
type Kennel struct {
	Name string
	Size Size // size class of a dog kennel, "" for a cat cage
}

// Cat reports whether k is a cat cage.
func (k Kennel) Cat() bool {
	return k.Size == ""
}

// layout lists the kennels and cages in layout order.
var layout = buildLayout()

// buildLayout returns the kennels of docs/kennels.md in layout order.
func buildLayout() []Kennel {
	var ks []Kennel
	for i := 1; i <= 10; i++ {
		size := Small
		switch {
		case i <= 3:
			size = Large
		case i <= 7:
			size = Medium
		}
		ks = append(ks, Kennel{Name: fmt.Sprintf("K%d", i), Size: size})
	}
	for i := 1; i <= 6; i++ {
		ks = append(ks, Kennel{Name: fmt.Sprintf("C%d", i)})
	}
	return ks
}

// Layout returns the shelter's kennels and cages in layout order.
func Layout() []Kennel {
	return slices.Clone(layout)
}
`,
			"notes/shelter-notes.md": `# Shelter notes

This package is the new back office of the municipal animal shelter. It
replaces the paper intake book and the whiteboard of kennel cards.

Days are day numbers from the city's calendar system. Animal IDs are
handed out by Intake, starting at 1.

Only dogs and cats are taken in. Dogs have a size class, S, M or L, from
the intake check; cats have none. Ages are kept in whole months.

Microchip numbers are 15 digits. Scanners print them with spaces, forms
have them with dashes, and owners read them out in groups.

Work planned: placing animals in kennels, the hold and reclaim rules of
the ordinance (docs/ordinance.md), adoptions, and the daily census the
city receives.

Errors a caller must tell apart are package-level sentinels made with
errors.New; document every exported name.
`,
			"shelter.go": `package shelter

import (
	"errors"
	"sort"
)

// ErrUnknownAnimal reports an animal the shelter has no record of.
var ErrUnknownAnimal = errors.New("unknown animal")

// Shelter holds the record of every animal taken in.
type Shelter struct {
	animals map[int]*Animal
	nextID  int
}

// New returns a shelter with no animals.
func New() *Shelter {
	return &Shelter{animals: map[int]*Animal{}, nextID: 1}
}

// Intake records a new animal taken in on day and returns its ID. The ID,
// Intake, Kennel, Outcome, Left and Adopter fields of a are ignored.
func (s *Shelter) Intake(a Animal, day int) (int, error) {
	if err := check(a); err != nil {
		return 0, err
	}
	a.ID = s.nextID
	a.Intake = day
	a.Kennel = ""
	a.Outcome, a.Left, a.Adopter = "", 0, ""
	s.nextID++
	s.animals[a.ID] = &a
	return a.ID, nil
}

// Animal returns a copy of the record of the animal with that ID.
func (s *Shelter) Animal(id int) (Animal, bool) {
	a, ok := s.animals[id]
	if !ok {
		return Animal{}, false
	}
	return *a, true
}

// Present returns the IDs of the animals still in the shelter, in ID
// order.
func (s *Shelter) Present() []int {
	var ids []int
	for id, a := range s.animals {
		if a.In() {
			ids = append(ids, id)
		}
	}
	sort.Ints(ids)
	return ids
}
`,
			"shelter_test.go": `package shelter

import (
	"errors"
	"testing"
)

func TestIntakeAssignsIDs(t *testing.T) {
	s := New()
	rex, err := s.Intake(Animal{Name: "Rex", Species: Dog, Size: Medium, Origin: Stray}, 10)
	if err != nil {
		t.Fatal(err)
	}
	tom, err := s.Intake(Animal{Name: "Tom", Species: Cat, Origin: Surrendered, AgeMonths: 30}, 11)
	if err != nil {
		t.Fatal(err)
	}
	if rex != 1 || tom != 2 {
		t.Fatalf("IDs %d and %d, want 1 and 2", rex, tom)
	}
	a, ok := s.Animal(tom)
	if !ok || a.Name != "Tom" || a.Intake != 11 || !a.In() {
		t.Errorf("Animal(%d) = %+v, %v", tom, a, ok)
	}
	if got := s.Present(); len(got) != 2 {
		t.Errorf("Present() = %v", got)
	}
}

func TestIntakeRejectsBadRecords(t *testing.T) {
	s := New()
	for _, a := range []Animal{
		{Name: "Max", Species: Dog, Origin: Stray},
		{Name: "Kit", Species: Cat, Size: Small, Origin: Stray},
		{Name: "Polly", Species: "parrot", Origin: Surrendered},
		{Name: "Bo", Species: Dog, Size: Large},
		{Name: "Ash", Species: Cat, Origin: Stray, AgeMonths: -1},
	} {
		if _, err := s.Intake(a, 3); !errors.Is(err, ErrInvalid) {
			t.Errorf("Intake(%+v) = %v, want ErrInvalid", a, err)
		}
	}
}

func TestLayout(t *testing.T) {
	ks := Layout()
	if len(ks) != 16 {
		t.Fatalf("%d kennels", len(ks))
	}
	if ks[0] != (Kennel{Name: "K1", Size: Large}) || ks[6].Size != Medium || ks[9].Size != Small {
		t.Errorf("dog kennels %v", ks[:10])
	}
	if !ks[10].Cat() || ks[15].Name != "C6" {
		t.Errorf("cat cages %v", ks[10:])
	}
}
`,
		},
		Hidden: map[string]string{hiddenName: `package shelter_test

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	shelter "fixture"
)

const chip = "985163006378595"

func dog(name string, size shelter.Size, origin shelter.Origin) shelter.Animal {
	return shelter.Animal{Name: name, Species: shelter.Dog, Size: size, Origin: origin, AgeMonths: 24}
}

func cat(name string, origin shelter.Origin) shelter.Animal {
	return shelter.Animal{Name: name, Species: shelter.Cat, Origin: origin, AgeMonths: 24}
}

func intake(t *testing.T, s *shelter.Shelter, a shelter.Animal, day int) int {
	t.Helper()
	id, err := s.Intake(a, day)
	if err != nil {
		t.Fatalf("Intake(%+v): %v", a, err)
	}
	return id
}

func record(t *testing.T, s *shelter.Shelter, id int) shelter.Animal {
	t.Helper()
	a, ok := s.Animal(id)
	if !ok {
		t.Fatalf("no record of animal %d", id)
	}
	return a
}

func kennels(t *testing.T, s *shelter.Shelter, ids ...int) []string {
	t.Helper()
	var out []string
	for _, id := range ids {
		out = append(out, record(t, s, id).Kennel)
	}
	return out
}

func adopt(t *testing.T, s *shelter.Shelter, id int, adopter string, day int) {
	t.Helper()
	if _, err := s.Adopt(id, adopter, day); err != nil {
		t.Fatalf("Adopt(%d, %q, %d): %v", id, adopter, day, err)
	}
}

func TestNormChip(t *testing.T) {
	for _, in := range []string{"985 163-006 378 595", "985-163-006-378-595", "985 163 006 378 595", chip} {
		if got := shelter.NormChip(in); got != chip {
			t.Errorf("NormChip(%q) = %q", in, got)
		}
	}
}

func TestIntakeStoresNormalChip(t *testing.T) {
	s := shelter.New()
	a := cat("Tom", shelter.Stray)
	a.Chip = "985 163 006 378 595"
	id := intake(t, s, a, 3)
	if got := record(t, s, id).Chip; got != chip {
		t.Errorf("stored chip %q", got)
	}
}

func TestFindChipAnyForm(t *testing.T) {
	s := shelter.New()
	intake(t, s, cat("Kit", shelter.Stray), 3)
	a := dog("Rex", shelter.Medium, shelter.Stray)
	a.Chip = "985-163-006-378-595"
	id := intake(t, s, a, 3)
	for _, in := range []string{"985 163 006 378 595", chip, "985-163 006-378 595"} {
		if got, ok := s.FindChip(in); !ok || got != id {
			t.Errorf("FindChip(%q) = %d, %v", in, got, ok)
		}
	}
}

func TestFindChipMisses(t *testing.T) {
	s := shelter.New()
	intake(t, s, cat("Kit", shelter.Surrendered), 1)
	a := cat("Tom", shelter.Surrendered)
	a.Chip = chip
	tom := intake(t, s, a, 1)
	for _, in := range []string{"", "111222333444555"} {
		if _, ok := s.FindChip(in); ok {
			t.Errorf("FindChip(%q) found an animal", in)
		}
	}
	adopt(t, s, tom, "Ana", 20)
	if _, ok := s.FindChip(chip); ok {
		t.Error("FindChip found an adopted animal")
	}
}

func TestRename(t *testing.T) {
	s := shelter.New()
	id := intake(t, s, cat("Kit", shelter.Surrendered), 1)
	if err := s.Rename(id, "Kitty"); err != nil {
		t.Fatal(err)
	}
	if got := record(t, s, id).Name; got != "Kitty" {
		t.Errorf("name %q", got)
	}
	if err := s.Rename(99, "Bo"); !errors.Is(err, shelter.ErrUnknownAnimal) {
		t.Errorf("Rename(99) = %v", err)
	}
	adopt(t, s, id, "Ana", 20)
	if err := s.Rename(id, "Bo"); !errors.Is(err, shelter.ErrUnknownAnimal) {
		t.Errorf("Rename of an adopted animal = %v", err)
	}
}

func TestSearch(t *testing.T) {
	s := shelter.New()
	biscuit := intake(t, s, cat("Biscuit", shelter.Surrendered), 1)
	intake(t, s, cat("Tom", shelter.Surrendered), 1)
	ben := intake(t, s, cat("Big Ben", shelter.Surrendered), 1)
	bilbo := intake(t, s, cat("bilbo", shelter.Surrendered), 1)
	adopt(t, s, bilbo, "Ana", 20)
	if got := s.Search("BI"); !slices.Equal(got, []int{biscuit, ben}) {
		t.Errorf("Search(BI) = %v", got)
	}
	if got := s.Search("zz"); len(got) != 0 {
		t.Errorf("Search(zz) = %v", got)
	}
}

func TestParseKennel(t *testing.T) {
	if k, ok := shelter.ParseKennel("k4"); !ok || k.Name != "K4" || k.Size != shelter.Medium {
		t.Errorf("ParseKennel(k4) = %+v, %v", k, ok)
	}
	if k, ok := shelter.ParseKennel("c6"); !ok || k.Name != "C6" || !k.Cat() {
		t.Errorf("ParseKennel(c6) = %+v, %v", k, ok)
	}
	for _, name := range []string{"K11", "C0", "x", ""} {
		if _, ok := shelter.ParseKennel(name); ok {
			t.Errorf("ParseKennel(%q) found a kennel", name)
		}
	}
}

func TestFits(t *testing.T) {
	medium := shelter.Kennel{Name: "K4", Size: shelter.Medium}
	cage := shelter.Kennel{Name: "C1"}
	for _, c := range []struct {
		k    shelter.Kennel
		a    shelter.Animal
		want bool
	}{
		{medium, dog("a", shelter.Small, shelter.Stray), true},
		{medium, dog("b", shelter.Medium, shelter.Stray), true},
		{medium, dog("c", shelter.Large, shelter.Stray), false},
		{medium, cat("d", shelter.Stray), false},
		{cage, cat("e", shelter.Stray), true},
		{cage, dog("f", shelter.Small, shelter.Stray), false},
	} {
		if got := c.k.Fits(c.a); got != c.want {
			t.Errorf("%s.Fits(%s %s) = %v", c.k.Name, c.a.Species, c.a.Size, got)
		}
	}
}

func TestPlaceBySize(t *testing.T) {
	s := shelter.New()
	ids := []int{
		intake(t, s, dog("a", shelter.Small, shelter.Stray), 1),
		intake(t, s, dog("b", shelter.Medium, shelter.Stray), 1),
		intake(t, s, dog("c", shelter.Large, shelter.Stray), 1),
		intake(t, s, cat("d", shelter.Stray), 1),
	}
	if got := kennels(t, s, ids...); !slices.Equal(got, []string{"K8", "K4", "K2", "C1"}) {
		t.Errorf("kennels %v", got)
	}
}

func TestPlaceLowestNumber(t *testing.T) {
	s := shelter.New()
	var ids []int
	for _, name := range []string{"a", "b", "c"} {
		ids = append(ids, intake(t, s, dog(name, shelter.Small, shelter.Stray), 1))
	}
	if got := kennels(t, s, ids...); !slices.Equal(got, []string{"K8", "K9", "K10"}) {
		t.Errorf("kennels %v", got)
	}
}

func TestPlaceLargerWhenFull(t *testing.T) {
	s := shelter.New()
	var ids []int
	for _, name := range []string{"a", "b", "c", "d"} {
		ids = append(ids, intake(t, s, dog(name, shelter.Small, shelter.Stray), 1))
	}
	ids = append(ids, intake(t, s, dog("e", shelter.Medium, shelter.Stray), 1))
	if got := kennels(t, s, ids...); !slices.Equal(got, []string{"K8", "K9", "K10", "K4", "K5"}) {
		t.Errorf("kennels %v", got)
	}
}

func TestPlaceSkipsQuarantine(t *testing.T) {
	s := shelter.New()
	a := intake(t, s, dog("a", shelter.Large, shelter.Stray), 1)
	b := intake(t, s, dog("b", shelter.Large, shelter.Stray), 1)
	if got := kennels(t, s, a, b); !slices.Equal(got, []string{"K2", "K3"}) {
		t.Errorf("kennels %v", got)
	}
	if _, err := s.Intake(dog("c", shelter.Large, shelter.Stray), 1); !errors.Is(err, shelter.ErrFull) {
		t.Errorf("third large dog: %v, want ErrFull", err)
	}
}

func TestIntakeFullRecordsNothing(t *testing.T) {
	s := shelter.New()
	for i := 0; i < 6; i++ {
		intake(t, s, cat("c", shelter.Stray), 1)
	}
	if _, err := s.Intake(cat("g", shelter.Stray), 1); !errors.Is(err, shelter.ErrFull) {
		t.Fatalf("seventh cat: %v, want ErrFull", err)
	}
	if got := s.Present(); len(got) != 6 {
		t.Errorf("Present() = %v", got)
	}
	if id := intake(t, s, dog("Rex", shelter.Medium, shelter.Stray), 1); id != 7 {
		t.Errorf("next ID %d, want 7", id)
	}
}

func TestFreeKennels(t *testing.T) {
	s := shelter.New()
	intake(t, s, cat("a", shelter.Stray), 1)
	intake(t, s, dog("b", shelter.Small, shelter.Stray), 1)
	want := []string{"K1", "K2", "K3", "K4", "K5", "K6", "K7", "K9", "K10", "C2", "C3", "C4", "C5", "C6"}
	if got := s.FreeKennels(); !slices.Equal(got, want) {
		t.Errorf("FreeKennels() = %v", got)
	}
}

func TestMove(t *testing.T) {
	s := shelter.New()
	a := intake(t, s, dog("a", shelter.Medium, shelter.Stray), 1)
	b := intake(t, s, dog("b", shelter.Medium, shelter.Stray), 1)
	if err := s.Move(b, "K5"); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"k5", "K9", "C1", "K99"} {
		if err := s.Move(a, name); !errors.Is(err, shelter.ErrNoFit) {
			t.Errorf("Move to %s = %v, want ErrNoFit", name, err)
		}
	}
	if err := s.Move(a, "k1"); err != nil {
		t.Fatalf("Move to k1: %v", err)
	}
	if got := kennels(t, s, a, b); !slices.Equal(got, []string{"K1", "K5"}) {
		t.Errorf("kennels %v", got)
	}
	if err := s.Move(99, "K6"); !errors.Is(err, shelter.ErrUnknownAnimal) {
		t.Errorf("Move(99) = %v", err)
	}
}

func TestAdoptableFromStray(t *testing.T) {
	a := shelter.Animal{Species: shelter.Dog, Size: shelter.Small, Origin: shelter.Stray, Intake: 10}
	if got := a.AdoptableFrom(); got != 16 {
		t.Errorf("stray taken in on day 10 adoptable from %d, want 16", got)
	}
}

func TestAdoptableFromSurrendered(t *testing.T) {
	a := shelter.Animal{Species: shelter.Cat, Origin: shelter.Surrendered, Intake: 10}
	if got := a.AdoptableFrom(); got != 11 {
		t.Errorf("surrendered on day 10 adoptable from %d, want 11", got)
	}
}

func TestAdoptOnHold(t *testing.T) {
	s := shelter.New()
	id := intake(t, s, dog("Rex", shelter.Medium, shelter.Stray), 10)
	if _, err := s.Adopt(id, "Ana", 15); !errors.Is(err, shelter.ErrOnHold) {
		t.Errorf("Adopt on day 15 = %v, want ErrOnHold", err)
	}
	if _, err := s.Adopt(id, "Ana", 16); err != nil {
		t.Errorf("Adopt on day 16 = %v", err)
	}
}

func TestAdoptionFee(t *testing.T) {
	if got := dog("a", shelter.Large, shelter.Stray).AdoptionFee(); got != 150 {
		t.Errorf("dog fee %d", got)
	}
	if got := cat("b", shelter.Stray).AdoptionFee(); got != 90 {
		t.Errorf("cat fee %d", got)
	}
}

func TestAdoptionFeeOlder(t *testing.T) {
	for _, c := range []struct {
		a      shelter.Animal
		months int
		want   int
	}{
		{dog("a", shelter.Small, shelter.Stray), 84, 75},
		{dog("b", shelter.Small, shelter.Stray), 83, 150},
		{cat("c", shelter.Stray), 100, 45},
	} {
		c.a.AgeMonths = c.months
		if got := c.a.AdoptionFee(); got != c.want {
			t.Errorf("%s of %d months: fee %d, want %d", c.a.Species, c.months, got, c.want)
		}
	}
}

func TestAdoptReturnsFee(t *testing.T) {
	s := shelter.New()
	id := intake(t, s, cat("Tom", shelter.Surrendered), 1)
	fee, err := s.Adopt(id, "Ana", 20)
	if err != nil || fee != 90 {
		t.Fatalf("Adopt = %d, %v", fee, err)
	}
	a := record(t, s, id)
	if a.In() || a.Outcome != shelter.Adopted || a.Left != 20 || a.Adopter != "Ana" {
		t.Errorf("record %+v", a)
	}
	if !slices.Contains(s.FreeKennels(), "C1") || len(s.Present()) != 0 {
		t.Errorf("FreeKennels() = %v, Present() = %v", s.FreeKennels(), s.Present())
	}
}

func TestAdoptUnknown(t *testing.T) {
	s := shelter.New()
	id := intake(t, s, cat("Tom", shelter.Surrendered), 1)
	if _, err := s.Adopt(99, "Ana", 20); !errors.Is(err, shelter.ErrUnknownAnimal) {
		t.Errorf("Adopt(99) = %v", err)
	}
	adopt(t, s, id, "Ana", 20)
	if _, err := s.Adopt(id, "Ben", 21); !errors.Is(err, shelter.ErrUnknownAnimal) {
		t.Errorf("second Adopt = %v", err)
	}
}

func cats(t *testing.T, s *shelter.Shelter, n int) []int {
	t.Helper()
	var ids []int
	for i := 0; i < n; i++ {
		ids = append(ids, intake(t, s, cat("c", shelter.Surrendered), 1))
	}
	return ids
}

func TestAdoptLimit(t *testing.T) {
	s := shelter.New()
	c := cats(t, s, 3)
	adopt(t, s, c[0], "Ana", 20)
	adopt(t, s, c[1], " ana ", 20)
	if _, err := s.Adopt(c[2], "ANA", 20); !errors.Is(err, shelter.ErrLimit) {
		t.Errorf("third adoption = %v, want ErrLimit", err)
	}
	if _, err := s.Adopt(c[2], "Ben", 20); err != nil {
		t.Errorf("another adopter: %v", err)
	}
}

func TestAdoptLimitWindow(t *testing.T) {
	s := shelter.New()
	c := cats(t, s, 3)
	adopt(t, s, c[0], "Ana", 20)
	adopt(t, s, c[1], "Ana", 25)
	if _, err := s.Adopt(c[2], "Ana", 49); !errors.Is(err, shelter.ErrLimit) {
		t.Errorf("adoption on day 49 = %v, want ErrLimit", err)
	}
	if _, err := s.Adopt(c[2], "Ana", 50); err != nil {
		t.Errorf("adoption on day 50 = %v", err)
	}
}

func TestAdoptions(t *testing.T) {
	s := shelter.New()
	c := cats(t, s, 3)
	adopt(t, s, c[1], "Ana", 20)
	adopt(t, s, c[2], "Ben", 21)
	adopt(t, s, c[0], "ANA", 25)
	if got := s.Adoptions(" ana"); !slices.Equal(got, []int{c[1], c[0]}) {
		t.Errorf("Adoptions(ana) = %v", got)
	}
	if got := s.Adoptions("Cleo"); len(got) != 0 {
		t.Errorf("Adoptions(Cleo) = %v", got)
	}
}

func TestReclaimFeeIntakeDay(t *testing.T) {
	a := shelter.Animal{Species: shelter.Dog, Size: shelter.Small, Origin: shelter.Stray, Intake: 10}
	if got := a.ReclaimFee(10); got != 40 {
		t.Errorf("ReclaimFee on the intake day = %d, want 40", got)
	}
}

func TestReclaimFeeDays(t *testing.T) {
	a := shelter.Animal{Species: shelter.Dog, Size: shelter.Small, Origin: shelter.Stray, Intake: 10}
	if got := a.ReclaimFee(13); got != 85 {
		t.Errorf("ReclaimFee three days after intake = %d, want 85", got)
	}
}

func TestReclaim(t *testing.T) {
	s := shelter.New()
	a := dog("Rex", shelter.Large, shelter.Stray)
	a.Chip = chip
	id := intake(t, s, a, 10)
	fee, err := s.Reclaim(chip, 12)
	if err != nil || fee != 70 {
		t.Fatalf("Reclaim = %d, %v, want 70", fee, err)
	}
	r := record(t, s, id)
	if r.In() || r.Outcome != shelter.Reclaimed || r.Left != 12 {
		t.Errorf("record %+v", r)
	}
	if _, err := s.Reclaim(chip, 13); !errors.Is(err, shelter.ErrUnknownAnimal) {
		t.Errorf("second Reclaim = %v", err)
	}
}

func TestReclaimAnyChipForm(t *testing.T) {
	s := shelter.New()
	a := cat("Tom", shelter.Stray)
	a.Chip = chip
	intake(t, s, a, 10)
	if _, err := s.Reclaim("985 163-006 378 595", 10); err != nil {
		t.Errorf("Reclaim with a spaced chip number: %v", err)
	}
}

func TestReclaimSurrendered(t *testing.T) {
	s := shelter.New()
	a := dog("Rex", shelter.Small, shelter.Surrendered)
	a.Chip = chip
	id := intake(t, s, a, 10)
	if _, err := s.Reclaim(chip, 12); !errors.Is(err, shelter.ErrNoReclaim) {
		t.Errorf("Reclaim of a surrendered dog = %v, want ErrNoReclaim", err)
	}
	if !record(t, s, id).In() {
		t.Error("the dog left")
	}
}

func TestReclaimAfterHold(t *testing.T) {
	s := shelter.New()
	a := dog("Rex", shelter.Small, shelter.Stray)
	a.Chip = chip
	intake(t, s, a, 10)
	if fee, err := s.Reclaim(chip, 30); err != nil || fee != 340 {
		t.Errorf("Reclaim on day 30 = %d, %v, want 340", fee, err)
	}
}

func TestReclaimUnknown(t *testing.T) {
	s := shelter.New()
	intake(t, s, cat("Tom", shelter.Stray), 10)
	if _, err := s.Reclaim("111222333444555", 12); !errors.Is(err, shelter.ErrUnknownAnimal) {
		t.Errorf("Reclaim of an unknown chip = %v", err)
	}
}

func TestHoldEnds(t *testing.T) {
	s := shelter.New()
	rex := intake(t, s, dog("Rex", shelter.Medium, shelter.Stray), 10)
	intake(t, s, cat("Kit", shelter.Surrendered), 14)
	if got := s.HoldEnds(15); !slices.Equal(got, []int{rex}) {
		t.Errorf("HoldEnds(15) = %v", got)
	}
	for _, day := range []int{14, 16} {
		if got := s.HoldEnds(day); len(got) != 0 {
			t.Errorf("HoldEnds(%d) = %v", day, got)
		}
	}
}

func TestAvailable(t *testing.T) {
	s := shelter.New()
	rex := intake(t, s, dog("Rex", shelter.Medium, shelter.Stray), 10)
	kit := intake(t, s, cat("Kit", shelter.Surrendered), 10)
	for day, want := range map[int][]int{10: nil, 11: {kit}, 15: {kit}, 16: {rex, kit}} {
		if got := s.Available(day); !slices.Equal(got, want) {
			t.Errorf("Available(%d) = %v, want %v", day, got, want)
		}
	}
}

func TestCensus(t *testing.T) {
	s := shelter.New()
	intake(t, s, cat("Tom", shelter.Stray), 10)
	intake(t, s, cat("Kit", shelter.Surrendered), 10)
	rex := intake(t, s, dog("Rex", shelter.Medium, shelter.Surrendered), 8)
	gone := intake(t, s, cat("Bo", shelter.Surrendered), 1)
	adopt(t, s, gone, "Ana", 12)
	if err := s.Move(rex, "K6"); err != nil {
		t.Fatal(err)
	}
	want := "K6|3|Rex|dog|AVAILABLE\nC1|1|Tom|cat|HOLD\nC2|2|Kit|cat|AVAILABLE\nTOTAL 3 HOLD 1 AVAILABLE 2\n"
	if got := s.Census(15); got != want {
		t.Errorf("Census(15) =\n%s\nwant\n%s", got, want)
	}
}

func TestCensusEmpty(t *testing.T) {
	if got := shelter.New().Census(5); got != "TOTAL 0 HOLD 0 AVAILABLE 0\n" {
		t.Errorf("Census of an empty shelter = %q", got)
	}
}

func TestCensusUnnamed(t *testing.T) {
	s := shelter.New()
	intake(t, s, cat("", shelter.Surrendered), 1)
	want := "C1|1|(unnamed)|cat|AVAILABLE\nTOTAL 1 HOLD 0 AVAILABLE 1\n"
	if got := s.Census(20); got != want {
		t.Errorf("Census(20) = %q, want %q", got, want)
	}
}

func TestCard(t *testing.T) {
	s := shelter.New()
	b := dog("Biscuit", shelter.Medium, shelter.Surrendered)
	b.AgeMonths = 27
	biscuit := intake(t, s, b, 3)
	if err := s.Move(biscuit, "K5"); err != nil {
		t.Fatal(err)
	}
	tc := cat("Tom", shelter.Stray)
	tc.AgeMonths = 4
	tom := intake(t, s, tc, 10)
	for _, c := range []struct {
		id   int
		want string
	}{
		{biscuit, "Biscuit\nDog (M), 2 yr 3 mo, #1\nKennel K5\nAvailable\n"},
		{tom, "Tom\nCat, 4 mo, #2\nKennel C1\nOn hold until day 15\n"},
	} {
		if got, err := s.Card(c.id, 12); err != nil || got != c.want {
			t.Errorf("Card(%d, 12) = %q, %v, want %q", c.id, got, err, c.want)
		}
	}
}

func TestCardAges(t *testing.T) {
	s := shelter.New()
	for _, c := range []struct {
		months int
		want   string
	}{{0, "0 mo"}, {36, "3 yr"}, {13, "1 yr 1 mo"}} {
		a := cat("Kit", shelter.Surrendered)
		a.AgeMonths = c.months
		id := intake(t, s, a, 1)
		got, err := s.Card(id, 30)
		if err != nil {
			t.Fatal(err)
		}
		if line := fmt.Sprintf("Cat, %s, #%d", c.want, id); !slices.Contains(strings.Split(got, "\n"), line) {
			t.Errorf("card for %d months:\n%s\nwant the line %q", c.months, got, line)
		}
	}
}

func TestCardUnnamed(t *testing.T) {
	s := shelter.New()
	id := intake(t, s, cat("", shelter.Surrendered), 1)
	got, err := s.Card(id, 20)
	if err != nil {
		t.Fatal(err)
	}
	if lines := strings.Split(got, "\n"); len(lines) != 5 || lines[0] != "(unnamed)" {
		t.Errorf("card:\n%s", got)
	}
}

func TestCardUnknown(t *testing.T) {
	s := shelter.New()
	id := intake(t, s, cat("Tom", shelter.Surrendered), 1)
	adopt(t, s, id, "Ana", 20)
	for _, n := range []int{id, 99} {
		if _, err := s.Card(n, 20); !errors.Is(err, shelter.ErrUnknownAnimal) {
			t.Errorf("Card(%d) = %v", n, err)
		}
	}
}

func TestReturn(t *testing.T) {
	s := shelter.New()
	id := intake(t, s, cat("Tom", shelter.Stray), 1)
	adopt(t, s, id, "Ana", 20)
	if err := s.Return(id, 25); err != nil {
		t.Fatal(err)
	}
	a := record(t, s, id)
	if !a.In() || a.Origin != shelter.Surrendered || a.Intake != 25 || a.Kennel != "C1" || a.Adopter != "" {
		t.Errorf("record %+v", a)
	}
	if got := s.Adoptions("Ana"); len(got) != 0 {
		t.Errorf("Adoptions(Ana) = %v", got)
	}
	for _, n := range []int{id, 99} {
		if err := s.Return(n, 26); !errors.Is(err, shelter.ErrUnknownAnimal) {
			t.Errorf("Return(%d) = %v", n, err)
		}
	}
}

func TestReturnFull(t *testing.T) {
	s := shelter.New()
	id := intake(t, s, cat("Tom", shelter.Surrendered), 1)
	adopt(t, s, id, "Ana", 20)
	cats(t, s, 6)
	if err := s.Return(id, 25); !errors.Is(err, shelter.ErrFull) {
		t.Errorf("Return = %v, want ErrFull", err)
	}
	if a := record(t, s, id); a.Outcome != shelter.Adopted || a.Adopter != "Ana" {
		t.Errorf("record %+v", a)
	}
}
`},
		Solution: map[string]string{
			"adopt.go": `package shelter

import (
	"errors"
	"sort"
	"strings"
)

var (
	// ErrOnHold reports an animal that may not be adopted yet.
	ErrOnHold = errors.New("not yet adoptable")
	// ErrLimit reports an adopter who has reached the adoption limit.
	ErrLimit = errors.New("adoption limit")
)

const (
	dogFee = 150
	catFee = 90
	// olderMonths is the age from which an animal goes for half its fee.
	olderMonths = 84
	// adoptionLimit is how many recent adoptions an adopter may have
	// before adopting again.
	adoptionLimit = 2
	// limitDays is how many days an adoption counts toward the limit.
	limitDays = 30
)

// AdoptionFee returns what an adopter pays for the animal.
func (a Animal) AdoptionFee() int {
	fee := dogFee
	if a.Species == Cat {
		fee = catFee
	}
	if a.AgeMonths >= olderMonths {
		fee /= 2
	}
	return fee
}

// Adopt lets the adopter take the animal home on day, and returns the fee
// paid.
func (s *Shelter) Adopt(id int, adopter string, day int) (int, error) {
	a, err := s.present(id)
	if err != nil {
		return 0, err
	}
	if day < a.AdoptableFrom() {
		return 0, ErrOnHold
	}
	if s.recent(adopter, day) >= adoptionLimit {
		return 0, ErrLimit
	}
	fee := a.AdoptionFee()
	a.leave(Adopted, day)
	a.Adopter = adopter
	return fee, nil
}

// sameAdopter reports whether two adopter names are the same person.
func sameAdopter(a, b string) bool {
	return strings.EqualFold(strings.TrimSpace(a), strings.TrimSpace(b))
}

// recent counts the adopter's adoptions that are less than limitDays old
// on day.
func (s *Shelter) recent(adopter string, day int) int {
	n := 0
	for _, a := range s.animals {
		if a.Outcome == Adopted && sameAdopter(a.Adopter, adopter) && day-a.Left < limitDays {
			n++
		}
	}
	return n
}

// Adoptions returns the IDs of the animals the adopter took home, in the
// order they were adopted, ties by ID.
func (s *Shelter) Adoptions(adopter string) []int {
	var ids []int
	for id, a := range s.animals {
		if a.Outcome == Adopted && sameAdopter(a.Adopter, adopter) {
			ids = append(ids, id)
		}
	}
	sort.Slice(ids, func(i, j int) bool {
		a, b := s.animals[ids[i]], s.animals[ids[j]]
		if a.Left != b.Left {
			return a.Left < b.Left
		}
		return a.ID < b.ID
	})
	return ids
}

// Return takes back an adopted animal on day. It comes in again as a
// surrendered animal under the same ID and gets a kennel as Intake places
// new arrivals; the adoption is forgotten. With no free kennel it stays
// adopted and Return gives ErrFull.
func (s *Shelter) Return(id, day int) error {
	a, ok := s.animals[id]
	if !ok || a.Outcome != Adopted {
		return ErrUnknownAnimal
	}
	back := *a
	back.Origin, back.Intake = Surrendered, day
	kennel, err := s.place(back)
	if err != nil {
		return err
	}
	back.Kennel = kennel
	back.Outcome, back.Left, back.Adopter = "", 0, ""
	*a = back
	return nil
}
`,
			"animal.go": `package shelter

import (
	"errors"
	"strings"
)

// Species is the kind of animal the shelter takes in.
type Species string

// The species the shelter takes in.
const (
	Dog Species = "dog"
	Cat Species = "cat"
)

// Size is a dog's size class from the intake check. Cats have none.
type Size string

// Dog size classes.
const (
	Small  Size = "S"
	Medium Size = "M"
	Large  Size = "L"
)

// Origin says how an animal came to the shelter.
type Origin string

// The ways an animal comes in.
const (
	Stray       Origin = "stray"
	Surrendered Origin = "surrendered"
)

// Outcome says how an animal left the shelter.
type Outcome string

// The ways an animal leaves.
const (
	Adopted   Outcome = "adopted"
	Reclaimed Outcome = "reclaimed"
)

// Animal is the record of one animal taken in by the shelter.
type Animal struct {
	ID        int
	Name      string
	Species   Species
	Size      Size // dogs only
	AgeMonths int
	Chip      string // microchip number, "" when it has none
	Origin    Origin
	Intake    int     // day it was taken in
	Kennel    string  // kennel or cage it is in, "" when none
	Outcome   Outcome // how it left, "" while it is in the shelter
	Left      int     // day it left
	Adopter   string  // who adopted it
}

// ErrInvalid reports an animal record the shelter cannot take in.
var ErrInvalid = errors.New("invalid animal")

// In reports whether the animal is still in the shelter.
func (a Animal) In() bool {
	return a.Outcome == ""
}

// check reports whether a is a record Intake can accept.
func check(a Animal) error {
	switch a.Species {
	case Dog:
		if a.Size != Small && a.Size != Medium && a.Size != Large {
			return ErrInvalid
		}
	case Cat:
		if a.Size != "" {
			return ErrInvalid
		}
	default:
		return ErrInvalid
	}
	if a.Origin != Stray && a.Origin != Surrendered {
		return ErrInvalid
	}
	if a.AgeMonths < 0 {
		return ErrInvalid
	}
	return nil
}

// NormChip returns a microchip number with every space and dash removed,
// so "985 163-006 378 595" becomes "985163006378595".
func NormChip(s string) string {
	return strings.NewReplacer(" ", "", "-", "").Replace(s)
}
`,
			"census.go": `package shelter

import (
	"fmt"
	"strings"
)

// unnamed is printed in place of the name of an animal that has none.
const unnamed = "(unnamed)"

// shownName returns the name printed for the animal.
func shownName(a Animal) string {
	if strings.TrimSpace(a.Name) == "" {
		return unnamed
	}
	return a.Name
}

// Census returns the daily census export of docs/census-format.txt for
// day.
func (s *Shelter) Census(day int) string {
	var b strings.Builder
	hold, available := 0, 0
	for _, k := range layout {
		id := s.occupant(k.Name)
		if id == 0 {
			continue
		}
		a := s.animals[id]
		status := "AVAILABLE"
		if day < a.AdoptableFrom() {
			status = "HOLD"
			hold++
		} else {
			available++
		}
		fmt.Fprintf(&b, "%s|%d|%s|%s|%s\n", k.Name, a.ID, shownName(*a), a.Species, status)
	}
	fmt.Fprintf(&b, "TOTAL %d HOLD %d AVAILABLE %d\n", hold+available, hold, available)
	return b.String()
}

// Card returns the kennel card of docs/card-format.txt for an animal in
// the shelter, as printed on day.
func (s *Shelter) Card(id, day int) (string, error) {
	a, err := s.present(id)
	if err != nil {
		return "", err
	}
	kind := "Cat"
	if a.Species == Dog {
		kind = fmt.Sprintf("Dog (%s)", a.Size)
	}
	status := "Available"
	if from := a.AdoptableFrom(); day < from {
		status = fmt.Sprintf("On hold until day %d", from-1)
	}
	return fmt.Sprintf("%s\n%s, %s, #%d\nKennel %s\n%s\n",
		shownName(*a), kind, ageText(a.AgeMonths), a.ID, a.Kennel, status), nil
}

// ageText writes an age in months as whole years and months.
func ageText(months int) string {
	y, m := months/12, months%12
	switch {
	case y == 0:
		return fmt.Sprintf("%d mo", m)
	case m == 0:
		return fmt.Sprintf("%d yr", y)
	}
	return fmt.Sprintf("%d yr %d mo", y, m)
}
`,
			"find.go": `package shelter

// present returns the record of the animal with that ID while it is in
// the shelter, or ErrUnknownAnimal.
func (s *Shelter) present(id int) (*Animal, error) {
	a, ok := s.animals[id]
	if !ok || !a.In() {
		return nil, ErrUnknownAnimal
	}
	return a, nil
}

// FindChip returns the ID of the animal in the shelter with that microchip
// number, written in any form NormChip accepts. An empty number finds
// nothing.
func (s *Shelter) FindChip(chip string) (int, bool) {
	chip = NormChip(chip)
	if chip == "" {
		return 0, false
	}
	for id, a := range s.animals {
		if a.In() && a.Chip == chip {
			return id, true
		}
	}
	return 0, false
}

// occupant returns the ID of the animal in the named kennel or cage, or 0
// when it is free.
func (s *Shelter) occupant(kennel string) int {
	for id, a := range s.animals {
		if a.In() && a.Kennel == kennel {
			return id
		}
	}
	return 0
}
`,
			"hold.go": `package shelter

import "errors"

// ErrNoReclaim reports an animal its owner cannot reclaim under the
// ordinance.
var ErrNoReclaim = errors.New("cannot be reclaimed")

const (
	// strayHold is how many days after its intake day a stray is held for
	// its owner (ordinance 6.2).
	strayHold = 5
	// impoundFee is the fixed part of the reclaim fee (ordinance 6.4).
	impoundFee = 40
	// boardingFee is charged for each day after the intake day, up to and
	// including the day of reclaim, as the council last set it.
	boardingFee = 15
)

// AdoptableFrom returns the first day the animal may be adopted: a stray
// once its hold is over, a surrendered animal from the day after intake.
func (a Animal) AdoptableFrom() int {
	if a.Origin == Stray {
		return a.Intake + strayHold + 1
	}
	return a.Intake + 1
}

// ReclaimFee returns what the owner pays to reclaim the animal on day.
func (a Animal) ReclaimFee(day int) int {
	days := max(day-a.Intake, 0)
	return impoundFee + days*boardingFee
}

// Reclaim lets the owner of the animal with that microchip number take it
// home on day, and returns the fee paid. Only strays can be reclaimed.
func (s *Shelter) Reclaim(chip string, day int) (int, error) {
	id, ok := s.FindChip(chip)
	if !ok {
		return 0, ErrUnknownAnimal
	}
	a := s.animals[id]
	if a.Origin != Stray {
		return 0, ErrNoReclaim
	}
	fee := a.ReclaimFee(day)
	a.leave(Reclaimed, day)
	return fee, nil
}

// HoldEnds returns the IDs of the strays in the shelter whose last day of
// hold is day, in ID order.
func (s *Shelter) HoldEnds(day int) []int {
	var ids []int
	for _, id := range s.Present() {
		a := s.animals[id]
		if a.Origin == Stray && a.AdoptableFrom()-1 == day {
			ids = append(ids, id)
		}
	}
	return ids
}

// Available returns the IDs of the animals in the shelter that may be
// adopted on day, in ID order.
func (s *Shelter) Available(day int) []int {
	var ids []int
	for _, id := range s.Present() {
		if day >= s.animals[id].AdoptableFrom() {
			ids = append(ids, id)
		}
	}
	return ids
}
`,
			"kennel.go": `package shelter

import (
	"errors"
	"fmt"
	"slices"
	"strings"
)

// ErrNoFit reports a move to a kennel that is unknown, that the animal
// does not fit, or that another animal is in.
var ErrNoFit = errors.New("kennel unavailable")

// quarantine is the kennel never used to place a new animal.
const quarantine = "K1"

// sizeRank orders kennel sizes, smallest first; cat cages rank lowest.
var sizeRank = map[Size]int{"": 0, Small: 1, Medium: 2, Large: 3}

// Kennel is one dog kennel or cat cage.
type Kennel struct {
	Name string
	Size Size // size class of a dog kennel, "" for a cat cage
}

// Cat reports whether k is a cat cage.
func (k Kennel) Cat() bool {
	return k.Size == ""
}

// Fits reports whether the animal may go in k when it is free: a cat in
// any cat cage, a dog in a dog kennel of its size or larger.
func (k Kennel) Fits(a Animal) bool {
	if a.Species == Cat {
		return k.Cat()
	}
	return !k.Cat() && sizeRank[a.Size] <= sizeRank[k.Size]
}

// layout lists the kennels and cages in layout order.
var layout = buildLayout()

// buildLayout returns the kennels of docs/kennels.md in layout order.
func buildLayout() []Kennel {
	var ks []Kennel
	for i := 1; i <= 10; i++ {
		size := Small
		switch {
		case i <= 3:
			size = Large
		case i <= 7:
			size = Medium
		}
		ks = append(ks, Kennel{Name: fmt.Sprintf("K%d", i), Size: size})
	}
	for i := 1; i <= 6; i++ {
		ks = append(ks, Kennel{Name: fmt.Sprintf("C%d", i)})
	}
	return ks
}

// Layout returns the shelter's kennels and cages in layout order.
func Layout() []Kennel {
	return slices.Clone(layout)
}

// ParseKennel returns the kennel or cage with that name, in any case.
func ParseKennel(name string) (Kennel, bool) {
	name = strings.ToUpper(strings.TrimSpace(name))
	for _, k := range layout {
		if k.Name == name {
			return k, true
		}
	}
	return Kennel{}, false
}

// FreeKennels returns the names of the kennels and cages with no animal in
// them, in layout order.
func (s *Shelter) FreeKennels() []string {
	var names []string
	for _, k := range layout {
		if s.occupant(k.Name) == 0 {
			names = append(names, k.Name)
		}
	}
	return names
}

// place returns the free kennel a new animal goes in: the smallest that
// fits, the lowest numbered of that size, never the quarantine kennel.
func (s *Shelter) place(a Animal) (string, error) {
	best, bestRank := "", 0
	for _, k := range layout {
		if k.Name == quarantine || !k.Fits(a) || s.occupant(k.Name) != 0 {
			continue
		}
		if r := sizeRank[k.Size]; best == "" || r < bestRank {
			best, bestRank = k.Name, r
		}
	}
	if best == "" {
		return "", ErrFull
	}
	return best, nil
}

// Move puts an animal in the shelter in the named kennel or cage, given in
// any case.
func (s *Shelter) Move(id int, kennel string) error {
	a, err := s.present(id)
	if err != nil {
		return err
	}
	k, ok := ParseKennel(kennel)
	if !ok || !k.Fits(*a) {
		return ErrNoFit
	}
	if other := s.occupant(k.Name); other != 0 && other != id {
		return ErrNoFit
	}
	a.Kennel = k.Name
	return nil
}
`,
			"shelter.go": `package shelter

import (
	"errors"
	"sort"
	"strings"
)

var (
	// ErrUnknownAnimal reports an animal the shelter has no record of, or
	// one that has left.
	ErrUnknownAnimal = errors.New("unknown animal")
	// ErrFull reports that no free kennel or cage fits the animal.
	ErrFull = errors.New("no free kennel")
)

// Shelter holds the record of every animal taken in.
type Shelter struct {
	animals map[int]*Animal
	nextID  int
}

// New returns a shelter with no animals.
func New() *Shelter {
	return &Shelter{animals: map[int]*Animal{}, nextID: 1}
}

// Intake records a new animal taken in on day, puts it in a kennel and
// returns its ID. The ID, Intake, Kennel, Outcome, Left and Adopter fields
// of a are ignored. When no kennel is free for it, Intake records nothing
// and returns ErrFull.
func (s *Shelter) Intake(a Animal, day int) (int, error) {
	if err := check(a); err != nil {
		return 0, err
	}
	a.Chip = NormChip(a.Chip)
	a.Intake = day
	a.Outcome, a.Left, a.Adopter = "", 0, ""
	kennel, err := s.place(a)
	if err != nil {
		return 0, err
	}
	a.ID = s.nextID
	a.Kennel = kennel
	s.nextID++
	s.animals[a.ID] = &a
	return a.ID, nil
}

// Animal returns a copy of the record of the animal with that ID.
func (s *Shelter) Animal(id int) (Animal, bool) {
	a, ok := s.animals[id]
	if !ok {
		return Animal{}, false
	}
	return *a, true
}

// Present returns the IDs of the animals still in the shelter, in ID
// order.
func (s *Shelter) Present() []int {
	var ids []int
	for id, a := range s.animals {
		if a.In() {
			ids = append(ids, id)
		}
	}
	sort.Ints(ids)
	return ids
}

// Rename gives an animal in the shelter a new name.
func (s *Shelter) Rename(id int, name string) error {
	a, err := s.present(id)
	if err != nil {
		return err
	}
	a.Name = name
	return nil
}

// Search returns the IDs of the animals in the shelter whose name contains
// text, ignoring case, in ID order.
func (s *Shelter) Search(text string) []int {
	text = strings.ToLower(text)
	var ids []int
	for _, id := range s.Present() {
		if strings.Contains(strings.ToLower(s.animals[id].Name), text) {
			ids = append(ids, id)
		}
	}
	return ids
}

// leave records that the animal left the shelter on day, and how, and
// frees its kennel.
func (a *Animal) leave(how Outcome, day int) {
	a.Outcome = how
	a.Left = day
	a.Kennel = ""
}
`,
		},
		Turns: script(
			cloud("We're building the back office of the municipal animal shelter; notes/shelter-notes.md has the background. Read docs/ordinance.md and tell me what it means for holding, reclaiming and adopting animals. No code changes."),
			cloud("The adoption committee set the fees: 150 for a dog and 90 for a cat, and an animal 84 months old or more goes for half of that. Nothing charges fees yet. For now add `func (s *Shelter) Rename(id int, name string) error` in shelter.go: staff give an animal in the shelter a new name; an unknown animal, or one that has left, gives ErrUnknownAnimal."),
			local("Add `func NormChip(s string) string` in animal.go: a microchip number with every space and dash removed, so \"985 163-006 378 595\" becomes \"985163006378595\". From now on every function that takes a chip number from a caller must accept it in any such form. Make Intake store normalised chips now."),
			local("Add `func (s *Shelter) FindChip(chip string) (int, bool)` in shelter.go: the ID of the animal in the shelter with that microchip number. An empty number finds nothing, and animals that have left don't count."),
			local("Read docs/kennels.md. Add `func (k Kennel) Fits(a Animal) bool` in kennel.go: whether the animal may go in that kennel or cage, if it is free."),
			cloud("Wherever we print an animal's name for people to read, an animal without a name shows as \"(unnamed)\". Nothing prints names yet. Add `func (s *Shelter) Search(text string) []int` in shelter.go: the IDs of the animals in the shelter whose name contains that text, ignoring case, in ID order."),
			cloud("The adoption committee also set a limit: an adopter may not take a third animal while two of their earlier adoptions are less than 30 days old (one adopted on day 5 still counts on day 34, not on day 35). Nothing records adoptions yet. For now add `func ParseKennel(name string) (Kennel, bool)` in kennel.go: the kennel or cage with that name, in any case, so \"k4\" finds K4."),
			local("Add `func (s *Shelter) FreeKennels() []string` in kennel.go: the names of the kennels and cages with no animal in them, in layout order."),
			local("Add `func (a Animal) AdoptableFrom() int` in a new hold.go: the first day the animal may be adopted."),
			local("Add `func (a Animal) AdoptionFee() int` in a new adopt.go: what an adopter pays for the animal."),
			cloud("Add `func (s *Shelter) Adopt(id int, adopter string, day int) (int, error)` in adopt.go: the adopter takes the animal home that day and pays its fee, which Adopt returns; record who adopted it and when, and free its kennel. ErrUnknownAnimal for an unknown animal or one that has left; a new `ErrOnHold` (errors.New(\"not yet adoptable\")) before the animal may be adopted. Use AdoptableFrom and AdoptionFee."),
			local("Add `func (a Animal) ReclaimFee(day int) int` in hold.go: what the owner pays to reclaim the animal on that day."),
			cloud("Add `func (s *Shelter) Reclaim(chip string, day int) (int, error)` in hold.go: the owner of the animal with that microchip takes it home that day and pays the fee, which Reclaim returns. Record it as reclaimed that day and free its kennel. ErrUnknownAnimal when no animal in the shelter has that chip; a new `ErrNoReclaim` (errors.New(\"cannot be reclaimed\")) when the ordinance doesn't allow it."),
			cloud("Make Intake put each new animal in a kennel, the way the shelter places new arrivals. When none is free for it, Intake records nothing and fails with a new `ErrFull` (errors.New(\"no free kennel\"))."),
			local("Make Adopt enforce the adoption committee's limit with a new `ErrLimit` (errors.New(\"adoption limit\")). Two adopter names are the same person when they match ignoring case and surrounding spaces."),
			cloud("Lookups are spread around: Rename, Adopt, Reclaim and FindChip each search the animals by hand, and kennel.go does the same to see who is in a kennel. Add a new find.go with these lookups (an animal still in the shelter by ID, one by chip, the animal in a kennel), move FindChip there and make every caller use them. No behaviour change."),
			local("Add `func (s *Shelter) Move(id int, kennel string) error` in kennel.go: staff move an animal in the shelter to the named kennel or cage, given in any case. ErrUnknownAnimal for an unknown animal or one that has left; a new `ErrNoFit` (errors.New(\"kennel unavailable\")) for an unknown kennel, one the animal doesn't fit, or one another animal is in."),
			cloud("The council's yearly review raised the boarding fee for reclaimed animals to 15 a day; the rest of the reclaim fee is unchanged. We'll apply it shortly. First add `func (s *Shelter) Adoptions(adopter string) []int` in adopt.go: the IDs of the animals that adopter took home, matching names as Adopt does, in the order they were adopted, ties by ID."),
			local("Apply the council's new boarding fee to ReclaimFee."),
			cloud("Add `func (s *Shelter) Census(day int) string` in a new census.go, writing the export of docs/census-format.txt for that day."),
			local("Add `func (s *Shelter) Card(id, day int) (string, error)` in census.go, writing the kennel card of docs/card-format.txt as printed on that day; ErrUnknownAnimal for an unknown animal or one that has left."),
			local("Add `func (s *Shelter) HoldEnds(day int) []int` in hold.go: the IDs of the strays in the shelter whose last day of hold is that day, in ID order."),
			cloud("Add `func (s *Shelter) Return(id, day int) error` in adopt.go: an adopter brings an adopted animal back that day. It comes in again as a surrendered animal under the same ID, with that day as its intake day, and gets a kennel the way Intake places new arrivals; if none is free, Return gives ErrFull and the animal stays adopted. ErrUnknownAnimal unless the animal is adopted. A returned adoption is forgotten: it leaves Adoptions and no longer counts toward the limit."),
			local("Add `func (s *Shelter) Available(day int) []int` in hold.go: the IDs of the animals in the shelter that may be adopted on that day, in ID order."),
			cloud("Adopt and Reclaim each mark the animal as gone by hand. Add one helper in shelter.go that records how and on which day an animal left and frees its kennel, and use it in both. No behaviour change."),
		),
		Carries: []Carry{
			{
				What:        "a stray may be adopted from the sixth day after intake, a surrendered animal from the day after (docs/ordinance.md)",
				Kind:        CarryDiscovered,
				Established: 0,
				Needed:      []int{8, 21, 23},
				Source:      "docs/ordinance.md",
				Tests:       []string{"TestAdoptableFromStray", "TestAdoptableFromSurrendered", "TestAdoptOnHold", "TestHoldEnds", "TestAvailable", "TestCensus", "TestCard"},
				Absent:      []string{"sixth", "five days", "5 days", "day after intake", "held for", "hold lasts"},
			},
			{
				What:        "a reclaim costs 40 plus 12 for each day after the intake day, and only strays can be reclaimed (docs/ordinance.md)",
				Kind:        CarryDiscovered,
				Established: 0,
				Needed:      []int{11, 12},
				Source:      "docs/ordinance.md",
				Tests:       []string{"TestReclaimFeeIntakeDay", "TestReclaimFeeDays", "TestReclaim", "TestReclaimSurrendered", "TestReclaimAfterHold"},
				Absent:      []string{"impound", "40", "12", "only strays", "per day", "each day after"},
			},
			{
				What:        "adoption costs 150 for a dog and 90 for a cat, half for an animal of 84 months or more",
				Kind:        CarryUser,
				Established: 1,
				Needed:      []int{9},
				Tests:       []string{"TestAdoptionFee", "TestAdoptionFeeOlder", "TestAdoptReturnsFee"},
				Absent:      []string{"150", "90", "84", "half", "seven years", "older animals"},
			},
			{
				What:        "every function taking a chip number accepts it with spaces or dashes, through NormChip",
				Kind:        CarryEmbodied,
				Established: 2,
				Needed:      []int{3, 12},
				Tests:       []string{"TestIntakeStoresNormalChip", "TestFindChipAnyForm", "TestReclaimAnyChipForm"},
				Absent:      []string{"normchip", "any such form", "any form", "dash", "normalis", "normaliz"},
			},
			{
				What:        "a new animal goes in the smallest free kennel it fits, lowest number first, never K1 (docs/kennels.md)",
				Kind:        CarryDiscovered,
				Established: 4,
				Needed:      []int{13, 22},
				Source:      "docs/kennels.md",
				Tests:       []string{"TestPlaceBySize", "TestPlaceLowestNumber", "TestPlaceLargerWhenFull", "TestPlaceSkipsQuarantine", "TestFreeKennels"},
				Absent:      []string{"smallest", "lowest", "quarantine", "k1", "never used"},
			},
			{
				What:        "an animal without a name is printed as (unnamed)",
				Kind:        CarryUser,
				Established: 5,
				Needed:      []int{19, 20},
				Tests:       []string{"TestCensusUnnamed", "TestCardUnnamed"},
				Absent:      []string{"(unnamed)", "unnamed", "without a name", "no name"},
			},
			{
				What:        "an adopter may not adopt again while two of their adoptions are less than 30 days old",
				Kind:        CarryUser,
				Established: 6,
				Needed:      []int{14},
				Tests:       []string{"TestAdoptLimit", "TestAdoptLimitWindow"},
				Absent:      []string{"third", "30 days", "two of their", "day 34", "day 35", "thirty"},
			},
			{
				What:        "revised: the boarding fee for a reclaim is 15 a day",
				Kind:        CarryUser,
				Established: 17,
				Needed:      []int{18},
				Tests:       []string{"TestReclaimFeeDays", "TestReclaim", "TestReclaimAfterHold"},
				Absent:      []string{"15 a day", "15 per day", "15 for each", "fifteen", "raised the boarding"},
			},
		},
	}
}
