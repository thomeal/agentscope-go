package s2

func long3B03() Task {
	return Task{
		ID:     "s2-long3-b03-photo-library",
		Set:    "long",
		System: system("a photo library tool"),
		Files: map[string]string{
			"go.mod": goMod,
			"photo.go": `package photos

import (
	"sort"
	"time"
)

// Photo is one image in the library.
type Photo struct {
	Name        string // file name, e.g. "IMG_0042.JPG"
	Width       int    // stored pixel width
	Height      int    // stored pixel height
	Orientation int    // EXIF orientation, 1 to 8; 0 means 1
	Camera      string // camera model
	Taken       time.Time
	Rating      int // 0 to 5 stars
	Tags        []string
}

// Rect is an area of an image or of a sheet, in pixels from the top left.
type Rect struct {
	X, Y, W, H int
}

// Area returns the number of pixels in r.
func (r Rect) Area() int { return r.W * r.H }

// ByTaken sorts photos by the time they were taken, oldest first, keeping
// the order of photos taken at the same moment.
func ByTaken(photos []Photo) {
	sort.SliceStable(photos, func(a, b int) bool { return photos[a].Taken.Before(photos[b].Taken) })
}
`,
			"docs/naming.txt": `Naming derived files

Every file we derive from a photo, such as a thumbnail or a crop, is
named from the photo's file name in four steps:

1. Drop the extension: "IMG 0042.JPG" becomes "IMG 0042".
2. Lower-case what is left and turn every run of characters other than
   a-z and 0-9 into a single "-", with none at either end: "img-0042".
   If nothing is left, use "photo".
3. Add "_" and the size as WIDTHxHEIGHT in pixels: "img-0042_160x120".
4. Add ".jpg", whatever format the original was in.

A contact sheet page is named from the album's name by steps 2 to 4,
with "_sheet-" and the page number in step 3: "summer-2024_sheet-2.jpg".

More examples:

  photo                   size        derived file
  Day at the Lake!.png    300 by 200  day-at-the-lake_300x200.jpg
  2024 07 14 (2).heic     160 by 120  2024-07-14-2_160x120.jpg

Names only depend on the photo's file name and the size, so the same
request always gives the same name and a derived file that exists
already is never made twice. The album's own folder keeps photos with
the same derived name apart.
`,
			"docs/sheet.txt": `Contact sheet layout

A contact sheet shows photo thumbnails in a grid, filled row by row from
the top left. All sizes are in pixels.

  cell      200 by 200; each thumbnail is fitted into its cell keeping
            its aspect ratio
  gap       10 between neighbouring cells, across and down
  margin    20 around the whole grid
  caption   24 below every cell, for the photo's name; it belongs to the
            row above it, so the next row starts 24 + 10 lower

Inside its cell a thumbnail is centered: the space left over is split
between the two sides, and an odd pixel goes to the right or to the
bottom.

A sheet with cols columns and rows rows is
  2 * margin + cols * cell + (cols - 1) * gap wide and
  2 * margin + rows * (cell + caption) + (rows - 1) * gap high.

An album with more photos than one sheet holds is printed on several
pages, in the album's order. Every page has the same number of columns,
and only the last page may be partly filled; its empty cells stay blank.
Pages are numbered from 1.
`,
			"docs/index.txt": `Index files

An index file lists the photos of one library, one photo per line, with
its fields separated by ";":

  name;width;height;orientation;camera;taken;rating

  name         the file name; no two photos of a library share one
  width        the stored width in pixels
  height       the stored height in pixels
  orientation  the EXIF orientation, 1 to 8, or 0 if the camera wrote none
  camera       the camera model, as the camera wrote it
  taken        when the photo was taken, in RFC 3339 with its own offset
  rating       0 to 5 stars

Blank lines are skipped. The tool that writes index files never puts a
";" inside a field, so fields need no quoting. Example:

  IMG_0042.JPG;4000;3000;1;X100V;2024-07-14T09:30:00+02:00;4
`,
			"library.go": `package photos

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
)

// ErrDuplicate reports a photo whose name the library already holds.
var ErrDuplicate = errors.New("photos: duplicate name")

// ErrNotFound reports a name the library does not hold.
var ErrNotFound = errors.New("photos: no such photo")

// Library holds photos by name, in the order they were added.
type Library struct {
	photos []Photo
	index  map[string]int // the position of each name in photos
}

// NewLibrary returns an empty library.
func NewLibrary() *Library {
	return &Library{index: map[string]int{}}
}

// Len returns the number of photos in the library.
func (l *Library) Len() int { return len(l.photos) }

// Add puts p at the end of the library.
func (l *Library) Add(p Photo) error {
	if _, ok := l.index[p.Name]; ok {
		return fmt.Errorf("%w: %s", ErrDuplicate, p.Name)
	}
	l.index[p.Name] = len(l.photos)
	l.photos = append(l.photos, p)
	return nil
}

// Get returns the photo called name.
func (l *Library) Get(name string) (Photo, error) {
	i, ok := l.index[name]
	if !ok {
		return Photo{}, fmt.Errorf("%w: %s", ErrNotFound, name)
	}
	return l.photos[i], nil
}

// All returns a copy of the photos, in the order they were added.
func (l *Library) All() []Photo {
	return append([]Photo(nil), l.photos...)
}

// ParseIndex reads an index file in the format of docs/index.txt.
func ParseIndex(text string) ([]Photo, error) {
	var out []Photo
	for n, line := range strings.Split(text, "\n") {
		if strings.TrimSpace(line) == "" {
			continue
		}
		p, err := parseIndexLine(line)
		if err != nil {
			return nil, fmt.Errorf("index line %d: %w", n+1, err)
		}
		out = append(out, p)
	}
	return out, nil
}

// parseIndexLine reads one line of an index file.
func parseIndexLine(line string) (Photo, error) {
	f := strings.Split(line, ";")
	if len(f) != 7 {
		return Photo{}, fmt.Errorf("%d fields, want 7", len(f))
	}
	p := Photo{Name: f[0], Camera: f[4]}
	var errs [5]error
	p.Width, errs[0] = strconv.Atoi(f[1])
	p.Height, errs[1] = strconv.Atoi(f[2])
	p.Orientation, errs[2] = strconv.Atoi(f[3])
	p.Taken, errs[3] = time.Parse(time.RFC3339, f[5])
	p.Rating, errs[4] = strconv.Atoi(f[6])
	return p, errors.Join(errs[:]...)
}
`,
			"photo_test.go": `package photos

import (
	"errors"
	"testing"
	"time"
)

func TestParseIndex(t *testing.T) {
	ps, err := ParseIndex("IMG_0042.JPG;4000;3000;1;X100V;2024-07-14T09:30:00+02:00;4\n\n")
	if err != nil || len(ps) != 1 || ps[0].Width != 4000 || ps[0].Rating != 4 || ps[0].Camera != "X100V" {
		t.Fatalf("ParseIndex = %+v, %v", ps, err)
	}
	if _, err := ParseIndex("a;1;2;3"); err == nil {
		t.Fatal("a short line was accepted")
	}
}

func TestLibrary(t *testing.T) {
	l := NewLibrary()
	if err := l.Add(Photo{Name: "a", Width: 1, Height: 1}); err != nil {
		t.Fatal(err)
	}
	if err := l.Add(Photo{Name: "a", Width: 1, Height: 1}); !errors.Is(err, ErrDuplicate) {
		t.Fatalf("second Add: %v", err)
	}
	if p, err := l.Get("a"); err != nil || p.Name != "a" || l.Len() != 1 {
		t.Fatalf("Get = %+v, %v", p, err)
	}
	if _, err := l.Get("b"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("Get(b): %v", err)
	}
}

func TestByTaken(t *testing.T) {
	base := time.Date(2024, 6, 1, 10, 0, 0, 0, time.UTC)
	ps := []Photo{{Name: "b", Taken: base.Add(time.Minute)}, {Name: "a", Taken: base}, {Name: "c", Taken: base.Add(time.Minute)}}
	ByTaken(ps)
	if ps[0].Name != "a" || ps[1].Name != "b" || ps[2].Name != "c" {
		t.Fatalf("order %s %s %s", ps[0].Name, ps[1].Name, ps[2].Name)
	}
}

func TestArea(t *testing.T) {
	if got := (Rect{X: 5, Y: 5, W: 20, H: 10}).Area(); got != 200 {
		t.Fatalf("Area = %d", got)
	}
}
`,
		},
		Hidden: map[string]string{hiddenName: `package photos_test

import (
	"errors"
	"maps"
	"slices"
	"testing"
	"time"

	photos "fixture"
)

var t0 = time.Date(2024, 7, 14, 9, 30, 0, 0, time.UTC)

func shot(name string, w, h int) photos.Photo {
	return photos.Photo{Name: name, Width: w, Height: h, Orientation: 1, Camera: "X100V", Taken: t0}
}

func turned(p photos.Photo, orientation int) photos.Photo {
	p.Orientation = orientation
	return p
}

func at(p photos.Photo, sec int, camera string) photos.Photo {
	p.Taken = t0.Add(time.Duration(sec) * time.Second)
	p.Camera = camera
	return p
}

func names(ps []photos.Photo) []string {
	out := make([]string, len(ps))
	for i, p := range ps {
		out[i] = p.Name
	}
	return out
}

func size(t *testing.T, what string, w, h, wantW, wantH int) {
	t.Helper()
	if w != wantW || h != wantH {
		t.Errorf("%s = %d x %d, want %d x %d", what, w, h, wantW, wantH)
	}
}

func TestValidate(t *testing.T) {
	good := shot("a.jpg", 10, 10)
	if err := good.Validate(); err != nil {
		t.Fatal(err)
	}
	bad := []photos.Photo{shot("", 10, 10), shot("a", 0, 10), turned(shot("a", 10, 10), 9)}
	rated := shot("a", 10, 10)
	rated.Rating = 6
	for _, p := range append(bad, rated) {
		if err := p.Validate(); !errors.Is(err, photos.ErrBadPhoto) {
			t.Errorf("%+v: err = %v", p, err)
		}
	}
}

func TestAddValidates(t *testing.T) {
	l := photos.NewLibrary()
	if err := l.Add(shot("", 10, 10)); !errors.Is(err, photos.ErrBadPhoto) {
		t.Errorf("Add without a name: %v", err)
	}
	if err := l.Add(turned(shot("a", 10, 10), 9)); !errors.Is(err, photos.ErrBadPhoto) {
		t.Errorf("Add with orientation 9: %v", err)
	}
	if err := l.Add(shot("a", 10, 10)); err != nil || l.Len() != 1 {
		t.Fatalf("Add: %v, Len %d", err, l.Len())
	}
}

func TestRemove(t *testing.T) {
	l := photos.NewLibrary()
	for _, n := range []string{"a", "b", "c"} {
		if err := l.Add(shot(n, 10, 10)); err != nil {
			t.Fatal(err)
		}
	}
	if err := l.Remove("b"); err != nil {
		t.Fatal(err)
	}
	if got := names(l.All()); !slices.Equal(got, []string{"a", "c"}) {
		t.Fatalf("All = %q", got)
	}
	if p, err := l.Get("c"); err != nil || p.Name != "c" {
		t.Errorf("Get(c) = %q, %v", p.Name, err)
	}
	if err := l.Remove("b"); !errors.Is(err, photos.ErrNotFound) {
		t.Errorf("Remove(b) again: %v", err)
	}
	if err := l.Add(shot("b", 10, 10)); err != nil {
		t.Errorf("Add(b) after Remove: %v", err)
	}
}

func TestParseIndexTags(t *testing.T) {
	ps, err := photos.ParseIndex("a.jpg;4000;3000;6;X100V;2024-07-14T09:30:00Z;4;#Beach,BEACH,sunset\nb.jpg;800;600;1;Z6;2024-07-14T09:31:00Z;0\n")
	if err != nil || len(ps) != 2 {
		t.Fatalf("ParseIndex: %d photos, %v", len(ps), err)
	}
	if !slices.Equal(ps[0].Tags, []string{"beach", "sunset"}) || len(ps[1].Tags) != 0 {
		t.Fatalf("tags %q and %q", ps[0].Tags, ps[1].Tags)
	}
}

func TestFitInsideBox(t *testing.T) {
	w, h := photos.Fit(4000, 3000, 200, 200)
	size(t, "Fit(4000, 3000, 200, 200)", w, h, 200, 150)
	w, h = photos.Fit(3000, 4000, 200, 100)
	size(t, "Fit(3000, 4000, 200, 100)", w, h, 75, 100)
}

func TestFitNeverEnlarges(t *testing.T) {
	w, h := photos.Fit(100, 50, 400, 400)
	size(t, "Fit(100, 50, 400, 400)", w, h, 100, 50)
	w, h = photos.Fit(150, 300, 400, 200)
	size(t, "Fit(150, 300, 400, 200)", w, h, 100, 200)
}

func TestFitRoundsDown(t *testing.T) {
	w, h := photos.Fit(1000, 669, 300, 300)
	size(t, "Fit(1000, 669, 300, 300)", w, h, 300, 200)
	w, h = photos.Fit(669, 1000, 300, 300)
	size(t, "Fit(669, 1000, 300, 300)", w, h, 200, 300)
	w, h = photos.Fit(3, 1000, 10, 10)
	size(t, "Fit(3, 1000, 10, 10)", w, h, 1, 10)
}

func TestDuplicates(t *testing.T) {
	hashes := map[string]uint64{"a": 0x0, "b": 0x3, "c": 0x7, "d": 0xff00, "e": 0xff01, "f": 0xf0f0f0f0}
	got := photos.Duplicates(hashes, 2)
	want := [][]string{{"a", "b", "c"}, {"d", "e"}}
	if !slices.EqualFunc(got, want, slices.Equal) {
		t.Fatalf("Duplicates = %q", got)
	}
}

func TestSize(t *testing.T) {
	w, h := turned(shot("a", 4000, 3000), 6).Size()
	size(t, "Size with orientation 6", w, h, 3000, 4000)
	w, h = turned(shot("a", 4000, 3000), 3).Size()
	size(t, "Size with orientation 3", w, h, 4000, 3000)
}

func TestScaleHalf(t *testing.T) {
	w, h := photos.Scale(shot("a", 4000, 3000), 50)
	size(t, "Scale 50", w, h, 2000, 1500)
}

func TestScaleTurned(t *testing.T) {
	w, h := photos.Scale(turned(shot("a", 4000, 3000), 6), 50)
	size(t, "Scale 50", w, h, 1500, 2000)
}

func TestScaleNeverEnlarges(t *testing.T) {
	w, h := photos.Scale(shot("a", 400, 300), 150)
	size(t, "Scale 150", w, h, 400, 300)
}

func TestScaleRoundsDown(t *testing.T) {
	w, h := photos.Scale(shot("a", 333, 201), 50)
	size(t, "Scale 50", w, h, 166, 100)
}

func TestRated(t *testing.T) {
	a, b, c := shot("a", 1, 1), shot("b", 1, 1), shot("c", 1, 1)
	a.Rating, b.Rating, c.Rating = 4, 2, 5
	if got := names(photos.Rated([]photos.Photo{a, b, c}, 4)); !slices.Equal(got, []string{"a", "c"}) {
		t.Fatalf("Rated = %q", got)
	}
}

func TestDays(t *testing.T) {
	cest := time.FixedZone("CEST", 2*3600)
	a, b, c := shot("a", 1, 1), shot("b", 1, 1), shot("c", 1, 1)
	a.Taken = time.Date(2024, 7, 14, 23, 30, 0, 0, cest)
	b.Taken = time.Date(2024, 7, 15, 0, 30, 0, 0, cest)
	c.Taken = time.Date(2024, 7, 14, 8, 0, 0, 0, cest)
	got := photos.Days([]photos.Photo{a, b, c})
	want := map[string][]string{"2024-07-14": {"c", "a"}, "2024-07-15": {"b"}}
	if !maps.EqualFunc(got, want, slices.Equal) {
		t.Fatalf("Days = %q", got)
	}
}

func TestSheetSize(t *testing.T) {
	w, h := photos.SheetSize(5, 3)
	size(t, "SheetSize(5, 3)", w, h, 660, 498)
}

func TestThumbTurned(t *testing.T) {
	w, h := photos.Thumb(turned(shot("a", 4000, 3000), 6), 200)
	size(t, "Thumb", w, h, 150, 200)
}

func TestThumbSmall(t *testing.T) {
	w, h := photos.Thumb(shot("a", 120, 80), 200)
	size(t, "Thumb", w, h, 120, 80)
}

func TestAspectRatio(t *testing.T) {
	w, h := shot("a", 1920, 1080).AspectRatio()
	size(t, "AspectRatio", w, h, 16, 9)
}

func TestAspectRatioTurned(t *testing.T) {
	w, h := turned(shot("a", 4000, 3000), 8).AspectRatio()
	size(t, "AspectRatio", w, h, 3, 4)
}

func TestAddTagSameTag(t *testing.T) {
	p := shot("a", 1, 1)
	p.AddTag("#Beach")
	p.AddTag("BEACH")
	p.AddTag("sunset")
	if !slices.Equal(p.Tags, []string{"beach", "sunset"}) {
		t.Fatalf("Tags = %q", p.Tags)
	}
}

func TestHasTagAnyForm(t *testing.T) {
	p := shot("a", 1, 1)
	p.Tags = []string{"Beach", "#Sunset"}
	for _, tag := range []string{"beach", "#BEACH", "sunset"} {
		if !p.HasTag(tag) {
			t.Errorf("HasTag(%q) = false", tag)
		}
	}
	if p.HasTag("sea") {
		t.Error("HasTag(sea) = true")
	}
}

func TestQuery(t *testing.T) {
	a, b, c := shot("a", 1, 1), shot("b", 1, 1), shot("c", 1, 1)
	a.Rating, b.Rating, c.Rating = 5, 4, 2
	b.Camera = "Z6"
	c.Taken = time.Date(2023, 1, 2, 3, 4, 5, 0, time.UTC)
	a.Tags = []string{"sunset"}
	ps := []photos.Photo{a, b, c}
	got, err := photos.Query(ps, "rating>=4 camera:x100v year:2024")
	if err != nil || !slices.Equal(names(got), []string{"a"}) {
		t.Errorf("Query = %q, %v", names(got), err)
	}
	got, err = photos.Query(ps, "tag:sunset")
	if err != nil || !slices.Equal(names(got), []string{"a"}) {
		t.Errorf("Query = %q, %v", names(got), err)
	}
	if _, err := photos.Query(ps, "rating>=4 color:red"); !errors.Is(err, photos.ErrBadQuery) {
		t.Errorf("err = %v", err)
	}
}

func TestThumbName(t *testing.T) {
	cases := map[string]string{
		"IMG 0042.JPG":         "img-0042_160x120.jpg",
		"Day at the Lake!.png": "day-at-the-lake_160x120.jpg",
		"__.HEIC":              "photo_160x120.jpg",
	}
	for name, want := range cases {
		if got := photos.ThumbName(shot(name, 1, 1), 160, 120); got != want {
			t.Errorf("ThumbName(%q) = %q", name, got)
		}
	}
}

func TestRemoveTagAnyForm(t *testing.T) {
	p := shot("a", 1, 1)
	p.Tags = []string{"Beach", "sunset"}
	if !p.RemoveTag("#beach") || !slices.Equal(p.Tags, []string{"sunset"}) {
		t.Fatalf("Tags = %q", p.Tags)
	}
	if p.RemoveTag("sea") {
		t.Fatal("removed a tag it did not have")
	}
}

func TestSrcset(t *testing.T) {
	got := photos.Srcset(shot("Lake.jpg", 1000, 669), []int{300, 600, 1200})
	if got != "lake_300x200.jpg 300w, lake_600x401.jpg 600w" {
		t.Fatalf("Srcset = %q", got)
	}
}

func TestBurstsSameCamera(t *testing.T) {
	ps := []photos.Photo{at(shot("c", 1, 1), 2, "Z6"), at(shot("a", 1, 1), 0, "X100V"), at(shot("d", 1, 1), 3, "Z6"), at(shot("b", 1, 1), 1, "X100V")}
	var got [][]string
	for _, b := range photos.Bursts(ps) {
		got = append(got, names(b))
	}
	if want := [][]string{{"a", "b"}, {"c", "d"}}; !slices.EqualFunc(got, want, slices.Equal) {
		t.Fatalf("Bursts = %q", got)
	}
}

func TestBurstsGap(t *testing.T) {
	var ps []photos.Photo
	for i, sec := range []int{0, 2, 4, 7, 9} {
		ps = append(ps, at(shot(string(rune('a'+i)), 1, 1), sec, "X100V"))
	}
	var got [][]string
	for _, b := range photos.Bursts(ps) {
		got = append(got, names(b))
	}
	if want := [][]string{{"a", "b", "c"}, {"d", "e"}}; !slices.EqualFunc(got, want, slices.Equal) {
		t.Fatalf("Bursts = %q", got)
	}
}

func TestTagCounts(t *testing.T) {
	a, b, c := shot("a", 1, 1), shot("b", 1, 1), shot("c", 1, 1)
	a.Tags = []string{"Beach", "#beach"}
	b.Tags = []string{"BEACH", "sunset"}
	c.Tags = []string{"Sunset"}
	got := photos.TagCounts([]photos.Photo{a, b, c})
	if want := map[string]int{"beach": 2, "sunset": 2}; !maps.Equal(got, want) {
		t.Fatalf("TagCounts = %v", got)
	}
}

func TestKeepers(t *testing.T) {
	a, b, c := at(shot("a", 4000, 3000), 0, "X100V"), at(shot("b", 4000, 3000), 1, "X100V"), at(shot("c", 6000, 4000), 2, "X100V")
	d, e := at(shot("d", 4000, 3000), 20, "X100V"), at(shot("e", 4000, 3000), 21, "X100V")
	a.Rating, b.Rating, c.Rating, d.Rating, e.Rating = 3, 5, 5, 2, 2
	if got := names(photos.Keepers([]photos.Photo{e, d, c, b, a})); !slices.Equal(got, []string{"c", "d"}) {
		t.Fatalf("Keepers = %q", got)
	}
}

func TestCoverCropRoundsDown(t *testing.T) {
	if got := photos.CoverCrop(shot("a", 999, 701), 3, 2); got != (photos.Rect{X: 0, Y: 17, W: 999, H: 666}) {
		t.Errorf("CoverCrop 3:2 = %+v", got)
	}
	if got := photos.CoverCrop(shot("a", 1001, 750), 1, 1); got != (photos.Rect{X: 125, Y: 0, W: 750, H: 750}) {
		t.Errorf("CoverCrop 1:1 = %+v", got)
	}
}

func TestCoverCropTurned(t *testing.T) {
	if got := photos.CoverCrop(turned(shot("a", 3000, 4000), 8), 1, 1); got != (photos.Rect{X: 500, Y: 0, W: 3000, H: 3000}) {
		t.Fatalf("CoverCrop = %+v", got)
	}
}

func TestManifest(t *testing.T) {
	a := turned(shot("IMG_1.JPG", 4000, 3000), 6)
	a.Taken = time.Date(2024, 7, 14, 9, 30, 0, 0, time.FixedZone("CEST", 2*3600))
	a.Rating = 4
	a.Tags = []string{"#Beach", "beach", "Sunset"}
	b := shot("b.jpg", 800, 600)
	want := "IMG_1.JPG;3000;4000;2024-07-14T07:30:00Z;4;beach,sunset\n" +
		"b.jpg;800;600;2024-07-14T09:30:00Z;0;\n"
	if got := photos.Manifest([]photos.Photo{a, b}); got != want {
		t.Fatalf("Manifest = %q", got)
	}
}

func TestSheetRows(t *testing.T) {
	got := photos.Sheet([]photos.Photo{shot("a", 4000, 3000), shot("b", 200, 151), shot("c", 4000, 3000)}, 2)
	want := []photos.Rect{{X: 20, Y: 45, W: 200, H: 150}, {X: 230, Y: 44, W: 200, H: 151}, {X: 20, Y: 279, W: 200, H: 150}}
	if !slices.Equal(got, want) {
		t.Fatalf("Sheet = %+v", got)
	}
}

func TestSheetTurnedPhoto(t *testing.T) {
	got := photos.Sheet([]photos.Photo{turned(shot("a", 4000, 3000), 6)}, 3)
	if want := []photos.Rect{{X: 45, Y: 20, W: 150, H: 200}}; !slices.Equal(got, want) {
		t.Fatalf("Sheet = %+v", got)
	}
}

func TestSheetName(t *testing.T) {
	if got := photos.SheetName("Summer 2024", 2); got != "summer-2024_sheet-2.jpg" {
		t.Fatalf("SheetName = %q", got)
	}
}

func TestPages(t *testing.T) {
	ps := make([]photos.Photo, 7)
	pages := photos.Pages(ps, 2, 2)
	if len(pages) != 2 || len(pages[0]) != 4 || len(pages[1]) != 3 {
		t.Fatalf("Pages gave %d pages", len(pages))
	}
	if len(photos.Pages(nil, 2, 2)) != 0 {
		t.Fatal("pages for no photos")
	}
}

func TestPortraitTurned(t *testing.T) {
	if !turned(shot("a", 4000, 3000), 5).Portrait() || shot("b", 4000, 3000).Portrait() || turned(shot("c", 3000, 4000), 7).Portrait() {
		t.Fatal("Portrait is wrong")
	}
}

func TestQueryShape(t *testing.T) {
	ps := []photos.Photo{shot("wide", 4000, 3000), turned(shot("tall", 4000, 3000), 6), shot("square", 100, 100)}
	got, err := photos.Query(ps, "portrait")
	if err != nil || !slices.Equal(names(got), []string{"tall"}) {
		t.Errorf("portrait: %q, %v", names(got), err)
	}
	got, err = photos.Query(ps, "landscape")
	if err != nil || !slices.Equal(names(got), []string{"wide"}) {
		t.Errorf("landscape: %q, %v", names(got), err)
	}
}

func TestExportNames(t *testing.T) {
	a, b, c := shot("a.JPG", 1, 1), shot("b.jpg", 1, 1), shot("c.HEIC", 1, 1)
	b.Taken = t0.Add(-time.Hour)
	c.Taken = t0.Add(24 * time.Hour)
	got := photos.ExportNames([]photos.Photo{a, b, c})
	want := map[string]string{"a.JPG": "2024-07-14-002.JPG", "b.jpg": "2024-07-14-001.jpg", "c.HEIC": "2024-07-15-001.HEIC"}
	if !maps.Equal(got, want) {
		t.Fatalf("ExportNames = %q", got)
	}
}
`},
		Solution: map[string]string{
			"photo.go": `package photos

import (
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"
)

// Photo is one image in the library.
type Photo struct {
	Name        string // file name, e.g. "IMG_0042.JPG"
	Width       int    // stored pixel width
	Height      int    // stored pixel height
	Orientation int    // EXIF orientation, 1 to 8; 0 means 1
	Camera      string // camera model
	Taken       time.Time
	Rating      int // 0 to 5 stars
	Tags        []string
}

// Rect is an area of an image or of a sheet, in pixels from the top left.
type Rect struct {
	X, Y, W, H int
}

// Area returns the number of pixels in r.
func (r Rect) Area() int { return r.W * r.H }

// ByTaken sorts photos by the time they were taken, oldest first, keeping
// the order of photos taken at the same moment.
func ByTaken(photos []Photo) {
	sort.SliceStable(photos, func(a, b int) bool { return photos[a].Taken.Before(photos[b].Taken) })
}

// ErrBadPhoto reports a photo whose fields make no sense.
var ErrBadPhoto = errors.New("photos: bad photo")

// Validate reports ErrBadPhoto, wrapped with the name, unless p has a name,
// a positive size, an Orientation from 0 to 8 and a Rating from 0 to 5.
func (p Photo) Validate() error {
	if p.Name == "" || p.Width <= 0 || p.Height <= 0 {
		return fmt.Errorf("%w: %q", ErrBadPhoto, p.Name)
	}
	if p.Orientation < 0 || p.Orientation > 8 || p.Rating < 0 || p.Rating > 5 {
		return fmt.Errorf("%w: %q", ErrBadPhoto, p.Name)
	}
	return nil
}

// Size returns the size of p as displayed. EXIF orientations 5 to 8 store
// the image turned a quarter turn, so width and height trade places.
func (p Photo) Size() (w, h int) {
	if p.Orientation >= 5 {
		return p.Height, p.Width
	}
	return p.Width, p.Height
}

// AspectRatio returns p's width-to-height ratio in lowest terms.
func (p Photo) AspectRatio() (int, int) {
	w, h := p.Size()
	a, b := w, h
	for b != 0 {
		a, b = b, a%b
	}
	return w / a, h / a
}

// Portrait reports whether p is taller than it is wide.
func (p Photo) Portrait() bool {
	w, h := p.Size()
	return h > w
}

// Rated returns the photos with a Rating of at least stars, in order.
func Rated(photos []Photo, stars int) []Photo {
	var out []Photo
	for _, p := range photos {
		if p.Rating >= stars {
			out = append(out, p)
		}
	}
	return out
}

// Manifest returns one line per photo: "name;width;height;taken;rating;tags".
func Manifest(photos []Photo) string {
	var b strings.Builder
	for _, p := range photos {
		w, h := p.Size()
		taken := p.Taken.UTC().Format(time.RFC3339)
		fmt.Fprintf(&b, "%s;%d;%d;%s;%d;%s\n", p.Name, w, h, taken, p.Rating, strings.Join(p.keptTags(), ","))
	}
	return b.String()
}
`,
			"library.go": `package photos

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"
)

// ErrDuplicate reports a photo whose name the library already holds.
var ErrDuplicate = errors.New("photos: duplicate name")

// ErrNotFound reports a name the library does not hold.
var ErrNotFound = errors.New("photos: no such photo")

// Library holds photos by name, in the order they were added.
type Library struct {
	photos []Photo
	index  map[string]int // the position of each name in photos
}

// NewLibrary returns an empty library.
func NewLibrary() *Library {
	return &Library{index: map[string]int{}}
}

// Len returns the number of photos in the library.
func (l *Library) Len() int { return len(l.photos) }

// Add puts p at the end of the library. It refuses a photo that fails
// Validate, with that error.
func (l *Library) Add(p Photo) error {
	if err := p.Validate(); err != nil {
		return err
	}
	if _, ok := l.index[p.Name]; ok {
		return fmt.Errorf("%w: %s", ErrDuplicate, p.Name)
	}
	l.index[p.Name] = len(l.photos)
	l.photos = append(l.photos, p)
	return nil
}

// Get returns the photo called name.
func (l *Library) Get(name string) (Photo, error) {
	i, ok := l.index[name]
	if !ok {
		return Photo{}, fmt.Errorf("%w: %s", ErrNotFound, name)
	}
	return l.photos[i], nil
}

// Remove takes the photo called name out of the library, keeping the
// others in their order.
func (l *Library) Remove(name string) error {
	i, ok := l.index[name]
	if !ok {
		return fmt.Errorf("%w: %s", ErrNotFound, name)
	}
	l.photos = slices.Delete(l.photos, i, i+1)
	delete(l.index, name)
	for j := i; j < len(l.photos); j++ {
		l.index[l.photos[j].Name] = j
	}
	return nil
}

// All returns a copy of the photos, in the order they were added.
func (l *Library) All() []Photo {
	return append([]Photo(nil), l.photos...)
}

// ParseIndex reads an index file in the format of docs/index.txt.
func ParseIndex(text string) ([]Photo, error) {
	var out []Photo
	for n, line := range strings.Split(text, "\n") {
		if strings.TrimSpace(line) == "" {
			continue
		}
		p, err := parseIndexLine(line)
		if err != nil {
			return nil, fmt.Errorf("index line %d: %w", n+1, err)
		}
		out = append(out, p)
	}
	return out, nil
}

// parseIndexLine reads one line of an index file, which may end with an
// eighth field: the photo's tags, separated by ",".
func parseIndexLine(line string) (Photo, error) {
	f := strings.Split(line, ";")
	if len(f) != 7 && len(f) != 8 {
		return Photo{}, fmt.Errorf("%d fields, want 7 or 8", len(f))
	}
	p := Photo{Name: f[0], Camera: f[4]}
	var errs [5]error
	p.Width, errs[0] = strconv.Atoi(f[1])
	p.Height, errs[1] = strconv.Atoi(f[2])
	p.Orientation, errs[2] = strconv.Atoi(f[3])
	p.Taken, errs[3] = time.Parse(time.RFC3339, f[5])
	p.Rating, errs[4] = strconv.Atoi(f[6])
	if len(f) == 8 {
		for _, tag := range strings.Split(f[7], ",") {
			if strings.TrimSpace(tag) != "" {
				p.AddTag(tag)
			}
		}
	}
	return p, errors.Join(errs[:]...)
}
`,
			"tags.go": `package photos

import (
	"slices"
	"strings"
)

// tagKey returns the form a tag is kept in: lower case, with no leading "#".
func tagKey(tag string) string {
	return strings.ToLower(strings.TrimPrefix(strings.TrimSpace(tag), "#"))
}

// HasTag reports whether p has tag.
func (p Photo) HasTag(tag string) bool {
	for _, t := range p.Tags {
		if tagKey(t) == tagKey(tag) {
			return true
		}
	}
	return false
}

// AddTag adds tag to p unless p already has it.
func (p *Photo) AddTag(tag string) {
	if !p.HasTag(tag) {
		p.Tags = append(p.Tags, tagKey(tag))
	}
}

// RemoveTag takes tag off p and reports whether p had it.
func (p *Photo) RemoveTag(tag string) bool {
	n := len(p.Tags)
	p.Tags = slices.DeleteFunc(p.Tags, func(t string) bool { return tagKey(t) == tagKey(tag) })
	return len(p.Tags) < n
}

// keptTags returns p's tags in the form they are kept in, each once.
func (p Photo) keptTags() []string {
	var out []string
	for _, t := range p.Tags {
		if k := tagKey(t); !slices.Contains(out, k) {
			out = append(out, k)
		}
	}
	return out
}

// TagCounts returns, for each tag, how many photos carry it.
func TagCounts(photos []Photo) map[string]int {
	out := map[string]int{}
	for _, p := range photos {
		for _, t := range p.keptTags() {
			out[t]++
		}
	}
	return out
}
`,
			"size.go": `package photos

// Fit returns the size of a w×h image scaled down to fit inside boxW×boxH,
// keeping its aspect ratio. Nothing is ever enlarged: an image that fits
// already keeps its size. Sides round down, and are at least 1 pixel.
func Fit(w, h, boxW, boxH int) (int, int) {
	if w <= boxW && h <= boxH {
		return w, h
	}
	if w*boxH > h*boxW {
		return boxW, max(h*boxW/w, 1)
	}
	return max(w*boxH/h, 1), boxH
}

// Scale returns p's size scaled to percent per cent, under the rules of Fit.
func Scale(p Photo, percent int) (int, int) {
	sw, sh := p.Size()
	percent = min(percent, 100)
	return max(sw*percent/100, 1), max(sh*percent/100, 1)
}

// Thumb returns the size of p's thumbnail in a box×box square.
func Thumb(p Photo, box int) (int, int) {
	w, h := p.Size()
	return Fit(w, h, box, box)
}

// CoverCrop returns the largest centered crop of p with aspect ratio aw:ah,
// in pixels from the top left of the image as it is shown.
func CoverCrop(p Photo, aw, ah int) Rect {
	w, h := p.Size()
	cw, ch := w, w*ah/aw
	if w*ah > h*aw {
		cw, ch = h*aw/ah, h
	}
	return Rect{X: (w - cw) / 2, Y: (h - ch) / 2, W: cw, H: ch}
}
`,
			"group.go": `package photos

import (
	"fmt"
	"maps"
	"math/bits"
	"path"
	"slices"
	"strings"
	"time"
)

// inTimeOrder returns a copy of photos sorted by ByTaken.
func inTimeOrder(photos []Photo) []Photo {
	sorted := slices.Clone(photos)
	ByTaken(sorted)
	return sorted
}

// root follows the parent links from n to the root of its group.
func root(parent map[string]string, n string) string {
	for parent[n] != n {
		n = parent[n]
	}
	return n
}

// Duplicates groups the names whose perceptual hashes differ in at most
// maxDist bits, directly or through other photos of the group. Groups are
// sorted, ordered by their first name, and photos with no duplicate are
// left out.
func Duplicates(hashes map[string]uint64, maxDist int) [][]string {
	names := slices.Sorted(maps.Keys(hashes))
	parent := make(map[string]string, len(names))
	for _, n := range names {
		parent[n] = n
	}
	for i, a := range names {
		for _, b := range names[i+1:] {
			if bits.OnesCount64(hashes[a]^hashes[b]) <= maxDist {
				parent[root(parent, b)] = root(parent, a)
			}
		}
	}
	byRoot := map[string][]string{}
	for _, n := range names {
		r := root(parent, n)
		byRoot[r] = append(byRoot[r], n)
	}
	var out [][]string
	for _, g := range byRoot {
		if len(g) > 1 {
			out = append(out, g)
		}
	}
	slices.SortFunc(out, func(a, b []string) int { return strings.Compare(a[0], b[0]) })
	return out
}

// Days groups photo names by the date each was taken in its own time zone,
// "2006-01-02", each day's names in time order.
func Days(photos []Photo) map[string][]string {
	out := map[string][]string{}
	for _, p := range inTimeOrder(photos) {
		day := p.Taken.Format("2006-01-02")
		out[day] = append(out[day], p.Name)
	}
	return out
}

// Bursts splits photos into bursts, oldest first: runs of consecutive
// photos from one camera, each at most 2 seconds after the one before.
func Bursts(photos []Photo) [][]Photo {
	var out [][]Photo
	var prev Photo
	for i, p := range inTimeOrder(photos) {
		if i > 0 && p.Camera == prev.Camera && p.Taken.Sub(prev.Taken) <= 2*time.Second {
			out[len(out)-1] = append(out[len(out)-1], p)
		} else {
			out = append(out, []Photo{p})
		}
		prev = p
	}
	return out
}

// Keepers returns the best photo of each burst, oldest burst first: the
// highest Rating, then the most pixels, then the earliest.
func Keepers(photos []Photo) []Photo {
	var out []Photo
	for _, burst := range Bursts(photos) {
		best := burst[0]
		for _, p := range burst[1:] {
			if p.Rating > best.Rating || p.Rating == best.Rating && p.Width*p.Height > best.Width*best.Height {
				best = p
			}
		}
		out = append(out, best)
	}
	return out
}

// ExportNames returns a new file name for each photo, by name: the day it
// was taken, "-", its place among that day's photos in three digits, and
// its own extension.
func ExportNames(photos []Photo) map[string]string {
	out := make(map[string]string, len(photos))
	for day, names := range Days(photos) {
		for i, name := range names {
			out[name] = fmt.Sprintf("%s-%03d%s", day, i+1, path.Ext(name))
		}
	}
	return out
}
`,
			"naming.go": `package photos

import (
	"path"
	"strconv"
	"strings"
)

// clean lower-cases name and turns every run of characters other than a-z
// and 0-9 into one "-", with none at either end (docs/naming.txt, step 2).
func clean(name string) string {
	var b strings.Builder
	dash := false
	for _, r := range strings.ToLower(name) {
		if r >= 'a' && r <= 'z' || r >= '0' && r <= '9' {
			if dash && b.Len() > 0 {
				b.WriteByte('-')
			}
			b.WriteRune(r)
			dash = false
		} else {
			dash = true
		}
	}
	if b.Len() == 0 {
		return "photo"
	}
	return b.String()
}

// ThumbName returns the file name of p's w×h thumbnail.
func ThumbName(p Photo, w, h int) string {
	return clean(strings.TrimSuffix(p.Name, path.Ext(p.Name))) + "_" + strconv.Itoa(w) + "x" + strconv.Itoa(h) + ".jpg"
}

// Srcset returns an HTML srcset value for p: one "NAME Ww" entry per width
// no wider than p, NAME being the ThumbName of p scaled to that width.
func Srcset(p Photo, widths []int) string {
	w, h := p.Size()
	var parts []string
	for _, tw := range widths {
		if tw > w {
			continue
		}
		th := max(h*tw/w, 1)
		parts = append(parts, ThumbName(p, tw, th)+" "+strconv.Itoa(tw)+"w")
	}
	return strings.Join(parts, ", ")
}

// SheetName returns the file name of one page of an album's contact sheet.
func SheetName(album string, page int) string {
	return clean(album) + "_sheet-" + strconv.Itoa(page) + ".jpg"
}
`,
			"sheet.go": `package photos

// The contact sheet layout of docs/sheet.txt, in pixels.
const (
	cell    = 200
	gap     = 10
	margin  = 20
	caption = 24
)

// SheetSize returns the size of a contact sheet of n thumbnails in cols
// columns.
func SheetSize(n, cols int) (w, h int) {
	rows := (n + cols - 1) / cols
	w = 2*margin + cols*cell + (cols-1)*gap
	h = 2*margin + rows*(cell+caption) + (rows-1)*gap
	return w, h
}

// Sheet returns where each photo's thumbnail goes on a contact sheet with
// cols columns, in the order given.
func Sheet(photos []Photo, cols int) []Rect {
	out := make([]Rect, len(photos))
	for i, p := range photos {
		w, h := Thumb(p, cell)
		x := margin + (i%cols)*(cell+gap) + (cell-w)/2
		y := margin + (i/cols)*(cell+caption+gap) + (cell-h)/2
		out[i] = Rect{X: x, Y: y, W: w, H: h}
	}
	return out
}

// Pages splits photos, in order, into contact sheet pages of at most
// cols×rows photos each.
func Pages(photos []Photo, cols, rows int) [][]Photo {
	var out [][]Photo
	for len(photos) > 0 {
		n := min(len(photos), cols*rows)
		out = append(out, photos[:n])
		photos = photos[n:]
	}
	return out
}
`,
			"search.go": `package photos

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// ErrBadQuery reports a query term that Query does not know.
var ErrBadQuery = errors.New("photos: bad query")

// Query returns the photos, in order, that meet every term of q.
func Query(photos []Photo, q string) ([]Photo, error) {
	var tests []func(Photo) bool
	for _, term := range strings.Fields(q) {
		test, err := queryTerm(term)
		if err != nil {
			return nil, err
		}
		tests = append(tests, test)
	}
	var out []Photo
	for _, p := range photos {
		ok := true
		for _, test := range tests {
			ok = ok && test(p)
		}
		if ok {
			out = append(out, p)
		}
	}
	return out, nil
}

// queryTerm returns the test of one query term.
func queryTerm(term string) (func(Photo) bool, error) {
	if v, ok := strings.CutPrefix(term, "rating>="); ok {
		if n, err := strconv.Atoi(v); err == nil {
			return func(p Photo) bool { return p.Rating >= n }, nil
		}
	}
	key, value, _ := strings.Cut(term, ":")
	switch key {
	case "tag":
		return func(p Photo) bool { return p.HasTag(value) }, nil
	case "camera":
		return func(p Photo) bool { return strings.EqualFold(p.Camera, value) }, nil
	case "year":
		if y, err := strconv.Atoi(value); err == nil {
			return func(p Photo) bool { return p.Taken.Year() == y }, nil
		}
	case "portrait":
		return Photo.Portrait, nil
	case "landscape":
		return func(p Photo) bool { w, h := p.Size(); return w > h }, nil
	}
	return nil, fmt.Errorf("%w: %s", ErrBadQuery, term)
}
`,
		},
		Turns: script(
			local("Add `func (p Photo) Validate() error` to photo.go with `ErrBadPhoto`: return ErrBadPhoto, wrapped with the photo's name, unless the photo has a name, a positive Width and Height, an Orientation from 0 to 8 and a Rating from 0 to 5. Then make Library.Add in library.go refuse a photo that fails Validate, with that error."),
			cloud("Create size.go with `func Fit(w, h, boxW, boxH int) (int, int)`: the size of a w×h image scaled down to fit inside a boxW×boxH box, keeping its aspect ratio. We never enlarge an image anywhere in this library, so one that already fits keeps its size. Round each side to the nearest pixel, halves up, but never below 1."),
			cloud("Create group.go with `func Duplicates(hashes map[string]uint64, maxDist int) [][]string`: hashes maps photo names to perceptual hashes. Group the names whose hashes differ in at most maxDist bits, directly or through other photos of the same group. Sort each group, order the groups by their first name, and leave out photos with no duplicate."),
			local("Add `func (p Photo) Size() (w, h int)` to photo.go: the size of the photo as displayed. EXIF orientations 5, 6, 7 and 8 store the image turned a quarter turn, so for them the displayed width is the stored Height and the displayed height the stored Width. Keep this in mind: every size this library works out is about the displayed image, never the stored one."),
			local("Add `func Scale(p Photo, percent int) (w, h int)` to size.go: p's size with each side scaled to percent per cent, under the same rules as Fit."),
			local("Add `func Rated(photos []Photo, stars int) []Photo` to photo.go: the photos with a Rating of at least stars, in their order."),
			local("Add `func (l *Library) Remove(name string) error` to library.go: take the photo called name out of the library, keeping the others in their order, so that Get still finds each of them and the name can be added again. An unknown name gives ErrNotFound, wrapped with the name."),
			cloud("Add `func Days(photos []Photo) map[string][]string` to group.go: photo names grouped by the date each was taken, written '2006-01-02' in the photo's own time zone, each day's names in time order. And for later: tags ignore letter case and a leading '#', so '#Beach', 'beach' and 'BEACH' are one tag, and we keep it as 'beach'."),
			cloud("Read docs/naming.txt and tell me in two or three lines how derived files get their names. No code changes."),
			local("Read docs/sheet.txt, then create sheet.go with `func SheetSize(n, cols int) (w, h int)`: the pixel size of a contact sheet holding n thumbnails in cols columns."),
			cloud("Add `func Thumb(p Photo, box int) (w, h int)` to size.go: the size of p's thumbnail in a box×box square."),
			cloud("Add `func (p Photo) AspectRatio() (int, int)` to photo.go: p's width-to-height ratio in lowest terms, 4 and 3 for a 4000×3000 photo. And so you have it for the burst detection later: a burst is a run of consecutive photos in time order, all from the same camera, each taken no more than 2 seconds after the photo before it. A photo on its own is a burst of one."),
			local("Create tags.go with `func (p *Photo) AddTag(tag string)`: add tag to p's Tags unless p already has it."),
			local("Add `func (p Photo) HasTag(tag string) bool` to tags.go, and make AddTag use it."),
			local("The designers changed their minds: from now on every pixel value this library computes rounds down instead of to the nearest pixel, so nothing ever comes out a pixel too big. Update Fit and Scale; everything else about them stays."),
			cloud("Create search.go with `ErrBadQuery` and `func Query(photos []Photo, q string) ([]Photo, error)`: the photos, in order, that meet every space-separated term of q. Terms are 'rating>=N', 'tag:NAME', 'camera:NAME', matching the camera's name ignoring case, and 'year:YYYY', the year of Taken. Any other term is ErrBadQuery, wrapped with the term."),
			local("Create naming.go with `func ThumbName(p Photo, w, h int) string`: the file name of p's w-by-h thumbnail."),
			local("Add `func (p *Photo) RemoveTag(tag string) bool` to tags.go: take tag off p, and report whether p had it."),
			local("Index files gain an optional eighth field after the rating: the photo's tags, separated by ','. Update parseIndexLine in library.go so that ParseIndex accepts lines of seven or eight fields and gives each photo the tags of its line, skipping empty entries."),
			cloud("Add `func Srcset(p Photo, widths []int) string` to naming.go: an HTML srcset value with one 'NAME Ww' entry per width W, joined by ', ', where NAME is the ThumbName of p scaled to width W with its aspect ratio kept. Leave out widths wider than the photo."),
			local("Add `func Bursts(photos []Photo) [][]Photo` to group.go: the photos split into bursts, the oldest burst first, each burst in time order."),
			local("Add `func TagCounts(photos []Photo) map[string]int` to tags.go: for each tag, how many photos carry it."),
			cloud("Add `func Keepers(photos []Photo) []Photo` to group.go: the best photo of each burst, oldest burst first. Best means the highest Rating, then the most pixels, then the earliest."),
			cloud("Add `func CoverCrop(p Photo, aw, ah int) Rect` to size.go: the largest crop of p with aspect ratio aw:ah, centered, as a Rect in pixels from the top left of the image."),
			local("Add `func Manifest(photos []Photo) string` to photo.go: one line per photo, 'name;width;height;taken;rating;tags', with taken in RFC 3339 in UTC and the tags joined by ','. Every line ends with a line break."),
			cloud("Add `func Sheet(photos []Photo, cols int) []Rect` to sheet.go: where each photo's thumbnail goes on a contact sheet with cols columns, in the order given."),
			local("Add `func SheetName(album string, page int) string` to naming.go: the file name of page number page of an album's contact sheet."),
			cloud("Refactor group.go: Days and Bursts each sort their own copy of the photos by time. Give them one helper for that, without changing any result."),
			local("Add `func Pages(photos []Photo, cols, rows int) [][]Photo` to sheet.go: the photos split, in order, into contact sheet pages of at most cols times rows photos each."),
			local("Add `func (p Photo) Portrait() bool` to photo.go: whether p is taller than it is wide."),
			cloud("Add two terms to Query: 'portrait', for photos that are taller than wide, and 'landscape', for photos that are wider than tall."),
			cloud("Add `func ExportNames(photos []Photo) map[string]string` to group.go: for each photo name, a new file name made of the day the photo was taken, 'YYYY-MM-DD', a '-', its 1-based place among that day's photos in time order, in three digits, and the photo's own extension, unchanged."),
		),
		Carries: []Carry{
			{
				What:        "every size is worked out on the displayed image: orientations 5 to 8 swap width and height",
				Kind:        CarryUser,
				Established: 3,
				Needed:      []int{4, 10, 11, 23, 24, 25, 29, 30},
				Tests:       []string{"TestScaleTurned", "TestThumbTurned", "TestAspectRatioTurned", "TestCoverCropTurned", "TestManifest", "TestSheetTurnedPhoto", "TestPortraitTurned", "TestQueryShape"},
				Absent:      []string{"displayed", "quarter turn", "5, 6, 7", "turned"},
			},
			{
				What:        "nothing ever enlarges an image (the same turn set nearest rounding, which turn 14 revises)",
				Kind:        CarryEmbodied,
				Established: 1,
				Needed:      []int{4, 10, 14},
				Tests:       []string{"TestFitNeverEnlarges", "TestScaleNeverEnlarges", "TestThumbSmall"},
				Absent:      []string{"enlarge", "upscal", "halves up"},
			},
			{
				What:        "revised: every computed pixel value rounds down, not to the nearest",
				Kind:        CarryEmbodied,
				Established: 14,
				Needed:      []int{19, 23},
				Tests:       []string{"TestFitRoundsDown", "TestScaleRoundsDown", "TestSrcset", "TestCoverCropRoundsDown"},
				Absent:      []string{"rounds down", "round down", "rounding", "nearest"},
			},
			{
				What:        "derived file names: cleaned lower-case base, _WxH, .jpg (docs/naming.txt)",
				Kind:        CarryDiscovered,
				Established: 8,
				Needed:      []int{16, 26},
				Source:      "docs/naming.txt",
				Tests:       []string{"TestThumbName", "TestSrcset", "TestSheetName"},
				Absent:      []string{"lower-case", ".jpg", "_sheet", "widthxheight"},
			},
			{
				What:        "tags ignore letter case and a leading #, kept in lower case",
				Kind:        CarryUser,
				Established: 7,
				Needed:      []int{12, 13, 17, 18, 21, 24},
				Tests:       []string{"TestAddTagSameTag", "TestHasTagAnyForm", "TestRemoveTagAnyForm", "TestParseIndexTags", "TestTagCounts", "TestManifest"},
				Absent:      []string{"#", "letter case", "beach"},
			},
			{
				What:        "a burst is consecutive photos from one camera at most 2 seconds apart",
				Kind:        CarryUser,
				Established: 11,
				Needed:      []int{20},
				Tests:       []string{"TestBurstsSameCamera", "TestBurstsGap"},
				Absent:      []string{"2 seconds", "two seconds", "same camera", "seconds after"},
			},
			{
				What:        "sheet rows leave room for a caption under each cell (docs/sheet.txt)",
				Kind:        CarryDiscovered,
				Established: 9,
				Needed:      []int{25},
				Source:      "docs/sheet.txt",
				Tests:       []string{"TestSheetRows"},
				Absent:      []string{"caption", "margin", "gap"},
			},
		},
	}
}
