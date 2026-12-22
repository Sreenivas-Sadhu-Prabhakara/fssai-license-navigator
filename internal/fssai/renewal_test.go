package fssai

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"
)

func day(s string) time.Time {
	t, err := time.Parse(DateLayout, s)
	if err != nil {
		panic(err)
	}
	return t
}

func TestDaysBetween(t *testing.T) {
	tests := []struct {
		name string
		from string
		to   string
		want int
	}{
		{"same day", "2026-11-24", "2026-11-24", 0},
		{"next day", "2026-11-24", "2026-11-25", 1},
		{"yesterday", "2026-11-24", "2026-11-23", -1},
		{"a full week", "2026-11-24", "2026-12-01", 7},
		{"across the month end", "2026-11-24", "2026-12-24", 30},
		{"across the year end", "2026-12-24", "2027-01-24", 31},
		{"thirty-one day month", "2026-01-31", "2026-03-01", 29},
		{"a common year february", "2027-02-28", "2027-03-01", 1},
		{"a leap year february", "2028-02-28", "2028-03-01", 2},
		{"onto the leap day", "2028-02-28", "2028-02-29", 1},
		{"off the leap day", "2028-02-29", "2028-03-01", 1},
		{"a common year", "2027-01-01", "2028-01-01", 365},
		{"a leap year", "2028-01-01", "2029-01-01", 366},
		{"five years of validity", "2026-11-24", "2031-11-24", 1826},
		{"a century year that is not a leap year", "2100-02-28", "2100-03-01", 1},
		{"a four-hundred year leap year", "2000-02-28", "2000-03-01", 2},
		{"before the epoch", "1969-12-01", "1970-01-01", 31},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := DaysBetween(day(tt.from), day(tt.to)); got != tt.want {
				t.Errorf("DaysBetween(%s, %s) = %d, want %d", tt.from, tt.to, got, tt.want)
			}
		})
	}
}

func TestDaysBetweenIgnoresTheClock(t *testing.T) {
	kolkata, err := time.LoadLocation("Asia/Kolkata")
	if err != nil {
		t.Skipf("no timezone database available: %v", err)
	}
	lateNight := time.Date(2026, 11, 24, 23, 55, 0, 0, kolkata)
	earlyMorning := time.Date(2026, 11, 25, 0, 5, 0, 0, kolkata)
	if got := DaysBetween(lateNight, earlyMorning); got != 1 {
		t.Errorf("DaysBetween across midnight = %d, want 1", got)
	}
	if got := DaysBetween(earlyMorning, lateNight); got != -1 {
		t.Errorf("DaysBetween backwards across midnight = %d, want -1", got)
	}
	noon := time.Date(2026, 11, 24, 12, 0, 0, 0, kolkata)
	if got := DaysBetween(lateNight, noon); got != 0 {
		t.Errorf("DaysBetween within one day = %d, want 0", got)
	}
}

func TestDueStatusBoundaries(t *testing.T) {
	asOf := day("2026-11-24")
	tests := []struct {
		name      string
		due       string
		wantDays  int
		wantLevel AlertLevel
	}{
		{"far off", "2027-06-30", 218, AlertOK},
		{"one day past the notice threshold", "2027-02-23", 91, AlertOK},
		{"exactly on the notice threshold", "2027-02-22", 90, AlertNotice},
		{"one day past the warning threshold", "2026-12-25", 31, AlertNotice},
		{"exactly on the warning threshold", "2026-12-24", 30, AlertWarning},
		{"one day past the critical threshold", "2026-12-02", 8, AlertWarning},
		{"exactly on the critical threshold", "2026-12-01", 7, AlertCritical},
		{"due today is still in time", "2026-11-24", 0, AlertCritical},
		{"due yesterday", "2026-11-23", -1, AlertOverdue},
		{"a year late", "2025-11-24", -365, AlertOverdue},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for _, kind := range []DueKind{DueFee, DueReturn} {
				d := DueStatus(DefaultParams(), kind, day(tt.due), asOf)
				if d.DaysRemaining != tt.wantDays || d.Level != tt.wantLevel || d.LevelName != tt.wantLevel.Name() {
					t.Errorf("%s: %d days at %v (%s), want %d at %v", kind, d.DaysRemaining, d.Level, d.LevelName, tt.wantDays, tt.wantLevel)
				}
				if d.Date != tt.due || d.AsOf != "2026-11-24" {
					t.Errorf("%s: dates = %q, %q", kind, d.Date, d.AsOf)
				}
				if late := strings.Contains(d.Message, "counts as suspended"); late != (tt.wantDays < 0) {
					t.Errorf("%s: suspension warning = %v in %q", kind, late, d.Message)
				}
				if strings.Contains(d.Message, "₹") {
					t.Errorf("%s: no late-fee amount is known, yet the message prints one: %q", kind, d.Message)
				}
			}
		})
	}
}

// TestPrintedDateAcrossTheRuleChange checks the last day of the old rule and
// the first day of the new one: until 9 March 2026 a licence ran out on its
// printed date, from 10 March 2026 it does not.
func TestPrintedDateAcrossTheRuleChange(t *testing.T) {
	asOf := day("2026-12-22")
	old := DueStatus(DefaultParams(), DuePrinted, day("2026-03-09"), asOf)
	if old.Level != AlertOverdue || old.LevelName != "Ran out" || !strings.Contains(old.Message, "do not trade on it") {
		t.Errorf("9 March 2026 = %+v, want it to have run out", old)
	}
	for _, date := range []string{"2026-03-10", "2026-12-21"} {
		now := DueStatus(DefaultParams(), DuePrinted, day(date), asOf)
		if now.Level != AlertCritical || now.LevelName != "Check on FoSCoS" {
			t.Errorf("%s = %v (%s), want a check on FoSCoS and not overdue", date, now.Level, now.LevelName)
		}
		if strings.Contains(strings.ToLower(now.Message), "expired") {
			t.Errorf("%s must not be called expired: %q", date, now.Message)
		}
	}
	ahead := DueStatus(DefaultParams(), DuePrinted, day("2027-01-01"), asOf)
	if ahead.Level != AlertWarning || !strings.Contains(ahead.Message, "Check its status and the fee due date on FoSCoS") {
		t.Errorf("a printed date ahead = %+v", ahead)
	}
}

func TestDueStatusWithOverriddenThresholds(t *testing.T) {
	asOf, due := day("2026-11-24"), day("2026-12-04") // ten days out
	if got := DueStatus(DefaultParams(), DueFee, due, asOf).Level; got != AlertWarning {
		t.Fatalf("with the default thresholds: Level = %v, want Warning", got)
	}
	p := DefaultParams()
	p.AlertCriticalDays = 14
	if got := DueStatus(p, DueFee, due, asOf).Level; got != AlertCritical {
		t.Errorf("with a fourteen-day critical threshold: Level = %v, want Critical", got)
	}
}

func TestParseDate(t *testing.T) {
	tests := []struct {
		in      string
		wantErr bool
	}{
		{"2026-11-24", false},
		{" 2026-11-24 ", false},
		{"2028-02-29", false},
		{"2000-02-29", false},
		{"2027-02-29", true},
		{"2100-02-29", true},
		{"2026-13-01", true},
		{"2026-00-10", true},
		{"2026-04-31", true},
		{"2026-11-32", true},
		{"24-11-2026", true},
		{"24/11/2026", true},
		{"2026-11", true},
		{"", true},
		{"tomorrow", true},
	}
	for _, tt := range tests {
		t.Run(tt.in, func(t *testing.T) {
			got, err := ParseDate(tt.in)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("ParseDate(%q) = %v, want an error", tt.in, got)
				}
				if !errors.Is(err, ErrInvalidDate) {
					t.Errorf("ParseDate(%q) = %v, want it to wrap ErrInvalidDate", tt.in, err)
				}
				return
			}
			if err != nil {
				t.Fatalf("ParseDate(%q) = %v", tt.in, err)
			}
			if got.Format(DateLayout) != strings.TrimSpace(tt.in) {
				t.Errorf("ParseDate(%q) came back as %q", tt.in, got.Format(DateLayout))
			}
		})
	}
}

func TestAlertLevelNamesAndJSON(t *testing.T) {
	tests := []struct {
		level AlertLevel
		name  string
		slug  string
	}{
		{AlertUnknown, "Unknown", "unknown"},
		{AlertOK, "In date", "ok"},
		{AlertNotice, "Notice", "notice"},
		{AlertWarning, "Warning", "warning"},
		{AlertCritical, "Critical", "critical"},
		{AlertOverdue, "Overdue", "overdue"},
	}
	for _, tt := range tests {
		if tt.level.Name() != tt.name || tt.level.String() != tt.name {
			t.Errorf("level %d names itself %q, want %q", tt.level, tt.level.Name(), tt.name)
		}
		if tt.level.Slug() != tt.slug {
			t.Errorf("level %q slug = %q, want %q", tt.name, tt.level.Slug(), tt.slug)
		}
		b, err := json.Marshal(tt.level)
		if err != nil {
			t.Fatalf("Marshal(%v) = %v", tt.level, err)
		}
		if want := `"` + tt.slug + `"`; string(b) != want {
			t.Errorf("Marshal(%v) = %s, want %s", tt.level, b, want)
		}
		var back AlertLevel
		if err := json.Unmarshal(b, &back); err != nil {
			t.Fatalf("Unmarshal(%s) = %v", b, err)
		}
		if back != tt.level {
			t.Errorf("round trip of %v gave %v", tt.level, back)
		}
		if got, err := ParseAlertLevel(strings.ToUpper(tt.slug)); err != nil || got != tt.level {
			t.Errorf("ParseAlertLevel(%q) = (%v, %v), want (%v, nil)", tt.slug, got, err, tt.level)
		}
	}
	if AlertOverdue <= AlertOK {
		t.Error("the alert levels should rank by urgency")
	}
	if _, err := ParseAlertLevel("lapsed"); !errors.Is(err, ErrUnknownAlertLevel) {
		t.Errorf("ParseAlertLevel(\"lapsed\") = %v, want ErrUnknownAlertLevel", err)
	}
	var bad AlertLevel
	if err := json.Unmarshal([]byte(`3`), &bad); err == nil {
		t.Error("Unmarshal of a number should fail")
	}
}

func TestLicenceValidate(t *testing.T) {
	good := Licence{
		ID:            "l1",
		BusinessName:  "Ananda Dairy",
		LicenceNumber: "12345678901234",
		Tier:          TierStateLicence,
		ExpiryDate:    "2027-03-31",
	}
	tests := []struct {
		name    string
		mutate  func(l *Licence)
		wantErr bool
	}{
		{"a complete licence", func(*Licence) {}, false},
		{"no licence number is allowed", func(l *Licence) { l.LicenceNumber = "" }, false},
		{"spaces in the number are stripped", func(l *Licence) { l.LicenceNumber = "1234 5678 9012 34" }, false},
		{"hyphens in the number are stripped", func(l *Licence) { l.LicenceNumber = "12345678-901234" }, false},
		{"no business name", func(l *Licence) { l.BusinessName = "   " }, true},
		{"no date at all", func(l *Licence) { l.ExpiryDate = "" }, true},
		{"issued on the last old day, no printed date any more", func(l *Licence) { l.ExpiryDate, l.IssueDate = "", "2026-03-31" }, false},
		{"issued on the last old day, printed date", func(l *Licence) { l.IssueDate = "2026-03-31" }, false},
		{"issued on the first new day, no printed date", func(l *Licence) { l.ExpiryDate, l.IssueDate = "", "2026-04-01" }, false},
		{"issued on the first new day, printed date", func(l *Licence) { l.IssueDate = "2026-04-01" }, true},
		{"an impossible fee date", func(l *Licence) { l.FeeDueDate = "2027-02-30" }, true},
		{"an impossible return date", func(l *Licence) { l.ReturnDueDate = "31 May" }, true},
		{"an impossible expiry date", func(l *Licence) { l.ExpiryDate = "2027-02-29" }, true},
		{"a short licence number", func(l *Licence) { l.LicenceNumber = "1234" }, true},
		{"a long licence number", func(l *Licence) { l.LicenceNumber = "123456789012345" }, true},
		{"letters in the licence number", func(l *Licence) { l.LicenceNumber = "1234567890123A" }, true},
		{"a tier out of range", func(l *Licence) { l.Tier = LicenceTier(9) }, true},
		{"a negative tier", func(l *Licence) { l.Tier = LicenceTier(-1) }, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			l := good
			tt.mutate(&l)
			err := l.Validate()
			if tt.wantErr {
				if err == nil {
					t.Fatal("Validate() = nil, want an error")
				}
				if !errors.Is(err, ErrInvalidLicence) {
					t.Errorf("Validate() = %v, want it to wrap ErrInvalidLicence", err)
				}
				return
			}
			if err != nil {
				t.Errorf("Validate() = %v, want nil", err)
			}
		})
	}
}

func TestNormalizeLicenceNumber(t *testing.T) {
	tests := []struct{ in, want string }{
		{"", ""},
		{"12345678901234", "12345678901234"},
		{"1234 5678 9012 34", "12345678901234"},
		{"12345678-901234", "12345678901234"},
		{"\t123 456", "123456"},
	}
	for _, tt := range tests {
		if got := NormalizeLicenceNumber(tt.in); got != tt.want {
			t.Errorf("NormalizeLicenceNumber(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

func TestWatchlistSortsByUrgency(t *testing.T) {
	asOf := day("2026-11-24")
	licences := []Licence{
		{ID: "a", BusinessName: "Calm Cafe", Tier: TierStateLicence, ExpiryDate: "2027-08-01"},
		{ID: "b", BusinessName: "Overdue Oils", Tier: TierStateLicence, ExpiryDate: "2026-10-01"},
		{ID: "c", BusinessName: "Broken Date", Tier: TierStateLicence, ExpiryDate: "not-a-date"},
		{ID: "d", BusinessName: "Due Tomorrow", Tier: TierBasicRegistration, ExpiryDate: "2026-11-25"},
		{ID: "e", BusinessName: "Long Overdue", Tier: TierCentralLicence, ExpiryDate: "2025-01-01"},
		{ID: "f", BusinessName: "Due In A Month", Tier: TierStateLicence, ExpiryDate: "2026-12-20"},
	}
	got := WatchlistWith(DefaultParams(), licences, asOf)
	if len(got) != len(licences) {
		t.Fatalf("Watchlist returned %d items, want %d", len(got), len(licences))
	}
	wantOrder := []string{"e", "b", "d", "f", "a", "c"}
	for i, want := range wantOrder {
		if got[i].Licence.ID != want {
			t.Errorf("position %d = %q (%s), want %q",
				i, got[i].Licence.ID, got[i].Licence.BusinessName, want)
		}
	}
	last := got[len(got)-1]
	if last.Next.Level != AlertUnknown || last.Next.LevelName != "Not watched" || !strings.Contains(last.Messages[0], "could not be read") {
		t.Errorf("the unreadable date should be marked as not watched, got %+v", last)
	}
	if got[0].Next.LevelName != "Ran out" || got[1].Next.LevelName != "Check on FoSCoS" {
		t.Errorf("printed dates before and after the rule change = %q, %q", got[0].Next.LevelName, got[1].Next.LevelName)
	}
}

func TestWatchShowsTheMostUrgentDateAndNamesMissingOnes(t *testing.T) {
	asOf := day("2027-06-02")
	l := Licence{ID: "a", BusinessName: "A", Tier: TierStateLicence, IssueDate: "2026-05-01",
		FeeDueDate: "2027-12-31", ReturnDueDate: "2027-05-31"}
	got := Watchlist([]Licence{l}, asOf)[0]
	if got.Next.Kind != DueReturn || got.Next.Level != AlertOverdue || len(got.Messages) != 2 {
		t.Errorf("a missed return should come first: %+v", got)
	}

	// Without a fee date nothing may read as in order.
	l.FeeDueDate, l.ReturnDueDate = "", "2028-05-31"
	got = Watchlist([]Licence{l}, asOf)[0]
	if got.Next.LevelName != "Fee date missing" || !strings.Contains(strings.Join(got.Messages, " "), "no due date saved") {
		t.Errorf("a missing fee date should be named: %+v", got)
	}
	l.ReturnDueDate = ""
	got = Watchlist([]Licence{l}, asOf)[0]
	if got.Next.Level != AlertUnknown || got.Next.LevelName != "Fee date missing" || got.Next.Date != "" {
		t.Errorf("a licence with no dates should not look watched: %+v", got)
	}

	// A Registration holder does not file the return, so it is not mentioned.
	reg := Watchlist([]Licence{{ID: "b", BusinessName: "B", Tier: TierBasicRegistration, IssueDate: "2026-05-01", FeeDueDate: "2028-04-30"}}, asOf)[0]
	if reg.Next.Level != AlertOK || len(reg.Messages) != 1 {
		t.Errorf("a registration with its fee date = %+v", reg)
	}
}

// An older licence that has moved to the new system may print no date, and one
// saved with an earlier version of this tool may carry a date that was made up
// because the field was required.
func TestWatchNamesWhatIsMissingOnOlderRecords(t *testing.T) {
	messages := func(l Licence) string {
		l.BusinessName, l.Tier = "A", TierBasicRegistration
		return strings.Join(Watchlist([]Licence{l}, day("2026-12-22"))[0].Messages, " ")
	}
	const noPrinted, noIssue = "usually prints one", "clear the \"valid up to\" date"
	for _, tt := range []struct {
		name                string
		l                   Licence
		wantPrint, wantDate bool
	}{
		{"older, nothing printed", Licence{IssueDate: "2026-03-31"}, true, false},
		{"new, nothing printed", Licence{IssueDate: "2026-04-01"}, false, false},
		{"printed 31 March 2026, so issued before", Licence{ExpiryDate: "2026-03-31"}, false, false},
		{"printed later, issue date unknown", Licence{ExpiryDate: "2027-06-01"}, false, true},
		{"printed later, issue date known", Licence{ExpiryDate: "2027-06-01", IssueDate: "2025-06-02"}, false, false},
	} {
		got := messages(tt.l)
		if strings.Contains(got, noPrinted) != tt.wantPrint || strings.Contains(got, noIssue) != tt.wantDate {
			t.Errorf("%s: %s", tt.name, got)
		}
	}
}

func TestWatchlistTieBreaksByName(t *testing.T) {
	asOf := day("2026-11-24")
	licences := []Licence{
		{ID: "z", BusinessName: "Zephyr Foods", Tier: TierStateLicence, ExpiryDate: "2026-12-01"},
		{ID: "a", BusinessName: "Amrit Foods", Tier: TierStateLicence, ExpiryDate: "2026-12-01"},
		{ID: "m", BusinessName: "Madhu Foods", Tier: TierStateLicence, ExpiryDate: "2026-12-01"},
	}
	got := Watchlist(licences, asOf)
	want := []string{"Amrit Foods", "Madhu Foods", "Zephyr Foods"}
	for i, name := range want {
		if got[i].Licence.BusinessName != name {
			t.Errorf("position %d = %q, want %q", i, got[i].Licence.BusinessName, name)
		}
	}
}

func TestWatchlistWithNoLicences(t *testing.T) {
	got := Watchlist(nil, day("2026-11-24"))
	if got == nil {
		t.Fatal("Watchlist(nil) = nil, want an empty list so it serialises as []")
	}
	if len(got) != 0 {
		t.Errorf("Watchlist(nil) has %d items, want none", len(got))
	}
}

func TestLicenceJSONRoundTrip(t *testing.T) {
	in := Licence{
		ID:            "l1",
		BusinessName:  "Ananda Dairy",
		LicenceNumber: "12345678901234",
		Tier:          TierCentralLicence,
		ExpiryDate:    "2029-02-28",
		Notes:         "Plant licence",
	}
	b, err := json.Marshal(in)
	if err != nil {
		t.Fatalf("Marshal() = %v", err)
	}
	if !strings.Contains(string(b), `"tier":"central"`) {
		t.Errorf("stored form %s should write the tier as a readable slug", b)
	}
	var out Licence
	if err := json.Unmarshal(b, &out); err != nil {
		t.Fatalf("Unmarshal() = %v", err)
	}
	if out != in {
		t.Errorf("round trip gave %+v, want %+v", out, in)
	}
}
