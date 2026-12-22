package fssai

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
)

// DateLayout is the date format used everywhere a date is stored or entered.
const DateLayout = "2006-01-02"

// AlertLevel grades how urgent a date is.
type AlertLevel int

// The alert levels, from "nothing to do" to "overdue".
const (
	// AlertUnknown is used when a date is missing or cannot be read.
	AlertUnknown AlertLevel = iota - 1
	AlertOK
	AlertNotice
	AlertWarning
	AlertCritical
	AlertOverdue
)

// Name returns the display name of the alert level.
func (l AlertLevel) Name() string {
	switch l {
	case AlertOK:
		return "In date"
	case AlertNotice:
		return "Notice"
	case AlertWarning:
		return "Warning"
	case AlertCritical:
		return "Critical"
	case AlertOverdue:
		return "Overdue"
	}
	return "Unknown"
}

func (l AlertLevel) String() string { return l.Name() }

// Slug returns a stable machine-readable key for the alert level.
func (l AlertLevel) Slug() string {
	switch l {
	case AlertOK:
		return "ok"
	case AlertNotice:
		return "notice"
	case AlertWarning:
		return "warning"
	case AlertCritical:
		return "critical"
	case AlertOverdue:
		return "overdue"
	}
	return "unknown"
}

// ErrUnknownAlertLevel reports an alert level slug that names no level.
var ErrUnknownAlertLevel = errors.New("unknown alert level")

// ParseAlertLevel reads an alert level from its slug.
func ParseAlertLevel(s string) (AlertLevel, error) {
	for _, l := range []AlertLevel{
		AlertUnknown, AlertOK, AlertNotice, AlertWarning, AlertCritical, AlertOverdue,
	} {
		if l.Slug() == strings.ToLower(strings.TrimSpace(s)) {
			return l, nil
		}
	}
	return AlertUnknown, fmt.Errorf("%w: %q", ErrUnknownAlertLevel, s)
}

// MarshalJSON writes the alert level as its slug.
func (l AlertLevel) MarshalJSON() ([]byte, error) { return json.Marshal(l.Slug()) }

// UnmarshalJSON reads an alert level written as a slug.
func (l *AlertLevel) UnmarshalJSON(b []byte) error {
	var s string
	if err := json.Unmarshal(b, &s); err != nil {
		return err
	}
	parsed, err := ParseAlertLevel(s)
	if err != nil {
		return err
	}
	*l = parsed
	return nil
}

// ErrInvalidDate reports a date that is not a real calendar date in
// [DateLayout].
var ErrInvalidDate = errors.New("invalid date")

// ParseDate reads a YYYY-MM-DD date as a calendar date. It rejects dates that
// do not exist, so 2027-02-29 fails while 2028-02-29 is accepted.
func ParseDate(s string) (time.Time, error) {
	t, err := time.Parse(DateLayout, strings.TrimSpace(s))
	if err != nil {
		return time.Time{}, fmt.Errorf("%w: %q is not a real date written as YYYY-MM-DD", ErrInvalidDate, s)
	}
	return t, nil
}

// civil strips a timestamp down to its calendar date at midnight UTC, so that
// day arithmetic is never shifted by a clock time or a daylight-saving change.
func civil(t time.Time) time.Time {
	y, m, d := t.Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

// dayNumber counts whole days from the Unix epoch to a calendar date. civil
// guarantees an exact multiple of a day, so the division is exact for dates
// before the epoch too.
func dayNumber(t time.Time) int {
	return int(civil(t).Unix() / int64(24*time.Hour/time.Second))
}

// DaysBetween counts calendar days from one date to another, ignoring the time
// of day. It is negative when to is earlier than from. Month lengths and leap
// days are handled by the calendar, not by an approximation.
func DaysBetween(from, to time.Time) int {
	return dayNumber(to) - dayNumber(from)
}

// DueKind says which of a licence's dates is being watched.
type DueKind string

// The dates a licence can carry.
const (
	// DueFee is the day the annual fee is due, as FoSCoS shows it.
	DueFee DueKind = "fee"
	// DueReturn is the day the annual return is due.
	DueReturn DueKind = "return"
	// DuePrinted is the "valid up to" date printed on an older licence.
	DuePrinted DueKind = "printed"
)

// Label returns the display name of the date.
func (k DueKind) Label() string {
	switch k {
	case DueFee:
		return "Annual fee"
	case DueReturn:
		return "Annual return"
	}
	return "Printed valid up to"
}

// Due is how one date of a licence stands on a given day.
type Due struct {
	Kind          DueKind    `json:"kind"`
	KindLabel     string     `json:"kindLabel"`
	Date          string     `json:"date"`
	AsOf          string     `json:"asOf"`
	DaysRemaining int        `json:"daysRemaining"`
	Level         AlertLevel `json:"level"`
	LevelName     string     `json:"levelName"`
	Message       string     `json:"message"`
}

// DueStatus reports the days remaining and the alert level for one date. The
// due date itself still counts as in time.
func DueStatus(p Params, kind DueKind, date, asOf time.Time) Due {
	days := DaysBetween(asOf, date)
	d := Due{
		Kind:          kind,
		KindLabel:     kind.Label(),
		Date:          civil(date).Format(DateLayout),
		AsOf:          civil(asOf).Format(DateLayout),
		DaysRemaining: days,
	}
	switch {
	case days < 0:
		d.Level = AlertOverdue
	case days <= p.AlertCriticalDays:
		d.Level = AlertCritical
	case days <= p.AlertWarningDays:
		d.Level = AlertWarning
	case days <= p.AlertNoticeDays:
		d.Level = AlertNotice
	default:
		d.Level = AlertOK
	}
	d.LevelName = d.Level.Name()

	left := plural(days, "day") + " left. "
	if days == 0 {
		left = "Due today. "
	}
	ago := plural(-days, "day") + " ago"
	switch {
	case kind == DueFee && days < 0:
		d.Message = "The annual fee was due " + ago + ". If it is not paid, the licence or registration counts as suspended and no food business may be done until it is. If you have paid, save the next due date FoSCoS shows."
	case kind == DueFee:
		d.Message = left + "Pay the annual fee on FoSCoS by this date. You can pay for any number of years at once."
	case kind == DueReturn && days < 0:
		d.Message = "The annual return was due " + ago + ". If it is not filed, the licence counts as suspended and no food business may be done until it is filed with the penalty. If you have filed, save the next due date."
	case kind == DueReturn:
		d.Message = left + "File the annual return on FoSCoS by this date."
	case d.Date < PerpetualRuleFrom && days < 0:
		d.LevelName = "Ran out"
		d.Message = "The printed date passed " + ago + ", while licences still ran out on that date. If it was renewed, save the new details. If it was not, do not trade on it: ask on FoSCoS whether you need a fresh application."
	case days < 0:
		// Not graded as expired: no FSSAI text settles what an older licence
		// has to do when its printed date passes under the new rule.
		d.Level, d.LevelName = AlertCritical, "Check on FoSCoS"
		d.Message = "The printed date passed " + ago + ". " + olderLicenceText + " Check its status and the fee due date on FoSCoS now."
	default:
		if days == 0 {
			left = "The printed date is today. "
		}
		d.Message = left + olderLicenceText + " Check its status and the fee due date on FoSCoS before this date."
	}
	return d
}

// olderLicenceText is what can honestly be said about a printed "valid up to"
// date since the rule changed.
const olderLicenceText = "Since 10 March 2026 a licence stays valid until it is suspended, cancelled or surrendered, and FSSAI says renewal is not required. Some advisers say an older licence still needs one last renewal, and no FSSAI text settling that was found."

func plural(n int, word string) string {
	if n == 1 {
		return fmt.Sprintf("1 %s", word)
	}
	return fmt.Sprintf("%d %ss", n, word)
}

// Licence is one saved registration or licence being watched. Records saved by
// earlier versions have only ExpiryDate.
type Licence struct {
	ID            string      `json:"id"`
	BusinessName  string      `json:"businessName"`
	LicenceNumber string      `json:"licenceNumber"`
	Tier          LicenceTier `json:"tier"`
	// IssueDate decides whether the licence has an expiry date at all.
	IssueDate string `json:"issueDate,omitempty"`
	// ExpiryDate is the "valid up to" date printed on a licence issued before
	// 1 April 2026. Later ones have none.
	ExpiryDate string `json:"expiryDate"`
	// FeeDueDate and ReturnDueDate are the next due dates the user read off
	// FoSCoS. The return date stays empty for those who do not file.
	FeeDueDate    string `json:"feeDueDate,omitempty"`
	ReturnDueDate string `json:"returnDueDate,omitempty"`
	Notes         string `json:"notes"`
}

// HasNoExpiry reports whether the licence was issued on or after 1 April 2026,
// and so has no expiry date.
func (l Licence) HasNoExpiry() bool {
	issued, err := ParseDate(l.IssueDate)
	return err == nil && issued.Format(DateLayout) >= NoExpiryIssuedFrom
}

// ErrInvalidLicence reports a saved licence that cannot be watched.
var ErrInvalidLicence = errors.New("invalid licence")

// Validate checks the fields the watchdog depends on. The licence number is
// optional, but when it is given it has to be the fourteen digits FSSAI
// issues.
func (l Licence) Validate() error {
	if strings.TrimSpace(l.BusinessName) == "" {
		return fmt.Errorf("%w: a business name is needed", ErrInvalidLicence)
	}
	for _, raw := range []string{l.IssueDate, l.ExpiryDate, l.FeeDueDate, l.ReturnDueDate} {
		if strings.TrimSpace(raw) == "" {
			continue
		}
		if _, err := ParseDate(raw); err != nil {
			return fmt.Errorf("%w: %v", ErrInvalidLicence, err)
		}
	}
	switch printed := strings.TrimSpace(l.ExpiryDate) != ""; {
	case l.HasNoExpiry() && printed:
		return fmt.Errorf("%w: a licence issued on or after 1 April 2026 has no expiry date; leave \"valid up to\" empty and save the annual fee due date instead", ErrInvalidLicence)
	case strings.TrimSpace(l.IssueDate) == "" && !printed:
		return fmt.Errorf("%w: enter the issue date, or the \"valid up to\" date if the licence was issued before 1 April 2026", ErrInvalidLicence)
	}
	if l.Tier < TierBasicRegistration || l.Tier > TierCentralLicence {
		return fmt.Errorf("%w: %v", ErrInvalidLicence, ErrUnknownTier)
	}
	if n := NormalizeLicenceNumber(l.LicenceNumber); n != "" {
		if len(n) != LicenceNumberDigits {
			return fmt.Errorf("%w: an FSSAI number is %d digits, got %d",
				ErrInvalidLicence, LicenceNumberDigits, len(n))
		}
		for _, c := range n {
			if c < '0' || c > '9' {
				return fmt.Errorf("%w: an FSSAI number is all digits", ErrInvalidLicence)
			}
		}
	}
	return nil
}

// NormalizeLicenceNumber strips the spaces and hyphens people type into a
// licence number field.
func NormalizeLicenceNumber(s string) string {
	var b strings.Builder
	for _, c := range s {
		if c == ' ' || c == '-' || c == '\t' {
			continue
		}
		b.WriteRune(c)
	}
	return b.String()
}

// WatchItem pairs a saved licence with how its dates stand today.
type WatchItem struct {
	Licence Licence `json:"licence"`
	// Next is the most urgent date.
	Next Due `json:"next"`
	// Messages says what to do about every date, and names the dates that are
	// missing, the most urgent first.
	Messages []string `json:"messages"`
}

// Watchlist grades every saved licence as of a given day and sorts the list by
// urgency, using the default alert thresholds.
func Watchlist(ls []Licence, asOf time.Time) []WatchItem {
	return WatchlistWith(DefaultParams(), ls, asOf)
}

// watch grades every date one licence carries.
func watch(p Params, l Licence, asOf time.Time) WatchItem {
	var dues []Due
	var unread []string
	for _, f := range []struct {
		kind DueKind
		raw  string
	}{{DueFee, l.FeeDueDate}, {DueReturn, l.ReturnDueDate}, {DuePrinted, l.ExpiryDate}} {
		if strings.TrimSpace(f.raw) == "" {
			continue
		}
		date, err := ParseDate(f.raw)
		if err != nil {
			unread = append(unread, fmt.Sprintf("%s: the date %q could not be read, so it is not being watched.", f.kind.Label(), f.raw))
			continue
		}
		dues = append(dues, DueStatus(p, f.kind, date, asOf))
	}
	slices.SortStableFunc(dues, moreUrgent)

	item := WatchItem{Licence: l, Messages: unread}
	for _, d := range dues {
		item.Messages = append(item.Messages, d.KindLabel+": "+d.Message)
	}
	if len(dues) > 0 {
		item.Next = dues[0]
	}
	if len(dues) == 0 || len(unread) > 0 {
		item.Next.Level, item.Next.LevelName = AlertUnknown, "Not watched"
	}
	item.Next.AsOf = civil(asOf).Format(DateLayout)

	switch printed := strings.TrimSpace(l.ExpiryDate); {
	case printed == "" && !l.HasNoExpiry():
		item.Messages = append(item.Messages, "Printed valid up to: no date saved. A licence issued before 1 April 2026 usually prints one. If yours does, save it with Change. If FoSCoS shows none now, the annual fee date is the one to watch.")
	case printed >= NoExpiryIssuedFrom && strings.TrimSpace(l.IssueDate) == "":
		item.Messages = append(item.Messages, "Issue date: none saved. If this was issued on or after 1 April 2026 it has no expiry date: use Change to save the issue date and clear the \"valid up to\" date.")
	}
	if strings.TrimSpace(l.FeeDueDate) == "" && item.Next.LevelName != "Ran out" {
		item.Messages = append(item.Messages, "Annual fee: no due date saved, so nothing here is watching it. A missed fee suspends the licence or registration. Look the date up on FoSCoS and save it with Change.")
		if item.Next.Level == AlertOK || len(dues)+len(unread) == 0 {
			item.Next.LevelName = "Fee date missing"
		}
	}
	if strings.TrimSpace(l.ReturnDueDate) == "" && l.Tier != TierBasicRegistration {
		item.Messages = append(item.Messages, "Annual return: no due date saved. If you make, repack, relabel or import food you file one by 31 May each year.")
	}
	return item
}

// moreUrgent orders dates by alert level, then by the days left.
func moreUrgent(a, b Due) int {
	return cmp.Or(cmp.Compare(b.Level, a.Level), cmp.Compare(a.DaysRemaining, b.DaysRemaining))
}

// WatchlistWith grades and sorts the saved licences against a caller-supplied
// threshold set. The most urgent licence comes first; one with a date that
// cannot be read, or with no date at all, is listed last and marked so that it
// cannot quietly look safe.
func WatchlistWith(p Params, ls []Licence, asOf time.Time) []WatchItem {
	out := make([]WatchItem, 0, len(ls))
	for _, l := range ls {
		out = append(out, watch(p, l, asOf))
	}
	slices.SortStableFunc(out, func(a, b WatchItem) int {
		return cmp.Or(moreUrgent(a.Next, b.Next),
			strings.Compare(a.Licence.BusinessName, b.Licence.BusinessName),
			strings.Compare(a.Licence.ID, b.Licence.ID))
	})
	return out
}
