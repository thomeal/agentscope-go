package s2

func long3A03() Task {
	return Task{
		ID:     "s2-long3-a03-course-registration",
		Set:    "long",
		System: system("the course registration back end of a community college"),
		Files: map[string]string{
			"go.mod": goMod,
			"catalog.go": `package registrar

// Meeting is one weekly meeting pattern of a section. Days holds the
// letters of the days it meets, from M T W R F (R is Thursday); Start and
// End are minutes after midnight, and the meeting runs up to End.
type Meeting struct {
	Days  string
	Start int
	End   int
}

// Course is one course section offered this term. Codes look like MATH101.
type Course struct {
	Code     string
	Title    string
	Credits  int
	Campus   string
	Capacity int
	Meets    []Meeting
	Prereqs  []string
	Lab      bool
}
`,
			"docs/academic-policy.md": `# Academic policy: registration excerpts

These are the parts of the college's academic policy that registration
software has to follow. The full policy is in the student handbook.

## Grades

Letter grades are A, A-, B+, B, B-, C+, C, C-, D and F. Courses taken
pass/fail record P or F. W marks a course the student withdrew from, and
I an incomplete.

## Prerequisites

A prerequisite is satisfied by a final grade of C or better, or by P.
C-, D, F, W and I never satisfy a prerequisite, and neither does a course
the student has not taken.

## Credit load

A student may be enrolled in at most 18 credits in a term. A student on
academic probation may be enrolled in at most 12.

## Dropping a course

Up to and including week 2 of term, a dropped course leaves no record.
From week 3 to week 10 the course stays on the student's record with the
grade W. After week 10 a course can no longer be dropped.

## Holds

A student with a hold on their account (unpaid fees, missing documents)
may not enrol in anything until the hold is lifted.

## Refunds

A student who drops a course in week 1 or 2 gets back everything they were
charged for it, laboratory charges included. In weeks 3 and 4 they get half of it
back. From week 5 on nothing is refunded.
`,
			"docs/catalog-format.txt": `Course catalog export
=====================

The timetabling office exports one course section per line, with eight
fields separated by semicolons:

    <code>;<title>;<credits>;<campus>;<capacity>;<meetings>;<prereqs>;<flags>

    code      course code, e.g. MATH101
    title     free text without semicolons
    credits   a positive integer
    campus    NORTH or SOUTH
    capacity  seats in the section, a positive integer
    meetings  one or more meeting patterns joined with "+", each as
              <days> <hh:mm>-<hh:mm>, days from the letters M T W R F
              (R is Thursday), e.g. "MWF 09:00-09:50+R 14:00-15:50"
    prereqs   course codes separated by commas; empty when there are none
    flags     "lab" for a course with a laboratory component, else empty

Spaces around fields are not significant. Any line that does not follow
this format is rejected.

Example:

    MATH201;Calculus II;4;NORTH;30;MWF 09:00-09:50+R 08:00-08:50;MATH101;
    ART210;Studio Drawing;3;SOUTH;16;TR 13:00-14:50;ART110;lab
`,
			"docs/roster-format.txt": `Class roster export
===================

Instructors receive a roster for each section as plain text. Every line
ends with a newline.

    ROSTER <code> <title>
    <student id>;<family name>, <given name>
    ...
    COUNT <number of students listed>

One line per student enrolled in the section. A section with nobody in it
is just the first and last lines, with COUNT 0.
`,
			"docs/timetable-format.txt": `Student timetable export
========================

Students see their week as plain text, one line per weekly meeting of each
course they are enrolled in:

    <day> <hh:mm>-<hh:mm> <code> <campus>

A course that meets on several days gives one line per day. Lines are
ordered by day of the week (M, T, W, R, F), then by start time, then by
course code. Times are 24-hour and zero padded. Every line ends with a
newline; a student with no courses gets an empty timetable.

Example:

    M 09:00-09:50 MATH101 NORTH
    T 13:00-14:50 ART210 SOUTH
`,
			"notes/registrar-notes.md": `# Registrar's office notes

This package is the start of the new registration back end for the
community college. It holds this term's sections and students and decides
whether an enrolment request can be accepted.

Registration runs over several days; day numbers start at 1 on the first
day registration opens. Terms are numbered in weeks from 1.

Student IDs look like S1042. Course codes are a subject and a number,
MATH101 or HIST110; people type them in all sorts of ways, and the catalog
export is the authoritative spelling.

The office wants, roughly in order: reading the catalog export, the
enrolment checks the academic policy requires, timetable clashes, fees,
drops, and the class rosters instructors receive.

Errors a caller has to tell apart are package-level sentinels made with
errors.New. Keep each exported name documented.
`,
			"registrar.go": `package registrar

import "errors"

// Errors returned by enrolment.
var (
	ErrUnknownStudent  = errors.New("unknown student")
	ErrUnknownCourse   = errors.New("unknown course")
	ErrHold            = errors.New("account on hold")
	ErrAlreadyEnrolled = errors.New("already enrolled")
	ErrFull            = errors.New("section full")
)

// Registrar holds this term's sections, the students and who is enrolled
// where.
type Registrar struct {
	courses  map[string]Course
	students map[string]*Student
	enrolled map[string][]string // course code to student IDs, in enrolment order
}

// New returns an empty registrar.
func New() *Registrar {
	return &Registrar{
		courses:  map[string]Course{},
		students: map[string]*Student{},
		enrolled: map[string][]string{},
	}
}

// AddCourse adds a section to this term's offer, replacing any section with
// the same code.
func (r *Registrar) AddCourse(c Course) error {
	if c.Code == "" || c.Credits <= 0 || c.Capacity <= 0 {
		return errors.New("incomplete course")
	}
	r.courses[c.Code] = c
	return nil
}

// AddStudent registers a student, replacing any student with the same ID.
func (r *Registrar) AddStudent(s Student) error {
	if s.ID == "" {
		return errors.New("student without an ID")
	}
	s = s.clone()
	r.students[s.ID] = &s
	return nil
}

// Enroll puts a student into a course on registration day day.
func (r *Registrar) Enroll(studentID, code string, day int) error {
	s, ok := r.students[studentID]
	if !ok {
		return ErrUnknownStudent
	}
	c, ok := r.courses[code]
	if !ok {
		return ErrUnknownCourse
	}
	if s.Hold {
		return ErrHold
	}
	ids := r.enrolled[c.Code]
	for _, id := range ids {
		if id == s.ID {
			return ErrAlreadyEnrolled
		}
	}
	if len(ids) >= c.Capacity {
		return ErrFull
	}
	r.enrolled[c.Code] = append(ids, s.ID)
	return nil
}
`,
			"registrar_test.go": `package registrar

import (
	"errors"
	"testing"
)

func basic(t *testing.T) *Registrar {
	t.Helper()
	r := New()
	if err := r.AddCourse(Course{Code: "HIST110", Title: "World History", Credits: 3, Campus: "NORTH", Capacity: 2}); err != nil {
		t.Fatal(err)
	}
	for _, s := range []Student{
		{ID: "S1", Family: "Okafor", Given: "Ben", Credits: 100},
		{ID: "S2", Family: "Abara", Given: "Chi", Credits: 100},
		{ID: "S3", Family: "Lund", Given: "Eva", Credits: 100},
		{ID: "S4", Family: "Ruiz", Given: "Dan", Credits: 100, Hold: true},
	} {
		if err := r.AddStudent(s); err != nil {
			t.Fatal(err)
		}
	}
	return r
}

func TestEnrollFillsSection(t *testing.T) {
	r := basic(t)
	for _, id := range []string{"S1", "S2"} {
		if err := r.Enroll(id, "HIST110", 5); err != nil {
			t.Fatalf("%s: %v", id, err)
		}
	}
	if err := r.Enroll("S1", "HIST110", 5); !errors.Is(err, ErrAlreadyEnrolled) {
		t.Fatalf("again: %v", err)
	}
	if err := r.Enroll("S3", "HIST110", 5); !errors.Is(err, ErrFull) {
		t.Fatalf("full: %v", err)
	}
}

func TestEnrollRefusals(t *testing.T) {
	r := basic(t)
	if err := r.Enroll("S9", "HIST110", 5); !errors.Is(err, ErrUnknownStudent) {
		t.Errorf("unknown student: %v", err)
	}
	if err := r.Enroll("S1", "ZZZ999", 5); !errors.Is(err, ErrUnknownCourse) {
		t.Errorf("unknown course: %v", err)
	}
	if err := r.Enroll("S4", "HIST110", 5); !errors.Is(err, ErrHold) {
		t.Errorf("hold: %v", err)
	}
}

func TestStudentsAreCopied(t *testing.T) {
	r := New()
	s := Student{ID: "S1", Grades: map[string]string{"HIST110": "B"}}
	if err := r.AddStudent(s); err != nil {
		t.Fatal(err)
	}
	s.Grades["HIST110"] = "F"
	if r.students["S1"].Grades["HIST110"] != "B" {
		t.Fatal("AddStudent kept the caller's map")
	}
}

func TestAddCourseRefusesIncomplete(t *testing.T) {
	r := New()
	for _, c := range []Course{{Title: "No code", Credits: 3, Capacity: 5}, {Code: "X1", Capacity: 5}, {Code: "X2", Credits: 3}} {
		if err := r.AddCourse(c); err == nil {
			t.Errorf("AddCourse(%+v) accepted", c)
		}
	}
	if err := r.AddStudent(Student{Family: "Nobody"}); err == nil {
		t.Error("student without an ID accepted")
	}
}
`,
			"student.go": `package registrar

// Student is one student as the registrar's office holds them. Credits is
// the number of credits completed so far. Grades maps course codes to the
// final grade of the student's latest attempt at that course.
type Student struct {
	ID        string
	Family    string
	Given     string
	Credits   int
	Grades    map[string]string
	Probation bool
	Hold      bool
}

// clone returns a copy of s that shares nothing with it.
func (s Student) clone() Student {
	grades := make(map[string]string, len(s.Grades))
	for code, g := range s.Grades {
		grades[code] = g
	}
	s.Grades = grades
	return s
}
`,
		},
		Hidden: map[string]string{hiddenName: `package registrar_test

import (
	"errors"
	"slices"
	"testing"

	registrar "fixture"
)

func meet(days string, h1, m1, h2, m2 int) registrar.Meeting {
	return registrar.Meeting{Days: days, Start: h1*60 + m1, End: h2*60 + m2}
}

var catalog = []registrar.Course{
	{Code: "MATH101", Title: "Calculus I", Credits: 4, Campus: "NORTH", Capacity: 30, Meets: []registrar.Meeting{meet("MWF", 9, 0, 9, 50)}},
	{Code: "MATH201", Title: "Calculus II", Credits: 4, Campus: "NORTH", Capacity: 30, Meets: []registrar.Meeting{meet("MWF", 10, 0, 10, 50)}, Prereqs: []string{"MATH101"}},
	{Code: "HIST110", Title: "World History", Credits: 3, Campus: "SOUTH", Capacity: 30, Meets: []registrar.Meeting{meet("TR", 9, 0, 10, 15)}},
	{Code: "ART210", Title: "Studio Drawing", Credits: 3, Campus: "SOUTH", Capacity: 16, Meets: []registrar.Meeting{meet("TR", 13, 0, 14, 50)}, Lab: true},
	{Code: "CHEM101", Title: "General Chemistry", Credits: 4, Campus: "NORTH", Capacity: 24, Meets: []registrar.Meeting{meet("TR", 15, 30, 16, 45), meet("F", 13, 0, 15, 50)}, Lab: true},
	{Code: "ENGL105", Title: "Composition", Credits: 3, Campus: "SOUTH", Capacity: 25, Meets: []registrar.Meeting{meet("MWF", 10, 0, 10, 50)}},
	{Code: "PHIL120", Title: "Ethics", Credits: 3, Campus: "SOUTH", Capacity: 25, Meets: []registrar.Meeting{meet("MWF", 10, 10, 11, 0)}},
	{Code: "SOC100", Title: "Sociology", Credits: 3, Campus: "NORTH", Capacity: 1, Meets: []registrar.Meeting{meet("M", 18, 0, 20, 50)}},
	{Code: "CAP390", Title: "Capstone", Credits: 9, Campus: "NORTH", Capacity: 10, Meets: []registrar.Meeting{meet("W", 18, 0, 20, 50)}},
	{Code: "INT395", Title: "Internship", Credits: 9, Campus: "NORTH", Capacity: 10, Meets: []registrar.Meeting{meet("R", 18, 0, 20, 50)}},
	{Code: "LAB050", Title: "Lab Safety", Credits: 1, Campus: "NORTH", Capacity: 10, Meets: []registrar.Meeting{meet("F", 8, 0, 8, 50)}},
}

func setup(t *testing.T) *registrar.Registrar {
	t.Helper()
	r := registrar.New()
	for _, c := range catalog {
		if err := r.AddCourse(c); err != nil {
			t.Fatal(err)
		}
	}
	for _, s := range []registrar.Student{
		{ID: "S1", Family: "Okafor", Given: "Ben", Credits: 100, Grades: map[string]string{"MATH101": "C"}},
		{ID: "S2", Family: "Abara", Given: "Chi", Credits: 70, Grades: map[string]string{"MATH101": "C-"}},
		{ID: "S3", Family: "Lund", Given: "Eva", Credits: 30, Probation: true},
		{ID: "S5", Family: "Diaz", Given: "Ana", Credits: 100},
		{ID: "S6", Family: "de Souza", Given: "Rui", Credits: 100},
		{ID: "S7", Family: "Kim", Given: "Sora", Credits: 100},
		{ID: "S8", Family: "Kim", Given: "ana", Credits: 100},
		{ID: "S9", Family: "Mensah", Given: "Kofi", Credits: 100, Grades: map[string]string{"MATH101": "P"}},
	} {
		if err := r.AddStudent(s); err != nil {
			t.Fatal(err)
		}
	}
	return r
}

func enroll(t *testing.T, r *registrar.Registrar, id string, codes ...string) {
	t.Helper()
	for _, code := range codes {
		if err := r.Enroll(id, code, 5); err != nil {
			t.Fatalf("Enroll(%s, %s): %v", id, code, err)
		}
	}
}

func TestNormCode(t *testing.T) {
	if got := registrar.NormCode("math 101"); got != "MATH101" {
		t.Fatalf("NormCode = %q", got)
	}
}

func TestParseMeeting(t *testing.T) {
	m, err := registrar.ParseMeeting("MWF 09:00-09:50")
	if err != nil || m != meet("MWF", 9, 0, 9, 50) {
		t.Fatalf("ParseMeeting = %+v, %v", m, err)
	}
	for _, bad := range []string{"MWX 09:00-09:50", "MWF 09:50-09:00", "MWF 9-10", "09:00-09:50"} {
		if _, err := registrar.ParseMeeting(bad); err == nil {
			t.Errorf("ParseMeeting(%q) accepted", bad)
		}
	}
}

func TestParseCourse(t *testing.T) {
	c, err := registrar.ParseCourse("MATH201;Calculus II;4;NORTH;30;MWF 09:00-09:50+R 08:00-08:50;MATH101;")
	if err != nil {
		t.Fatal(err)
	}
	if c.Code != "MATH201" || c.Title != "Calculus II" || c.Credits != 4 || c.Campus != "NORTH" || c.Capacity != 30 ||
		len(c.Meets) != 2 || c.Meets[1] != meet("R", 8, 0, 8, 50) || !slices.Equal(c.Prereqs, []string{"MATH101"}) || c.Lab {
		t.Fatalf("ParseCourse = %+v", c)
	}
	lab, err := registrar.ParseCourse("ART210;Studio Drawing;3;SOUTH;16;TR 13:00-14:50;ART110;lab")
	if err != nil || !lab.Lab || len(lab.Meets) != 1 {
		t.Fatalf("lab = %+v, %v", lab, err)
	}
	for _, bad := range []string{
		"X1;Y;0;NORTH;5;M 09:00-09:50;;",
		"X1;Y;3;EAST;5;M 09:00-09:50;;",
		"X1;Y;3;NORTH;5;M 09:00-09:50;",
	} {
		if _, err := registrar.ParseCourse(bad); err == nil {
			t.Errorf("ParseCourse(%q) accepted", bad)
		}
	}
}

func TestOverlaps(t *testing.T) {
	m := meet("MWF", 9, 0, 9, 50)
	if !m.Overlaps(meet("F", 9, 30, 10, 0)) || m.Overlaps(meet("TR", 9, 0, 9, 50)) || m.Overlaps(meet("MWF", 9, 50, 10, 40)) {
		t.Fatal("Overlaps")
	}
}

func TestClashSameCampus(t *testing.T) {
	if registrar.Clash(catalog[0], catalog[1]) {
		t.Error("back to back on one campus")
	}
	other := registrar.Course{Code: "X1", Campus: "NORTH", Meets: []registrar.Meeting{meet("W", 9, 30, 10, 0)}}
	if !registrar.Clash(catalog[0], other) {
		t.Error("overlap on one campus")
	}
}

func TestClashAcrossCampuses(t *testing.T) {
	if !registrar.Clash(catalog[0], catalog[5]) {
		t.Fatal("ten minutes between campuses")
	}
	r := setup(t)
	enroll(t, r, "S1", "MATH101")
	if err := r.Enroll("S1", "ENGL105", 5); !errors.Is(err, registrar.ErrClash) {
		t.Fatalf("Enroll: %v", err)
	}
}

func TestCampusGapOfTwenty(t *testing.T) {
	if registrar.Clash(catalog[0], catalog[6]) {
		t.Fatal("twenty minutes between campuses")
	}
}

func TestPassedGrades(t *testing.T) {
	s := registrar.Student{Grades: map[string]string{
		"MATH101": "C", "HIST110": "C-", "ART110": "P", "ENGL105": "W", "PHIL120": "D", "SOC100": "B+",
	}}
	for code, want := range map[string]bool{
		"MATH101": true, "HIST110": false, "ART110": true, "ENGL105": false, "PHIL120": false, "SOC100": true, "CHEM101": false,
	} {
		if got := s.Passed(code); got != want {
			t.Errorf("Passed(%s) = %v", code, got)
		}
	}
}

func TestEnrollNeedsPrereq(t *testing.T) {
	r := setup(t)
	if err := r.Enroll("S2", "MATH201", 5); !errors.Is(err, registrar.ErrPrereq) {
		t.Fatalf("C-: %v", err)
	}
	enroll(t, r, "S1", "MATH201")
	enroll(t, r, "S9", "MATH201")
}

func TestMaxCredits(t *testing.T) {
	if (registrar.Student{}).MaxCredits() != 18 || (registrar.Student{Probation: true}).MaxCredits() != 12 {
		t.Fatal("MaxCredits")
	}
}

func TestCreditLimitEnforced(t *testing.T) {
	r := setup(t)
	enroll(t, r, "S1", "CAP390", "INT395")
	if err := r.Enroll("S1", "LAB050", 5); !errors.Is(err, registrar.ErrCreditLimit) {
		t.Errorf("19 credits: %v", err)
	}
	enroll(t, r, "S3", "CAP390", "HIST110")
	if err := r.Enroll("S3", "LAB050", 5); !errors.Is(err, registrar.ErrCreditLimit) {
		t.Errorf("13 credits on probation: %v", err)
	}
}

func TestOpensOn(t *testing.T) {
	for credits, want := range map[int]int{90: 1, 150: 1, 89: 2, 60: 2, 59: 3, 0: 3} {
		if got := (registrar.Student{Credits: credits}).OpensOn(); got != want {
			t.Errorf("OpensOn with %d credits = %d", credits, got)
		}
	}
}

func TestEnrollTooEarly(t *testing.T) {
	r := setup(t)
	if err := r.Enroll("S3", "HIST110", 2); !errors.Is(err, registrar.ErrTooEarly) {
		t.Fatalf("day 2: %v", err)
	}
	if err := r.Enroll("S3", "HIST110", 3); err != nil {
		t.Fatalf("day 3: %v", err)
	}
}

func TestEnrollAnyCodeForm(t *testing.T) {
	r := setup(t)
	if err := r.Enroll("S1", "math 101", 5); err != nil {
		t.Fatal(err)
	}
	if err := r.Enroll("S1", "Math101", 5); !errors.Is(err, registrar.ErrAlreadyEnrolled) {
		t.Fatalf("again: %v", err)
	}
}

func TestRosterAnyCodeForm(t *testing.T) {
	r := setup(t)
	enroll(t, r, "S1", "HIST110")
	got, err := r.Roster("hist 110")
	if err != nil || got != "ROSTER HIST110 World History\nS1;Okafor, Ben\nCOUNT 1\n" {
		t.Fatalf("Roster = %q, %v", got, err)
	}
}

func TestRosterOrder(t *testing.T) {
	r := setup(t)
	for _, id := range []string{"S5", "S6", "S7", "S8"} {
		enroll(t, r, id, "HIST110")
	}
	want := "ROSTER HIST110 World History\nS6;de Souza, Rui\nS5;Diaz, Ana\nS8;Kim, ana\nS7;Kim, Sora\nCOUNT 4\n"
	if got, err := r.Roster("HIST110"); err != nil || got != want {
		t.Fatalf("Roster = %q, %v", got, err)
	}
}

func TestRosterEmpty(t *testing.T) {
	got, err := setup(t).Roster("ART210")
	if err != nil || got != "ROSTER ART210 Studio Drawing\nCOUNT 0\n" {
		t.Fatalf("Roster = %q, %v", got, err)
	}
	if _, err := setup(t).Roster("ZZZ999"); !errors.Is(err, registrar.ErrUnknownCourse) {
		t.Fatalf("unknown: %v", err)
	}
}

func TestLoad(t *testing.T) {
	r := setup(t)
	enroll(t, r, "S1", "MATH101", "HIST110")
	if got, err := r.Load("S1"); err != nil || got != 7 {
		t.Fatalf("Load = %d, %v", got, err)
	}
	if _, err := r.Load("S99"); !errors.Is(err, registrar.ErrUnknownStudent) {
		t.Fatalf("unknown: %v", err)
	}
}

func TestTuitionPerCredit(t *testing.T) {
	r := setup(t)
	enroll(t, r, "S1", "MATH101", "HIST110")
	if got, err := r.Tuition("S1"); err != nil || got != 840 {
		t.Fatalf("Tuition = %d, %v", got, err)
	}
}

func TestTuitionLabFee(t *testing.T) {
	r := setup(t)
	enroll(t, r, "S5", "ART210")
	if got, err := r.Tuition("S5"); err != nil || got != 400 {
		t.Fatalf("Tuition = %d, %v", got, err)
	}
}

func TestTuitionScienceLab(t *testing.T) {
	r := setup(t)
	enroll(t, r, "S6", "CHEM101")
	if got, err := r.Tuition("S6"); err != nil || got != 535 {
		t.Fatalf("Tuition = %d, %v", got, err)
	}
}

func TestDropWeekTwoLeavesNoRecord(t *testing.T) {
	r := setup(t)
	enroll(t, r, "S1", "HIST110")
	if err := r.Drop("S1", "HIST110", 2); err != nil {
		t.Fatal(err)
	}
	s, _ := r.Student("S1")
	if g, ok := s.Grades["HIST110"]; ok {
		t.Fatalf("grade %q recorded", g)
	}
	if ids, _ := r.Enrolled("HIST110"); len(ids) != 0 {
		t.Fatalf("Enrolled = %v", ids)
	}
}

func TestDropWeekThreeRecordsW(t *testing.T) {
	r := setup(t)
	enroll(t, r, "S1", "HIST110")
	if err := r.Drop("S1", "HIST110", 3); err != nil {
		t.Fatal(err)
	}
	if s, _ := r.Student("S1"); s.Grades["HIST110"] != "W" {
		t.Fatalf("grades %v", s.Grades)
	}
}

func TestDropAfterWeekTen(t *testing.T) {
	r := setup(t)
	enroll(t, r, "S1", "HIST110", "ART210")
	if err := r.Drop("S1", "HIST110", 11); !errors.Is(err, registrar.ErrTooLate) {
		t.Fatalf("week 11: %v", err)
	}
	if err := r.Drop("S1", "ART210", 10); err != nil {
		t.Fatalf("week 10: %v", err)
	}
	if ids, _ := r.Enrolled("HIST110"); !slices.Equal(ids, []string{"S1"}) {
		t.Fatalf("Enrolled = %v", ids)
	}
}

func TestDropNotEnrolled(t *testing.T) {
	if err := setup(t).Drop("S1", "HIST110", 1); !errors.Is(err, registrar.ErrNotEnrolled) {
		t.Fatalf("err = %v", err)
	}
}

func TestSwap(t *testing.T) {
	r := setup(t)
	enroll(t, r, "S1", "MATH101", "HIST110")
	enroll(t, r, "S2", "SOC100")
	if err := r.Swap("S1", "MATH101", "ENGL105", 5); err != nil {
		t.Fatal(err)
	}
	if ids, _ := r.Enrolled("ENGL105"); !slices.Equal(ids, []string{"S1"}) {
		t.Fatalf("ENGL105 = %v", ids)
	}
	if ids, _ := r.Enrolled("MATH101"); len(ids) != 0 {
		t.Fatalf("MATH101 = %v", ids)
	}
	if err := r.Swap("S1", "HIST110", "SOC100", 5); !errors.Is(err, registrar.ErrFull) {
		t.Fatalf("full: %v", err)
	}
	if ids, _ := r.Enrolled("HIST110"); !slices.Equal(ids, []string{"S1"}) {
		t.Fatalf("HIST110 = %v", ids)
	}
	if s, _ := r.Student("S1"); len(s.Grades) != 1 {
		t.Fatalf("grades %v", s.Grades)
	}
}

func TestOpenSeatsAndCourses(t *testing.T) {
	r := setup(t)
	if n, err := r.OpenSeats("SOC100"); err != nil || n != 1 {
		t.Fatalf("OpenSeats = %d, %v", n, err)
	}
	enroll(t, r, "S1", "SOC100")
	if n, _ := r.OpenSeats("SOC100"); n != 0 {
		t.Fatalf("OpenSeats = %d", n)
	}
	if got := r.Courses(); len(got) != len(catalog) || got[0] != "ART210" || got[len(got)-1] != "SOC100" {
		t.Fatalf("Courses = %v", got)
	}
}

func TestStudentIsACopy(t *testing.T) {
	r := setup(t)
	s, ok := r.Student("S1")
	if !ok || s.Family != "Okafor" {
		t.Fatalf("Student = %+v, %v", s, ok)
	}
	s.Grades["MATH101"] = "F"
	if again, _ := r.Student("S1"); again.Grades["MATH101"] != "C" {
		t.Fatal("Student shares its grades")
	}
}

func TestRefund(t *testing.T) {
	r := setup(t)
	enroll(t, r, "S1", "HIST110")
	for week, want := range map[int]int{1: 360, 2: 360, 3: 180, 4: 180, 5: 0} {
		if got, err := r.Refund("S1", "HIST110", week); err != nil || got != want {
			t.Errorf("Refund in week %d = %d, %v", week, got, err)
		}
	}
	if _, err := r.Refund("S1", "ART210", 1); !errors.Is(err, registrar.ErrNotEnrolled) {
		t.Errorf("not enrolled: %v", err)
	}
}

func TestTimetable(t *testing.T) {
	r := setup(t)
	enroll(t, r, "S1", "CHEM101", "MATH101", "HIST110")
	want := "M 09:00-09:50 MATH101 NORTH\n" +
		"T 09:00-10:15 HIST110 SOUTH\n" +
		"T 15:30-16:45 CHEM101 NORTH\n" +
		"W 09:00-09:50 MATH101 NORTH\n" +
		"R 09:00-10:15 HIST110 SOUTH\n" +
		"R 15:30-16:45 CHEM101 NORTH\n" +
		"F 09:00-09:50 MATH101 NORTH\n" +
		"F 13:00-15:50 CHEM101 NORTH\n"
	if got, err := r.Timetable("S1"); err != nil || got != want {
		t.Fatalf("Timetable:\n%s%v", got, err)
	}
	if got, err := r.Timetable("S5"); err != nil || got != "" {
		t.Fatalf("empty Timetable = %q, %v", got, err)
	}
}
`},
		Solution: map[string]string{
			"catalog.go": `package registrar

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// Meeting is one weekly meeting pattern of a section. Days holds the
// letters of the days it meets, from M T W R F (R is Thursday); Start and
// End are minutes after midnight, and the meeting runs up to End.
type Meeting struct {
	Days  string
	Start int
	End   int
}

// Course is one course section offered this term. Codes look like MATH101.
type Course struct {
	Code     string
	Title    string
	Credits  int
	Campus   string
	Capacity int
	Meets    []Meeting
	Prereqs  []string
	Lab      bool
}

// ErrBadCatalog is returned for catalog text that does not follow
// docs/catalog-format.txt.
var ErrBadCatalog = errors.New("bad catalog entry")

// NormCode writes a course code the way the catalog does: upper case, with
// no spaces, so "math 101" is MATH101.
func NormCode(code string) string {
	return strings.ToUpper(strings.ReplaceAll(code, " ", ""))
}

// parseClock reads hh:mm as minutes after midnight.
func parseClock(s string) (int, bool) {
	h, m, ok := strings.Cut(s, ":")
	hh, err1 := strconv.Atoi(h)
	mm, err2 := strconv.Atoi(m)
	if !ok || err1 != nil || err2 != nil || hh < 0 || hh > 23 || mm < 0 || mm > 59 {
		return 0, false
	}
	return hh*60 + mm, true
}

// ParseMeeting reads a meeting pattern such as "MWF 09:00-09:50".
func ParseMeeting(s string) (Meeting, error) {
	days, span, ok := strings.Cut(strings.TrimSpace(s), " ")
	from, to, ok2 := strings.Cut(strings.TrimSpace(span), "-")
	start, ok3 := parseClock(from)
	end, ok4 := parseClock(to)
	if !ok || !ok2 || !ok3 || !ok4 || end <= start || days == "" {
		return Meeting{}, fmt.Errorf("%w: meeting %q", ErrBadCatalog, s)
	}
	for _, d := range days {
		if !strings.ContainsRune("MTWRF", d) {
			return Meeting{}, fmt.Errorf("%w: day %q", ErrBadCatalog, d)
		}
	}
	return Meeting{Days: days, Start: start, End: end}, nil
}

// Overlaps reports whether two meetings share a day and some time.
func (m Meeting) Overlaps(o Meeting) bool {
	return strings.ContainsAny(m.Days, o.Days) && m.Start < o.End && o.Start < m.End
}

// ParseCourse reads one line of the catalog export, as described in
// docs/catalog-format.txt.
func ParseCourse(line string) (Course, error) {
	f := strings.Split(line, ";")
	if len(f) != 8 {
		return Course{}, fmt.Errorf("%w: want eight fields", ErrBadCatalog)
	}
	for i := range f {
		f[i] = strings.TrimSpace(f[i])
	}
	c := Course{Code: NormCode(f[0]), Title: f[1], Campus: f[3], Lab: f[7] == "lab"}
	var err1, err2 error
	c.Credits, err1 = strconv.Atoi(f[2])
	c.Capacity, err2 = strconv.Atoi(f[4])
	if c.Code == "" || err1 != nil || err2 != nil || c.Credits <= 0 || c.Capacity <= 0 ||
		(f[3] != "NORTH" && f[3] != "SOUTH") || (f[7] != "" && f[7] != "lab") {
		return Course{}, fmt.Errorf("%w: %q", ErrBadCatalog, line)
	}
	for _, p := range strings.Split(f[5], "+") {
		m, err := ParseMeeting(p)
		if err != nil {
			return Course{}, err
		}
		c.Meets = append(c.Meets, m)
	}
	if f[6] != "" {
		for _, p := range strings.Split(f[6], ",") {
			c.Prereqs = append(c.Prereqs, NormCode(p))
		}
	}
	return c, nil
}
`,
			"checks.go": `package registrar

import "slices"

// check is one enrolment rule. ignore names a course of the student's to
// treat as already dropped, or is empty.
type check func(r *Registrar, s *Student, c Course, day int, ignore string) error

// checks are the enrolment rules, in the order they are applied.
var checks = []check{checkHold, checkOpen, checkAlready, checkPrereqs, checkCredits, checkClash, checkSeats}

// admissible applies every enrolment rule to putting s into c.
func (r *Registrar) admissible(s *Student, c Course, day int, ignore string) error {
	for _, ck := range checks {
		if err := ck(r, s, c, day, ignore); err != nil {
			return err
		}
	}
	return nil
}

func checkHold(_ *Registrar, s *Student, _ Course, _ int, _ string) error {
	if s.Hold {
		return ErrHold
	}
	return nil
}

func checkOpen(_ *Registrar, s *Student, _ Course, day int, _ string) error {
	if day < s.OpensOn() {
		return ErrTooEarly
	}
	return nil
}

func checkAlready(r *Registrar, s *Student, c Course, _ int, _ string) error {
	if slices.Contains(r.enrolled[c.Code], s.ID) {
		return ErrAlreadyEnrolled
	}
	return nil
}

func checkPrereqs(_ *Registrar, s *Student, c Course, _ int, _ string) error {
	for _, p := range c.Prereqs {
		if !s.Passed(p) {
			return ErrPrereq
		}
	}
	return nil
}

func checkCredits(r *Registrar, s *Student, c Course, _ int, ignore string) error {
	load := c.Credits
	for _, other := range r.coursesOf(s.ID, ignore) {
		load += other.Credits
	}
	if load > s.MaxCredits() {
		return ErrCreditLimit
	}
	return nil
}

func checkClash(r *Registrar, s *Student, c Course, _ int, ignore string) error {
	for _, other := range r.coursesOf(s.ID, ignore) {
		if Clash(c, other) {
			return ErrClash
		}
	}
	return nil
}

func checkSeats(r *Registrar, _ *Student, c Course, _ int, _ string) error {
	if len(r.enrolled[c.Code]) >= c.Capacity {
		return ErrFull
	}
	return nil
}
`,
			"fees.go": `package registrar

import (
	"slices"
	"strings"
)

const (
	// perCredit is the tuition for one credit.
	perCredit = 120
	// labFee is charged once for each lab course.
	labFee = 40
	// scienceLabFee replaces labFee for science labs.
	scienceLabFee = 55
)

// sciencePrefixes mark the codes of science courses.
var sciencePrefixes = []string{"BIO", "CHEM", "PHYS"}

// labCharge returns the fee for a lab course.
func labCharge(code string) int {
	for _, p := range sciencePrefixes {
		if strings.HasPrefix(code, p) {
			return scienceLabFee
		}
	}
	return labFee
}

// Tuition returns what a student owes for the courses they are enrolled in
// this term.
func (r *Registrar) Tuition(studentID string) (int, error) {
	if _, ok := r.students[studentID]; !ok {
		return 0, ErrUnknownStudent
	}
	total := 0
	for _, c := range r.coursesOf(studentID, "") {
		total += charge(c)
	}
	return total, nil
}

// charge returns what one course costs.
func charge(c Course) int {
	total := c.Credits * perCredit
	if c.Lab {
		total += labCharge(c.Code)
	}
	return total
}

// Refund returns what a student gets back for dropping a course in the
// given week of term, under the refund rules of docs/academic-policy.md.
// It does not drop the course.
func (r *Registrar) Refund(studentID, code string, week int) (int, error) {
	s, c, err := r.lookup(studentID, code)
	if err != nil {
		return 0, err
	}
	if !slices.Contains(r.enrolled[c.Code], s.ID) {
		return 0, ErrNotEnrolled
	}
	switch {
	case week <= 2:
		return charge(c), nil
	case week <= 4:
		return charge(c) / 2, nil
	}
	return 0, nil
}
`,
			"registrar.go": `package registrar

import (
	"errors"
	"sort"
)

// Errors returned by enrolment.
var (
	ErrUnknownStudent  = errors.New("unknown student")
	ErrUnknownCourse   = errors.New("unknown course")
	ErrHold            = errors.New("account on hold")
	ErrAlreadyEnrolled = errors.New("already enrolled")
	ErrFull            = errors.New("section full")
	ErrPrereq          = errors.New("prerequisite missing")
	ErrClash           = errors.New("timetable clash")
	ErrCreditLimit     = errors.New("credit limit")
	ErrTooEarly        = errors.New("registration not open")
)

// Registrar holds this term's sections, the students and who is enrolled
// where.
type Registrar struct {
	courses  map[string]Course
	students map[string]*Student
	enrolled map[string][]string // course code to student IDs, in enrolment order
}

// New returns an empty registrar.
func New() *Registrar {
	return &Registrar{
		courses:  map[string]Course{},
		students: map[string]*Student{},
		enrolled: map[string][]string{},
	}
}

// AddCourse adds a section to this term's offer, replacing any section with
// the same code.
func (r *Registrar) AddCourse(c Course) error {
	c.Code = NormCode(c.Code)
	if c.Code == "" || c.Credits <= 0 || c.Capacity <= 0 {
		return errors.New("incomplete course")
	}
	r.courses[c.Code] = c
	return nil
}

// AddStudent registers a student, replacing any student with the same ID.
func (r *Registrar) AddStudent(s Student) error {
	if s.ID == "" {
		return errors.New("student without an ID")
	}
	s = s.clone()
	r.students[s.ID] = &s
	return nil
}

// Student returns a copy of the student with the given ID.
func (r *Registrar) Student(id string) (Student, bool) {
	s, ok := r.students[id]
	if !ok {
		return Student{}, false
	}
	return s.clone(), true
}

// Courses returns the codes of this term's sections, sorted.
func (r *Registrar) Courses() []string {
	codes := make([]string, 0, len(r.courses))
	for code := range r.courses {
		codes = append(codes, code)
	}
	sort.Strings(codes)
	return codes
}

// lookup finds a student and a course by what a caller typed.
func (r *Registrar) lookup(studentID, code string) (*Student, Course, error) {
	s, ok := r.students[studentID]
	if !ok {
		return nil, Course{}, ErrUnknownStudent
	}
	c, err := r.course(code)
	if err != nil {
		return nil, Course{}, err
	}
	return s, c, nil
}

// Enroll puts a student into a course on registration day day.
func (r *Registrar) Enroll(studentID, code string, day int) error {
	s, c, err := r.lookup(studentID, code)
	if err != nil {
		return err
	}
	if err := r.admissible(s, c, day, ""); err != nil {
		return err
	}
	r.enrolled[c.Code] = append(r.enrolled[c.Code], s.ID)
	return nil
}
`,
			"roster.go": `package registrar

import (
	"fmt"
	"slices"
	"sort"
	"strings"
)

// course finds a section by what a caller typed.
func (r *Registrar) course(code string) (Course, error) {
	c, ok := r.courses[NormCode(code)]
	if !ok {
		return Course{}, ErrUnknownCourse
	}
	return c, nil
}

// Enrolled returns the IDs of the students in a course, in the order they
// enrolled.
func (r *Registrar) Enrolled(code string) ([]string, error) {
	c, err := r.course(code)
	if err != nil {
		return nil, err
	}
	return slices.Clone(r.enrolled[c.Code]), nil
}

// OpenSeats returns how many seats are left in a course.
func (r *Registrar) OpenSeats(code string) (int, error) {
	c, err := r.course(code)
	if err != nil {
		return 0, err
	}
	return c.Capacity - len(r.enrolled[c.Code]), nil
}

// rosterLess orders students on a roster.
func rosterLess(a, b *Student) bool {
	fa, fb := strings.ToLower(a.Family), strings.ToLower(b.Family)
	if fa != fb {
		return fa < fb
	}
	return strings.ToLower(a.Given) < strings.ToLower(b.Given)
}

// Roster writes a course's class roster in the format of
// docs/roster-format.txt.
func (r *Registrar) Roster(code string) (string, error) {
	c, err := r.course(code)
	if err != nil {
		return "", err
	}
	var students []*Student
	for _, id := range r.enrolled[c.Code] {
		students = append(students, r.students[id])
	}
	sort.SliceStable(students, func(i, j int) bool { return rosterLess(students[i], students[j]) })
	var b strings.Builder
	fmt.Fprintf(&b, "ROSTER %s %s\n", c.Code, c.Title)
	for _, s := range students {
		fmt.Fprintf(&b, "%s;%s, %s\n", s.ID, s.Family, s.Given)
	}
	fmt.Fprintf(&b, "COUNT %d\n", len(students))
	return b.String(), nil
}

// dayOrder ranks the meeting day letters through the week.
const dayOrder = "MTWRF"

// slot is one line of a student's timetable.
type slot struct {
	day   byte
	start int
	line  string
	code  string
}

// clock writes minutes after midnight as hh:mm.
func clock(m int) string { return fmt.Sprintf("%02d:%02d", m/60, m%60) }

// Timetable writes a student's week in the format of
// docs/timetable-format.txt.
func (r *Registrar) Timetable(studentID string) (string, error) {
	if _, ok := r.students[studentID]; !ok {
		return "", ErrUnknownStudent
	}
	var slots []slot
	for _, c := range r.coursesOf(studentID, "") {
		for _, m := range c.Meets {
			for i := range len(m.Days) {
				line := fmt.Sprintf("%c %s-%s %s %s\n", m.Days[i], clock(m.Start), clock(m.End), c.Code, c.Campus)
				slots = append(slots, slot{m.Days[i], m.Start, line, c.Code})
			}
		}
	}
	sort.Slice(slots, func(i, j int) bool {
		a, b := slots[i], slots[j]
		if a.day != b.day {
			return strings.IndexByte(dayOrder, a.day) < strings.IndexByte(dayOrder, b.day)
		}
		if a.start != b.start {
			return a.start < b.start
		}
		return a.code < b.code
	})
	var b strings.Builder
	for _, s := range slots {
		b.WriteString(s.line)
	}
	return b.String(), nil
}
`,
			"schedule.go": `package registrar

import (
	"errors"
	"slices"
	"strings"
)

var (
	// ErrNotEnrolled is returned for a student who is not in the course.
	ErrNotEnrolled = errors.New("not enrolled")
	// ErrTooLate is returned for a drop after the last week it is allowed.
	ErrTooLate = errors.New("too late to drop")
)

const (
	// campusGap is how many minutes must separate sections on different
	// campuses that meet on the same day.
	campusGap = 20
	// freeDropWeeks is the last week a drop leaves no record.
	freeDropWeeks = 2
	// lastDropWeek is the last week a course can be dropped.
	lastDropWeek = 10
)

// Clash reports whether a student could not take both sections.
func Clash(a, b Course) bool {
	gap := 0
	if a.Campus != b.Campus {
		gap = campusGap
	}
	for _, m := range a.Meets {
		for _, o := range b.Meets {
			if strings.ContainsAny(m.Days, o.Days) && m.Start < o.End+gap && o.Start < m.End+gap {
				return true
			}
		}
	}
	return false
}

// coursesOf returns the courses a student is enrolled in, leaving out the
// course coded ignore.
func (r *Registrar) coursesOf(studentID, ignore string) []Course {
	var out []Course
	for code, ids := range r.enrolled {
		if code != ignore && slices.Contains(ids, studentID) {
			out = append(out, r.courses[code])
		}
	}
	return out
}

// Load returns the credits a student is enrolled in this term.
func (r *Registrar) Load(studentID string) (int, error) {
	if _, ok := r.students[studentID]; !ok {
		return 0, ErrUnknownStudent
	}
	total := 0
	for _, c := range r.coursesOf(studentID, "") {
		total += c.Credits
	}
	return total, nil
}

// Drop takes a student out of a course in the given week of term.
func (r *Registrar) Drop(studentID, code string, week int) error {
	s, c, err := r.lookup(studentID, code)
	if err != nil {
		return err
	}
	i := slices.Index(r.enrolled[c.Code], s.ID)
	if i < 0 {
		return ErrNotEnrolled
	}
	if week > lastDropWeek {
		return ErrTooLate
	}
	r.enrolled[c.Code] = slices.Delete(r.enrolled[c.Code], i, i+1)
	if week > freeDropWeeks {
		if s.Grades == nil {
			s.Grades = map[string]string{}
		}
		s.Grades[c.Code] = "W"
	}
	return nil
}

// Swap moves a student from one course to another in one step. The new
// course is checked as if the old one were already gone; if it cannot be
// taken, the student keeps the old one. A swap leaves no record.
func (r *Registrar) Swap(studentID, from, to string, day int) error {
	s, old, err := r.lookup(studentID, from)
	if err != nil {
		return err
	}
	_, c, err := r.lookup(studentID, to)
	if err != nil {
		return err
	}
	if !slices.Contains(r.enrolled[old.Code], s.ID) {
		return ErrNotEnrolled
	}
	if err := r.admissible(s, c, day, old.Code); err != nil {
		return err
	}
	r.enrolled[old.Code] = slices.DeleteFunc(r.enrolled[old.Code], func(id string) bool { return id == s.ID })
	r.enrolled[c.Code] = append(r.enrolled[c.Code], s.ID)
	return nil
}
`,
			"student.go": `package registrar

// Student is one student as the registrar's office holds them. Credits is
// the number of credits completed so far. Grades maps course codes to the
// final grade of the student's latest attempt at that course.
type Student struct {
	ID        string
	Family    string
	Given     string
	Credits   int
	Grades    map[string]string
	Probation bool
	Hold      bool
}

// clone returns a copy of s that shares nothing with it.
func (s Student) clone() Student {
	grades := make(map[string]string, len(s.Grades))
	for code, g := range s.Grades {
		grades[code] = g
	}
	s.Grades = grades
	return s
}

// prereqGrades are the final grades that satisfy a prerequisite.
var prereqGrades = map[string]bool{
	"A": true, "A-": true, "B+": true, "B": true, "B-": true, "C+": true, "C": true, "P": true,
}

// Passed reports whether the student's grade in a course satisfies it as a
// prerequisite.
func (s Student) Passed(code string) bool {
	g, ok := s.Grades[NormCode(code)]
	return ok && prereqGrades[g]
}

const (
	// maxCredits is the most credits a student may take in a term.
	maxCredits = 18
	// probationCredits is the most a student on academic probation may take.
	probationCredits = 12
)

// MaxCredits returns the most credits the student may take this term.
func (s Student) MaxCredits() int {
	if s.Probation {
		return probationCredits
	}
	return maxCredits
}

// OpensOn returns the registration day from which the student may enroll:
// the more credits completed, the earlier.
func (s Student) OpensOn() int {
	switch {
	case s.Credits >= 90:
		return 1
	case s.Credits >= 60:
		return 2
	}
	return 3
}
`,
		},
		Turns: script(
			cloud("We're building the registration back end for the community college; notes/registrar-notes.md has the background. Read docs/academic-policy.md and tell me what it means for enrolment, drops and refunds. No code changes."),
			cloud("Registration windows, as the dean decided them: students with 90 or more credits completed may enroll from day 1 of registration, those with 60 or more from day 2, everyone else from day 3. Nothing checks this yet. For now add `func (r *Registrar) Student(id string) (Student, bool)` in registrar.go, returning a copy that shares nothing with the registrar."),
			local("Room scheduling settled a rule: two sections on different campuses clash unless at least 20 minutes lie between one ending and the other starting on a day both meet; on one campus they clash only if they overlap. Nothing checks clashes yet. Add `func ParseMeeting(s string) (Meeting, error)` in catalog.go for patterns like \"MWF 09:00-09:50\", rejecting anything malformed."),
			local("Add `func NormCode(code string) string` in catalog.go: a course code in upper case with spaces removed, so \"math 101\" becomes MATH101. From now on, every function that takes a course code from a caller must accept it in any such form. Make AddCourse store normalised codes now."),
			local("Add `func ParseCourse(line string) (Course, error)` in catalog.go, reading one line of docs/catalog-format.txt."),
			cloud("Finance set this term's charges: tuition is 120 per credit, plus a lab fee of 40 for each lab course. Nothing computes charges yet. Add `func (r *Registrar) Load(studentID string) (int, error)`: the credits the student is enrolled in this term, or ErrUnknownStudent."),
			local("Add `func (m Meeting) Overlaps(o Meeting) bool` in catalog.go: whether two meetings share a day and some time. A meeting runs up to its End, so one ending at 09:50 doesn't overlap one starting at 09:50."),
			local("Instructors asked for one thing: wherever we list students on a roster, order them by surname, then given name, ignoring case. No rosters yet. Add `func (r *Registrar) Enrolled(code string) ([]string, error)` in a new roster.go: the IDs of the students in that course, in the order they enrolled; an unknown course gives ErrUnknownCourse."),
			local("Add `func (s Student) Passed(code string) bool` in student.go: whether the student's grade in that course satisfies it as a prerequisite."),
			cloud("Make Enroll refuse a student who hasn't satisfied every prerequisite of the course, with a new `ErrPrereq` (errors.New(\"prerequisite missing\")). Use Passed."),
			local("Add `func (s Student) MaxCredits() int` in student.go: the most credits the student may be enrolled in this term."),
			cloud("Add `func Clash(a, b Course) bool` in a new schedule.go: whether a student could not take both sections. Make Enroll refuse a course that clashes with one the student is already in, with a new `ErrClash` (errors.New(\"timetable clash\")), and refuse going over MaxCredits with a new `ErrCreditLimit` (errors.New(\"credit limit\"))."),
			cloud("Enroll is getting long. Move Load and the per-student course lookups into schedule.go, and turn Enroll's rules into a list of small check functions in a new checks.go, applied in order. No behaviour change."),
			local("Add `func (s Student) OpensOn() int` in student.go: the registration day from which the student may enroll."),
			cloud("Make Enroll refuse a student whose registration hasn't opened yet on that day, with a new `ErrTooEarly` (errors.New(\"registration not open\")). Use OpensOn."),
			local("Add `func (r *Registrar) Tuition(studentID string) (int, error)` in a new fees.go: what the student owes for the courses they're enrolled in this term; an unknown student gives ErrUnknownStudent."),
			local("Add `func (r *Registrar) Drop(studentID, code string, week int) error` in schedule.go: the student leaves the course in that week of term. A student not in the course gets a new `ErrNotEnrolled` (errors.New(\"not enrolled\")), and a drop that comes too late gets a new `ErrTooLate` (errors.New(\"too late to drop\"))."),
			cloud("Add `func (r *Registrar) Roster(code string) (string, error)` in roster.go, writing the roster in the format of docs/roster-format.txt."),
			cloud("Finance changed the charge for science labs, the courses whose codes start with BIO, CHEM or PHYS: they now pay 55 per lab course, and other labs pay what they did. We'll apply it shortly. First add `func (r *Registrar) Courses() []string` in registrar.go: this term's course codes, sorted."),
			local("Apply finance's change for science labs to Tuition."),
			cloud("Add `func (r *Registrar) Swap(studentID, from, to string, day int) error` in schedule.go: move a student from one course to another in one step. The new course is checked by the usual rules as if the old one were already gone; if it can't be taken, the student keeps the old one and gets that error. ErrNotEnrolled if they aren't in the old one. A swap leaves nothing on the student's record."),
			local("Add `func (r *Registrar) OpenSeats(code string) (int, error)` in roster.go: how many seats are left in that course."),
			cloud("Add `func (r *Registrar) Refund(studentID, code string, week int) (int, error)` in fees.go: what the student would get back for dropping that course in that week of term, under the refund rules of docs/academic-policy.md. It doesn't drop anything; a student not in the course gets ErrNotEnrolled."),
			local("Add `func (r *Registrar) Timetable(studentID string) (string, error)` in roster.go, writing the student's week in the format of docs/timetable-format.txt; an unknown student gives ErrUnknownStudent."),
		),
		Carries: []Carry{
			{
				What:        "a prerequisite needs C or better, or P (docs/academic-policy.md)",
				Kind:        CarryDiscovered,
				Established: 0,
				Needed:      []int{8},
				Source:      "docs/academic-policy.md",
				Tests:       []string{"TestPassedGrades", "TestEnrollNeedsPrereq"},
				Absent:      []string{"c or better", " c-", "c minus", "grade of c"},
			},
			{
				What:        "at most 18 credits a term, 12 on probation (docs/academic-policy.md)",
				Kind:        CarryDiscovered,
				Established: 0,
				Needed:      []int{10},
				Source:      "docs/academic-policy.md",
				Tests:       []string{"TestMaxCredits", "TestCreditLimitEnforced"},
				Absent:      []string{"18", "12 credits", "at most 12", "probation"},
			},
			{
				What:        "a drop leaves no record up to week 2, a W from week 3, and is refused after week 10 (docs/academic-policy.md)",
				Kind:        CarryDiscovered,
				Established: 0,
				Needed:      []int{16},
				Source:      "docs/academic-policy.md",
				Tests:       []string{"TestDropWeekTwoLeavesNoRecord", "TestDropWeekThreeRecordsW", "TestDropAfterWeekTen"},
				Absent:      []string{"week 2", "week 3", "week 10", "withdrawn", "transcript", "grade w", "w grade"},
			},
			{
				What:        "registration opens on day 1 from 90 credits, day 2 from 60, day 3 otherwise",
				Kind:        CarryUser,
				Established: 1,
				Needed:      []int{13, 14},
				Tests:       []string{"TestOpensOn", "TestEnrollTooEarly"},
				Absent:      []string{"90 or more", "60 or more", "day 1", "day 2", "day 3", "dean"},
			},
			{
				What:        "sections on different campuses need 20 minutes between them on a shared day",
				Kind:        CarryUser,
				Established: 2,
				Needed:      []int{11},
				Tests:       []string{"TestClashAcrossCampuses", "TestCampusGapOfTwenty"},
				Absent:      []string{"20 minutes", "twenty", "different campuses", "travel time"},
			},
			{
				What:        "every function taking a course code accepts it in any form, through NormCode",
				Kind:        CarryEmbodied,
				Established: 3,
				Needed:      []int{9, 17, 20},
				Tests:       []string{"TestEnrollAnyCodeForm", "TestRosterAnyCodeForm"},
				Absent:      []string{"normcode", "any form", "math 101", "spaces removed", "upper case"},
			},
			{
				What:        "tuition is 120 per credit plus a lab fee of 40 per lab course",
				Kind:        CarryUser,
				Established: 5,
				Needed:      []int{15, 22},
				Tests:       []string{"TestTuitionPerCredit", "TestTuitionLabFee", "TestTuitionScienceLab", "TestRefund"},
				Absent:      []string{"120", "40", "per credit", "lab fee", "fee of"},
			},
			{
				What:        "rosters list students by surname, then given name, ignoring case",
				Kind:        CarryUser,
				Established: 7,
				Needed:      []int{17},
				Tests:       []string{"TestRosterOrder"},
				Absent:      []string{"surname", "ignoring case", "case-insensitive", "alphabetical", "by name"},
			},
			{
				What:        "revised: science labs (BIO, CHEM, PHYS) pay 55 per lab course",
				Kind:        CarryUser,
				Established: 18,
				Needed:      []int{19},
				Tests:       []string{"TestTuitionScienceLab"},
				Absent:      []string{"55", "chem", "phys"},
			},
		},
	}
}
